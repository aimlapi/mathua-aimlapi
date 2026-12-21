package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// OperationProcessSample is one replica's process-local sample at a point in
// time. Deltas cover the interval since that replica's previous sample and
// rate fields are derived from those deltas, so counter resets after a restart
// never appear as negative or false spikes.
type OperationProcessSample struct {
	SampledAt                 time.Time
	ReplicaID                 string
	Role                      string
	Goroutines                int64
	HeapAllocBytes            int64
	HeapInuseBytes            int64
	CacheHits                 int64
	CacheMisses               int64
	CacheErrors               int64
	CacheHitPermille          int64
	RateLimitRejected         int64
	LoadShedRejected          int64
	SymPyGraded               int64
	SymPyUnavailable          int64
	DBLoadShedRejected        int64
	DBQueryCount              int64
	DBLatencyP50MS            float64
	DBLatencyP95MS            float64
	DBLatencyMaxMS            float64
	DBPoolUtilizationPermille int64
}

// OperationDatabaseSample is the single cluster-level sample of stored
// database aggregates.
type OperationDatabaseSample struct {
	SampledAt       time.Time
	DBOpen          int64
	DBInUse         int64
	DBIdle          int64
	DBMaxOpen       int64
	DBWaitCount     int64
	OutboxPending   int64
	OutboxRetrying  int64
	OutboxCompleted int64
	JobsQueued      int64
	JobsRunning     int64
	JobsSucceeded   int64
	JobsDead        int64
}

// InfraInventorySample stores aggregate provider inventory counts only. It
// never stores credentials, resource identifiers or raw provider payloads.
type InfraInventorySample struct {
	SampledAt         time.Time
	FlyConfigured     bool
	FlyAvailable      bool
	FlyTotal          int64
	FlyStarted        int64
	FlyStopped        int64
	FlyOther          int64
	FlyWebStarted     int64
	FlyWorkerStarted  int64
	FlySympyStarted   int64
	NeonConfigured    bool
	NeonAvailable     bool
	NeonTotal         int64
	NeonActive        int64
	NeonSuspended     int64
	NeonOther         int64
	UpstashConfigured bool
	UpstashAvailable  bool
	UpstashActive     bool
}

// OperationsHistoryStore is the bounded history source for the admin
// Operations and Live Infrastructure dashboards.
type OperationsHistoryStore interface {
	InsertOperationProcessSample(ctx context.Context, sample OperationProcessSample) error
	InsertOperationDatabaseSample(ctx context.Context, sample OperationDatabaseSample) error
	OperationProcessSamples(ctx context.Context, since time.Time) ([]OperationProcessSample, error)
	OperationDatabaseSamples(ctx context.Context, since time.Time) ([]OperationDatabaseSample, error)
	PruneOperationsHistory(ctx context.Context, before time.Time) error

	InsertInfraInventorySample(ctx context.Context, sample InfraInventorySample) error
	InfraInventorySamples(ctx context.Context, since time.Time) ([]InfraInventorySample, error)
	PruneInfraInventoryHistory(ctx context.Context, before time.Time) error
}

var (
	_ OperationsHistoryStore = (*SQLiteStore)(nil)
	_ OperationsHistoryStore = (*PostgresStore)(nil)
)

type historySQL struct {
	db     *sql.DB
	rebind func(string) string
}

func (s *SQLiteStore) operationHistory() *historySQL {
	return &historySQL{db: s.db, rebind: func(q string) string { return q }}
}

func (s *PostgresStore) operationHistory() *historySQL {
	return &historySQL{db: s.db, rebind: rebindDollars}
}

func (s *SQLiteStore) InsertOperationProcessSample(ctx context.Context, sample OperationProcessSample) error {
	return s.operationHistory().insertOperationProcessSample(ctx, sample)
}

func (s *PostgresStore) InsertOperationProcessSample(ctx context.Context, sample OperationProcessSample) error {
	return s.operationHistory().insertOperationProcessSample(ctx, sample)
}

func (h *historySQL) insertOperationProcessSample(ctx context.Context, sample OperationProcessSample) error {
	_, err := h.db.ExecContext(ctx, h.rebind(`INSERT INTO operation_process_samples (
		sampled_at, replica_id, role, goroutines, heap_alloc_bytes, heap_inuse_bytes,
		cache_hits, cache_misses, cache_errors, cache_hit_permille,
		rate_limit_rejected, load_shed_rejected, sympy_graded, sympy_unavailable,
		db_load_shed_rejected, db_query_count, db_latency_p50_ms, db_latency_p95_ms,
		db_latency_max_ms, db_pool_utilization_permille
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		sample.SampledAt.UTC().Unix(), sample.ReplicaID, sample.Role,
		sample.Goroutines, sample.HeapAllocBytes, sample.HeapInuseBytes,
		sample.CacheHits, sample.CacheMisses, sample.CacheErrors, sample.CacheHitPermille,
		sample.RateLimitRejected, sample.LoadShedRejected, sample.SymPyGraded, sample.SymPyUnavailable,
		sample.DBLoadShedRejected, sample.DBQueryCount, sample.DBLatencyP50MS, sample.DBLatencyP95MS,
		sample.DBLatencyMaxMS, sample.DBPoolUtilizationPermille,
	)
	if err != nil {
		return fmt.Errorf("insert process operations sample: %w", err)
	}
	return nil
}

func (s *SQLiteStore) InsertOperationDatabaseSample(ctx context.Context, sample OperationDatabaseSample) error {
	return s.operationHistory().insertOperationDatabaseSample(ctx, sample)
}

func (s *PostgresStore) InsertOperationDatabaseSample(ctx context.Context, sample OperationDatabaseSample) error {
	return s.operationHistory().insertOperationDatabaseSample(ctx, sample)
}

func (h *historySQL) insertOperationDatabaseSample(ctx context.Context, sample OperationDatabaseSample) error {
	_, err := h.db.ExecContext(ctx, h.rebind(`INSERT INTO operation_database_samples (
		sampled_at, db_open, db_in_use, db_idle, db_max_open, db_wait_count,
		outbox_pending, outbox_retrying, outbox_completed,
		jobs_queued, jobs_running, jobs_succeeded, jobs_dead
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		sample.SampledAt.UTC().Unix(), sample.DBOpen, sample.DBInUse, sample.DBIdle, sample.DBMaxOpen, sample.DBWaitCount,
		sample.OutboxPending, sample.OutboxRetrying, sample.OutboxCompleted,
		sample.JobsQueued, sample.JobsRunning, sample.JobsSucceeded, sample.JobsDead,
	)
	if err != nil {
		return fmt.Errorf("insert database operations sample: %w", err)
	}
	return nil
}

func (s *SQLiteStore) OperationProcessSamples(ctx context.Context, since time.Time) ([]OperationProcessSample, error) {
	return s.operationHistory().operationProcessSamples(ctx, since)
}

func (s *PostgresStore) OperationProcessSamples(ctx context.Context, since time.Time) ([]OperationProcessSample, error) {
	return s.operationHistory().operationProcessSamples(ctx, since)
}

func (h *historySQL) operationProcessSamples(ctx context.Context, since time.Time) ([]OperationProcessSample, error) {
	rows, err := h.db.QueryContext(ctx, h.rebind(`SELECT sampled_at, replica_id, role, goroutines,
		heap_alloc_bytes, heap_inuse_bytes, cache_hits, cache_misses, cache_errors,
		cache_hit_permille, rate_limit_rejected, load_shed_rejected, sympy_graded, sympy_unavailable,
		db_load_shed_rejected, db_query_count, db_latency_p50_ms, db_latency_p95_ms,
		db_latency_max_ms, db_pool_utilization_permille
		FROM operation_process_samples WHERE sampled_at >= ? ORDER BY sampled_at, id`), since.UTC().Unix())
	if err != nil {
		return nil, fmt.Errorf("query process operations samples: %w", err)
	}
	defer rows.Close()
	out := make([]OperationProcessSample, 0, 256)
	for rows.Next() {
		var sample OperationProcessSample
		var sampledAt int64
		if err := rows.Scan(&sampledAt, &sample.ReplicaID, &sample.Role, &sample.Goroutines,
			&sample.HeapAllocBytes, &sample.HeapInuseBytes, &sample.CacheHits, &sample.CacheMisses,
			&sample.CacheErrors, &sample.CacheHitPermille, &sample.RateLimitRejected,
			&sample.LoadShedRejected, &sample.SymPyGraded, &sample.SymPyUnavailable,
			&sample.DBLoadShedRejected, &sample.DBQueryCount, &sample.DBLatencyP50MS,
			&sample.DBLatencyP95MS, &sample.DBLatencyMaxMS, &sample.DBPoolUtilizationPermille); err != nil {
			return nil, fmt.Errorf("scan process operations sample: %w", err)
		}
		sample.SampledAt = time.Unix(sampledAt, 0).UTC()
		out = append(out, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate process operations samples: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) OperationDatabaseSamples(ctx context.Context, since time.Time) ([]OperationDatabaseSample, error) {
	return s.operationHistory().operationDatabaseSamples(ctx, since)
}

func (s *PostgresStore) OperationDatabaseSamples(ctx context.Context, since time.Time) ([]OperationDatabaseSample, error) {
	return s.operationHistory().operationDatabaseSamples(ctx, since)
}

func (h *historySQL) operationDatabaseSamples(ctx context.Context, since time.Time) ([]OperationDatabaseSample, error) {
	rows, err := h.db.QueryContext(ctx, h.rebind(`SELECT sampled_at, db_open, db_in_use, db_idle,
		db_max_open, db_wait_count, outbox_pending, outbox_retrying, outbox_completed,
		jobs_queued, jobs_running, jobs_succeeded, jobs_dead
		FROM operation_database_samples WHERE sampled_at >= ? ORDER BY sampled_at, id`), since.UTC().Unix())
	if err != nil {
		return nil, fmt.Errorf("query database operations samples: %w", err)
	}
	defer rows.Close()
	out := make([]OperationDatabaseSample, 0, 256)
	for rows.Next() {
		var sample OperationDatabaseSample
		var sampledAt int64
		if err := rows.Scan(&sampledAt, &sample.DBOpen, &sample.DBInUse, &sample.DBIdle,
			&sample.DBMaxOpen, &sample.DBWaitCount, &sample.OutboxPending, &sample.OutboxRetrying,
			&sample.OutboxCompleted, &sample.JobsQueued, &sample.JobsRunning,
			&sample.JobsSucceeded, &sample.JobsDead); err != nil {
			return nil, fmt.Errorf("scan database operations sample: %w", err)
		}
		sample.SampledAt = time.Unix(sampledAt, 0).UTC()
		out = append(out, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate database operations samples: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) PruneOperationsHistory(ctx context.Context, before time.Time) error {
	return s.operationHistory().pruneOperationsHistory(ctx, before)
}

func (s *PostgresStore) PruneOperationsHistory(ctx context.Context, before time.Time) error {
	return s.operationHistory().pruneOperationsHistory(ctx, before)
}

func (h *historySQL) pruneOperationsHistory(ctx context.Context, before time.Time) error {
	cutoff := before.UTC().Unix()
	if _, err := h.db.ExecContext(ctx, h.rebind(`DELETE FROM operation_process_samples WHERE sampled_at < ?`), cutoff); err != nil {
		return fmt.Errorf("prune process operations history: %w", err)
	}
	if _, err := h.db.ExecContext(ctx, h.rebind(`DELETE FROM operation_database_samples WHERE sampled_at < ?`), cutoff); err != nil {
		return fmt.Errorf("prune database operations history: %w", err)
	}
	return nil
}

func (s *SQLiteStore) InsertInfraInventorySample(ctx context.Context, sample InfraInventorySample) error {
	return s.operationHistory().insertInfraInventorySample(ctx, sample)
}

func (s *PostgresStore) InsertInfraInventorySample(ctx context.Context, sample InfraInventorySample) error {
	return s.operationHistory().insertInfraInventorySample(ctx, sample)
}

func historyBoolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (h *historySQL) insertInfraInventorySample(ctx context.Context, sample InfraInventorySample) error {
	_, err := h.db.ExecContext(ctx, h.rebind(`INSERT INTO infra_inventory_samples (
		sampled_at, fly_configured, fly_available, fly_total, fly_started, fly_stopped, fly_other,
		fly_web_started, fly_worker_started, fly_sympy_started,
		neon_configured, neon_available, neon_total, neon_active, neon_suspended, neon_other,
		upstash_configured, upstash_available, upstash_active
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		sample.SampledAt.UTC().Unix(), historyBoolInt(sample.FlyConfigured), historyBoolInt(sample.FlyAvailable),
		sample.FlyTotal, sample.FlyStarted, sample.FlyStopped, sample.FlyOther,
		sample.FlyWebStarted, sample.FlyWorkerStarted, sample.FlySympyStarted,
		historyBoolInt(sample.NeonConfigured), historyBoolInt(sample.NeonAvailable), sample.NeonTotal,
		sample.NeonActive, sample.NeonSuspended, sample.NeonOther,
		historyBoolInt(sample.UpstashConfigured), historyBoolInt(sample.UpstashAvailable), historyBoolInt(sample.UpstashActive),
	)
	if err != nil {
		return fmt.Errorf("insert infrastructure inventory sample: %w", err)
	}
	return nil
}

func (s *SQLiteStore) InfraInventorySamples(ctx context.Context, since time.Time) ([]InfraInventorySample, error) {
	return s.operationHistory().infraInventorySamples(ctx, since)
}

func (s *PostgresStore) InfraInventorySamples(ctx context.Context, since time.Time) ([]InfraInventorySample, error) {
	return s.operationHistory().infraInventorySamples(ctx, since)
}

func (h *historySQL) infraInventorySamples(ctx context.Context, since time.Time) ([]InfraInventorySample, error) {
	rows, err := h.db.QueryContext(ctx, h.rebind(`SELECT sampled_at, fly_configured, fly_available,
		fly_total, fly_started, fly_stopped, fly_other, fly_web_started, fly_worker_started, fly_sympy_started,
		neon_configured, neon_available, neon_total, neon_active, neon_suspended, neon_other,
		upstash_configured, upstash_available, upstash_active
		FROM infra_inventory_samples WHERE sampled_at >= ? ORDER BY sampled_at, id`), since.UTC().Unix())
	if err != nil {
		return nil, fmt.Errorf("query infrastructure inventory samples: %w", err)
	}
	defer rows.Close()
	out := make([]InfraInventorySample, 0, 128)
	for rows.Next() {
		var sample InfraInventorySample
		var sampledAt int64
		var flyConfigured, flyAvailable, neonConfigured, neonAvailable, upstashConfigured, upstashAvailable, upstashActive int
		if err := rows.Scan(&sampledAt, &flyConfigured, &flyAvailable,
			&sample.FlyTotal, &sample.FlyStarted, &sample.FlyStopped, &sample.FlyOther,
			&sample.FlyWebStarted, &sample.FlyWorkerStarted, &sample.FlySympyStarted,
			&neonConfigured, &neonAvailable, &sample.NeonTotal, &sample.NeonActive,
			&sample.NeonSuspended, &sample.NeonOther,
			&upstashConfigured, &upstashAvailable, &upstashActive); err != nil {
			return nil, fmt.Errorf("scan infrastructure inventory sample: %w", err)
		}
		sample.SampledAt = time.Unix(sampledAt, 0).UTC()
		sample.FlyConfigured = flyConfigured != 0
		sample.FlyAvailable = flyAvailable != 0
		sample.NeonConfigured = neonConfigured != 0
		sample.NeonAvailable = neonAvailable != 0
		sample.UpstashConfigured = upstashConfigured != 0
		sample.UpstashAvailable = upstashAvailable != 0
		sample.UpstashActive = upstashActive != 0
		out = append(out, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate infrastructure inventory samples: %w", err)
	}
	return out, nil
}

func (s *SQLiteStore) PruneInfraInventoryHistory(ctx context.Context, before time.Time) error {
	return s.operationHistory().pruneInfraInventoryHistory(ctx, before)
}

func (s *PostgresStore) PruneInfraInventoryHistory(ctx context.Context, before time.Time) error {
	return s.operationHistory().pruneInfraInventoryHistory(ctx, before)
}

func (h *historySQL) pruneInfraInventoryHistory(ctx context.Context, before time.Time) error {
	if _, err := h.db.ExecContext(ctx, h.rebind(`DELETE FROM infra_inventory_samples WHERE sampled_at < ?`), before.UTC().Unix()); err != nil {
		return fmt.Errorf("prune infrastructure inventory history: %w", err)
	}
	return nil
}

// NeonAutoRaiseState is the single-row persisted controller state for the
// guarded Neon auto-raise feature. RaisedSince is zero when the endpoint is at
// its normal range.
type NeonAutoRaiseState struct {
	RaisedSince              int64
	RaisedUntil              int64
	CooldownUntil            int64
	LastPressureAt           int64
	BudgetAccruedAt          int64
	RaisedSeconds            int64
	BudgetMonth              string
	LastAction               string
	LastError                string
	TriggerCount             int64
	LastQualifyingRejections int64
	RaiseAttempts            int64
	RaiseFailures            int64
	RestoreAttempts          int64
	RestoreFailures          int64
	ObservedMinCU            float64
	ObservedMaxCU            float64
	ObservedState            string
	ObservedAt               int64
	LeaseOwner               string
	LeaseUntil               int64
	UpdatedAt                int64
}

// ErrNeonAutoRaiseLeaseLost means another controller took over the durable
// lease before this worker tried to write state.
var ErrNeonAutoRaiseLeaseLost = errors.New("neon auto-raise lease lost")

// NeonAutoRaiseStore persists auto-raise state across worker restarts.
type NeonAutoRaiseStore interface {
	GetNeonAutoRaiseState(ctx context.Context) (NeonAutoRaiseState, error)
	SaveNeonAutoRaiseState(ctx context.Context, state NeonAutoRaiseState) error
	TryAcquireNeonAutoRaiseLease(ctx context.Context, owner string, now, until time.Time) (bool, error)
	SaveNeonAutoRaiseStateLeased(ctx context.Context, owner string, now time.Time, state NeonAutoRaiseState) error
	ReleaseNeonAutoRaiseLease(ctx context.Context, owner string) error
}

var (
	_ NeonAutoRaiseStore = (*SQLiteStore)(nil)
	_ NeonAutoRaiseStore = (*PostgresStore)(nil)
)

func (s *SQLiteStore) GetNeonAutoRaiseState(ctx context.Context) (NeonAutoRaiseState, error) {
	return s.operationHistory().getNeonAutoRaiseState(ctx)
}

func (s *PostgresStore) GetNeonAutoRaiseState(ctx context.Context) (NeonAutoRaiseState, error) {
	return s.operationHistory().getNeonAutoRaiseState(ctx)
}

func (h *historySQL) getNeonAutoRaiseState(ctx context.Context) (NeonAutoRaiseState, error) {
	var state NeonAutoRaiseState
	row := h.db.QueryRowContext(ctx, h.rebind(`SELECT raised_since, raised_until, cooldown_until,
		last_pressure_at, budget_accrued_at, raised_seconds, budget_month, last_action, last_error,
		trigger_count, last_qualifying_rejections, raise_attempts, raise_failures,
		restore_attempts, restore_failures, observed_min_cu, observed_max_cu, observed_state,
		observed_at, lease_owner, lease_until, updated_at
		FROM neon_autoraise_state WHERE id = 1`))
	err := row.Scan(&state.RaisedSince, &state.RaisedUntil, &state.CooldownUntil,
		&state.LastPressureAt, &state.BudgetAccruedAt, &state.RaisedSeconds, &state.BudgetMonth,
		&state.LastAction, &state.LastError, &state.TriggerCount, &state.LastQualifyingRejections,
		&state.RaiseAttempts, &state.RaiseFailures, &state.RestoreAttempts, &state.RestoreFailures,
		&state.ObservedMinCU, &state.ObservedMaxCU, &state.ObservedState, &state.ObservedAt,
		&state.LeaseOwner, &state.LeaseUntil, &state.UpdatedAt)
	if err == sql.ErrNoRows {
		return state, nil
	}
	if err != nil {
		return state, fmt.Errorf("read neon auto-raise state: %w", err)
	}
	return state, nil
}

func (s *SQLiteStore) SaveNeonAutoRaiseState(ctx context.Context, state NeonAutoRaiseState) error {
	return s.operationHistory().saveNeonAutoRaiseState(ctx, state)
}

func (s *PostgresStore) SaveNeonAutoRaiseState(ctx context.Context, state NeonAutoRaiseState) error {
	return s.operationHistory().saveNeonAutoRaiseState(ctx, state)
}

func (h *historySQL) saveNeonAutoRaiseState(ctx context.Context, state NeonAutoRaiseState) error {
	_, err := h.db.ExecContext(ctx, h.rebind(`INSERT INTO neon_autoraise_state (
		id, raised_since, raised_until, cooldown_until, last_pressure_at, budget_accrued_at,
		raised_seconds, budget_month, last_action, last_error, trigger_count,
		last_qualifying_rejections, raise_attempts, raise_failures, restore_attempts,
		restore_failures, observed_min_cu, observed_max_cu, observed_state, observed_at,
		lease_owner, lease_until, updated_at
	) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		raised_since = excluded.raised_since,
		raised_until = excluded.raised_until,
		cooldown_until = excluded.cooldown_until,
		last_pressure_at = excluded.last_pressure_at,
		budget_accrued_at = excluded.budget_accrued_at,
		raised_seconds = excluded.raised_seconds,
		budget_month = excluded.budget_month,
		last_action = excluded.last_action,
		last_error = excluded.last_error,
		trigger_count = excluded.trigger_count,
		last_qualifying_rejections = excluded.last_qualifying_rejections,
		raise_attempts = excluded.raise_attempts,
		raise_failures = excluded.raise_failures,
		restore_attempts = excluded.restore_attempts,
		restore_failures = excluded.restore_failures,
		observed_min_cu = excluded.observed_min_cu,
		observed_max_cu = excluded.observed_max_cu,
		observed_state = excluded.observed_state,
		observed_at = excluded.observed_at,
		lease_owner = excluded.lease_owner,
		lease_until = excluded.lease_until,
		updated_at = excluded.updated_at`),
		state.RaisedSince, state.RaisedUntil, state.CooldownUntil, state.LastPressureAt,
		state.BudgetAccruedAt, state.RaisedSeconds, state.BudgetMonth, state.LastAction,
		state.LastError, state.TriggerCount, state.LastQualifyingRejections, state.RaiseAttempts,
		state.RaiseFailures, state.RestoreAttempts, state.RestoreFailures, state.ObservedMinCU,
		state.ObservedMaxCU, state.ObservedState, state.ObservedAt, state.LeaseOwner,
		state.LeaseUntil, state.UpdatedAt)
	if err != nil {
		return fmt.Errorf("save neon auto-raise state: %w", err)
	}
	return nil
}

func (s *SQLiteStore) TryAcquireNeonAutoRaiseLease(ctx context.Context, owner string, now, until time.Time) (bool, error) {
	return s.operationHistory().tryAcquireNeonAutoRaiseLease(ctx, owner, now, until)
}

func (s *PostgresStore) TryAcquireNeonAutoRaiseLease(ctx context.Context, owner string, now, until time.Time) (bool, error) {
	return s.operationHistory().tryAcquireNeonAutoRaiseLease(ctx, owner, now, until)
}

func (h *historySQL) tryAcquireNeonAutoRaiseLease(ctx context.Context, owner string, now, until time.Time) (bool, error) {
	if strings.TrimSpace(owner) == "" {
		return false, nil
	}
	if _, err := h.db.ExecContext(ctx, h.rebind(`INSERT INTO neon_autoraise_state (id) VALUES (1) ON CONFLICT (id) DO NOTHING`)); err != nil {
		return false, fmt.Errorf("initialize neon auto-raise state: %w", err)
	}
	res, err := h.db.ExecContext(ctx, h.rebind(`UPDATE neon_autoraise_state
		SET lease_owner = ?, lease_until = ?, updated_at = ?
		WHERE id = 1 AND (lease_owner = '' OR lease_owner = ? OR lease_until <= ?)`),
		owner, until.UTC().Unix(), now.UTC().Unix(), owner, now.UTC().Unix())
	if err != nil {
		return false, fmt.Errorf("acquire neon auto-raise lease: %w", err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

func (s *SQLiteStore) SaveNeonAutoRaiseStateLeased(ctx context.Context, owner string, now time.Time, state NeonAutoRaiseState) error {
	return s.operationHistory().saveNeonAutoRaiseStateLeased(ctx, owner, now, state)
}

func (s *PostgresStore) SaveNeonAutoRaiseStateLeased(ctx context.Context, owner string, now time.Time, state NeonAutoRaiseState) error {
	return s.operationHistory().saveNeonAutoRaiseStateLeased(ctx, owner, now, state)
}

func (h *historySQL) saveNeonAutoRaiseStateLeased(ctx context.Context, owner string, now time.Time, state NeonAutoRaiseState) error {
	res, err := h.db.ExecContext(ctx, h.rebind(`UPDATE neon_autoraise_state SET
		raised_since = ?, raised_until = ?, cooldown_until = ?, last_pressure_at = ?,
		budget_accrued_at = ?, raised_seconds = ?, budget_month = ?, last_action = ?,
		last_error = ?, trigger_count = ?, last_qualifying_rejections = ?,
		raise_attempts = ?, raise_failures = ?, restore_attempts = ?, restore_failures = ?,
		observed_min_cu = ?, observed_max_cu = ?, observed_state = ?, observed_at = ?,
		updated_at = ?
		WHERE id = 1 AND lease_owner = ? AND lease_until >= ?`),
		state.RaisedSince, state.RaisedUntil, state.CooldownUntil, state.LastPressureAt,
		state.BudgetAccruedAt, state.RaisedSeconds, state.BudgetMonth, state.LastAction,
		state.LastError, state.TriggerCount, state.LastQualifyingRejections, state.RaiseAttempts,
		state.RaiseFailures, state.RestoreAttempts, state.RestoreFailures, state.ObservedMinCU,
		state.ObservedMaxCU, state.ObservedState, state.ObservedAt, state.UpdatedAt,
		owner, now.UTC().Unix())
	if err != nil {
		return fmt.Errorf("save leased neon auto-raise state: %w", err)
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return ErrNeonAutoRaiseLeaseLost
	}
	return nil
}

func (s *SQLiteStore) ReleaseNeonAutoRaiseLease(ctx context.Context, owner string) error {
	return s.operationHistory().releaseNeonAutoRaiseLease(ctx, owner)
}

func (s *PostgresStore) ReleaseNeonAutoRaiseLease(ctx context.Context, owner string) error {
	return s.operationHistory().releaseNeonAutoRaiseLease(ctx, owner)
}

func (h *historySQL) releaseNeonAutoRaiseLease(ctx context.Context, owner string) error {
	_, err := h.db.ExecContext(ctx, h.rebind(`UPDATE neon_autoraise_state
		SET lease_owner = '', lease_until = 0
		WHERE id = 1 AND lease_owner = ?`), owner)
	if err != nil {
		return fmt.Errorf("release neon auto-raise lease: %w", err)
	}
	return nil
}
