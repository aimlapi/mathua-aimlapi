package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/cache"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestAdminOperationsReturnsSampledHistory(t *testing.T) {
	e := newAdminEnv(t)
	store, ok := e.store.(storage.OperationsHistoryStore)
	if !ok {
		t.Fatalf("store %T lacks OperationsHistoryStore", e.store)
	}
	now := time.Now().UTC()
	for i, replica := range []string{"web-a", "web-b"} {
		if err := store.InsertOperationProcessSample(context.Background(), storage.OperationProcessSample{
			SampledAt: now.Add(-20 * time.Second), ReplicaID: replica, Role: "web",
			Goroutines: 20 + int64(i), HeapAllocBytes: 1000, HeapInuseBytes: 2000,
			CacheHits: 9, CacheMisses: 1, CacheHitPermille: 900,
			RateLimitRejected: 1, SymPyGraded: 2,
		}); err != nil {
			t.Fatalf("insert process sample: %v", err)
		}
	}
	if err := store.InsertOperationDatabaseSample(context.Background(), storage.OperationDatabaseSample{
		SampledAt: now.Add(-15 * time.Second), DBOpen: 4, DBInUse: 1, DBIdle: 3,
		DBMaxOpen: 8, OutboxPending: 2, OutboxRetrying: 1, JobsDead: 0,
	}); err != nil {
		t.Fatalf("insert database sample: %v", err)
	}

	rec := e.do(t, "GET", "/api/admin/operations", e.adminTok, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("operations = %d %s", rec.Code, rec.Body.String())
	}
	var out adminOperationsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.History.OneHour) != 60 || len(out.History.SixHours) != 72 || len(out.History.Day) != 96 {
		t.Fatalf("history lengths = %d/%d/%d", len(out.History.OneHour), len(out.History.SixHours), len(out.History.Day))
	}
	var found bool
	for _, point := range out.History.OneHour {
		if point.Replicas == 2 && point.Goroutines == 41 && point.DBInUse == 1 && point.OutboxPending == 2 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("aggregated two-replica history point not found: %+v", out.History.OneHour)
	}
}

func TestSampleOperationsProcessTracksIntervalDeltas(t *testing.T) {
	e := newAdminEnv(t)
	e.srv.cache = cache.NewMemoryStore(64)
	store, ok := e.store.(storage.OperationsHistoryStore)
	if !ok {
		t.Fatalf("store %T lacks OperationsHistoryStore", e.store)
	}
	ctx := context.Background()
	// Prime the previous counters so the next sample represents an interval.
	e.srv.opsHistoryPrev = operationProcessCounters{}
	e.srv.opsHistoryPrevSet = true
	e.srv.opsHistoryMu.Lock()
	e.srv.opsHistoryMu.Unlock()
	e.srv.cache.Set(ctx, "k", []byte("v"), time.Minute)
	if _, ok := e.srv.cache.Get(ctx, "k"); !ok {
		t.Fatal("cache get missed seeded key")
	}
	if err := e.srv.SampleOperationsProcess(ctx); err != nil {
		t.Fatalf("sample process: %v", err)
	}
	samples, err := store.OperationProcessSamples(ctx, time.Now().UTC().Add(-time.Minute))
	if err != nil || len(samples) != 1 {
		t.Fatalf("samples = %+v, err=%v", samples, err)
	}
	if samples[0].CacheHits < 1 || samples[0].HeapInuseBytes <= 0 || samples[0].ReplicaID == "" {
		t.Fatalf("unexpected sample: %+v", samples[0])
	}
}

func TestAdminLiveInfrastructureReturnsInventoryHistory(t *testing.T) {
	e := newAdminEnv(t)
	store, ok := e.store.(storage.OperationsHistoryStore)
	if !ok {
		t.Fatalf("store %T lacks OperationsHistoryStore", e.store)
	}
	if err := store.InsertInfraInventorySample(context.Background(), storage.InfraInventorySample{
		SampledAt: time.Now().UTC().Add(-time.Minute), FlyConfigured: true, FlyAvailable: true,
		FlyTotal: 17, FlyStarted: 4, FlyStopped: 13, FlyWebStarted: 3, FlyWorkerStarted: 1,
		NeonConfigured: true, NeonAvailable: true, NeonTotal: 2, NeonActive: 2,
		UpstashConfigured: true, UpstashAvailable: true, UpstashActive: true,
	}); err != nil {
		t.Fatalf("insert inventory sample: %v", err)
	}
	rec := e.do(t, "GET", "/api/admin/infrastructure/live", e.adminTok, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("live infrastructure = %d %s", rec.Code, rec.Body.String())
	}
	var out adminLiveInfrastructureResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.History.Day) != 24 || len(out.History.Week) != 28 {
		t.Fatalf("history lengths = %d/%d", len(out.History.Day), len(out.History.Week))
	}
	var found bool
	for _, point := range out.History.Day {
		if point.FlyStarted == 4 && point.NeonActive == 2 && point.UpstashActive {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("inventory history point not found: %+v", out.History.Day)
	}
}
