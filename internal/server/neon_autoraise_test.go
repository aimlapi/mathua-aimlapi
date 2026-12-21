package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

type recordedNeonPatch struct {
	MinCU float64
	MaxCU float64
}

func neonPatchServer(t *testing.T) (*httptest.Server, *[]recordedNeonPatch, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	var calls []recordedNeonPatch
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/projects/proj/endpoints/ep" {
			t.Errorf("unexpected Neon request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected Neon auth header")
		}
		var body struct {
			Endpoint struct {
				MinCU float64 `json:"autoscaling_limit_min_cu"`
				MaxCU float64 `json:"autoscaling_limit_max_cu"`
			} `json:"endpoint"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode patch: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		calls = append(calls, recordedNeonPatch{MinCU: body.Endpoint.MinCU, MaxCU: body.Endpoint.MaxCU})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"endpoint":{}}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls, &mu
}

func testNeonAutoRaiseController(e *adminEnv, baseURL string, now *time.Time) *NeonAutoRaiseController {
	return &NeonAutoRaiseController{
		repo: e.store,
		cfg: NeonAutoRaiseConfig{
			Enabled:            true,
			APIKey:             "test-key",
			ProjectID:          "proj",
			EndpointID:         "ep",
			BaseURL:            baseURL,
			DefaultMinCU:       0.25,
			DefaultMaxCU:       8,
			RaisedMinCU:        8,
			RaisedMaxCU:        16,
			PollInterval:       time.Minute,
			Lookback:           2 * time.Minute,
			RejectionThreshold: 10,
			MaxRaisedDuration:  20 * time.Minute,
			MinRaisedDuration:  2 * time.Minute,
			QuietPeriod:        5 * time.Minute,
			Cooldown:           10 * time.Minute,
			MonthlyBudget:      time.Hour,
		},
		client: http.DefaultClient,
		now:    func() time.Time { return *now },
	}
}

func TestNeonAutoRaiseRaisesAndRestoresWithGuards(t *testing.T) {
	e := newAdminEnv(t)
	server, calls, mu := neonPatchServer(t)
	history := e.store.(storage.OperationsHistoryStore)
	stateStore := e.store.(storage.NeonAutoRaiseStore)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	controller := testNeonAutoRaiseController(e, server.URL, &now)

	ctx := context.Background()
	if err := history.InsertOperationProcessSample(ctx, storage.OperationProcessSample{
		SampledAt: now.Add(-30 * time.Second), ReplicaID: "web-a", Role: "web", LoadShedRejected: 12,
	}); err != nil {
		t.Fatalf("insert pressure sample: %v", err)
	}
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("raise: %v", err)
	}
	mu.Lock()
	if len(*calls) != 1 || (*calls)[0].MinCU != 8 || (*calls)[0].MaxCU != 16 {
		t.Fatalf("raise calls = %+v", *calls)
	}
	mu.Unlock()
	state, err := stateStore.GetNeonAutoRaiseState(ctx)
	if err != nil || state.RaisedSince != now.Unix() || state.LastAction != "raised" {
		t.Fatalf("raised state = %+v, err=%v", state, err)
	}

	// A second interval while still raised must not issue another patch.
	now = now.Add(time.Minute)
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("still raised: %v", err)
	}
	mu.Lock()
	if len(*calls) != 1 {
		t.Fatalf("unexpected extra patch calls = %+v", *calls)
	}
	mu.Unlock()

	// Expiry restores the default range and records raised time.
	now = now.Add(19 * time.Minute)
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("restore: %v", err)
	}
	mu.Lock()
	if len(*calls) != 2 || (*calls)[1].MinCU != 0.25 || (*calls)[1].MaxCU != 8 {
		t.Fatalf("restore calls = %+v", *calls)
	}
	mu.Unlock()
	state, err = stateStore.GetNeonAutoRaiseState(ctx)
	if err != nil || state.RaisedSince != 0 || state.RaisedUntil != 0 || state.RaisedSeconds != 20*60 || state.LastAction != "restored" {
		t.Fatalf("restored state = %+v, err=%v", state, err)
	}

	// Cooldown prevents immediate re-raise even under pressure.
	if err := history.InsertOperationProcessSample(ctx, storage.OperationProcessSample{
		SampledAt: now.Add(-30 * time.Second), ReplicaID: "web-a", Role: "web", LoadShedRejected: 50,
	}); err != nil {
		t.Fatalf("insert cooldown pressure: %v", err)
	}
	now = now.Add(5 * time.Minute)
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("cooldown: %v", err)
	}
	mu.Lock()
	if len(*calls) != 2 {
		t.Fatalf("cooldown allowed another raise: %+v", *calls)
	}
	mu.Unlock()
}

func TestNeonAutoRaiseHonorsMonthlyBudgetAndDisabledFlag(t *testing.T) {
	e := newAdminEnv(t)
	server, calls, mu := neonPatchServer(t)
	history := e.store.(storage.OperationsHistoryStore)
	stateStore := e.store.(storage.NeonAutoRaiseStore)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	controller := testNeonAutoRaiseController(e, server.URL, &now)
	ctx := context.Background()

	if err := stateStore.SaveNeonAutoRaiseState(ctx, storage.NeonAutoRaiseState{
		RaisedSeconds: 3600, BudgetMonth: "2026-12",
	}); err != nil {
		t.Fatalf("seed state: %v", err)
	}
	if err := history.InsertOperationProcessSample(ctx, storage.OperationProcessSample{
		SampledAt: now.Add(-30 * time.Second), ReplicaID: "web-a", Role: "web", LoadShedRejected: 100,
	}); err != nil {
		t.Fatalf("insert pressure: %v", err)
	}
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("budget run: %v", err)
	}
	mu.Lock()
	if len(*calls) != 0 {
		t.Fatalf("monthly budget allowed raise: %+v", *calls)
	}
	mu.Unlock()

	disabled := testNeonAutoRaiseController(e, server.URL, &now)
	disabled.cfg.Enabled = false
	if disabled.Enabled() {
		t.Fatal("disabled controller reports Enabled")
	}
	if err := disabled.RunOnce(ctx); err != nil {
		t.Fatalf("disabled RunOnce: %v", err)
	}
	// Disabling auto-raise must still restore an expired raised endpoint.
	if err := stateStore.SaveNeonAutoRaiseState(ctx, storage.NeonAutoRaiseState{
		RaisedSince: now.Add(-30 * time.Minute).Unix(),
		RaisedUntil: now.Add(-time.Minute).Unix(),
		LastAction:  "raised",
		BudgetMonth: "2026-12",
	}); err != nil {
		t.Fatalf("seed raised state: %v", err)
	}
	if err := disabled.RunOnce(ctx); err != nil {
		t.Fatalf("disabled restore: %v", err)
	}
	mu.Lock()
	if len(*calls) != 1 || (*calls)[0].MinCU != 0.25 || (*calls)[0].MaxCU != 8 {
		t.Fatalf("disabled restore calls = %+v", *calls)
	}
	mu.Unlock()
}
