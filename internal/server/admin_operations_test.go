package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/cache"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestAdminOperationsRequiresAdmin(t *testing.T) {
	e := newAdminEnv(t)
	if rec := e.do(t, "GET", "/api/admin/operations", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated = %d, want 401", rec.Code)
	}
	if rec := e.do(t, "GET", "/api/admin/operations", e.studentTok, ""); rec.Code != http.StatusForbidden {
		t.Errorf("learner = %d, want 403", rec.Code)
	}
	if rec := e.do(t, "POST", "/api/admin/operations", e.adminTok, ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d, want 405", rec.Code)
	}
	if rec := e.do(t, "GET", "/api/admin/operations", e.adminTok, ""); rec.Code != http.StatusOK {
		t.Fatalf("admin = %d %s", rec.Code, rec.Body.String())
	}
}

func TestAdminOperationsSnapshotShapeAndNoSecrets(t *testing.T) {
	e := newAdminEnv(t)
	if err := e.store.SetPasswordHash(e.studentID, "argon2id$v=19$m=65536$secret-hash"); err != nil {
		t.Fatalf("set password hash: %v", err)
	}
	WithProcessRole("worker")(e.srv)
	e.srv.cache = cache.NewMemoryStore(64)
	t.Setenv("MATHUA_MONTHLY_BUDGET_USD", "425.5")
	t.Setenv("MATHUA_BILLING_WEBHOOK_SECRET", "super-secret-webhook-value")
	t.Setenv("REDIS_URL", "rediss://user:pass@example.invalid/0")
	t.Setenv("SYMPY_AUTH_TOKEN", "secret-task-token")

	infra, ok := e.store.(storage.InfraBillingStore)
	if !ok {
		t.Fatalf("store %T lacks InfraBillingStore", e.store)
	}
	if inserted, err := infra.RecordInfraUsageSample(context.Background(), storage.InfraUsageSample{
		Provider: "neon", Resource: "postgres", Metric: "compute_cu_hours",
		PeriodStart: "2026-12-01", PeriodEnd: "2026-12-18", Value: 10, Unit: "cu_h", Source: "test",
	}); err != nil || !inserted {
		t.Fatalf("record neon sample: inserted=%v err=%v", inserted, err)
	}

	rec := e.do(t, "GET", "/api/admin/operations", e.adminTok, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("operations = %d %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", got)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	body := rec.Body.String()
	for _, forbidden := range []string{
		"super-secret-webhook-value",
		"rediss://",
		"secret-task-token",
		"argon2id",
		"secret-hash",
		"ada@example.com",
		"root@example.com",
		e.studentID,
		e.adminID,
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("operations response leaked %q: %s", forbidden, body)
		}
	}

	var out adminOperationsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, out.GeneratedAt); err != nil {
		t.Errorf("generated_at = %q: %v", out.GeneratedAt, err)
	}
	if _, ok := out.Notes["redis_command_counters"]; !ok {
		t.Error("notes.redis_command_counters is missing")
	}
	if out.Runtime.Source != "live_process" || out.Runtime.Role != "worker" || out.Runtime.Build.GoVersion == "" {
		t.Errorf("runtime = %+v", out.Runtime)
	}
	if out.Cache.Source != "live_process" || out.Cache.Mode != "memory" || out.Cache.RedisConfigured {
		t.Errorf("cache = %+v", out.Cache)
	}
	if out.Cache.RedisCommands.Available || out.Cache.RedisCommands.Source != "redis_client" ||
		out.Cache.RedisCommands.Attempted != 0 || out.Cache.RedisCommands.ByCommand == nil ||
		len(out.Cache.RedisCommands.ByCommand) != 0 {
		t.Errorf("redis command counters = %+v", out.Cache.RedisCommands)
	}
	if len(out.RateLimit.Limiters) == 0 || out.RateLimit.Source != "live_process" {
		t.Errorf("rate_limit = %+v", out.RateLimit)
	}
	for _, limiter := range out.RateLimit.Limiters {
		if limiter.Backend != "memory" {
			t.Errorf("limiter %s backend = %q, want memory", limiter.Name, limiter.Backend)
		}
	}
	if out.SymPy.Source != "live_process" || out.SymPy.Mode == "" {
		t.Errorf("sympy = %+v", out.SymPy)
	}
	if out.LoadShed.Source != "live_process" || out.Metering.Source != "live_process" {
		t.Errorf("load shedding/metering sources = %+v / %+v", out.LoadShed, out.Metering)
	}
	if out.Database.Source != "database" || out.Database.Driver != "sqlite" {
		t.Errorf("database = %+v", out.Database)
	}
	if out.Database.Pool.Primary == nil || out.Database.Pool.ReadReplica != nil {
		t.Errorf("database pool = %+v", out.Database.Pool)
	}
	sections := []struct {
		name      string
		available bool
		errText   string
	}{
		{"outbox", out.Database.Outbox.Available, out.Database.Outbox.Error},
		{"submissions", out.Database.Submissions.Available, out.Database.Submissions.Error},
		{"background_jobs", out.Database.BackgroundJobs.Available, out.Database.BackgroundJobs.Error},
		{"notifications", out.Database.Notifications.Available, out.Database.Notifications.Error},
		{"billing_webhooks", out.Database.BillingWebhooks.Available, out.Database.BillingWebhooks.Error},
		{"provider_imports", out.Database.ProviderImports.Available, out.Database.ProviderImports.Error},
	}
	for _, section := range sections {
		if !section.available || section.errText != "" {
			t.Errorf("%s unavailable: available=%v error=%q", section.name, section.available, section.errText)
		}
	}
	if out.Database.ProviderImports.NeonUsageSamples != 1 || out.Database.ProviderImports.NeonLastPeriodEnd != "2026-12-18" {
		t.Errorf("provider imports = %+v", out.Database.ProviderImports)
	}
	if out.Database.Notifications.ByStatus == nil {
		t.Error("notifications.by_channel_status is nil, want []")
	}
	if out.Database.BackgroundJobs.Counts["queued"] != 0 || len(out.Database.BackgroundJobs.Counts) != 4 {
		t.Errorf("background jobs counts = %+v", out.Database.BackgroundJobs.Counts)
	}
	if !out.Budget.Configured || out.Budget.MonthlyBudgetUSD != 425.5 {
		t.Errorf("budget = %+v", out.Budget)
	}
}

func TestAdminOperationsSummarizesRedisCommandCounters(t *testing.T) {
	stats := cache.RedisStats{
		Attempted: 19,
		Succeeded: 17,
		Errors:    2,
		ByCommand: map[string]cache.RedisCommandStats{
			"set":   {Attempted: 4, Succeeded: 4},
			"ping":  {Attempted: 2, Succeeded: 2},
			"get":   {Attempted: 12, Succeeded: 10, Errors: 2},
			"other": {Attempted: 1},
		},
	}
	got := summarizeOperationsRedisCommands(stats)
	if !got.Available || got.Source != "redis_client" || got.Attempted != 19 || got.Succeeded != 17 || got.Errors != 2 {
		t.Fatalf("summary = %+v", got)
	}
	if len(got.ByCommand) != 4 {
		t.Fatalf("by_command = %+v", got.ByCommand)
	}
	wantOrder := []string{"get", "other", "ping", "set"}
	for i, name := range wantOrder {
		if got.ByCommand[i].Command != name {
			t.Fatalf("by_command order = %+v, want %v", got.ByCommand, wantOrder)
		}
	}
	if got.ByCommand[0].Attempted != 12 || got.ByCommand[0].Succeeded != 10 || got.ByCommand[0].Errors != 2 {
		t.Errorf("get row = %+v", got.ByCommand[0])
	}
}

func TestAdminOperationsToleratesMissingOptionalStores(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	d, _ := concepts.Build([]concepts.Concept{
		{ID: "a", Label: "A", Domain: "d", GradingType: "numeric", Prerequisites: []string{},
			MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}},
	})
	reg := generator.NewRegistry()
	reg.Register("a", &testGen{})
	s := New(engine.New(store, d, reg, nil, nil), &operationsPartialRepo{Repository: store}, auth.New(store), WithProcessRole("web"))
	rec := httptest.NewRecorder()
	s.handleAdminOperations(rec, httptest.NewRequest("GET", "/api/admin/operations", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("operations = %d %s", rec.Code, rec.Body.String())
	}
	var out adminOperationsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Runtime.Role != "web" {
		t.Errorf("role = %q, want web", out.Runtime.Role)
	}
	if out.Database.Driver != "unknown" || out.Database.Pool.Primary != nil {
		t.Errorf("database fallback = %+v", out.Database)
	}
	if out.Database.Outbox.Available || out.Database.Outbox.Error == "" ||
		out.Database.Submissions.Available || out.Database.BackgroundJobs.Available ||
		out.Database.BillingWebhooks.Available || out.Database.ProviderImports.Available {
		t.Errorf("optional operations sections should be unavailable: %+v", out.Database)
	}
	if out.Database.Notifications.Available || out.Database.Notifications.Error == "" {
		t.Errorf("notifications should be unavailable: %+v", out.Database.Notifications)
	}
}

// operationsPartialRepo keeps the required Repository behavior but hides the
// optional interfaces, matching a minimal test double or alternate adapter.
type operationsPartialRepo struct {
	storage.Repository
}
