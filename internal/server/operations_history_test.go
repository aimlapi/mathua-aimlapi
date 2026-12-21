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

func TestSampleOperationsProcessRecordsDatabasePressureFields(t *testing.T) {
	e := newAdminEnv(t)
	store, ok := e.store.(storage.OperationsHistoryStore)
	if !ok {
		t.Fatalf("store %T lacks OperationsHistoryStore", e.store)
	}
	ctx := context.Background()
	resetLoadShedStatsForTest()
	defer resetLoadShedStatsForTest()
	loadShedRejected.Store(5)
	loadShedDBRejected.Store(3)
	e.srv.opsHistoryPrev = operationProcessCounters{}
	e.srv.opsHistoryPrevSet = true
	if err := e.srv.SampleOperationsProcess(ctx); err != nil {
		t.Fatalf("sample process: %v", err)
	}
	samples, err := store.OperationProcessSamples(ctx, time.Now().UTC().Add(-time.Minute))
	if err != nil || len(samples) != 1 {
		t.Fatalf("samples = %+v, err=%v", samples, err)
	}
	if samples[0].LoadShedRejected != 5 || samples[0].DBLoadShedRejected != 3 {
		t.Fatalf("load shed counters = %d / %d, want 5 / 3", samples[0].LoadShedRejected, samples[0].DBLoadShedRejected)
	}
	if samples[0].DBLatencyMaxMS < samples[0].DBLatencyP95MS || samples[0].DBLatencyP95MS < samples[0].DBLatencyP50MS {
		t.Fatalf("latency percentiles are not ordered: %+v", samples[0])
	}
}

func TestAggregateOperationsHistoryExposesDatabasePressure(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Minute)
	samples := []storage.OperationProcessSample{
		{
			SampledAt: now.Add(-30 * time.Second), ReplicaID: "web-a", Role: "web",
			LoadShedRejected: 4, DBLoadShedRejected: 3,
			DBQueryCount: 10, DBLatencyP50MS: 20, DBLatencyP95MS: 120, DBLatencyMaxMS: 300,
			DBPoolUtilizationPermille: 500,
		},
		{
			SampledAt: now.Add(-30 * time.Second), ReplicaID: "web-b", Role: "web",
			LoadShedRejected: 2, DBLoadShedRejected: 1,
			DBQueryCount: 30, DBLatencyP50MS: 40, DBLatencyP95MS: 80, DBLatencyMaxMS: 200,
			DBPoolUtilizationPermille: 750,
		},
	}
	points := aggregateOperationsHistory(samples, nil, now, time.Hour, time.Minute)
	if len(points) == 0 {
		t.Fatal("no aggregated history points")
	}
	var found bool
	for _, point := range points {
		if point.LoadShedRejected != 6 || point.DBLoadShedRejected != 4 {
			continue
		}
		found = true
		if point.DBQueryCount != 40 {
			t.Fatalf("db query count = %d, want 40", point.DBQueryCount)
		}
		wantP50 := (20*10 + 40*30) / 40.0
		wantP95 := (120*10 + 80*30) / 40.0
		if point.DBLatencyP50MS != wantP50 || point.DBLatencyP95MS != wantP95 {
			t.Fatalf("weighted latency = %.2f/%.2f, want %.2f/%.2f", point.DBLatencyP50MS, point.DBLatencyP95MS, wantP50, wantP95)
		}
		if point.DBLatencyMaxMS != 300 || point.DBPoolUtilizationPermille != 750 {
			t.Fatalf("max latency/pool = %.2f/%d, want 300/750", point.DBLatencyMaxMS, point.DBPoolUtilizationPermille)
		}
	}
	if !found {
		t.Fatalf("database pressure point not found: %+v", points)
	}
}
