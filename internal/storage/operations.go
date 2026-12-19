package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// StudyEffectCounts is the durable study outbox state. Pending counts every
// unprocessed row, Retrying is the subset that has failed at least once and is
// waiting for its next attempt, and Completed counts rows the prune worker has
// not removed yet.
type StudyEffectCounts struct {
	Pending   int64
	Retrying  int64
	Completed int64
}

// BackgroundJobCounts is the durable job queue grouped by terminal or active
// status. Payloads and last_error are deliberately not part of this projection.
type BackgroundJobCounts struct {
	Queued    int64
	Running   int64
	Succeeded int64
	Dead      int64
}

// BillingWebhookStats is a counts-only view of authenticated provider webhook
// facts. It carries no learner id, event id or provider payload.
type BillingWebhookStats struct {
	RecentOutcomes map[string]int64
	LastEventType  string
	LastOutcome    string
	LastReceivedAt time.Time
	LastOccurredAt time.Time
}

// InfraImportSummary reports imported provider usage samples without exposing
// their source rows. Neon is called out because its compute samples feed the
// infrastructure cost estimate.
type InfraImportSummary struct {
	UsageSamples       int64
	LastImportedAt     time.Time
	NeonUsageSamples   int64
	NeonLastImportedAt time.Time
	NeonLastPeriodEnd  string
}

// OperationsStore is the optional, read-only projection behind the admin
// operations page. Every method is a bounded aggregate over an indexed or
// pruned table; none writes state.
type OperationsStore interface {
	StudyEffectCounts(ctx context.Context) (StudyEffectCounts, error)
	StudySubmissionCompactionCandidates(ctx context.Context, olderThan time.Time) (int64, error)
	BackgroundJobCounts(ctx context.Context) (BackgroundJobCounts, error)
	BillingWebhookStats(ctx context.Context, since time.Time) (BillingWebhookStats, error)
	InfraImportSummary(ctx context.Context) (InfraImportSummary, error)
	DatabaseBackend() string
}

var (
	_ OperationsStore = (*SQLiteStore)(nil)
	_ OperationsStore = (*PostgresStore)(nil)
)

type operationsAccess struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) operations() operationsAccess {
	return operationsAccess{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) operations() operationsAccess {
	return operationsAccess{db: s.db, rebind: rebindDollars}
}

func (s *SQLiteStore) DatabaseBackend() string   { return "sqlite" }
func (s *PostgresStore) DatabaseBackend() string { return "postgres" }

func (s *SQLiteStore) StudyEffectCounts(ctx context.Context) (StudyEffectCounts, error) {
	return s.operations().studyEffectCounts(ctx)
}

func (s *PostgresStore) StudyEffectCounts(ctx context.Context) (StudyEffectCounts, error) {
	return s.operations().studyEffectCounts(ctx)
}

func (a operationsAccess) studyEffectCounts(ctx context.Context) (StudyEffectCounts, error) {
	var out StudyEffectCounts
	err := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT
			COALESCE(SUM(CASE WHEN processed_at = 0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN processed_at = 0 AND attempts > 0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN processed_at <> 0 THEN 1 ELSE 0 END), 0)
		FROM study_answer_effects
	`)).Scan(&out.Pending, &out.Retrying, &out.Completed)
	if err != nil {
		return out, fmt.Errorf("operations: study effect counts: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) StudySubmissionCompactionCandidates(ctx context.Context, olderThan time.Time) (int64, error) {
	return s.operations().studySubmissionCompactionCandidates(ctx, olderThan)
}

func (s *PostgresStore) StudySubmissionCompactionCandidates(ctx context.Context, olderThan time.Time) (int64, error) {
	return s.operations().studySubmissionCompactionCandidates(ctx, olderThan)
}

func (a operationsAccess) studySubmissionCompactionCandidates(ctx context.Context, olderThan time.Time) (int64, error) {
	var count int64
	err := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT COUNT(*)
		FROM answer_submissions
		WHERE response_json <> '' AND response_json <> '{"expired":true}'
		  AND attempt_id > 0 AND created_at < ?
	`), olderThan.UTC().UnixNano()).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("operations: study submission compaction candidates: %w", err)
	}
	return count, nil
}

func (s *SQLiteStore) BackgroundJobCounts(ctx context.Context) (BackgroundJobCounts, error) {
	return s.operations().backgroundJobCounts(ctx)
}

func (s *PostgresStore) BackgroundJobCounts(ctx context.Context) (BackgroundJobCounts, error) {
	return s.operations().backgroundJobCounts(ctx)
}

func (a operationsAccess) backgroundJobCounts(ctx context.Context) (BackgroundJobCounts, error) {
	var out BackgroundJobCounts
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT status, COUNT(*) FROM background_jobs GROUP BY status
	`))
	if err != nil {
		return out, fmt.Errorf("operations: background job counts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return out, fmt.Errorf("operations: background job count scan: %w", err)
		}
		switch status {
		case "queued":
			out.Queued = count
		case "running":
			out.Running = count
		case "succeeded":
			out.Succeeded = count
		case "dead":
			out.Dead = count
		}
	}
	if err := rows.Err(); err != nil {
		return out, fmt.Errorf("operations: background job count rows: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) BillingWebhookStats(ctx context.Context, since time.Time) (BillingWebhookStats, error) {
	return s.operations().billingWebhookStats(ctx, since)
}

func (s *PostgresStore) BillingWebhookStats(ctx context.Context, since time.Time) (BillingWebhookStats, error) {
	return s.operations().billingWebhookStats(ctx, since)
}

func (a operationsAccess) billingWebhookStats(ctx context.Context, since time.Time) (BillingWebhookStats, error) {
	out := BillingWebhookStats{RecentOutcomes: map[string]int64{}}
	rows, err := a.db.QueryContext(ctx, a.rebind(`
		SELECT outcome, COUNT(*)
		FROM billing_events
		WHERE received_at >= ?
		GROUP BY outcome
	`), since.UTC().UnixNano())
	if err != nil {
		return out, fmt.Errorf("operations: billing webhook outcomes: %w", err)
	}
	for rows.Next() {
		var outcome string
		var count int64
		if err := rows.Scan(&outcome, &count); err != nil {
			rows.Close()
			return out, fmt.Errorf("operations: billing webhook outcome scan: %w", err)
		}
		out.RecentOutcomes[outcome] = count
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return out, fmt.Errorf("operations: billing webhook outcome rows: %w", err)
	}
	if err := rows.Close(); err != nil {
		return out, fmt.Errorf("operations: billing webhook outcome close: %w", err)
	}

	var (
		eventType, outcome string
		received, occurred int64
	)
	err = a.db.QueryRowContext(ctx, a.rebind(`
		SELECT event_type, outcome, received_at, occurred_at
		FROM billing_events
		ORDER BY received_at DESC, id DESC
		LIMIT 1
	`)).Scan(&eventType, &outcome, &received, &occurred)
	if err == sql.ErrNoRows {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("operations: last billing webhook: %w", err)
	}
	out.LastEventType = eventType
	out.LastOutcome = outcome
	if received != 0 {
		out.LastReceivedAt = time.Unix(0, received).UTC()
	}
	if occurred != 0 {
		out.LastOccurredAt = time.Unix(0, occurred).UTC()
	}
	return out, nil
}

func (s *SQLiteStore) InfraImportSummary(ctx context.Context) (InfraImportSummary, error) {
	return s.operations().infraImportSummary(ctx)
}

func (s *PostgresStore) InfraImportSummary(ctx context.Context) (InfraImportSummary, error) {
	return s.operations().infraImportSummary(ctx)
}

func (a operationsAccess) infraImportSummary(ctx context.Context) (InfraImportSummary, error) {
	var (
		out                        InfraImportSummary
		lastImported, neonImported int64
	)
	err := a.db.QueryRowContext(ctx, a.rebind(`
		SELECT
			COUNT(*),
			COALESCE(MAX(imported_at), 0),
			COALESCE(SUM(CASE WHEN provider = 'neon' THEN 1 ELSE 0 END), 0),
			COALESCE(MAX(CASE WHEN provider = 'neon' THEN imported_at ELSE 0 END), 0),
			COALESCE(MAX(CASE WHEN provider = 'neon' THEN period_end ELSE '' END), '')
		FROM infra_usage_samples
	`)).Scan(
		&out.UsageSamples, &lastImported, &out.NeonUsageSamples,
		&neonImported, &out.NeonLastPeriodEnd,
	)
	if err != nil {
		return out, fmt.Errorf("operations: infra import summary: %w", err)
	}
	if lastImported != 0 {
		out.LastImportedAt = time.Unix(lastImported, 0).UTC()
	}
	if neonImported != 0 {
		out.NeonLastImportedAt = time.Unix(neonImported, 0).UTC()
	}
	return out, nil
}
