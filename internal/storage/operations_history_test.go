package storage

import (
	"context"
	"database/sql"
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
		DBLoadShedRejected: 1, DBQueryCount: 12, DBLatencyP50MS: 3.5, DBLatencyP95MS: 18,
		DBLatencyMaxMS: 40, DBPoolUtilizationPermille: 250,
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
		BudgetAccruedAt: 95, RaisedSeconds: 42, BudgetMonth: "2026-12", LastAction: "raised",
		LastError: "endpoint read failed", TriggerCount: 3, LastQualifyingRejections: 27,
		RaiseAttempts: 4, RaiseFailures: 1, RestoreAttempts: 2, RestoreFailures: 1,
		ObservedMinCU: 8, ObservedMaxCU: 16, ObservedState: "active", ObservedAt: 99,
		LeaseOwner: "worker-a", LeaseUntil: 500, UpdatedAt: 101,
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

	// Durable lease: one owner at a time, expiry takeover, same-owner renewal,
	// stale writes rejected. Release allows the next owner.
	now := time.Unix(1_000, 0).UTC()
	acquired, err := store.TryAcquireNeonAutoRaiseLease(ctx, "worker-a", now, now.Add(30*time.Second))
	if err != nil || !acquired {
		t.Fatalf("first lease acquire = %v, err=%v", acquired, err)
	}
	acquired, err = store.TryAcquireNeonAutoRaiseLease(ctx, "worker-b", now.Add(10*time.Second), now.Add(40*time.Second))
	if err != nil || acquired {
		t.Fatalf("second owner acquired live lease = %v, err=%v", acquired, err)
	}
	acquired, err = store.TryAcquireNeonAutoRaiseLease(ctx, "worker-a", now.Add(10*time.Second), now.Add(50*time.Second))
	if err != nil || !acquired {
		t.Fatalf("same owner renewal = %v, err=%v", acquired, err)
	}
	want.LeaseOwner = "worker-a"
	want.LeaseUntil = now.Add(50 * time.Second).Unix()
	if err := store.SaveNeonAutoRaiseStateLeased(ctx, "worker-a", now.Add(10*time.Second), want); err != nil {
		t.Fatalf("leased save: %v", err)
	}
	if err := store.SaveNeonAutoRaiseStateLeased(ctx, "worker-b", now.Add(10*time.Second), want); err != ErrNeonAutoRaiseLeaseLost {
		t.Fatalf("stale owner save err = %v, want lease lost", err)
	}
	acquired, err = store.TryAcquireNeonAutoRaiseLease(ctx, "worker-b", now.Add(51*time.Second), now.Add(90*time.Second))
	if err != nil || !acquired {
		t.Fatalf("expired lease takeover = %v, err=%v", acquired, err)
	}
	if err := store.ReleaseNeonAutoRaiseLease(ctx, "worker-a"); err != nil {
		t.Fatalf("stale release: %v", err)
	}
	got, err = store.GetNeonAutoRaiseState(ctx)
	if err != nil || got.LeaseOwner != "worker-b" {
		t.Fatalf("stale release changed owner: %+v, err=%v", got, err)
	}
	if err := store.ReleaseNeonAutoRaiseLease(ctx, "worker-b"); err != nil {
		t.Fatalf("release: %v", err)
	}
	acquired, err = store.TryAcquireNeonAutoRaiseLease(ctx, "worker-c", now.Add(52*time.Second), now.Add(80*time.Second))
	if err != nil || !acquired {
		t.Fatalf("acquire after release = %v, err=%v", acquired, err)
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

func TestRunOnceSQLiteIsIdempotentAfterPartialAdditiveMigration(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("create schema_migrations: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE sample (id INTEGER PRIMARY KEY, value BIGINT NOT NULL DEFAULT 0)`); err != nil {
		t.Fatalf("create sample: %v", err)
	}
	if _, err := db.Exec(`ALTER TABLE sample ADD COLUMN value BIGINT NOT NULL DEFAULT 0`); err == nil {
		t.Fatal("expected duplicate column on second add")
	}
	stmts := []string{
		`ALTER TABLE sample ADD COLUMN value BIGINT NOT NULL DEFAULT 0`,
		`ALTER TABLE sample ADD COLUMN extra BIGINT NOT NULL DEFAULT 0`,
	}
	if err := runOnceSQLite(db, 99, stmts); err != nil {
		t.Fatalf("runOnceSQLite after partial additive migration: %v", err)
	}
	var marker int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 99`).Scan(&marker); err != nil || marker != 1 {
		t.Fatalf("migration marker = %d, err=%v", marker, err)
	}
	if err := runOnceSQLite(db, 99, stmts); err != nil {
		t.Fatalf("runOnceSQLite second call: %v", err)
	}
}
