package storage

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func exerciseOperationsHistory(t *testing.T, store interface {
	OperationsHistoryStore
	Close() error
}) {
	t.Helper()
	ctx := context.Background()
	base := time.Now().UTC().Truncate(time.Second)
	if err := store.InsertOperationProcessSample(ctx, OperationProcessSample{
		SampledAt: base.Add(-2 * time.Minute), ReplicaID: "web-a", Role: "web",
		Goroutines: 12, HeapAllocBytes: 1024, HeapInuseBytes: 2048,
		CacheHits: 8, CacheMisses: 2, CacheHitPermille: 800,
		RateLimitRejected: 1, LoadShedRejected: 2, SymPyGraded: 3, SymPyUnavailable: 1,
	}); err != nil {
		t.Fatalf("insert process sample: %v", err)
	}
	if err := store.InsertOperationDatabaseSample(ctx, OperationDatabaseSample{
		SampledAt: base.Add(-time.Minute), DBOpen: 4, DBInUse: 2, DBIdle: 2,
		DBMaxOpen: 20, DBWaitCount: 1, OutboxPending: 3, OutboxRetrying: 1,
		OutboxCompleted: 9, JobsQueued: 2, JobsRunning: 1, JobsSucceeded: 7, JobsDead: 0,
	}); err != nil {
		t.Fatalf("insert database sample: %v", err)
	}
	if err := store.InsertInfraInventorySample(ctx, InfraInventorySample{
		SampledAt: base.Add(-15 * time.Minute), FlyConfigured: true, FlyAvailable: true,
		FlyTotal: 17, FlyStarted: 6, FlyStopped: 11, FlyWebStarted: 5, FlyWorkerStarted: 1,
		NeonConfigured: true, NeonAvailable: true, NeonTotal: 2, NeonActive: 2,
		UpstashConfigured: true, UpstashAvailable: true, UpstashActive: true,
	}); err != nil {
		t.Fatalf("insert inventory sample: %v", err)
	}

	process, err := store.OperationProcessSamples(ctx, base.Add(-time.Hour))
	if err != nil || len(process) != 1 || process[0].ReplicaID != "web-a" || process[0].CacheHitPermille != 800 {
		t.Fatalf("process samples = %+v, err=%v", process, err)
	}
	database, err := store.OperationDatabaseSamples(ctx, base.Add(-time.Hour))
	if err != nil || len(database) != 1 || database[0].DBInUse != 2 || database[0].OutboxPending != 3 {
		t.Fatalf("database samples = %+v, err=%v", database, err)
	}
	inventory, err := store.InfraInventorySamples(ctx, base.Add(-time.Hour))
	if err != nil || len(inventory) != 1 || !inventory[0].FlyAvailable || !inventory[0].UpstashActive {
		t.Fatalf("inventory samples = %+v, err=%v", inventory, err)
	}
	if err := store.PruneOperationsHistory(ctx, base.Add(time.Minute)); err != nil {
		t.Fatalf("prune operations: %v", err)
	}
	process, err = store.OperationProcessSamples(ctx, base.Add(-time.Hour))
	if err != nil || len(process) != 0 {
		t.Fatalf("process samples after prune = %d, err=%v", len(process), err)
	}
	if err := store.PruneInfraInventoryHistory(ctx, base.Add(time.Hour)); err != nil {
		t.Fatalf("prune inventory: %v", err)
	}
	inventory, err = store.InfraInventorySamples(ctx, base.Add(-time.Hour))
	if err != nil || len(inventory) != 0 {
		t.Fatalf("inventory samples after prune = %d, err=%v", len(inventory), err)
	}
}

func TestOperationsHistorySQLiteRoundTrip(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("sqlite store: %v", err)
	}
	defer store.Close()
	exerciseOperationsHistory(t, store)
}

func TestOperationsHistoryPostgresRoundTrip(t *testing.T) {
	if strings.TrimSpace(os.Getenv("TEST_POSTGRES_DSN")) == "" {
		t.Skip("TEST_POSTGRES_DSN is not set")
	}
	store := testPostgresMigrationStore(t)
	exerciseOperationsHistory(t, store)
}

func exerciseNeonAutoRaiseState(t *testing.T, store interface {
	NeonAutoRaiseStore
	Close() error
}) {
	t.Helper()
	ctx := context.Background()
	initial, err := store.GetNeonAutoRaiseState(ctx)
	if err != nil || initial.RaisedSince != 0 {
		t.Fatalf("initial state = %+v, err=%v", initial, err)
	}
	want := NeonAutoRaiseState{
		RaisedSince: 100, RaisedUntil: 200, CooldownUntil: 300, LastPressureAt: 90,
		RaisedSeconds: 42, BudgetMonth: "2026-12", LastAction: "raised", UpdatedAt: 101,
	}
	if err := store.SaveNeonAutoRaiseState(ctx, want); err != nil {
		t.Fatalf("save state: %v", err)
	}
	got, err := store.GetNeonAutoRaiseState(ctx)
	if err != nil || got != want {
		t.Fatalf("state = %+v, want %+v, err=%v", got, want, err)
	}
	want.RaisedSince = 0
	want.RaisedUntil = 0
	want.LastAction = "restored"
	if err := store.SaveNeonAutoRaiseState(ctx, want); err != nil {
		t.Fatalf("update state: %v", err)
	}
	got, err = store.GetNeonAutoRaiseState(ctx)
	if err != nil || got != want {
		t.Fatalf("updated state = %+v, want %+v, err=%v", got, want, err)
	}
}

func TestNeonAutoRaiseStateSQLiteRoundTrip(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("sqlite store: %v", err)
	}
	defer store.Close()
	exerciseNeonAutoRaiseState(t, store)
}

func TestNeonAutoRaiseStatePostgresRoundTrip(t *testing.T) {
	if strings.TrimSpace(os.Getenv("TEST_POSTGRES_DSN")) == "" {
		t.Skip("TEST_POSTGRES_DSN is not set")
	}
	store := testPostgresMigrationStore(t)
	exerciseNeonAutoRaiseState(t, store)
}
