package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

type fakeNeonServer struct {
	mu                sync.Mutex
	minCU             float64
	maxCU             float64
	state             string
	patchCalls        int
	getCalls          int
	patchFailures     []int
	getFailures       []int
	failGetAfterPatch int
	patchEntered      chan struct{}
	patchBlock        chan struct{}
}

func newFakeNeonServer(t *testing.T) (*fakeNeonServer, *httptest.Server) {
	t.Helper()
	f := &fakeNeonServer{minCU: 0.25, maxCU: 8, state: "active"}
	srv := httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeNeonServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer test-key" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.Path != "/projects/proj/endpoints/ep" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodGet:
		f.mu.Lock()
		f.getCalls++
		if len(f.getFailures) > 0 {
			status := f.getFailures[0]
			f.getFailures = f.getFailures[1:]
			f.mu.Unlock()
			w.WriteHeader(status)
			return
		}
		minCU, maxCU, state := f.minCU, f.maxCU, f.state
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"endpoint": map[string]any{
				"autoscaling_limit_min_cu": minCU,
				"autoscaling_limit_max_cu": maxCU,
				"current_state":            state,
			},
		})
	case http.MethodPatch:
		var body struct {
			Endpoint struct {
				MinCU float64 `json:"autoscaling_limit_min_cu"`
				MaxCU float64 `json:"autoscaling_limit_max_cu"`
			} `json:"endpoint"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		if f.patchEntered != nil {
			select {
			case f.patchEntered <- struct{}{}:
			default:
			}
		}
		block := f.patchBlock
		if block != nil {
			f.mu.Unlock()
			<-block
			f.mu.Lock()
		}
		if len(f.patchFailures) > 0 {
			status := f.patchFailures[0]
			f.patchFailures = f.patchFailures[1:]
			f.mu.Unlock()
			w.WriteHeader(status)
			return
		}
		f.minCU = body.Endpoint.MinCU
		f.maxCU = body.Endpoint.MaxCU
		f.patchCalls++
		if f.failGetAfterPatch > 0 {
			f.failGetAfterPatch--
			f.getFailures = append(f.getFailures, http.StatusServiceUnavailable)
		}
		minCU, maxCU := f.minCU, f.maxCU
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"endpoint": map[string]any{
				"autoscaling_limit_min_cu": minCU,
				"autoscaling_limit_max_cu": maxCU,
			},
		})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (f *fakeNeonServer) rangeNow() (float64, float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.minCU, f.maxCU
}

func (f *fakeNeonServer) patches() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.patchCalls
}

func (f *fakeNeonServer) queuePatchFailures(statuses ...int) {
	f.mu.Lock()
	f.patchFailures = append(f.patchFailures, statuses...)
	f.mu.Unlock()
}

func (f *fakeNeonServer) queueGetFailures(statuses ...int) {
	f.mu.Lock()
	f.getFailures = append(f.getFailures, statuses...)
	f.mu.Unlock()
}

func (f *fakeNeonServer) setRange(minCU, maxCU float64) {
	f.mu.Lock()
	f.minCU, f.maxCU = minCU, maxCU
	f.mu.Unlock()
}

func testNeonAutoRaiseController(e *adminEnv, baseURL string, now *time.Time) *NeonAutoRaiseController {
	return testNeonAutoRaiseControllerWithRepo(e, baseURL, now, e.store)
}

func testNeonAutoRaiseControllerWithRepo(e *adminEnv, baseURL string, now *time.Time, repo storage.Repository) *NeonAutoRaiseController {
	return &NeonAutoRaiseController{
		repo: repo,
		cfg: NeonAutoRaiseConfig{
			Enabled:              true,
			APIKey:               "test-key",
			ProjectID:            "proj",
			EndpointID:           "ep",
			BaseURL:              baseURL,
			DefaultMinCU:         0.25,
			DefaultMaxCU:         8,
			RaisedMinCU:          8,
			RaisedMaxCU:          16,
			PollInterval:         time.Minute,
			Lookback:             2 * time.Minute,
			RejectionThreshold:   25,
			DBLatencyThresholdMS: 100,
			MaxRaisedDuration:    20 * time.Minute,
			MinRaisedDuration:    2 * time.Minute,
			QuietPeriod:          5 * time.Minute,
			Cooldown:             10 * time.Minute,
			MonthlyBudget:        time.Hour,
			LeaseDuration:        30 * time.Second,
		},
		client: &http.Client{Timeout: 5 * time.Second},
		now:    func() time.Time { return *now },
		owner:  "worker-a",
	}
}

func insertDBPressure(t *testing.T, e *adminEnv, at time.Time, count int64) {
	t.Helper()
	history := e.store.(storage.OperationsHistoryStore)
	if err := history.InsertOperationProcessSample(context.Background(), storage.OperationProcessSample{
		SampledAt: at, ReplicaID: "web-a", Role: "web", DBLoadShedRejected: count,
	}); err != nil {
		t.Fatalf("insert pressure sample: %v", err)
	}
}

func insertGenericPressure(t *testing.T, e *adminEnv, at time.Time, count int64) {
	t.Helper()
	history := e.store.(storage.OperationsHistoryStore)
	if err := history.InsertOperationProcessSample(context.Background(), storage.OperationProcessSample{
		SampledAt: at, ReplicaID: "web-a", Role: "web", LoadShedRejected: count,
	}); err != nil {
		t.Fatalf("insert generic pressure sample: %v", err)
	}
}

func seedAutoRaiseState(t *testing.T, e *adminEnv, state storage.NeonAutoRaiseState) {
	t.Helper()
	if err := e.store.(storage.NeonAutoRaiseStore).SaveNeonAutoRaiseState(context.Background(), state); err != nil {
		t.Fatalf("seed state: %v", err)
	}
}

func loadAutoRaiseState(t *testing.T, e *adminEnv) storage.NeonAutoRaiseState {
	t.Helper()
	state, err := e.store.(storage.NeonAutoRaiseStore).GetNeonAutoRaiseState(context.Background())
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	return state
}

type auditStore struct {
	storage.Repository
	inner          storage.NeonAutoRaiseStore
	history        storage.OperationsHistoryStore
	failGetState   func() error
	failSaveLeased func(storage.NeonAutoRaiseState) error
	failSamples    func() error
}

func newAuditStore(e *adminEnv) *auditStore {
	return &auditStore{
		Repository: e.store,
		inner:      e.store.(storage.NeonAutoRaiseStore),
		history:    e.store.(storage.OperationsHistoryStore),
	}
}

func (s *auditStore) InsertOperationProcessSample(ctx context.Context, sample storage.OperationProcessSample) error {
	return s.history.InsertOperationProcessSample(ctx, sample)
}

func (s *auditStore) InsertOperationDatabaseSample(ctx context.Context, sample storage.OperationDatabaseSample) error {
	return s.history.InsertOperationDatabaseSample(ctx, sample)
}

func (s *auditStore) OperationProcessSamples(ctx context.Context, since time.Time) ([]storage.OperationProcessSample, error) {
	if s.failSamples != nil {
		if err := s.failSamples(); err != nil {
			return nil, err
		}
	}
	return s.history.OperationProcessSamples(ctx, since)
}

func (s *auditStore) OperationDatabaseSamples(ctx context.Context, since time.Time) ([]storage.OperationDatabaseSample, error) {
	return s.history.OperationDatabaseSamples(ctx, since)
}

func (s *auditStore) PruneOperationsHistory(ctx context.Context, before time.Time) error {
	return s.history.PruneOperationsHistory(ctx, before)
}

func (s *auditStore) InsertInfraInventorySample(ctx context.Context, sample storage.InfraInventorySample) error {
	return s.history.InsertInfraInventorySample(ctx, sample)
}

func (s *auditStore) InfraInventorySamples(ctx context.Context, since time.Time) ([]storage.InfraInventorySample, error) {
	return s.history.InfraInventorySamples(ctx, since)
}

func (s *auditStore) PruneInfraInventoryHistory(ctx context.Context, before time.Time) error {
	return s.history.PruneInfraInventoryHistory(ctx, before)
}

func (s *auditStore) GetNeonAutoRaiseState(ctx context.Context) (storage.NeonAutoRaiseState, error) {
	if s.failGetState != nil {
		if err := s.failGetState(); err != nil {
			return storage.NeonAutoRaiseState{}, err
		}
	}
	return s.inner.GetNeonAutoRaiseState(ctx)
}

func (s *auditStore) SaveNeonAutoRaiseState(ctx context.Context, state storage.NeonAutoRaiseState) error {
	return s.inner.SaveNeonAutoRaiseState(ctx, state)
}

func (s *auditStore) TryAcquireNeonAutoRaiseLease(ctx context.Context, owner string, now, until time.Time) (bool, error) {
	return s.inner.TryAcquireNeonAutoRaiseLease(ctx, owner, now, until)
}

func (s *auditStore) SaveNeonAutoRaiseStateLeased(ctx context.Context, owner string, now time.Time, state storage.NeonAutoRaiseState) error {
	if s.failSaveLeased != nil {
		if err := s.failSaveLeased(state); err != nil {
			return err
		}
	}
	return s.inner.SaveNeonAutoRaiseStateLeased(ctx, owner, now, state)
}

func (s *auditStore) ReleaseNeonAutoRaiseLease(ctx context.Context, owner string) error {
	return s.inner.ReleaseNeonAutoRaiseLease(ctx, owner)
}

func TestNeonAutoRaiseOnlyCountsDatabaseRejectionsWithinWindow(t *testing.T) {
	e := newAdminEnv(t)
	fake, server := newFakeNeonServer(t)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	controller := testNeonAutoRaiseController(e, server.URL, &now)
	ctx := context.Background()

	insertGenericPressure(t, e, now.Add(-30*time.Second), 100)
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("generic pressure run: %v", err)
	}
	if fake.patches() != 0 {
		t.Fatal("generic load shedding triggered a raise")
	}

	insertDBPressure(t, e, now.Add(-30*time.Second), 24)
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("below threshold run: %v", err)
	}
	if fake.patches() != 0 {
		t.Fatal("24 qualifying rejections triggered a raise")
	}

	insertDBPressure(t, e, now.Add(-20*time.Second), 1)
	if err := controller.RunOnce(ctx); err != nil {
		t.Fatalf("threshold run: %v", err)
	}
	if fake.patches() != 1 {
		t.Fatalf("patches = %d, want 1", fake.patches())
	}
	minCU, maxCU := fake.rangeNow()
	if minCU != 8 || maxCU != 16 {
		t.Fatalf("range = %v-%v, want 8-16", minCU, maxCU)
	}
	state := loadAutoRaiseState(t, e)
	if state.TriggerCount != 1 || state.LastQualifyingRejections != 25 || state.LastAction != "raised" {
		t.Fatalf("state = %+v", state)
	}

	// Expired pressure outside the two-minute lookback is ignored.
	e2 := newAdminEnv(t)
	fake2, server2 := newFakeNeonServer(t)
	controller2 := testNeonAutoRaiseController(e2, server2.URL, &now)
	insertDBPressure(t, e2, now.Add(-2*time.Minute-time.Second), 25)
	if err := controller2.RunOnce(ctx); err != nil {
		t.Fatalf("expired pressure run: %v", err)
	}
	if fake2.patches() != 0 {
		t.Fatal("expired pressure triggered a raise")
	}
	insertDBPressure(t, e2, now.Add(-time.Minute), 25)
	if err := controller2.RunOnce(ctx); err != nil {
		t.Fatalf("fresh pressure run: %v", err)
	}
	if fake2.patches() != 1 {
		t.Fatalf("patches = %d, want 1", fake2.patches())
	}
}

func TestNeonAutoRaiseQuietPeriodMaxDurationAndCooldown(t *testing.T) {
	t.Run("quiet period", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(4 * time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("early quiet run: %v", err)
		}
		if fake.patches() != 1 {
			t.Fatal("restored before quiet period elapsed")
		}
		now = now.Add(time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("quiet restore: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		minCU, maxCU := fake.rangeNow()
		if minCU != 0.25 || maxCU != 8 {
			t.Fatalf("range = %v-%v, want 0.25-8", minCU, maxCU)
		}
		state := loadAutoRaiseState(t, e)
		if state.LastAction != "restored" || state.RaisedSince != 0 || state.RaisedSeconds != 5*60 {
			t.Fatalf("state = %+v", state)
		}
		if state.CooldownUntil != now.Add(10*time.Minute).Unix() {
			t.Fatalf("cooldown = %d, want %d", state.CooldownUntil, now.Add(10*time.Minute).Unix())
		}

		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		now = now.Add(9 * time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("cooldown active run: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatal("cooldown allowed another raise")
		}
		insertDBPressure(t, e, now.Add(-5*time.Second), 25)
		now = now.Add(time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("cooldown boundary run: %v", err)
		}
		if fake.patches() != 3 {
			t.Fatalf("cooldown boundary did not allow raise, patches = %d", fake.patches())
		}
	})

	t.Run("minimum raised duration", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		controller.cfg.QuietPeriod = 30 * time.Second
		controller.cfg.MinRaisedDuration = 2 * time.Minute
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("min duration run: %v", err)
		}
		if fake.patches() != 1 {
			t.Fatal("restored before minimum raised duration")
		}
		now = now.Add(time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("quiet restore after minimum: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
	})

	t.Run("maximum duration", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(19 * time.Minute)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("sustained pressure run: %v", err)
		}
		if fake.patches() != 1 {
			t.Fatal("restored before max duration")
		}
		now = now.Add(time.Minute)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("max duration run: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		state := loadAutoRaiseState(t, e)
		if state.LastAction != "restored" || state.RaisedSeconds != 20*60 {
			t.Fatalf("state = %+v", state)
		}
	})
}

func TestNeonAutoRaiseMonthlyBudgetDurableAndMonthBoundary(t *testing.T) {
	t.Run("exhaustion", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		seedAutoRaiseState(t, e, storage.NeonAutoRaiseState{
			BudgetMonth: "2026-12", RaisedSeconds: 3590,
		})
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise with remaining budget: %v", err)
		}
		state := loadAutoRaiseState(t, e)
		if state.RaisedUntil != now.Add(10*time.Second).Unix() {
			t.Fatalf("raised_until = %d, want %d", state.RaisedUntil, now.Add(10*time.Second).Unix())
		}
		now = now.Add(10 * time.Second)
		insertDBPressure(t, e, now.Add(-time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("budget restore: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		state = loadAutoRaiseState(t, e)
		if state.LastAction != "restored" || state.RaisedSeconds < 3600 {
			t.Fatalf("state = %+v", state)
		}
		now = now.Add(11 * time.Minute)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("exhausted budget run: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatal("exhausted monthly budget allowed another raise")
		}
	})

	t.Run("restart accrual", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		first := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := first.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(5 * time.Minute)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := first.RunOnce(ctx); err != nil {
			t.Fatalf("first cycle: %v", err)
		}
		if state := loadAutoRaiseState(t, e); state.RaisedSeconds != 300 {
			t.Fatalf("raised_seconds after first cycle = %d", state.RaisedSeconds)
		}
		restarted := testNeonAutoRaiseController(e, server.URL, &now)
		restarted.owner = "worker-restarted"
		now = now.Add(5 * time.Minute)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := restarted.RunOnce(ctx); err != nil {
			t.Fatalf("restarted cycle: %v", err)
		}
		if state := loadAutoRaiseState(t, e); state.RaisedSeconds != 600 || state.RaisedSince == 0 {
			t.Fatalf("restart reset or lost budget: %+v", state)
		}
		if fake.patches() != 1 {
			t.Fatalf("restart issued extra patches: %d", fake.patches())
		}
		now = now.Add(10 * time.Minute)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := restarted.RunOnce(ctx); err != nil {
			t.Fatalf("expiry after restart: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		if state := loadAutoRaiseState(t, e); state.RaisedSeconds != 1200 || state.RaisedSince != 0 {
			t.Fatalf("final state = %+v", state)
		}
	})

	t.Run("month boundary", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 31, 23, 50, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		controller.cfg.MaxRaisedDuration = 30 * time.Minute
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = time.Date(2026, 12, 31, 23, 55, 0, 0, time.UTC)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("december cycle: %v", err)
		}
		if state := loadAutoRaiseState(t, e); state.RaisedSeconds != 300 || state.BudgetMonth != "2026-12" {
			t.Fatalf("december state = %+v", state)
		}
		now = time.Date(2027, 1, 1, 0, 5, 0, 0, time.UTC)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("january cycle: %v", err)
		}
		state := loadAutoRaiseState(t, e)
		if state.BudgetMonth != "2027-01" || state.RaisedSeconds != 300 || state.RaisedSince == 0 {
			t.Fatalf("january state = %+v", state)
		}
		now = time.Date(2027, 1, 1, 0, 10, 0, 0, time.UTC)
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("january second cycle: %v", err)
		}
		if state := loadAutoRaiseState(t, e); state.RaisedSeconds != 600 {
			t.Fatalf("january raised_seconds = %d, want 600", state.RaisedSeconds)
		}
		if fake.patches() != 1 {
			t.Fatalf("month boundary caused unexpected patches: %d", fake.patches())
		}
	})

	t.Run("new month resets unspent prior budget", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2027, 1, 1, 0, 1, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		seedAutoRaiseState(t, e, storage.NeonAutoRaiseState{
			BudgetMonth: "2026-12", RaisedSeconds: 3600,
		})
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("new month run: %v", err)
		}
		if fake.patches() != 1 {
			t.Fatal("new month budget did not reset")
		}
		if state := loadAutoRaiseState(t, e); state.BudgetMonth != "2027-01" || state.RaisedSeconds != 0 {
			t.Fatalf("state = %+v", state)
		}
	})
}

func TestNeonAutoRaiseCrashRecoveryAndReconciliation(t *testing.T) {
	t.Run("crash after raise restores at expiry", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		first := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := first.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		state := loadAutoRaiseState(t, e)
		if state.RaisedSince == 0 || state.LastAction != "raised" {
			t.Fatalf("raised state not persisted: %+v", state)
		}
		restarted := testNeonAutoRaiseController(e, server.URL, &now)
		restarted.owner = "worker-b"
		now = now.Add(20 * time.Minute)
		if err := restarted.RunOnce(ctx); err != nil {
			t.Fatalf("restarted restore: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		minCU, maxCU := fake.rangeNow()
		if minCU != 0.25 || maxCU != 8 {
			t.Fatalf("range = %v-%v, want 0.25-8", minCU, maxCU)
		}
		state = loadAutoRaiseState(t, e)
		if state.RaisedSince != 0 || state.LastAction != "restored" || state.RaisedSeconds != 1200 {
			t.Fatalf("state = %+v", state)
		}
	})

	t.Run("crash after patch before verification", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		fake.failGetAfterPatch = 1
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		first := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := first.RunOnce(ctx); err == nil {
			t.Fatal("expected verification error")
		}
		state := loadAutoRaiseState(t, e)
		if state.LastAction != "raise_unverified" || state.RaisedSince == 0 || state.TriggerCount != 0 {
			t.Fatalf("partial raise state = %+v", state)
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 8 || maxCU != 16 {
			t.Fatalf("endpoint was not raised: %v-%v", minCU, maxCU)
		}
		restarted := testNeonAutoRaiseController(e, server.URL, &now)
		restarted.owner = "worker-b"
		now = now.Add(20 * time.Minute)
		if err := restarted.RunOnce(ctx); err != nil {
			t.Fatalf("restarted reconcile and restore: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		state = loadAutoRaiseState(t, e)
		if state.TriggerCount != 1 || state.RaisedSince != 0 || state.LastAction != "restored" {
			t.Fatalf("reconciled state = %+v", state)
		}
	})

	t.Run("crash during restoration", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		fake.setRange(8, 16)
		seedAutoRaiseState(t, e, storage.NeonAutoRaiseState{
			RaisedSince: now.Add(-19 * time.Minute).Unix(), RaisedUntil: now.Add(time.Minute).Unix(),
			BudgetMonth: "2026-12", BudgetAccruedAt: now.Add(-19 * time.Minute).Unix(),
			LastAction: "restoring", RestoreAttempts: 1,
		})
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		if err := controller.RunOnce(context.Background()); err != nil {
			t.Fatalf("restore recovery: %v", err)
		}
		if fake.patches() != 1 {
			t.Fatalf("patches = %d, want 1", fake.patches())
		}
		state := loadAutoRaiseState(t, e)
		if state.LastAction != "restored" || state.RaisedSince != 0 || state.RestoreAttempts != 2 {
			t.Fatalf("state = %+v", state)
		}
	})
}

func TestNeonAutoRaiseFailureRecovery(t *testing.T) {
	t.Run("restore api failure retries", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(20 * time.Minute)
		fake.queuePatchFailures(http.StatusLocked)
		if err := controller.RunOnce(ctx); err == nil {
			t.Fatal("expected restore api failure")
		}
		state := loadAutoRaiseState(t, e)
		if state.LastAction != "restore_failed" || state.RestoreFailures != 1 || state.RaisedSince == 0 {
			t.Fatalf("failed restore state = %+v", state)
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 8 || maxCU != 16 {
			t.Fatalf("failed restore changed endpoint: %v-%v", minCU, maxCU)
		}
		now = now.Add(time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("restore retry: %v", err)
		}
		state = loadAutoRaiseState(t, e)
		if state.LastAction != "restored" || state.RestoreFailures != 1 || state.RestoreAttempts != 2 {
			t.Fatalf("retried state = %+v", state)
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 0.25 || maxCU != 8 {
			t.Fatalf("range after retry = %v-%v", minCU, maxCU)
		}
	})

	t.Run("get failure before deadline preserves raised state", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(5 * time.Minute)
		fake.queueGetFailures(http.StatusServiceUnavailable)
		if err := controller.RunOnce(ctx); err == nil {
			t.Fatal("expected endpoint read failure")
		}
		if fake.patches() != 1 {
			t.Fatal("endpoint read failure issued unexpected patch")
		}
		state := loadAutoRaiseState(t, e)
		if state.RaisedSince == 0 || state.LastError == "" {
			t.Fatalf("state after read failure = %+v", state)
		}
	})

	t.Run("get failure at deadline still restores", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(20 * time.Minute)
		fake.queueGetFailures(http.StatusServiceUnavailable)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("deadline restore despite read failure: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 0.25 || maxCU != 8 {
			t.Fatalf("range = %v-%v, want 0.25-8", minCU, maxCU)
		}
	})

	t.Run("database connectivity loss uses cached fail-safe restore", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		wrapped := newAuditStore(e)
		controller := testNeonAutoRaiseControllerWithRepo(e, server.URL, &now, wrapped)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(20 * time.Minute)
		wrapped.failGetState = func() error { return errors.New("database unavailable") }
		if err := controller.RunOnce(ctx); err == nil {
			t.Fatal("expected state read failure")
		}
		if fake.patches() != 2 {
			t.Fatalf("fail-safe restore patches = %d, want 2", fake.patches())
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 0.25 || maxCU != 8 {
			t.Fatalf("fail-safe range = %v-%v, want 0.25-8", minCU, maxCU)
		}
		wrapped.failGetState = nil
		now = now.Add(time.Minute)
		reconcile := testNeonAutoRaiseControllerWithRepo(e, server.URL, &now, wrapped)
		reconcile.owner = "worker-b"
		if err := reconcile.RunOnce(ctx); err != nil {
			t.Fatalf("reconcile persisted state: %v", err)
		}
		state := loadAutoRaiseState(t, e)
		if state.RaisedSince != 0 || state.LastAction != "reconciled_normal" || state.RaisedSeconds != 1260 {
			t.Fatalf("reconciled state = %+v", state)
		}
	})

	t.Run("fresh worker with database unavailable restores raised endpoint", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		fake.setRange(8, 16)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		wrapped := newAuditStore(e)
		wrapped.failGetState = func() error { return errors.New("database unavailable") }
		controller := testNeonAutoRaiseControllerWithRepo(e, server.URL, &now, wrapped)
		if err := controller.RunOnce(context.Background()); err == nil {
			t.Fatal("expected state read failure")
		}
		if fake.patches() != 1 {
			t.Fatalf("fresh worker fail-safe patches = %d, want 1", fake.patches())
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 0.25 || maxCU != 8 {
			t.Fatalf("fresh worker fail-safe range = %v-%v, want 0.25-8", minCU, maxCU)
		}
	})

	t.Run("fresh worker with database unavailable leaves normal endpoint unchanged", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		wrapped := newAuditStore(e)
		wrapped.failGetState = func() error { return errors.New("database unavailable") }
		controller := testNeonAutoRaiseControllerWithRepo(e, server.URL, &now, wrapped)
		if err := controller.RunOnce(context.Background()); err == nil {
			t.Fatal("expected state read failure")
		}
		if fake.patches() != 0 {
			t.Fatalf("normal endpoint patches = %d, want 0", fake.patches())
		}
	})

	t.Run("restore succeeds but state save fails reconciles next cycle", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		wrapped := newAuditStore(e)
		controller := testNeonAutoRaiseControllerWithRepo(e, server.URL, &now, wrapped)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		now = now.Add(20 * time.Minute)
		wrapped.failSaveLeased = func(state storage.NeonAutoRaiseState) error {
			if state.LastAction == "restored" && state.RaisedSince == 0 {
				return errors.New("state write failed")
			}
			return nil
		}
		if err := controller.RunOnce(ctx); err == nil {
			t.Fatal("expected state save failure")
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 0.25 || maxCU != 8 {
			t.Fatalf("restore did not reach endpoint: %v-%v", minCU, maxCU)
		}
		persisted := loadAutoRaiseState(t, e)
		if persisted.RaisedSince == 0 || persisted.LastAction != "restoring" {
			t.Fatalf("state should remain raised after failed save: %+v", persisted)
		}
		wrapped.failSaveLeased = nil
		now = now.Add(time.Minute)
		reconcile := testNeonAutoRaiseControllerWithRepo(e, server.URL, &now, wrapped)
		reconcile.owner = "worker-b"
		if err := reconcile.RunOnce(ctx); err != nil {
			t.Fatalf("reconcile after failed save: %v", err)
		}
		state := loadAutoRaiseState(t, e)
		if state.RaisedSince != 0 || state.LastAction != "restored" || state.RaisedSeconds != 1260 {
			t.Fatalf("state = %+v", state)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
	})

	t.Run("state save succeeds but raise api fails reconciles normal", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		controller := testNeonAutoRaiseController(e, server.URL, &now)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		fake.queuePatchFailures(http.StatusLocked)
		if err := controller.RunOnce(ctx); err == nil {
			t.Fatal("expected raise api failure")
		}
		state := loadAutoRaiseState(t, e)
		if state.LastAction != "raise_failed" || state.RaiseFailures != 1 || state.RaisedSince == 0 {
			t.Fatalf("failed raise state = %+v", state)
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 0.25 || maxCU != 8 {
			t.Fatalf("failed raise changed endpoint: %v-%v", minCU, maxCU)
		}
		now = now.Add(time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("reconcile failed raise: %v", err)
		}
		state = loadAutoRaiseState(t, e)
		if state.RaisedSince != 0 || state.LastAction != "reconciled_normal" {
			t.Fatalf("state = %+v", state)
		}
	})

	t.Run("pressure history failure while raised still enforces deadline", func(t *testing.T) {
		e := newAdminEnv(t)
		fake, server := newFakeNeonServer(t)
		now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
		wrapped := newAuditStore(e)
		controller := testNeonAutoRaiseControllerWithRepo(e, server.URL, &now, wrapped)
		ctx := context.Background()
		insertDBPressure(t, e, now.Add(-10*time.Second), 25)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("raise: %v", err)
		}
		wrapped.failSamples = func() error { return errors.New("samples unavailable") }
		now = now.Add(3 * time.Minute)
		if err := controller.RunOnce(ctx); err == nil {
			t.Fatal("expected pressure history error")
		}
		if fake.patches() != 1 {
			t.Fatal("pressure history failure restored before deadline")
		}
		now = now.Add(17 * time.Minute)
		if err := controller.RunOnce(ctx); err != nil {
			t.Fatalf("deadline with pressure error: %v", err)
		}
		if fake.patches() != 2 {
			t.Fatalf("patches = %d, want 2", fake.patches())
		}
		if minCU, maxCU := fake.rangeNow(); minCU != 0.25 || maxCU != 8 {
			t.Fatalf("range = %v-%v, want 0.25-8", minCU, maxCU)
		}
	})
}

func TestNeonAutoRaiseConcurrentTriggersSerialize(t *testing.T) {
	e := newAdminEnv(t)
	fake, server := newFakeNeonServer(t)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	fake.patchEntered = make(chan struct{}, 1)
	fake.patchBlock = make(chan struct{})
	first := testNeonAutoRaiseController(e, server.URL, &now)
	second := testNeonAutoRaiseController(e, server.URL, &now)
	second.owner = "worker-b"
	ctx := context.Background()
	insertDBPressure(t, e, now.Add(-10*time.Second), 25)

	firstErr := make(chan error, 1)
	go func() {
		firstErr <- first.RunOnce(ctx)
	}()
	select {
	case <-fake.patchEntered:
	case <-time.After(5 * time.Second):
		t.Fatal("first controller never reached patch")
	}
	if err := second.RunOnce(ctx); err != nil {
		t.Fatalf("second controller run: %v", err)
	}
	close(fake.patchBlock)
	if err := <-firstErr; err != nil {
		t.Fatalf("first controller run: %v", err)
	}
	if fake.patches() != 1 {
		t.Fatalf("concurrent triggers issued %d patches, want 1", fake.patches())
	}
	state := loadAutoRaiseState(t, e)
	if state.TriggerCount != 1 || state.LastAction != "raised" {
		t.Fatalf("state = %+v", state)
	}

	// A live lease held by another worker prevents any controller action.
	e2 := newAdminEnv(t)
	fake2, server2 := newFakeNeonServer(t)
	now2 := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	seedAutoRaiseState(t, e2, storage.NeonAutoRaiseState{
		LeaseOwner: "other-worker", LeaseUntil: now2.Add(5 * time.Minute).Unix(),
	})
	blocked := testNeonAutoRaiseController(e2, server2.URL, &now2)
	insertDBPressure(t, e2, now2.Add(-10*time.Second), 25)
	if err := blocked.RunOnce(ctx); err != nil {
		t.Fatalf("blocked controller: %v", err)
	}
	if fake2.patches() != 0 {
		t.Fatal("controller acted while another worker held the lease")
	}
}

func TestNeonAutoRaiseObservabilityEndpoint(t *testing.T) {
	t.Setenv("MATHUA_NEON_AUTORAISE_ENABLED", "1")
	t.Setenv("MATHUA_NEON_AUTORAISE_API_KEY", "super-secret-key")
	t.Setenv("MATHUA_NEON_AUTORAISE_PROJECT_ID", "proj-secret")
	t.Setenv("MATHUA_NEON_AUTORAISE_ENDPOINT_ID", "ep-secret")
	t.Setenv("MATHUA_NEON_AUTORAISE_BASE_URL", "https://neon-secret.example.invalid/api/v2")
	e := newAdminEnv(t)
	now := time.Now().UTC()
	month := now.Format("2006-01")
	seedAutoRaiseState(t, e, storage.NeonAutoRaiseState{
		RaisedSeconds: 120, BudgetMonth: month, TriggerCount: 4,
		LastQualifyingRejections: 26, RaiseAttempts: 4, RaiseFailures: 1,
		RestoreAttempts: 2, RestoreFailures: 0, LastAction: "restored",
		CooldownUntil: now.Add(5 * time.Minute).Unix(),
		ObservedMinCU: 0.25, ObservedMaxCU: 8, ObservedState: "active", ObservedAt: now.Unix(),
	})

	if rec := e.do(t, "GET", "/api/admin/infrastructure/neon-autoraise", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", rec.Code)
	}
	if rec := e.do(t, "GET", "/api/admin/infrastructure/neon-autoraise", e.studentTok, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("student status = %d, want 403", rec.Code)
	}
	if rec := e.do(t, "POST", "/api/admin/infrastructure/neon-autoraise", e.adminTok, "{}"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("post status = %d, want 405", rec.Code)
	}
	rec := e.do(t, "GET", "/api/admin/infrastructure/neon-autoraise", e.adminTok, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("admin status = %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, secret := range []string{"super-secret-key", "proj-secret", "ep-secret", "neon-secret.example.invalid"} {
		if strings.Contains(body, secret) {
			t.Fatalf("observability response leaked %q", secret)
		}
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, key := range []string{
		"configuration", "observed_endpoint", "database", "lease",
		"trigger_count", "last_qualifying_rejections", "recent_qualifying_rejections",
		"raise_attempts", "raise_failures", "restore_attempts", "restore_failures",
		"raised_seconds_total", "budget_remaining_seconds", "cooldown_active",
		"cooldown_remaining_seconds", "db_load_shed_rejected_total",
	} {
		if _, ok := out[key]; !ok {
			t.Fatalf("response missing %q: %s", key, body)
		}
	}
	if out["trigger_count"].(float64) != 4 || out["cooldown_active"] != true {
		t.Fatalf("response state mismatch: %+v", out)
	}
	cfg := out["configuration"].(map[string]any)
	if cfg["default_max_cu"].(float64) != 8 || cfg["raised_max_cu"].(float64) != 16 || cfg["monthly_budget_seconds"].(float64) != 3600 {
		t.Fatalf("configuration mismatch: %+v", cfg)
	}
}

func TestNeonAutoRaiseLatencyThresholdConfig(t *testing.T) {
	t.Setenv("MATHUA_NEON_AUTORAISE_DB_LATENCY_THRESHOLD_MS", "")
	if got := loadNeonAutoRaiseConfig().DBLatencyThresholdMS; got != neonAutoRaiseDefaultDBLatencyThresholdMS {
		t.Fatalf("default threshold = %v, want %v", got, neonAutoRaiseDefaultDBLatencyThresholdMS)
	}
	t.Setenv("MATHUA_NEON_AUTORAISE_DB_LATENCY_THRESHOLD_MS", "250")
	if got := loadNeonAutoRaiseConfig().DBLatencyThresholdMS; got != 250 {
		t.Fatalf("override threshold = %v, want 250", got)
	}
	for _, raw := range []string{"not-a-number", "-5", "NaN", "+Inf"} {
		t.Setenv("MATHUA_NEON_AUTORAISE_DB_LATENCY_THRESHOLD_MS", raw)
		if got := loadNeonAutoRaiseConfig().DBLatencyThresholdMS; got != neonAutoRaiseDefaultDBLatencyThresholdMS {
			t.Fatalf("invalid threshold %q loaded as %v, want default %v", raw, got, neonAutoRaiseDefaultDBLatencyThresholdMS)
		}
	}
	t.Setenv("MATHUA_NEON_AUTORAISE_DB_LATENCY_THRESHOLD_MS", "0")
	if got := loadNeonAutoRaiseConfig().DBLatencyThresholdMS; got != 0 {
		t.Fatalf("zero threshold = %v, want 0 so validation rejects it", got)
	}
	valid := NeonAutoRaiseConfig{
		APIKey: "test-key", ProjectID: "proj", EndpointID: "ep", BaseURL: "https://example.invalid",
		DefaultMinCU: 0.25, DefaultMaxCU: 8, RaisedMinCU: 8, RaisedMaxCU: 16,
		PollInterval: time.Minute, Lookback: 2 * time.Minute, RejectionThreshold: 25,
		DBLatencyThresholdMS: neonAutoRaiseDefaultDBLatencyThresholdMS,
		MaxRaisedDuration:    20 * time.Minute, MinRaisedDuration: 2 * time.Minute,
		QuietPeriod: 5 * time.Minute, Cooldown: 10 * time.Minute, MonthlyBudget: time.Hour,
	}
	if !valid.valid() {
		t.Fatal("baseline auto-raise configuration is invalid")
	}
	valid.DBLatencyThresholdMS = 0
	if valid.valid() {
		t.Fatal("zero latency threshold config passed validation")
	}
}

func TestDatabaseCapacityClassifierAndLoadShedCounter(t *testing.T) {
	if !isDatabaseBackedLearningPath("/api/progress/lesson") || !isDatabaseBackedLearningPath("/api/lessons") {
		t.Fatal("learning paths not classified as database backed")
	}
	for _, path := range []string{"/api/auth/login", "/api/billing/checkout", "/api/admin/overview", "/api/health", "/api/ai/chat"} {
		if isDatabaseBackedLearningPath(path) {
			t.Fatalf("non-learning path %q classified as database backed", path)
		}
	}
	stats := storage.DBQueryStats{Count: 10, P95MS: 100}
	if !databaseCapacityPressure(stats, 100) {
		t.Fatal("latency at threshold not treated as pressure")
	}
	if databaseCapacityPressure(stats, 101) || databaseCapacityPressure(storage.DBQueryStats{ErrorCount: 10, P95MS: 500}, 100) {
		t.Fatal("sub-threshold or error-only stats treated as pressure")
	}

	resetLoadShedStatsForTest()
	SetLoadShedDBClassifier(func(r *http.Request) bool {
		return r.URL.Path == "/api/progress/lesson"
	})
	defer SetLoadShedDBClassifier(nil)
	entered := make(chan struct{})
	release := make(chan struct{})
	handler := LoadShedMiddleware(1, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/progress/lesson" {
			close(entered)
			<-release
		}
		w.WriteHeader(http.StatusOK)
	}))
	firstDone := make(chan struct{})
	go func() {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/progress/lesson", nil))
		close(firstDone)
	}()
	<-entered
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/progress/lesson", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("database-backed shed status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/auth/login", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unrelated shed status = %d", rec.Code)
	}
	close(release)
	<-firstDone
	_, _, rejected := LoadShedStats()
	if rejected != 2 || LoadShedDBRejectedStats() != 1 {
		t.Fatalf("rejected = %d, db rejected = %d, want 2 and 1", rejected, LoadShedDBRejectedStats())
	}
}

func TestNeonAutoRaiseClearsStaleErrorAfterSuccessfulEndpointRead(t *testing.T) {
	e := newAdminEnv(t)
	_, server := newFakeNeonServer(t)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	seedAutoRaiseState(t, e, storage.NeonAutoRaiseState{
		LastError: "endpoint read failed", LastAction: "restored", BudgetMonth: "2026-12",
	})
	controller := testNeonAutoRaiseController(e, server.URL, &now)
	if err := controller.RunOnce(context.Background()); err != nil {
		t.Fatalf("run: %v", err)
	}
	state := loadAutoRaiseState(t, e)
	if state.LastError != "" {
		t.Fatalf("stale error was not cleared: %+v", state)
	}
}
