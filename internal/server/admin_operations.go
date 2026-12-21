package server

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/cache"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/storage"
)

const operationsBillingWindow = 24 * time.Hour
const operationsCompactionAge = 7 * 24 * time.Hour

type adminOperationsResponse struct {
	GeneratedAt string                  `json:"generated_at"`
	Notes       map[string]string       `json:"notes"`
	Runtime     adminOperationsRuntime  `json:"runtime"`
	Cache       adminOperationsCache    `json:"cache"`
	RateLimit   adminOperationsRate     `json:"rate_limit"`
	LoadShed    adminOperationsLoadShed `json:"load_shedding"`
	Metering    adminOperationsMetering `json:"metering"`
	SymPy       adminOperationsSymPy    `json:"sympy"`
	Database    adminOperationsDatabase `json:"database"`
	Budget      adminOperationsBudget   `json:"budget"`
	History     adminOperationsHistory  `json:"history"`
}

type adminOperationsRuntime struct {
	Source       string                 `json:"source"`
	Role         string                 `json:"role"`
	LoadtestMode bool                   `json:"loadtest_mode"`
	JobsEnabled  bool                   `json:"jobs_enabled"`
	Friends      bool                   `json:"friends_enabled"`
	Build        adminOperationsBuild   `json:"build"`
	Process      adminOperationsProcess `json:"process"`
}

type adminOperationsBuild struct {
	Version    string `json:"version"`
	Commit     string `json:"commit"`
	CommitTime string `json:"commit_time"`
	Modified   bool   `json:"modified"`
	GoVersion  string `json:"go_version"`
}

type adminOperationsProcess struct {
	UptimeSeconds       float64 `json:"uptime_seconds"`
	Goroutines          int     `json:"goroutines"`
	HeapAllocBytes      uint64  `json:"heap_alloc_bytes"`
	HeapInuseBytes      uint64  `json:"heap_inuse_bytes"`
	GCCycles            uint32  `json:"gc_cycles"`
	GCPauseSecondsTotal float64 `json:"gc_pause_seconds_total"`
}

type adminOperationsRedisCommand struct {
	Command   string `json:"command"`
	Attempted uint64 `json:"attempted"`
	Succeeded uint64 `json:"succeeded"`
	Errors    uint64 `json:"errors"`
}

type adminOperationsRedisCommands struct {
	Source    string                        `json:"source"`
	Available bool                          `json:"available"`
	Attempted uint64                        `json:"attempted"`
	Succeeded uint64                        `json:"succeeded"`
	Errors    uint64                        `json:"errors"`
	ByCommand []adminOperationsRedisCommand `json:"by_command"`
}

type adminOperationsCache struct {
	Source          string                       `json:"source"`
	Mode            string                       `json:"mode"`
	RedisConfigured bool                         `json:"redis_configured"`
	Hits            uint64                       `json:"hits"`
	Misses          uint64                       `json:"misses"`
	Errors          uint64                       `json:"errors"`
	Scope           string                       `json:"scope"`
	RedisCommands   adminOperationsRedisCommands `json:"redis_commands"`
}

type adminOperationsLimiter struct {
	Name     string `json:"name"`
	Backend  string `json:"backend"`
	Keys     int    `json:"keys"`
	Rejected uint64 `json:"rejected"`
}

type adminOperationsRate struct {
	Source        string                   `json:"source"`
	Mode          string                   `json:"mode"`
	LocalOverride bool                     `json:"local_override"`
	Limiters      []adminOperationsLimiter `json:"limiters"`
}

type adminOperationsLoadShed struct {
	Source                    string  `json:"source"`
	Inflight                  int64   `json:"inflight"`
	Max                       int64   `json:"max"`
	RejectedTotal             uint64  `json:"rejected_total"`
	DBRejectedTotal           uint64  `json:"db_rejected_total"`
	DBQueryCount              int64   `json:"db_query_count"`
	DBQueryErrors             int64   `json:"db_query_errors"`
	DBLatencyAvgMS            float64 `json:"db_latency_avg_ms"`
	DBLatencyP50MS            float64 `json:"db_latency_p50_ms"`
	DBLatencyP95MS            float64 `json:"db_latency_p95_ms"`
	DBLatencyMaxMS            float64 `json:"db_latency_max_ms"`
	DBPoolUtilizationPermille int64   `json:"db_pool_utilization_permille"`
}

type adminOperationsMetering struct {
	Source      string `json:"source"`
	Enabled     bool   `json:"enabled"`
	PendingKeys int    `json:"pending_keys"`
	Dropped     uint64 `json:"dropped"`
	FlushErrors uint64 `json:"flush_errors"`
	LastFlushAt string `json:"last_flush_at"`
}

type adminOperationsSymPy struct {
	Source           string  `json:"source"`
	Mode             string  `json:"mode"`
	CircuitOpen      bool    `json:"circuit_open"`
	PoolSize         int     `json:"pool_size"`
	IdleWorkers      int     `json:"idle_workers"`
	GradedTotal      uint64  `json:"graded_total"`
	UnavailableTotal uint64  `json:"unavailable_total"`
	QueueWaitSeconds float64 `json:"queue_wait_seconds_total"`
	RemoteFailures   int64   `json:"remote_failures"`
}

type adminOperationsDBPool struct {
	OpenConnections     int     `json:"open_connections"`
	InUse               int     `json:"in_use"`
	Idle                int     `json:"idle"`
	MaxOpenConnections  int     `json:"max_open_connections"`
	WaitCount           int64   `json:"wait_count"`
	WaitDurationSeconds float64 `json:"wait_duration_seconds_total"`
	MaxIdleClosed       int64   `json:"max_idle_closed_total"`
	MaxIdleTimeClosed   int64   `json:"max_idle_time_closed_total"`
	MaxLifetimeClosed   int64   `json:"max_lifetime_closed_total"`
}

type adminOperationsDatabase struct {
	Source          string                       `json:"source"`
	Driver          string                       `json:"driver"`
	Pool            adminOperationsDBPoolPair    `json:"pool"`
	Outbox          adminOperationsOutbox        `json:"outbox"`
	Submissions     adminOperationsSubmissions   `json:"submissions"`
	BackgroundJobs  adminOperationsJobs          `json:"background_jobs"`
	Notifications   adminOperationsNotifications `json:"notifications"`
	BillingWebhooks adminOperationsBilling       `json:"billing_webhooks"`
	ProviderImports adminOperationsImports       `json:"provider_imports"`
}

type adminOperationsDBPoolPair struct {
	Primary     *adminOperationsDBPool `json:"primary"`
	ReadReplica *adminOperationsDBPool `json:"read_replica"`
}

type adminOperationsOutbox struct {
	Source    string `json:"source"`
	Available bool   `json:"available"`
	Pending   int64  `json:"pending"`
	Retrying  int64  `json:"retrying"`
	Completed int64  `json:"completed"`
	Error     string `json:"error,omitempty"`
}

type adminOperationsSubmissions struct {
	Source     string `json:"source"`
	Available  bool   `json:"available"`
	Cutoff     string `json:"compaction_cutoff"`
	Candidates int64  `json:"compaction_candidates"`
	Error      string `json:"error,omitempty"`
}

type adminOperationsJobs struct {
	Source    string           `json:"source"`
	Available bool             `json:"available"`
	Counts    map[string]int64 `json:"counts"`
	Error     string           `json:"error,omitempty"`
}

type adminOperationsNotificationStat struct {
	Channel string `json:"channel"`
	Status  string `json:"status"`
	Count   int    `json:"count"`
}

type adminOperationsNotifications struct {
	Source    string                            `json:"source"`
	Available bool                              `json:"available"`
	ByStatus  []adminOperationsNotificationStat `json:"by_channel_status"`
	Error     string                            `json:"error,omitempty"`
}

type adminOperationsBilling struct {
	Source         string           `json:"source"`
	Available      bool             `json:"available"`
	WindowHours    int              `json:"window_hours"`
	RecentOutcomes map[string]int64 `json:"recent_outcomes"`
	LastEventType  string           `json:"last_event_type"`
	LastOutcome    string           `json:"last_outcome"`
	LastReceivedAt string           `json:"last_received_at"`
	LastOccurredAt string           `json:"last_occurred_at"`
	Error          string           `json:"error,omitempty"`
}

type adminOperationsImports struct {
	Source             string `json:"source"`
	Available          bool   `json:"available"`
	UsageSamples       int64  `json:"usage_samples"`
	LastImportedAt     string `json:"last_imported_at"`
	NeonUsageSamples   int64  `json:"neon_usage_samples"`
	NeonLastImportedAt string `json:"neon_last_imported_at"`
	NeonLastPeriodEnd  string `json:"neon_last_period_end"`
	Error              string `json:"error,omitempty"`
}

type adminOperationsBudget struct {
	Source           string  `json:"source"`
	Configured       bool    `json:"configured"`
	MonthlyBudgetUSD float64 `json:"monthly_budget_usd"`
	Note             string  `json:"note"`
}

type operationsDBStatsProvider interface {
	DBStats() sql.DBStats
}

type operationsReadDBStatsProvider interface {
	ReadDBStats() (sql.DBStats, bool)
}

type operationsBackendProvider interface {
	DatabaseBackend() string
}

type operationsNotificationStatsProvider interface {
	NotificationDeliveryStats() ([]storage.NotificationDeliveryStat, error)
}

func operationsDBPoolFromStats(st sql.DBStats) *adminOperationsDBPool {
	return &adminOperationsDBPool{
		OpenConnections:     st.OpenConnections,
		InUse:               st.InUse,
		Idle:                st.Idle,
		MaxOpenConnections:  st.MaxOpenConnections,
		WaitCount:           st.WaitCount,
		WaitDurationSeconds: st.WaitDuration.Seconds(),
		MaxIdleClosed:       st.MaxIdleClosed,
		MaxIdleTimeClosed:   st.MaxIdleTimeClosed,
		MaxLifetimeClosed:   st.MaxLifetimeClosed,
	}
}

func formatOperationsTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func operationsBuildInfo() adminOperationsBuild {
	out := adminOperationsBuild{GoVersion: runtime.Version()}
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return out
	}
	if v := strings.TrimSpace(bi.Main.Version); v != "" && v != "(devel)" {
		out.Version = v
	}
	for _, setting := range bi.Settings {
		switch setting.Key {
		case "vcs.revision":
			out.Commit = strings.TrimSpace(setting.Value)
		case "vcs.time":
			out.CommitTime = strings.TrimSpace(setting.Value)
		case "vcs.modified":
			out.Modified = strings.EqualFold(strings.TrimSpace(setting.Value), "true")
		}
	}
	return out
}

// summarizeOperationsRedisCommands returns client operation counters with a
// fixed sorted category order. It reports client-level operations, not wire
// commands sent by other replicas or provider-billed usage.
func summarizeOperationsRedisCommands(stats cache.RedisStats) adminOperationsRedisCommands {
	out := adminOperationsRedisCommands{
		Source:    "redis_client",
		Available: true,
		Attempted: stats.Attempted,
		Succeeded: stats.Succeeded,
		Errors:    stats.Errors,
		ByCommand: make([]adminOperationsRedisCommand, 0, len(stats.ByCommand)),
	}
	names := make([]string, 0, len(stats.ByCommand))
	for name := range stats.ByCommand {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		row := stats.ByCommand[name]
		out.ByCommand = append(out.ByCommand, adminOperationsRedisCommand{
			Command:   name,
			Attempted: row.Attempted,
			Succeeded: row.Succeeded,
			Errors:    row.Errors,
		})
	}
	return out
}

// GET /api/admin/operations is a read-only operations snapshot built from
// live process counters and small database aggregates. It never writes state,
// never reads provider credentials and never includes learner identity.
func (s *Server) handleAdminOperations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	now := time.Now().UTC()

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	uptime := 0.0
	if !s.startedAt.IsZero() {
		uptime = time.Since(s.startedAt).Seconds()
	}
	role := s.processRole
	if role == "" {
		role = normalizeProcessRole(os.Getenv("MATHUA_ROLE"))
	}

	// Cache statistics are process-local atomics. Redis command counters come
	// from this process's Redis client when one is attached and never send a
	// command just to render this snapshot.
	cacheSection := adminOperationsCache{
		Source: "live_process",
		Mode:   "disabled",
		Scope:  "process_local",
		RedisCommands: adminOperationsRedisCommands{
			Source:    "redis_client",
			ByCommand: []adminOperationsRedisCommand{},
		},
	}
	if s.cache != nil {
		cs := s.cache.Stats()
		cacheSection.Mode = cs.Mode
		cacheSection.RedisConfigured = s.cache.Redis() != nil
		cacheSection.Hits = cs.Hits
		cacheSection.Misses = cs.Misses
		cacheSection.Errors = cs.Errors
		if rc := s.cache.Redis(); rc != nil {
			cacheSection.RedisCommands = summarizeOperationsRedisCommands(rc.Stats())
		}
	}

	limiters := []struct {
		name string
		rl   *rateLimiter
	}{
		{"auth", s.authLimiter},
		{"auth_email", s.authEmailLimiter},
		{"anon_report", s.anonReportLimiter},
		{"csp", s.cspLimiter},
		{"ai", s.aiLimiter},
		{"mcp", s.mcpLimiter},
		{"write", s.writeLimiter},
		{"share", s.shareLimiter},
	}
	limiterRows := make([]adminOperationsLimiter, 0, len(limiters))
	hasLimiter := false
	sharedRateLimit := false
	for _, entry := range limiters {
		if entry.rl == nil {
			continue
		}
		hasLimiter = true
		backend := "memory"
		if entry.rl.redis != nil {
			backend = "redis"
			sharedRateLimit = true
		}
		limiterRows = append(limiterRows, adminOperationsLimiter{
			Name:     entry.name,
			Backend:  backend,
			Keys:     entry.rl.Len(),
			Rejected: entry.rl.Rejected(),
		})
	}
	rateMode := "local_memory"
	if sharedRateLimit {
		rateMode = "shared_redis"
	} else if !hasLimiter {
		rateMode = "disabled"
	}

	inflight, maxInflight, shedTotal := LoadShedStats()
	dbShedTotal := LoadShedDBRejectedStats()
	dbQueryStats := storage.PeekDBQueryStats()
	primaryPoolUtilPermille := int64(0)
	meterStats := s.meter.Stats()
	metering := adminOperationsMetering{
		Source:      "live_process",
		Enabled:     meterStats.Enabled,
		PendingKeys: meterStats.PendingKeys,
		Dropped:     meterStats.Dropped,
		FlushErrors: meterStats.FlushErrors,
	}
	if meterStats.LastFlushUnix > 0 {
		metering.LastFlushAt = time.Unix(meterStats.LastFlushUnix, 0).UTC().Format(time.RFC3339)
	}

	sym := grader.SymPyStats()
	sympy := adminOperationsSymPy{
		Source:           "live_process",
		Mode:             sym.Mode,
		CircuitOpen:      sym.CircuitOpen,
		PoolSize:         sym.PoolSize,
		IdleWorkers:      sym.IdleWorkers,
		GradedTotal:      sym.GradedTotal,
		UnavailableTotal: sym.UnavailableTotal,
		QueueWaitSeconds: float64(sym.QueueWaitNanos) / 1e9,
		RemoteFailures:   sym.RemoteFailures,
	}

	db := adminOperationsDatabase{
		Source: "database",
		Driver: "unknown",
		Outbox: adminOperationsOutbox{Source: "database"},
		Submissions: adminOperationsSubmissions{
			Source: "database",
			Cutoff: formatOperationsTime(now.Add(-operationsCompactionAge)),
		},
		BackgroundJobs: adminOperationsJobs{
			Source: "database",
			Counts: map[string]int64{"queued": 0, "running": 0, "succeeded": 0, "dead": 0},
		},
		Notifications: adminOperationsNotifications{
			Source:   "database",
			ByStatus: []adminOperationsNotificationStat{},
		},
		BillingWebhooks: adminOperationsBilling{
			Source:         "database",
			WindowHours:    int(operationsBillingWindow.Hours()),
			RecentOutcomes: map[string]int64{},
		},
		ProviderImports: adminOperationsImports{Source: "database"},
	}
	if backend, ok := s.repo.(operationsBackendProvider); ok {
		if name := strings.TrimSpace(backend.DatabaseBackend()); name != "" {
			db.Driver = name
		}
	}
	if provider, ok := s.repo.(operationsDBStatsProvider); ok {
		primaryStats := provider.DBStats()
		db.Pool.Primary = operationsDBPoolFromStats(primaryStats)
		if primaryStats.MaxOpenConnections > 0 {
			primaryPoolUtilPermille = int64(primaryStats.InUse) * 1000 / int64(primaryStats.MaxOpenConnections)
		}
	}
	if provider, ok := s.repo.(operationsReadDBStatsProvider); ok {
		if st, hasRead := provider.ReadDBStats(); hasRead {
			db.Pool.ReadReplica = operationsDBPoolFromStats(st)
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if store, ok := s.repo.(operationsNotificationStatsProvider); ok {
		stats, err := store.NotificationDeliveryStats()
		if err != nil {
			db.Notifications.Error = "could not read notification delivery counts"
		} else {
			db.Notifications.Available = true
			rows := make([]adminOperationsNotificationStat, 0, len(stats))
			for _, stat := range stats {
				rows = append(rows, adminOperationsNotificationStat{
					Channel: stat.Channel,
					Status:  stat.Status,
					Count:   stat.Count,
				})
			}
			sort.Slice(rows, func(i, j int) bool {
				if rows[i].Channel != rows[j].Channel {
					return rows[i].Channel < rows[j].Channel
				}
				return rows[i].Status < rows[j].Status
			})
			db.Notifications.ByStatus = rows
		}
	} else {
		db.Notifications.Error = "notification delivery stats are not available in this store"
	}

	if store, ok := s.repo.(storage.OperationsStore); ok {
		if counts, err := store.StudyEffectCounts(ctx); err != nil {
			db.Outbox.Error = "could not read study outbox counts"
		} else {
			db.Outbox.Available = true
			db.Outbox.Pending = counts.Pending
			db.Outbox.Retrying = counts.Retrying
			db.Outbox.Completed = counts.Completed
		}

		if candidates, err := store.StudySubmissionCompactionCandidates(ctx, now.Add(-operationsCompactionAge)); err != nil {
			db.Submissions.Error = "could not count study submission compaction candidates"
		} else {
			db.Submissions.Available = true
			db.Submissions.Candidates = candidates
		}

		if counts, err := store.BackgroundJobCounts(ctx); err != nil {
			db.BackgroundJobs.Error = "could not read background job counts"
		} else {
			db.BackgroundJobs.Available = true
			db.BackgroundJobs.Counts = map[string]int64{
				"queued":    counts.Queued,
				"running":   counts.Running,
				"succeeded": counts.Succeeded,
				"dead":      counts.Dead,
			}
		}

		if billing, err := store.BillingWebhookStats(ctx, now.Add(-operationsBillingWindow)); err != nil {
			db.BillingWebhooks.Error = "could not read billing webhook outcomes"
		} else {
			db.BillingWebhooks.Available = true
			if billing.RecentOutcomes != nil {
				db.BillingWebhooks.RecentOutcomes = billing.RecentOutcomes
			}
			db.BillingWebhooks.LastEventType = billing.LastEventType
			db.BillingWebhooks.LastOutcome = billing.LastOutcome
			db.BillingWebhooks.LastReceivedAt = formatOperationsTime(billing.LastReceivedAt)
			db.BillingWebhooks.LastOccurredAt = formatOperationsTime(billing.LastOccurredAt)
		}

		if imports, err := store.InfraImportSummary(ctx); err != nil {
			db.ProviderImports.Error = "could not read provider usage imports"
		} else {
			db.ProviderImports.Available = true
			db.ProviderImports.UsageSamples = imports.UsageSamples
			db.ProviderImports.LastImportedAt = formatOperationsTime(imports.LastImportedAt)
			db.ProviderImports.NeonUsageSamples = imports.NeonUsageSamples
			db.ProviderImports.NeonLastImportedAt = formatOperationsTime(imports.NeonLastImportedAt)
			db.ProviderImports.NeonLastPeriodEnd = imports.NeonLastPeriodEnd
		}
	} else {
		db.Outbox.Error = "operations aggregates are not available in this store"
		db.Submissions.Error = "operations aggregates are not available in this store"
		db.BackgroundJobs.Error = "operations aggregates are not available in this store"
		db.BillingWebhooks.Error = "operations aggregates are not available in this store"
		db.ProviderImports.Error = "operations aggregates are not available in this store"
	}

	budget := envFloat64("MATHUA_MONTHLY_BUDGET_USD", 0)
	budgetSection := adminOperationsBudget{
		Source:           "configuration",
		Configured:       budget > 0,
		MonthlyBudgetUSD: budget,
		Note:             "Set MATHUA_MONTHLY_BUDGET_USD to enable the budget-exceeded alert on the Infrastructure costs page.",
	}
	if !budgetSection.Configured {
		budgetSection.Note = "MATHUA_MONTHLY_BUDGET_USD is not configured, so the budget-exceeded alert is inactive."
	}

	response := adminOperationsResponse{
		GeneratedAt: now.Format(time.RFC3339),
		Notes: map[string]string{
			"redis_command_counters": "Redis command counters are client-level operations by fixed command category from this process's Redis client. They exclude other replicas and are not provider-billed totals.",
		},
		Runtime: adminOperationsRuntime{
			Source:       "live_process",
			Role:         role,
			LoadtestMode: s.loadtestMode,
			JobsEnabled:  s.jobsEnabled && s.jobQueue != nil,
			Friends:      s.friendsEnabled,
			Build:        operationsBuildInfo(),
			Process: adminOperationsProcess{
				UptimeSeconds:       uptime,
				Goroutines:          runtime.NumGoroutine(),
				HeapAllocBytes:      ms.HeapAlloc,
				HeapInuseBytes:      ms.HeapInuse,
				GCCycles:            ms.NumGC,
				GCPauseSecondsTotal: float64(ms.PauseTotalNs) / 1e9,
			},
		},
		Cache: cacheSection,
		RateLimit: adminOperationsRate{
			Source:        "live_process",
			Mode:          rateMode,
			LocalOverride: s.loadtestMode || os.Getenv("MATHUA_LOCAL_RATE_LIMIT") == "1",
			Limiters:      limiterRows,
		},
		LoadShed: adminOperationsLoadShed{
			Source:                    "live_process",
			Inflight:                  inflight,
			Max:                       maxInflight,
			RejectedTotal:             shedTotal,
			DBRejectedTotal:           dbShedTotal,
			DBQueryCount:              dbQueryStats.Count,
			DBQueryErrors:             dbQueryStats.ErrorCount,
			DBLatencyAvgMS:            dbQueryStats.AvgMS,
			DBLatencyP50MS:            dbQueryStats.P50MS,
			DBLatencyP95MS:            dbQueryStats.P95MS,
			DBLatencyMaxMS:            dbQueryStats.MaxMS,
			DBPoolUtilizationPermille: primaryPoolUtilPermille,
		},
		Metering: metering,
		SymPy:    sympy,
		Database: db,
		Budget:   budgetSection,
		History:  s.operationsHistory(ctx, now),
	}
	writeJSON(w, response)
}
