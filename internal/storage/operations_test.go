package storage

import (
	"context"
	"testing"
	"time"
)

func TestOperationsStoreSnapshotCounts(t *testing.T) {
	ctx := context.Background()
	repo := newTestStore(t)
	store, ok := repo.(OperationsStore)
	if !ok {
		t.Fatalf("repository %T does not implement OperationsStore", repo)
	}
	student, err := repo.CreateStudent("Operations Learner")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	now := time.Now().UTC()
	old := now.Add(-8 * 24 * time.Hour).UnixNano()
	recent := now.Add(-time.Hour).UnixNano()

	for _, row := range []struct {
		id          string
		attempts    int
		processedAt int64
	}{
		{"pending", 0, 0},
		{"retrying", 2, 0},
		{"completed", 1, now.UnixNano()},
	} {
		execSeed(t, repo, `
			INSERT INTO study_answer_effects
				(student_id, submission_id, effect, payload_json, created_at, attempts, next_attempt_at, claimed_until, processed_at, last_error)
			VALUES (?, ?, ?, '', ?, ?, ?, 0, ?, '')
		`, student.ID, "sub-"+row.id, row.id, now.UnixNano(), row.attempts, now.UnixNano(), row.processedAt)
	}
	counts, err := store.StudyEffectCounts(ctx)
	if err != nil {
		t.Fatalf("study effect counts: %v", err)
	}
	if counts.Pending != 2 || counts.Retrying != 1 || counts.Completed != 1 {
		t.Fatalf("study effect counts = %+v, want pending=2 retrying=1 completed=1", counts)
	}

	for _, row := range []struct {
		id        string
		response  string
		attemptID int
		createdAt int64
	}{
		{"old-live", `{"ok":true}`, 1, old},
		{"old-expired", `{"expired":true}`, 1, old},
		{"old-empty", ``, 1, old},
		{"recent-live", `{"ok":true}`, 1, recent},
		{"old-unlinked", `{"ok":true}`, 0, old},
	} {
		execSeed(t, repo, `
			INSERT INTO answer_submissions
				(student_id, operation, submission_id, request_hash, response_json, attempt_id, created_at)
			VALUES (?, 'study', ?, 'hash', ?, ?, ?)
		`, student.ID, row.id, row.response, row.attemptID, row.createdAt)
	}
	cutoff := now.Add(-7 * 24 * time.Hour)
	candidates, err := store.StudySubmissionCompactionCandidates(ctx, cutoff)
	if err != nil {
		t.Fatalf("compaction candidates: %v", err)
	}
	if candidates != 1 {
		t.Fatalf("compaction candidates = %d, want 1", candidates)
	}
	submissions, ok := repo.(StudySubmissionStore)
	if !ok {
		t.Fatalf("repository %T does not implement StudySubmissionStore", repo)
	}
	if compacted, err := submissions.CompactStudySubmissions(cutoff, 10); err != nil || compacted != 1 {
		t.Fatalf("compact = %d, %v; want 1", compacted, err)
	}
	candidates, err = store.StudySubmissionCompactionCandidates(ctx, cutoff)
	if err != nil || candidates != 0 {
		t.Fatalf("compaction candidates after compact = %d, %v; want 0", candidates, err)
	}

	for _, row := range []struct {
		id     string
		status string
	}{
		{"job-queued-1", "queued"},
		{"job-queued-2", "queued"},
		{"job-running", "running"},
		{"job-succeeded", "succeeded"},
		{"job-dead", "dead"},
	} {
		execSeed(t, repo, `
			INSERT INTO background_jobs
				(id, student_id, kind, idempotency_key, payload, status, attempts, max_attempts,
				 run_after, lease_until, worker, last_error, created_at, updated_at)
			VALUES (?, ?, 'integration.import', '', ?, ?, 0, 5, ?, 0, '', '', ?, ?)
		`, row.id, student.ID, []byte(`{}`), row.status, now.UnixNano(), now.UnixNano(), now.UnixNano())
	}
	jobs, err := store.BackgroundJobCounts(ctx)
	if err != nil {
		t.Fatalf("background job counts: %v", err)
	}
	if jobs.Queued != 2 || jobs.Running != 1 || jobs.Succeeded != 1 || jobs.Dead != 1 {
		t.Fatalf("background job counts = %+v", jobs)
	}

	recentEvent := now.Add(-2 * time.Hour)
	oldEvent := now.Add(-48 * time.Hour)
	for _, row := range []struct {
		eventID string
		outcome string
		at      time.Time
	}{
		{"evt-recent", "applied", recentEvent},
		{"evt-old", "ignored", oldEvent},
	} {
		execSeed(t, repo, `
			INSERT INTO billing_events
				(provider, event_id, event_type, student_id, provider_subscription_id, occurred_at, received_at, outcome, detail)
			VALUES ('paddle', ?, 'subscription.activated', ?, '', ?, ?, ?, '')
		`, row.eventID, student.ID, row.at.UnixNano(), row.at.UnixNano(), row.outcome)
	}
	billing, err := store.BillingWebhookStats(ctx, now.Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("billing webhook stats: %v", err)
	}
	if billing.RecentOutcomes["applied"] != 1 || billing.RecentOutcomes["ignored"] != 0 {
		t.Fatalf("recent outcomes = %+v, want only recent applied", billing.RecentOutcomes)
	}
	if billing.LastEventType != "subscription.activated" || billing.LastOutcome != "applied" {
		t.Fatalf("last webhook = %+v", billing)
	}
	if billing.LastReceivedAt.IsZero() || billing.LastReceivedAt.UnixNano() != recentEvent.UnixNano() {
		t.Fatalf("last received = %v, want %v", billing.LastReceivedAt, recentEvent)
	}

	infra, ok := repo.(InfraBillingStore)
	if !ok {
		t.Fatalf("repository %T does not implement InfraBillingStore", repo)
	}
	if inserted, err := infra.RecordInfraUsageSample(ctx, InfraUsageSample{
		Provider: "neon", Resource: "postgres", Metric: "compute_cu_hours",
		PeriodStart: "2026-12-01", PeriodEnd: "2026-12-18", Value: 12.5, Unit: "cu_h", Source: "test",
	}); err != nil || !inserted {
		t.Fatalf("record neon sample: inserted=%v err=%v", inserted, err)
	}
	if inserted, err := infra.RecordInfraUsageSample(ctx, InfraUsageSample{
		Provider: "cloudflare", Resource: "worker", Metric: "requests",
		PeriodStart: "2026-12-01", PeriodEnd: "2026-12-17", Value: 100, Unit: "requests", Source: "test",
	}); err != nil || !inserted {
		t.Fatalf("record cloudflare sample: inserted=%v err=%v", inserted, err)
	}
	imports, err := store.InfraImportSummary(ctx)
	if err != nil {
		t.Fatalf("infra import summary: %v", err)
	}
	if imports.UsageSamples != 2 || imports.NeonUsageSamples != 1 || imports.NeonLastPeriodEnd != "2026-12-18" {
		t.Fatalf("infra import summary = %+v", imports)
	}
	if imports.LastImportedAt.IsZero() || imports.NeonLastImportedAt.IsZero() {
		t.Fatalf("infra import timestamps missing: %+v", imports)
	}

	switch repo.(type) {
	case *SQLiteStore:
		if got := store.DatabaseBackend(); got != "sqlite" {
			t.Fatalf("backend = %q, want sqlite", got)
		}
	case *PostgresStore:
		if got := store.DatabaseBackend(); got != "postgres" {
			t.Fatalf("backend = %q, want postgres", got)
		}
	}
	for _, idx := range []string{"idx_answer_submissions_compaction", "idx_billing_events_received_time"} {
		if !hasIndex(t, repo, idx) {
			t.Errorf("missing operations index %s", idx)
		}
	}
}
