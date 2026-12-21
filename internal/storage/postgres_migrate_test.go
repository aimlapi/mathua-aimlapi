package storage

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var postgresTestSchemaSeq atomic.Uint64

func postgresDSNWithSearchPath(base, searchPath string) (string, error) {
	base = strings.TrimSpace(base)
	if strings.HasPrefix(base, "postgres://") || strings.HasPrefix(base, "postgresql://") {
		parsed, err := url.Parse(base)
		if err != nil {
			return "", err
		}
		query := parsed.Query()
		query.Set("search_path", searchPath)
		parsed.RawQuery = query.Encode()
		return parsed.String(), nil
	}
	return base + " search_path='" + searchPath + "'", nil
}

func testPostgresMigrationDSN(t *testing.T) string {
	t.Helper()
	base := strings.TrimSpace(os.Getenv("TEST_POSTGRES_DSN"))
	if base == "" {
		t.Skip("TEST_POSTGRES_DSN is not set")
	}
	schema := fmt.Sprintf("mathua_test_%d_%d", time.Now().UnixNano(), postgresTestSchemaSeq.Add(1))
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Fatalf("open postgres admin connection: %v", err)
	}
	if _, err := admin.Exec(`CREATE SCHEMA "` + schema + `"`); err != nil {
		_ = admin.Close()
		t.Fatalf("create test schema %s: %v", schema, err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, `DROP SCHEMA IF EXISTS "`+schema+`" CASCADE`); err != nil {
			t.Logf("drop test schema %s: %v", schema, err)
		}
		_ = admin.Close()
	})
	dsn, err := postgresDSNWithSearchPath(base, schema+",public")
	if err != nil {
		t.Fatalf("build isolated postgres dsn: %v", err)
	}
	return dsn
}

func testPostgresMigrationStoreWithDSN(t *testing.T) (*PostgresStore, string) {
	t.Helper()
	dsn := testPostgresMigrationDSN(t)
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("NewPostgresStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store, dsn
}

func testPostgresMigrationStore(t *testing.T) *PostgresStore {
	t.Helper()
	store, _ := testPostgresMigrationStoreWithDSN(t)
	return store
}

func TestPostgresDSNWithSearchPath(t *testing.T) {
	urlDSN, err := postgresDSNWithSearchPath("postgres://pg:pg@localhost:5432/mathua?sslmode=disable", "mathua_test_x,public")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(urlDSN)
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.Query().Get("search_path"); got != "mathua_test_x,public" {
		t.Fatalf("url search_path = %q, want mathua_test_x,public", got)
	}
	if got := parsed.Query().Get("sslmode"); got != "disable" {
		t.Fatalf("url dropped sslmode: %q", urlDSN)
	}
	keywordDSN, err := postgresDSNWithSearchPath("host=localhost user=pg dbname=mathua", "mathua_test_y,public")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(keywordDSN, "search_path='mathua_test_y,public'") {
		t.Fatalf("keyword dsn = %q, want isolated search_path", keywordDSN)
	}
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
	seed, dsn := testPostgresMigrationStoreWithDSN(t)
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
			store, err := NewPostgresStore(dsn)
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

// A boot on an already-migrated database must not take the session advisory
// lock. Through Neon's transaction-pooling endpoint, an unlock can land on a
// different backend and leak the lock, blocking later replicas at startup.
func TestPostgresMigrate_AlreadyAppliedSkipsSessionLock(t *testing.T) {
	store := testPostgresMigrationStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	blocker, err := store.db.Conn(ctx)
	if err != nil {
		t.Fatalf("reserve blocker connection: %v", err)
	}
	defer blocker.Close()
	if _, err := blocker.ExecContext(ctx, `SELECT pg_advisory_lock(hashtextextended($1, 0))`, pgMigrationLockKey); err != nil {
		t.Fatalf("hold migration lock: %v", err)
	}
	defer func() {
		unlockCtx, unlockCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer unlockCancel()
		_, _ = blocker.ExecContext(unlockCtx, `SELECT pg_advisory_unlock(hashtextextended($1, 0))`, pgMigrationLockKey)
	}()

	done := make(chan error, 1)
	go func() { done <- store.Migrate() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Migrate on applied database: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Migrate blocked on migration lock even though all migrations are applied")
	}
}
