package server

import (
	"context"
	"fmt"
	"math"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	operationsHistoryRetention = 24 * time.Hour
	infraHistoryRetention      = 7 * 24 * time.Hour
)

type operationProcessCounters struct {
	CacheHits          uint64
	CacheMisses        uint64
	CacheErrors        uint64
	RateLimitRejected  uint64
	LoadShedRejected   uint64
	DBLoadShedRejected uint64
	SymPyGraded        uint64
	SymPyUnavailable   uint64
}

type adminOperationsHistory struct {
	StartAt  string                        `json:"start_at"`
	EndAt    string                        `json:"end_at"`
	OneHour  []adminOperationsHistoryPoint `json:"one_hour"`
	SixHours []adminOperationsHistoryPoint `json:"six_hours"`
	Day      []adminOperationsHistoryPoint `json:"day"`
}

type adminOperationsHistoryPoint struct {
	T                         string  `json:"t"`
	Replicas                  int64   `json:"replicas"`
	Goroutines                int64   `json:"goroutines"`
	HeapAllocBytes            int64   `json:"heap_alloc_bytes"`
	HeapInuseBytes            int64   `json:"heap_inuse_bytes"`
	CacheHits                 int64   `json:"cache_hits"`
	CacheMisses               int64   `json:"cache_misses"`
	CacheErrors               int64   `json:"cache_errors"`
	CacheHitPermille          int64   `json:"cache_hit_permille"`
	RateLimitRejected         int64   `json:"rate_limit_rejected"`
	LoadShedRejected          int64   `json:"load_shed_rejected"`
	DBLoadShedRejected        int64   `json:"db_load_shed_rejected"`
	DBQueryCount              int64   `json:"db_query_count"`
	DBLatencyP50MS            float64 `json:"db_latency_p50_ms"`
	DBLatencyP95MS            float64 `json:"db_latency_p95_ms"`
	DBLatencyMaxMS            float64 `json:"db_latency_max_ms"`
	DBPoolUtilizationPermille int64   `json:"db_pool_utilization_permille"`
	SymPyGraded               int64   `json:"sympy_graded"`
	SymPyUnavailable          int64   `json:"sympy_unavailable"`
	DBOpen                    int64   `json:"db_open"`
	DBInUse                   int64   `json:"db_in_use"`
	DBIdle                    int64   `json:"db_idle"`
	DBMaxOpen                 int64   `json:"db_max_open"`
	DBWaitCount               int64   `json:"db_wait_count"`
	OutboxPending             int64   `json:"outbox_pending"`
	OutboxRetrying            int64   `json:"outbox_retrying"`
	OutboxCompleted           int64   `json:"outbox_completed"`
	JobsQueued                int64   `json:"jobs_queued"`
	JobsRunning               int64   `json:"jobs_running"`
	JobsSucceeded             int64   `json:"jobs_succeeded"`
	JobsDead                  int64   `json:"jobs_dead"`
}

type adminInfrastructureHistory struct {
	Day  []adminInfrastructureHistoryPoint `json:"day"`
	Week []adminInfrastructureHistoryPoint `json:"week"`
}

type adminInfrastructureHistoryPoint struct {
	T                 string `json:"t"`
	FlyConfigured     bool   `json:"fly_configured"`
	FlyAvailable      bool   `json:"fly_available"`
	FlyTotal          int64  `json:"fly_total"`
	FlyStarted        int64  `json:"fly_started"`
	FlyStopped        int64  `json:"fly_stopped"`
	FlyOther          int64  `json:"fly_other"`
	FlyWebStarted     int64  `json:"fly_web_started"`
	FlyWorkerStarted  int64  `json:"fly_worker_started"`
	FlySympyStarted   int64  `json:"fly_sympy_started"`
	NeonConfigured    bool   `json:"neon_configured"`
	NeonAvailable     bool   `json:"neon_available"`
	NeonTotal         int64  `json:"neon_total"`
	NeonActive        int64  `json:"neon_active"`
	NeonSuspended     int64  `json:"neon_suspended"`
	NeonOther         int64  `json:"neon_other"`
	UpstashConfigured bool   `json:"upstash_configured"`
	UpstashAvailable  bool   `json:"upstash_available"`
	UpstashActive     bool   `json:"upstash_active"`
}

func emptyOperationsHistory(now time.Time) adminOperationsHistory {
	return adminOperationsHistory{
		StartAt:  now.Add(-operationsHistoryRetention).UTC().Format(time.RFC3339),
		EndAt:    now.UTC().Format(time.RFC3339),
		OneHour:  []adminOperationsHistoryPoint{},
		SixHours: []adminOperationsHistoryPoint{},
		Day:      []adminOperationsHistoryPoint{},
	}
}

func emptyInfrastructureHistory() adminInfrastructureHistory {
	return adminInfrastructureHistory{Day: []adminInfrastructureHistoryPoint{}, Week: []adminInfrastructureHistoryPoint{}}
}

func saturatingInt64(value uint64) int64 {
	if value > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(value)
}

func histogramDelta(current, previous uint64) uint64 {
	if current < previous {
		return 0
	}
	return current - previous
}

func (s *Server) replicaID() string {
	if s.opsHistoryReplica != "" {
		return s.opsHistoryReplica
	}
	host, _ := os.Hostname()
	if host == "" {
		host = "mathua"
	}
	s.opsHistoryReplica = fmt.Sprintf("%s:%s:%d", host, s.processRole, os.Getpid())
	if len(s.opsHistoryReplica) > 160 {
		s.opsHistoryReplica = s.opsHistoryReplica[:160]
	}
	return s.opsHistoryReplica
}

func (s *Server) operationProcessCounters() operationProcessCounters {
	var out operationProcessCounters
	if s.cache != nil {
		stats := s.cache.Stats()
		out.CacheHits = stats.Hits
		out.CacheMisses = stats.Misses
		out.CacheErrors = stats.Errors
	}
	for _, limiter := range []*rateLimiter{
		s.authLimiter, s.authEmailLimiter, s.anonReportLimiter, s.cspLimiter,
		s.aiLimiter, s.mcpLimiter, s.writeLimiter, s.shareLimiter,
	} {
		if limiter != nil {
			out.RateLimitRejected += limiter.Rejected()
		}
	}
	_, _, out.LoadShedRejected = LoadShedStats()
	out.DBLoadShedRejected = LoadShedDBRejectedStats()
	sym := grader.SymPyStats()
	out.SymPyGraded = sym.GradedTotal
	out.SymPyUnavailable = sym.UnavailableTotal
	return out
}

// SampleOperationsProcess stores one process-local sample. It is intended to
// run once per minute on each web replica. The first sample in a process
// records gauges with zero deltas so a restart cannot create a spike.
func (s *Server) SampleOperationsProcess(ctx context.Context) error {
	store, ok := s.repo.(storage.OperationsHistoryStore)
	if !ok {
		return nil
	}
	now := time.Now().UTC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	current := s.operationProcessCounters()
	dbStats := storage.SnapshotDBQueryStats()
	poolUtilPermille := int64(0)
	if provider, ok := s.repo.(operationsDBStatsProvider); ok {
		st := provider.DBStats()
		if st.MaxOpenConnections > 0 {
			poolUtilPermille = int64(st.InUse) * 1000 / int64(st.MaxOpenConnections)
		}
	}

	s.opsHistoryMu.Lock()
	previous := s.opsHistoryPrev
	hasPrevious := s.opsHistoryPrevSet
	s.opsHistoryPrev = current
	s.opsHistoryPrevSet = true
	s.opsHistoryMu.Unlock()

	var hits, misses, errors, rejected, shed, dbShed, graded, unavailable uint64
	if hasPrevious {
		hits = histogramDelta(current.CacheHits, previous.CacheHits)
		misses = histogramDelta(current.CacheMisses, previous.CacheMisses)
		errors = histogramDelta(current.CacheErrors, previous.CacheErrors)
		rejected = histogramDelta(current.RateLimitRejected, previous.RateLimitRejected)
		shed = histogramDelta(current.LoadShedRejected, previous.LoadShedRejected)
		dbShed = histogramDelta(current.DBLoadShedRejected, previous.DBLoadShedRejected)
		graded = histogramDelta(current.SymPyGraded, previous.SymPyGraded)
		unavailable = histogramDelta(current.SymPyUnavailable, previous.SymPyUnavailable)
	}
	hitPermille := int64(0)
	if total := hits + misses; total > 0 {
		hitPermille = int64(hits * 1000 / total)
	}

	if err := store.InsertOperationProcessSample(ctx, storage.OperationProcessSample{
		SampledAt:                 now,
		ReplicaID:                 s.replicaID(),
		Role:                      normalizeProcessRole(s.processRole),
		Goroutines:                int64(runtime.NumGoroutine()),
		HeapAllocBytes:            saturatingInt64(ms.HeapAlloc),
		HeapInuseBytes:            saturatingInt64(ms.HeapInuse),
		CacheHits:                 saturatingInt64(hits),
		CacheMisses:               saturatingInt64(misses),
		CacheErrors:               saturatingInt64(errors),
		CacheHitPermille:          hitPermille,
		RateLimitRejected:         saturatingInt64(rejected),
		LoadShedRejected:          saturatingInt64(shed),
		DBLoadShedRejected:        saturatingInt64(dbShed),
		DBQueryCount:              dbStats.Count,
		DBLatencyP50MS:            dbStats.P50MS,
		DBLatencyP95MS:            dbStats.P95MS,
		DBLatencyMaxMS:            dbStats.MaxMS,
		DBPoolUtilizationPermille: poolUtilPermille,
		SymPyGraded:               saturatingInt64(graded),
		SymPyUnavailable:          saturatingInt64(unavailable),
	}); err != nil {
		return err
	}
	return store.PruneOperationsHistory(ctx, now.Add(-operationsHistoryRetention))
}

// SampleOperationsDatabase stores the cluster-level database and backlog
// warehouse counts from one worker process.
func (s *Server) SampleOperationsDatabase(ctx context.Context) error {
	store, ok := s.repo.(storage.OperationsHistoryStore)
	if !ok {
		return nil
	}
	now := time.Now().UTC()
	sample := storage.OperationDatabaseSample{SampledAt: now}
	if provider, ok := s.repo.(operationsDBStatsProvider); ok {
		stats := provider.DBStats()
		sample.DBOpen = int64(stats.OpenConnections)
		sample.DBInUse = int64(stats.InUse)
		sample.DBIdle = int64(stats.Idle)
		sample.DBMaxOpen = int64(stats.MaxOpenConnections)
		sample.DBWaitCount = stats.WaitCount
	}
	if operations, ok := s.repo.(storage.OperationsStore); ok {
		if counts, err := operations.StudyEffectCounts(ctx); err == nil {
			sample.OutboxPending = counts.Pending
			sample.OutboxRetrying = counts.Retrying
			sample.OutboxCompleted = counts.Completed
		}
		if jobs, err := operations.BackgroundJobCounts(ctx); err == nil {
			sample.JobsQueued = jobs.Queued
			sample.JobsRunning = jobs.Running
			sample.JobsSucceeded = jobs.Succeeded
			sample.JobsDead = jobs.Dead
		}
	}
	if err := store.InsertOperationDatabaseSample(ctx, sample); err != nil {
		return err
	}
	return store.PruneOperationsHistory(ctx, now.Add(-operationsHistoryRetention))
}

// SampleLiveInfrastructure stores aggregate read-only provider inventory
// counts. It never stores provider credentials, IDs or raw payloads.
func (s *Server) SampleLiveInfrastructure(ctx context.Context) error {
	store, ok := s.repo.(storage.OperationsHistoryStore)
	if !ok {
		return nil
	}
	deps := s.liveInfrastructureDeps()
	callCtx, cancel := context.WithTimeout(ctx, deps.overallTimeout)
	defer cancel()
	providers := fetchLiveInfrastructureProviders(callCtx, loadLiveInfrastructureConfig(), deps)
	now := time.Now().UTC()
	sample := storage.InfraInventorySample{
		SampledAt:         now,
		FlyConfigured:     providers.Fly.Configured,
		FlyAvailable:      providers.Fly.Available,
		FlyTotal:          int64(providers.Fly.AppsSummary.Total),
		FlyStarted:        int64(providers.Fly.AppsSummary.Started),
		FlyStopped:        int64(providers.Fly.AppsSummary.Stopped),
		FlyOther:          int64(providers.Fly.AppsSummary.Other),
		NeonConfigured:    providers.Neon.Configured,
		NeonAvailable:     providers.Neon.Available,
		NeonTotal:         int64(providers.Neon.Summary.Total),
		NeonActive:        int64(providers.Neon.Summary.Active),
		NeonSuspended:     int64(providers.Neon.Summary.Suspended),
		NeonOther:         int64(providers.Neon.Summary.Other),
		UpstashConfigured: providers.Upstash.Configured,
		UpstashAvailable:  providers.Upstash.Available,
		UpstashActive:     providers.Upstash.Database != nil && strings.EqualFold(providers.Upstash.Database.State, "active"),
	}
	for _, role := range providers.Fly.AppsSummary.ByRole {
		switch role.Role {
		case "web":
			sample.FlyWebStarted = int64(role.Started)
		case "worker":
			sample.FlyWorkerStarted = int64(role.Started)
		case "sympy":
			sample.FlySympyStarted = int64(role.Started)
		}
	}
	if err := store.InsertInfraInventorySample(ctx, sample); err != nil {
		return err
	}
	return store.PruneInfraInventoryHistory(ctx, now.Add(-infraHistoryRetention))
}

type operationsHistoryAccumulator struct {
	lastProcess map[string]storage.OperationProcessSample
	process     operationHistoryProcessTotals
	db          *storage.OperationDatabaseSample
}

type operationHistoryProcessTotals struct {
	cacheHits, cacheMisses, cacheErrors int64
	rateRejected, shedRejected          int64
	dbShedRejected                      int64
	dbQueryCount                        int64
	dbP50Weighted, dbP95Weighted        float64
	dbLatencyMaxMS                      float64
	dbPoolUtilizationPermille           int64
	sympyGraded, sympyUnavailable       int64
}

func bucketStarts(now time.Time, window, step time.Duration) []time.Time {
	end := now.UTC().Truncate(step)
	start := end.Add(-window).Add(step)
	out := make([]time.Time, 0, int(window/step))
	for t := start; !t.After(end); t = t.Add(step) {
		out = append(out, t)
	}
	return out
}

func aggregateOperationsHistory(
	process []storage.OperationProcessSample,
	database []storage.OperationDatabaseSample,
	now time.Time,
	window, step time.Duration,
) []adminOperationsHistoryPoint {
	start := now.UTC().Truncate(step).Add(-window).Add(step)
	slots := bucketStarts(now, window, step)
	acc := make([]operationsHistoryAccumulator, len(slots))
	for i := range acc {
		acc[i].lastProcess = make(map[string]storage.OperationProcessSample)
	}
	for _, sample := range process {
		if sample.SampledAt.Before(start) || sample.SampledAt.After(now) {
			continue
		}
		idx := int(sample.SampledAt.UTC().Sub(start) / step)
		if idx < 0 || idx >= len(acc) {
			continue
		}
		slot := &acc[idx]
		slot.lastProcess[sample.ReplicaID] = sample
		slot.process.cacheHits += sample.CacheHits
		slot.process.cacheMisses += sample.CacheMisses
		slot.process.cacheErrors += sample.CacheErrors
		slot.process.rateRejected += sample.RateLimitRejected
		slot.process.shedRejected += sample.LoadShedRejected
		slot.process.dbShedRejected += sample.DBLoadShedRejected
		slot.process.dbQueryCount += sample.DBQueryCount
		slot.process.dbP50Weighted += sample.DBLatencyP50MS * float64(sample.DBQueryCount)
		slot.process.dbP95Weighted += sample.DBLatencyP95MS * float64(sample.DBQueryCount)
		if sample.DBLatencyMaxMS > slot.process.dbLatencyMaxMS {
			slot.process.dbLatencyMaxMS = sample.DBLatencyMaxMS
		}
		if sample.DBPoolUtilizationPermille > slot.process.dbPoolUtilizationPermille {
			slot.process.dbPoolUtilizationPermille = sample.DBPoolUtilizationPermille
		}
		slot.process.sympyGraded += sample.SymPyGraded
		slot.process.sympyUnavailable += sample.SymPyUnavailable
	}
	for _, sample := range database {
		if sample.SampledAt.Before(start) || sample.SampledAt.After(now) {
			continue
		}
		idx := int(sample.SampledAt.UTC().Sub(start) / step)
		if idx < 0 || idx >= len(acc) {
			continue
		}
		copy := sample
		acc[idx].db = &copy
	}
	out := make([]adminOperationsHistoryPoint, 0, len(slots))
	for i, slot := range acc {
		point := adminOperationsHistoryPoint{
			T:                         slots[i].UTC().Format(time.RFC3339),
			CacheHits:                 slot.process.cacheHits,
			CacheMisses:               slot.process.cacheMisses,
			CacheErrors:               slot.process.cacheErrors,
			RateLimitRejected:         slot.process.rateRejected,
			LoadShedRejected:          slot.process.shedRejected,
			DBLoadShedRejected:        slot.process.dbShedRejected,
			DBQueryCount:              slot.process.dbQueryCount,
			DBLatencyMaxMS:            slot.process.dbLatencyMaxMS,
			DBPoolUtilizationPermille: slot.process.dbPoolUtilizationPermille,
			SymPyGraded:               slot.process.sympyGraded,
			SymPyUnavailable:          slot.process.sympyUnavailable,
		}
		if slot.process.dbQueryCount > 0 {
			point.DBLatencyP50MS = slot.process.dbP50Weighted / float64(slot.process.dbQueryCount)
			point.DBLatencyP95MS = slot.process.dbP95Weighted / float64(slot.process.dbQueryCount)
		}
		replicaIDs := make([]string, 0, len(slot.lastProcess))
		for id := range slot.lastProcess {
			replicaIDs = append(replicaIDs, id)
		}
		sort.Strings(replicaIDs)
		point.Replicas = int64(len(replicaIDs))
		var totalHits, totalMisses int64
		for _, id := range replicaIDs {
			sample := slot.lastProcess[id]
			point.Goroutines += sample.Goroutines
			point.HeapAllocBytes += sample.HeapAllocBytes
			point.HeapInuseBytes += sample.HeapInuseBytes
			totalHits += sample.CacheHits
			totalMisses += sample.CacheMisses
		}
		if totalHits+totalMisses > 0 {
			point.CacheHitPermille = totalHits * 1000 / (totalHits + totalMisses)
		}
		if slot.db != nil {
			point.DBOpen = slot.db.DBOpen
			point.DBInUse = slot.db.DBInUse
			point.DBIdle = slot.db.DBIdle
			point.DBMaxOpen = slot.db.DBMaxOpen
			point.DBWaitCount = slot.db.DBWaitCount
			point.OutboxPending = slot.db.OutboxPending
			point.OutboxRetrying = slot.db.OutboxRetrying
			point.OutboxCompleted = slot.db.OutboxCompleted
			point.JobsQueued = slot.db.JobsQueued
			point.JobsRunning = slot.db.JobsRunning
			point.JobsSucceeded = slot.db.JobsSucceeded
			point.JobsDead = slot.db.JobsDead
		}
		out = append(out, point)
	}
	return out
}

func (s *Server) operationsHistory(ctx context.Context, now time.Time) adminOperationsHistory {
	history := emptyOperationsHistory(now)
	store, ok := s.repo.(storage.OperationsHistoryStore)
	if !ok {
		return history
	}
	process, err := store.OperationProcessSamples(ctx, now.Add(-operationsHistoryRetention))
	if err != nil {
		return history
	}
	database, err := store.OperationDatabaseSamples(ctx, now.Add(-operationsHistoryRetention))
	if err != nil {
		return history
	}
	history.OneHour = aggregateOperationsHistory(process, database, now, time.Hour, time.Minute)
	history.SixHours = aggregateOperationsHistory(process, database, now, 6*time.Hour, 5*time.Minute)
	history.Day = aggregateOperationsHistory(process, database, now, 24*time.Hour, 15*time.Minute)
	return history
}

func aggregateInfraHistory(samples []storage.InfraInventorySample, now time.Time, window, step time.Duration) []adminInfrastructureHistoryPoint {
	start := now.UTC().Truncate(step).Add(-window).Add(step)
	slots := bucketStarts(now, window, step)
	out := make([]adminInfrastructureHistoryPoint, len(slots))
	for i := range out {
		out[i] = adminInfrastructureHistoryPoint{T: slots[i].UTC().Format(time.RFC3339)}
	}
	for _, sample := range samples {
		if sample.SampledAt.Before(start) || sample.SampledAt.After(now) {
			continue
		}
		idx := int(sample.SampledAt.UTC().Sub(start) / step)
		if idx < 0 || idx >= len(out) {
			continue
		}
		out[idx] = adminInfrastructureHistoryPoint{
			T:                 slots[idx].UTC().Format(time.RFC3339),
			FlyConfigured:     sample.FlyConfigured,
			FlyAvailable:      sample.FlyAvailable,
			FlyTotal:          sample.FlyTotal,
			FlyStarted:        sample.FlyStarted,
			FlyStopped:        sample.FlyStopped,
			FlyOther:          sample.FlyOther,
			FlyWebStarted:     sample.FlyWebStarted,
			FlyWorkerStarted:  sample.FlyWorkerStarted,
			FlySympyStarted:   sample.FlySympyStarted,
			NeonConfigured:    sample.NeonConfigured,
			NeonAvailable:     sample.NeonAvailable,
			NeonTotal:         sample.NeonTotal,
			NeonActive:        sample.NeonActive,
			NeonSuspended:     sample.NeonSuspended,
			NeonOther:         sample.NeonOther,
			UpstashConfigured: sample.UpstashConfigured,
			UpstashAvailable:  sample.UpstashAvailable,
			UpstashActive:     sample.UpstashActive,
		}
	}
	return out
}

func (s *Server) liveInfrastructureHistory(ctx context.Context, now time.Time) adminInfrastructureHistory {
	history := emptyInfrastructureHistory()
	store, ok := s.repo.(storage.OperationsHistoryStore)
	if !ok {
		return history
	}
	samples, err := store.InfraInventorySamples(ctx, now.Add(-infraHistoryRetention))
	if err != nil {
		return history
	}
	history.Day = aggregateInfraHistory(samples, now, 24*time.Hour, time.Hour)
	history.Week = aggregateInfraHistory(samples, now, 7*24*time.Hour, 6*time.Hour)
	return history
}
