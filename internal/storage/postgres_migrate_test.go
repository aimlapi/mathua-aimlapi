package storage

import (
	"os"
	"strings"
	"testing"
)

func testPostgresMigrationStore(t *testing.T) *PostgresStore {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("TEST_POSTGRES_DSN"))
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN is not set")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("NewPostgresStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func migrationVersionCount(t *testing.T, store *PostgresStore, version int) int {
	t.Helper()
	var count int
	if err := store.db.QueryRow(`
		SELECT COUNT(*) FROM schema_migrations WHERE version = $1
	`, version).Scan(&count); err != nil {
		t.Fatalf("count migration version %d: %v", version, err)
	}
	return count
}

// Every Postgres-backed process runs Migrate at startup. The baseline schema
// and additive DDL must run once for the schema, not on every replica wake-up,
// so a marker records that the baseline was applied and later boots skip it.
func TestPostgresMigrate_RecordsBaselineAndRestoresMarker(t *testing.T) {
	store := testPostgresMigrationStore(t)

	if got := migrationVersionCount(t, store, pgSchemaBaselineVersion); got != 1 {
		t.Fatalf("baseline migration rows after open = %d, want 1", got)
	}
	if _, err := store.db.Exec(`DELETE FROM schema_migrations WHERE version = $1`, pgSchemaBaselineVersion); err != nil {
		t.Fatalf("delete baseline marker: %v", err)
	}
	if got := migrationVersionCount(t, store, pgSchemaBaselineVersion); got != 0 {
		t.Fatalf("baseline migration rows after delete = %d, want 0", got)
	}

	if err := store.Migrate(); err != nil {
		t.Fatalf("Migrate after deleting baseline marker: %v", err)
	}
	if got := migrationVersionCount(t, store, pgSchemaBaselineVersion); got != 1 {
		t.Fatalf("baseline migration rows after Migrate = %d, want 1", got)
	}
	if err := store.Migrate(); err != nil {
		t.Fatalf("second Migrate with baseline marker present: %v", err)
	}
	if got := migrationVersionCount(t, store, pgSchemaBaselineVersion); got != 1 {
		t.Fatalf("baseline migration rows after repeated Migrate = %d, want 1", got)
	}
}

// Several replicas can wake at the same moment on a database whose baseline
// marker is missing (for example a first rollout or a manually cleared marker).
// The advisory lock must serialize them and let all of them finish startup
// without duplicate DDL or deadlocks.
func TestPostgresMigrate_ConcurrentStartupSerialized(t *testing.T) {
	seed := testPostgresMigrationStore(t)
	if _, err := seed.db.Exec(`DELETE FROM schema_migrations WHERE version = $1`, pgSchemaBaselineVersion); err != nil {
		t.Fatalf("delete baseline marker: %v", err)
	}
	if got := migrationVersionCount(t, seed, pgSchemaBaselineVersion); got != 0 {
		t.Fatalf("baseline migration rows after delete = %d, want 0", got)
	}

	const workers = 4
	type startResult struct {
		store *PostgresStore
		err   error
	}
	start := make(chan struct{})
	results := make(chan startResult, workers)
	for i := 0; i < workers; i++ {
		go func() {
			<-start
			store, err := NewPostgresStore(strings.TrimSpace(os.Getenv("TEST_POSTGRES_DSN")))
			results <- startResult{store: store, err: err}
		}()
	}
	close(start)

	var stores []*PostgresStore
	for i := 0; i < workers; i++ {
		result := <-results
		if result.err != nil {
			t.Errorf("concurrent NewPostgresStore: %v", result.err)
		}
		if result.store != nil {
			stores = append(stores, result.store)
		}
	}
	for _, store := range stores {
		store.Close()
	}

	if got := migrationVersionCount(t, seed, pgSchemaBaselineVersion); got != 1 {
		t.Fatalf("baseline migration rows after concurrent startup = %d, want 1", got)
	}
}
