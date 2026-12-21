package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

const neonAutoRaiseDefaultBaseURL = "https://console.neon.tech/api/v2"

// neonAutoRaiseDefaultDBLatencyThresholdMS is the starting p95 threshold for
// database-backed learning requests. Ordinary indexed queries sit well below
// it, so it only contributes to a raise while requests are already slowed by
// database pressure. Operators can override it with the environment variable
// after inspecting the p95 latency reported by the observability endpoint.
const neonAutoRaiseDefaultDBLatencyThresholdMS = 100

// NeonAutoRaiseConfig controls a guarded temporary Neon range raise. The
// endpoint's default range stays at the configured normal values unless
// sustained database-capacity pressure is observed.
type NeonAutoRaiseConfig struct {
	Enabled              bool
	APIKey               string
	ProjectID            string
	EndpointID           string
	BaseURL              string
	DefaultMinCU         float64
	DefaultMaxCU         float64
	RaisedMinCU          float64
	RaisedMaxCU          float64
	PollInterval         time.Duration
	Lookback             time.Duration
	RejectionThreshold   int64
	DBLatencyThresholdMS float64
	MaxRaisedDuration    time.Duration
	MinRaisedDuration    time.Duration
	QuietPeriod          time.Duration
	Cooldown             time.Duration
	MonthlyBudget        time.Duration
	LeaseDuration        time.Duration
}

func envDurationDefault(name string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func loadNeonAutoRaiseConfig() NeonAutoRaiseConfig {
	apiKey := strings.TrimSpace(os.Getenv("MATHUA_NEON_AUTORAISE_API_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("MATHUA_LIVE_NEON_API_KEY"))
	}
	projectID := strings.TrimSpace(os.Getenv("MATHUA_NEON_AUTORAISE_PROJECT_ID"))
	if projectID == "" {
		projectID = strings.TrimSpace(os.Getenv("MATHUA_LIVE_NEON_PROJECT_ID"))
	}
	baseURL := strings.TrimSpace(os.Getenv("MATHUA_NEON_AUTORAISE_BASE_URL"))
	if baseURL == "" {
		baseURL = neonAutoRaiseDefaultBaseURL
	}
	return NeonAutoRaiseConfig{
		Enabled:              envBool("MATHUA_NEON_AUTORAISE_ENABLED"),
		APIKey:               apiKey,
		ProjectID:            projectID,
		EndpointID:           strings.TrimSpace(os.Getenv("MATHUA_NEON_AUTORAISE_ENDPOINT_ID")),
		BaseURL:              baseURL,
		DefaultMinCU:         envFloat64("MATHUA_NEON_AUTORAISE_DEFAULT_MIN_CU", 0.25),
		DefaultMaxCU:         envFloat64("MATHUA_NEON_AUTORAISE_DEFAULT_MAX_CU", 8),
		RaisedMinCU:          envFloat64("MATHUA_NEON_AUTORAISE_MIN_CU", 8),
		RaisedMaxCU:          envFloat64("MATHUA_NEON_AUTORAISE_MAX_CU", 16),
		PollInterval:         envDurationDefault("MATHUA_NEON_AUTORAISE_POLL_INTERVAL", time.Minute),
		Lookback:             envDurationDefault("MATHUA_NEON_AUTORAISE_LOOKBACK", 2*time.Minute),
		RejectionThreshold:   int64(envIntDefault("MATHUA_NEON_AUTORAISE_REJECTION_THRESHOLD", 25)),
		DBLatencyThresholdMS: envFloat64("MATHUA_NEON_AUTORAISE_DB_LATENCY_THRESHOLD_MS", neonAutoRaiseDefaultDBLatencyThresholdMS),
		MaxRaisedDuration:    envDurationDefault("MATHUA_NEON_AUTORAISE_MAX_DURATION", 20*time.Minute),
		MinRaisedDuration:    envDurationDefault("MATHUA_NEON_AUTORAISE_MIN_DURATION", 2*time.Minute),
		QuietPeriod:          envDurationDefault("MATHUA_NEON_AUTORAISE_QUIET_PERIOD", 5*time.Minute),
		Cooldown:             envDurationDefault("MATHUA_NEON_AUTORAISE_COOLDOWN", 10*time.Minute),
		MonthlyBudget:        envDurationDefault("MATHUA_NEON_AUTORAISE_MONTHLY_BUDGET", time.Hour),
		LeaseDuration:        envDurationDefault("MATHUA_NEON_AUTORAISE_LEASE_DURATION", 2*time.Minute),
	}
}

func (c NeonAutoRaiseConfig) valid() bool {
	return c.APIKey != "" && c.ProjectID != "" && c.EndpointID != "" && c.BaseURL != "" &&
		c.DefaultMinCU > 0 && c.DefaultMaxCU >= c.DefaultMinCU &&
		c.RaisedMinCU >= c.DefaultMinCU && c.RaisedMaxCU >= c.RaisedMinCU &&
		c.PollInterval > 0 && c.Lookback > 0 && c.RejectionThreshold > 0 &&
		c.DBLatencyThresholdMS > 0 &&
		c.MaxRaisedDuration > 0 && c.MinRaisedDuration > 0 &&
		c.QuietPeriod > 0 && c.Cooldown > 0 && c.MonthlyBudget > 0
}

func (c NeonAutoRaiseConfig) effectiveLeaseDuration() time.Duration {
	if c.LeaseDuration > 0 {
		return c.LeaseDuration
	}
	if c.PollInterval > 0 {
		if d := 2 * c.PollInterval; d > 0 {
			return d
		}
	}
	return 2 * time.Minute
}

var neonAutoRaiseOwnerSeq atomic.Uint64

func newNeonAutoRaiseOwner() string {
	host, _ := os.Hostname()
	if host == "" {
		host = "mathua"
	}
	return fmt.Sprintf("%s:%d:%d:%d", host, os.Getpid(), time.Now().UnixNano(), neonAutoRaiseOwnerSeq.Add(1))
}

type NeonAutoRaiseController struct {
	repo    storage.Repository
	cfg     NeonAutoRaiseConfig
	client  *http.Client
	now     func() time.Time
	owner   string
	cycleMu sync.Mutex

	ownerOnce sync.Once
	stateMu   sync.Mutex
	lastState *storage.NeonAutoRaiseState
}

func NewNeonAutoRaiseController(s *Server) *NeonAutoRaiseController {
	return &NeonAutoRaiseController{
		repo:   s.repo,
		cfg:    loadNeonAutoRaiseConfig(),
		client: &http.Client{Timeout: 10 * time.Second},
		now:    time.Now,
	}
}

func (c *NeonAutoRaiseController) Configured() bool {
	if c == nil || !c.cfg.valid() {
		return false
	}
	_, stateOK := c.repo.(storage.NeonAutoRaiseStore)
	_, historyOK := c.repo.(storage.OperationsHistoryStore)
	return stateOK && historyOK
}

func (c *NeonAutoRaiseController) Enabled() bool {
	return c.Configured() && c.cfg.Enabled
}

func (c *NeonAutoRaiseController) ownerID() string {
	if c.owner != "" {
		return c.owner
	}
	c.ownerOnce.Do(func() {
		if c.owner == "" {
			c.owner = newNeonAutoRaiseOwner()
		}
	})
	return c.owner
}

func (c *NeonAutoRaiseController) rememberState(state storage.NeonAutoRaiseState) {
	c.stateMu.Lock()
	copy := state
	c.lastState = &copy
	c.stateMu.Unlock()
}

func (c *NeonAutoRaiseController) cachedState() (storage.NeonAutoRaiseState, bool) {
	c.stateMu.Lock()
	defer c.stateMu.Unlock()
	if c.lastState == nil {
		return storage.NeonAutoRaiseState{}, false
	}
	return *c.lastState, true
}

func (c *NeonAutoRaiseController) Run(ctx context.Context) {
	if !c.Configured() {
		return
	}
	run := func() {
		if err := c.RunOnce(ctx); err != nil && ctx.Err() == nil {
			log.Printf("neon auto-raise: event=cycle_error error=%q", safeNeonError(err))
		}
	}
	run()
	ticker := time.NewTicker(c.cfg.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

func safeNeonError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, storage.ErrNeonAutoRaiseLeaseLost) {
		return "controller lease lost"
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "neon endpoint"):
		return msg
	case strings.Contains(msg, "lease"):
		return "controller lease unavailable"
	case strings.Contains(msg, "pressure"):
		return "pressure history unavailable"
	case strings.Contains(msg, "state"):
		return "controller state unavailable"
	default:
		return "controller operation failed"
	}
}

func logNeonAutoRaise(event string, fields ...string) {
	parts := []string{"neon auto-raise:", "event=" + event}
	parts = append(parts, fields...)
	log.Print(strings.Join(parts, " "))
}

type neonEndpointUpdateRequest struct {
	Endpoint struct {
		AutoscalingLimitMinCU float64 `json:"autoscaling_limit_min_cu"`
		AutoscalingLimitMaxCU float64 `json:"autoscaling_limit_max_cu"`
	} `json:"endpoint"`
}

type neonEndpointInfo struct {
	MinCU float64
	MaxCU float64
	State string
}

type neonEndpointEnvelope struct {
	Endpoint struct {
		AutoscalingLimitMinCU float64 `json:"autoscaling_limit_min_cu"`
		AutoscalingLimitMaxCU float64 `json:"autoscaling_limit_max_cu"`
		CurrentState          string  `json:"current_state"`
	} `json:"endpoint"`
}

func (c *NeonAutoRaiseController) endpointURL() string {
	return strings.TrimRight(c.cfg.BaseURL, "/") +
		"/projects/" + url.PathEscape(c.cfg.ProjectID) +
		"/endpoints/" + url.PathEscape(c.cfg.EndpointID)
}

func (c *NeonAutoRaiseController) getEndpoint(ctx context.Context) (neonEndpointInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpointURL(), nil)
	if err != nil {
		return neonEndpointInfo{}, fmt.Errorf("neon endpoint read request invalid")
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	resp, err := c.client.Do(req)
	if err != nil {
		return neonEndpointInfo{}, fmt.Errorf("neon endpoint read transport failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return neonEndpointInfo{}, fmt.Errorf("neon endpoint read returned HTTP %d", resp.StatusCode)
	}
	var payload neonEndpointEnvelope
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return neonEndpointInfo{}, fmt.Errorf("neon endpoint read returned invalid response")
	}
	return neonEndpointInfo{
		MinCU: payload.Endpoint.AutoscalingLimitMinCU,
		MaxCU: payload.Endpoint.AutoscalingLimitMaxCU,
		State: payload.Endpoint.CurrentState,
	}, nil
}

func (c *NeonAutoRaiseController) patchEndpoint(ctx context.Context, minCU, maxCU float64) error {
	var payload neonEndpointUpdateRequest
	payload.Endpoint.AutoscalingLimitMinCU = minCU
	payload.Endpoint.AutoscalingLimitMaxCU = maxCU
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode endpoint update: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, c.endpointURL(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("neon endpoint update request invalid")
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("neon endpoint update transport failed")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("neon endpoint update returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func almostEqualCU(a, b float64) bool {
	return math.Abs(a-b) < 0.0001
}

func matchesRange(ep neonEndpointInfo, minCU, maxCU float64) bool {
	return almostEqualCU(ep.MinCU, minCU) && almostEqualCU(ep.MaxCU, maxCU)
}

func (c *NeonAutoRaiseController) recentRejections(ctx context.Context, now time.Time) (int64, error) {
	history, ok := c.repo.(storage.OperationsHistoryStore)
	if !ok {
		return 0, nil
	}
	since := now.Add(-c.cfg.Lookback)
	samples, err := history.OperationProcessSamples(ctx, since)
	if err != nil {
		return 0, fmt.Errorf("read pressure samples: %w", err)
	}
	var total int64
	for _, sample := range samples {
		if sample.SampledAt.After(since) && !sample.SampledAt.After(now) {
			total += sample.DBLoadShedRejected
		}
	}
	return total, nil
}

func neonMonthStartUTC(t time.Time) time.Time {
	y, m, _ := t.UTC().Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
}

func normalizeBudget(state *storage.NeonAutoRaiseState, now time.Time) bool {
	month := now.Format("2006-01")
	if state.BudgetMonth == month {
		return false
	}
	if state.RaisedSince > 0 {
		start := state.RaisedSince
		ms := neonMonthStartUTC(now).Unix()
		if ms > start {
			start = ms
		}
		elapsed := now.Unix() - start
		if elapsed < 0 {
			elapsed = 0
		}
		state.RaisedSeconds = elapsed
		state.BudgetAccruedAt = now.Unix()
	} else {
		state.RaisedSeconds = 0
		state.BudgetAccruedAt = 0
	}
	state.BudgetMonth = month
	return true
}

func accrueBudget(state *storage.NeonAutoRaiseState, now time.Time) {
	if state.RaisedSince <= 0 {
		state.BudgetAccruedAt = 0
		return
	}
	anchor := state.BudgetAccruedAt
	if anchor <= 0 {
		anchor = state.RaisedSince
	}
	if now.Unix() > anchor {
		state.RaisedSeconds += now.Unix() - anchor
	}
	state.BudgetAccruedAt = now.Unix()
}

func budgetRemainingSeconds(cfg NeonAutoRaiseConfig, state storage.NeonAutoRaiseState, now time.Time) int64 {
	used := state.RaisedSeconds
	if state.RaisedSince > 0 {
		anchor := state.BudgetAccruedAt
		if anchor <= 0 {
			anchor = state.RaisedSince
		}
		if now.Unix() > anchor {
			used += now.Unix() - anchor
		}
	}
	remaining := int64(cfg.MonthlyBudget.Seconds()) - used
	if remaining < 0 {
		return 0
	}
	return remaining
}

func restoreShouldAccrue(lastAction string) bool {
	switch lastAction {
	case "raising", "raise_failed", "reconciling_orphan", "reconciling_unexpected":
		return false
	default:
		return true
	}
}

func (c *NeonAutoRaiseController) saveLeased(
	ctx context.Context,
	store storage.NeonAutoRaiseStore,
	owner string,
	state *storage.NeonAutoRaiseState,
	now time.Time,
) error {
	state.UpdatedAt = now.Unix()
	if err := store.SaveNeonAutoRaiseStateLeased(ctx, owner, now, *state); err != nil {
		return err
	}
	c.rememberState(*state)
	return nil
}

// RunOnce evaluates one controller interval. It is exported for tests and for
// callers that want to drive the controller on their own schedule.
func (c *NeonAutoRaiseController) RunOnce(ctx context.Context) error {
	if !c.Configured() {
		return nil
	}
	c.cycleMu.Lock()
	defer c.cycleMu.Unlock()

	store := c.repo.(storage.NeonAutoRaiseStore)
	owner := c.ownerID()
	now := c.now().UTC()
	acquired, err := store.TryAcquireNeonAutoRaiseLease(ctx, owner, now, now.Add(c.cfg.effectiveLeaseDuration()))
	if err != nil {
		logNeonAutoRaise("lease_error", "error=\"controller lease unavailable\"")
		if ferr := c.failSafeRestoreFromCache(ctx, now); ferr != nil {
			logNeonAutoRaise("failsafe_restore_error", "error="+fmt.Sprintf("%q", safeNeonError(ferr)))
		}
		return fmt.Errorf("acquire controller lease: %w", err)
	}
	if !acquired {
		return nil
	}
	defer func() {
		relCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := store.ReleaseNeonAutoRaiseLease(relCtx, owner); err != nil {
			logNeonAutoRaise("lease_release_error", "error=\"controller lease unavailable\"")
		}
	}()

	state, err := store.GetNeonAutoRaiseState(ctx)
	if err != nil {
		logNeonAutoRaise("state_read_error", "error=\"controller state unavailable\"")
		if ferr := c.failSafeRestoreFromCache(ctx, now); ferr != nil {
			logNeonAutoRaise("failsafe_restore_error", "error="+fmt.Sprintf("%q", safeNeonError(ferr)))
		}
		return fmt.Errorf("read controller state: %w", err)
	}
	c.rememberState(state)
	normalizeBudget(&state, now)

	endpoint, getErr := c.getEndpoint(ctx)
	if getErr != nil {
		logNeonAutoRaise("endpoint_read_error", "error="+fmt.Sprintf("%q", safeNeonError(getErr)))
		state.LastError = safeNeonError(getErr)
		if state.RaisedSince > 0 {
			accrueBudget(&state, now)
			if now.Unix() >= state.RaisedUntil || budgetRemainingSeconds(c.cfg, state, now) <= 0 {
				return c.performRestore(ctx, store, owner, &state, now, "deadline_or_budget")
			}
		}
		if saveErr := c.saveLeased(ctx, store, owner, &state, now); saveErr != nil {
			return saveErr
		}
		return getErr
	}

	state.ObservedMinCU = endpoint.MinCU
	state.ObservedMaxCU = endpoint.MaxCU
	state.ObservedState = endpoint.State
	state.ObservedAt = now.Unix()
	// A successful provider read clears any previous endpoint or cycle error.
	state.LastError = ""

	actualNormal := matchesRange(endpoint, c.cfg.DefaultMinCU, c.cfg.DefaultMaxCU)
	actualRaised := matchesRange(endpoint, c.cfg.RaisedMinCU, c.cfg.RaisedMaxCU)

	if state.RaisedSince > 0 {
		if actualNormal {
			return c.reconcileEndpointNormal(ctx, store, owner, &state, now)
		}
		if !actualRaised {
			logNeonAutoRaise("reconcile_unexpected_range", "observed_min_cu="+fmt.Sprintf("%.2f", endpoint.MinCU), "observed_max_cu="+fmt.Sprintf("%.2f", endpoint.MaxCU))
			return c.performRestore(ctx, store, owner, &state, now, "unexpected_range")
		}
		return c.runRaisedCycle(ctx, store, owner, &state, now)
	}

	if actualRaised {
		return c.reconcileOrphanRaised(ctx, store, owner, &state, now)
	}
	if !actualNormal {
		state.LastAction = "reconciling_unexpected"
		state.RaisedSince = now.Unix()
		state.RaisedUntil = now.Unix()
		state.BudgetAccruedAt = now.Unix()
		return c.performRestore(ctx, store, owner, &state, now, "unexpected_range")
	}

	return c.runNormalCycle(ctx, store, owner, &state, now)
}

func (c *NeonAutoRaiseController) reconcileEndpointNormal(
	ctx context.Context,
	store storage.NeonAutoRaiseStore,
	owner string,
	state *storage.NeonAutoRaiseState,
	now time.Time,
) error {
	lastAction := state.LastAction
	if restoreShouldAccrue(lastAction) {
		accrueBudget(state, now)
	}
	state.RaisedSince = 0
	state.RaisedUntil = 0
	state.BudgetAccruedAt = 0
	state.CooldownUntil = now.Add(c.cfg.Cooldown).Unix()
	if lastAction == "restoring" || lastAction == "restore_failed" || lastAction == "restore_unverified" {
		state.LastAction = "restored"
	} else {
		state.LastAction = "reconciled_normal"
	}
	state.LastError = ""
	if err := c.saveLeased(ctx, store, owner, state, now); err != nil {
		return err
	}
	logNeonAutoRaise("endpoint_reconciled_normal", "last_action="+lastAction, "raised_seconds="+fmt.Sprintf("%d", state.RaisedSeconds))
	return nil
}

func (c *NeonAutoRaiseController) runRaisedCycle(
	ctx context.Context,
	store storage.NeonAutoRaiseStore,
	owner string,
	state *storage.NeonAutoRaiseState,
	now time.Time,
) error {
	if state.LastAction == "raising" || state.LastAction == "raise_failed" || state.LastAction == "raise_unverified" {
		state.TriggerCount++
		state.LastAction = "raised"
		state.LastError = ""
		logNeonAutoRaise("raise_reconciled", "trigger_count="+fmt.Sprintf("%d", state.TriggerCount))
	}
	if state.LastAction == "restoring" || state.LastAction == "restore_failed" || state.LastAction == "restore_unverified" {
		accrueBudget(state, now)
		return c.performRestore(ctx, store, owner, state, now, "retry_restore")
	}

	accrueBudget(state, now)
	rejections, pressureErr := c.recentRejections(ctx, now)
	pressure := false
	if pressureErr != nil {
		state.LastError = safeNeonError(pressureErr)
	} else {
		state.LastQualifyingRejections = rejections
		pressure = rejections >= c.cfg.RejectionThreshold
		if pressure {
			state.LastPressureAt = now.Unix()
		}
		if state.LastError == "pressure history unavailable" {
			state.LastError = ""
		}
	}

	lastPressure := time.Unix(state.LastPressureAt, 0).UTC()
	raisedSince := time.Unix(state.RaisedSince, 0).UTC()
	remaining := budgetRemainingSeconds(c.cfg, *state, now)
	quietRestore := !pressure &&
		now.Sub(lastPressure) >= c.cfg.QuietPeriod &&
		now.Sub(raisedSince) >= c.cfg.MinRaisedDuration
	shouldRestore := now.Unix() >= state.RaisedUntil || remaining <= 0 || quietRestore
	if shouldRestore {
		reason := "quiet_period"
		switch {
		case now.Unix() >= state.RaisedUntil:
			reason = "max_duration"
		case remaining <= 0:
			reason = "monthly_budget"
		}
		return c.performRestore(ctx, store, owner, state, now, reason)
	}
	if err := c.saveLeased(ctx, store, owner, state, now); err != nil {
		return err
	}
	if pressureErr != nil {
		return pressureErr
	}
	return nil
}

func (c *NeonAutoRaiseController) reconcileOrphanRaised(
	ctx context.Context,
	store storage.NeonAutoRaiseStore,
	owner string,
	state *storage.NeonAutoRaiseState,
	now time.Time,
) error {
	remaining := budgetRemainingSeconds(c.cfg, *state, now)
	if !c.cfg.Enabled || remaining <= 0 {
		state.LastAction = "reconciling_orphan"
		state.RaisedSince = now.Unix()
		state.RaisedUntil = now.Unix()
		state.BudgetAccruedAt = now.Unix()
		return c.performRestore(ctx, store, owner, state, now, "orphan_raised")
	}
	state.RaisedSince = now.Unix()
	until := now.Add(c.cfg.MaxRaisedDuration)
	if budgetUntil := now.Add(time.Duration(remaining) * time.Second); budgetUntil.Before(until) {
		until = budgetUntil
	}
	state.RaisedUntil = until.Unix()
	state.BudgetAccruedAt = now.Unix()
	state.LastPressureAt = 0
	state.LastAction = "reconciled_raised"
	state.LastError = ""
	if err := c.saveLeased(ctx, store, owner, state, now); err != nil {
		return err
	}
	logNeonAutoRaise("endpoint_reconciled_raised", "raised_until="+time.Unix(state.RaisedUntil, 0).UTC().Format(time.RFC3339))
	return nil
}

func (c *NeonAutoRaiseController) runNormalCycle(
	ctx context.Context,
	store storage.NeonAutoRaiseStore,
	owner string,
	state *storage.NeonAutoRaiseState,
	now time.Time,
) error {
	rejections, pressureErr := c.recentRejections(ctx, now)
	if pressureErr != nil {
		state.LastError = safeNeonError(pressureErr)
		if err := c.saveLeased(ctx, store, owner, state, now); err != nil {
			return err
		}
		return pressureErr
	}
	state.LastQualifyingRejections = rejections
	pressure := rejections >= c.cfg.RejectionThreshold
	if state.LastError == "pressure history unavailable" {
		state.LastError = ""
	}

	if !c.cfg.Enabled || now.Unix() < state.CooldownUntil || !pressure {
		return c.saveLeased(ctx, store, owner, state, now)
	}
	remaining := budgetRemainingSeconds(c.cfg, *state, now)
	if remaining <= 0 {
		state.LastError = ""
		return c.saveLeased(ctx, store, owner, state, now)
	}

	state.RaiseAttempts++
	state.LastAction = "raising"
	state.LastError = ""
	state.RaisedSince = now.Unix()
	until := now.Add(c.cfg.MaxRaisedDuration)
	if budgetUntil := now.Add(time.Duration(remaining) * time.Second); budgetUntil.Before(until) {
		until = budgetUntil
	}
	state.RaisedUntil = until.Unix()
	state.BudgetAccruedAt = now.Unix()
	state.LastPressureAt = now.Unix()
	if err := c.saveLeased(ctx, store, owner, state, now); err != nil {
		return err
	}
	logNeonAutoRaise("raise_attempt", "qualifying_rejections="+fmt.Sprintf("%d", rejections), "raised_until="+time.Unix(state.RaisedUntil, 0).UTC().Format(time.RFC3339))
	if err := c.patchEndpoint(ctx, c.cfg.RaisedMinCU, c.cfg.RaisedMaxCU); err != nil {
		state.RaiseFailures++
		state.LastAction = "raise_failed"
		state.LastError = safeNeonError(err)
		if saveErr := c.saveLeased(ctx, store, owner, state, now); saveErr != nil {
			return saveErr
		}
		logNeonAutoRaise("raise_failure", "error="+fmt.Sprintf("%q", state.LastError))
		return err
	}
	verified, verifyErr := c.getEndpoint(ctx)
	if verifyErr != nil || !matchesRange(verified, c.cfg.RaisedMinCU, c.cfg.RaisedMaxCU) {
		state.LastAction = "raise_unverified"
		if verifyErr != nil {
			state.LastError = safeNeonError(verifyErr)
		} else {
			state.LastError = "endpoint verification failed after raise"
		}
		if saveErr := c.saveLeased(ctx, store, owner, state, now); saveErr != nil {
			return saveErr
		}
		logNeonAutoRaise("raise_unverified", "error="+fmt.Sprintf("%q", state.LastError))
		if verifyErr != nil {
			return verifyErr
		}
		return fmt.Errorf("neon endpoint verification failed after raise")
	}
	state.ObservedMinCU = verified.MinCU
	state.ObservedMaxCU = verified.MaxCU
	state.ObservedState = verified.State
	state.ObservedAt = now.Unix()
	state.TriggerCount++
	state.LastAction = "raised"
	state.LastError = ""
	if err := c.saveLeased(ctx, store, owner, state, now); err != nil {
		return err
	}
	logNeonAutoRaise("raise_success", "trigger_count="+fmt.Sprintf("%d", state.TriggerCount), "qualifying_rejections="+fmt.Sprintf("%d", rejections))
	return nil
}

func (c *NeonAutoRaiseController) performRestore(
	ctx context.Context,
	store storage.NeonAutoRaiseStore,
	owner string,
	state *storage.NeonAutoRaiseState,
	now time.Time,
	reason string,
) error {
	accrue := restoreShouldAccrue(state.LastAction)
	state.RestoreAttempts++
	state.LastAction = "restoring"
	state.LastError = ""
	saveAttemptErr := c.saveLeased(ctx, store, owner, state, now)
	if errors.Is(saveAttemptErr, storage.ErrNeonAutoRaiseLeaseLost) {
		logNeonAutoRaise("lease_lost", "phase=restore")
		return saveAttemptErr
	}
	logNeonAutoRaise("restore_attempt", "reason="+reason, "restore_attempts="+fmt.Sprintf("%d", state.RestoreAttempts))
	if err := c.patchEndpoint(ctx, c.cfg.DefaultMinCU, c.cfg.DefaultMaxCU); err != nil {
		state.RestoreFailures++
		state.LastAction = "restore_failed"
		state.LastError = safeNeonError(err)
		if saveErr := c.saveLeased(ctx, store, owner, state, now); saveErr != nil {
			return saveErr
		}
		logNeonAutoRaise("restore_failure", "reason="+reason, "error="+fmt.Sprintf("%q", state.LastError))
		return err
	}
	verified, verifyErr := c.getEndpoint(ctx)
	if verifyErr != nil || !matchesRange(verified, c.cfg.DefaultMinCU, c.cfg.DefaultMaxCU) {
		state.RestoreFailures++
		state.LastAction = "restore_unverified"
		if verifyErr != nil {
			state.LastError = safeNeonError(verifyErr)
		} else {
			state.LastError = "endpoint verification failed after restore"
		}
		if saveErr := c.saveLeased(ctx, store, owner, state, now); saveErr != nil {
			return saveErr
		}
		logNeonAutoRaise("restore_unverified", "reason="+reason, "error="+fmt.Sprintf("%q", state.LastError))
		if verifyErr != nil {
			return verifyErr
		}
		return fmt.Errorf("neon endpoint verification failed after restore")
	}
	if accrue {
		accrueBudget(state, now)
	}
	state.RaisedSince = 0
	state.RaisedUntil = 0
	state.BudgetAccruedAt = 0
	state.CooldownUntil = now.Add(c.cfg.Cooldown).Unix()
	state.ObservedMinCU = verified.MinCU
	state.ObservedMaxCU = verified.MaxCU
	state.ObservedState = verified.State
	state.ObservedAt = now.Unix()
	state.LastAction = "restored"
	state.LastError = ""
	if err := c.saveLeased(ctx, store, owner, state, now); err != nil {
		logNeonAutoRaise("restore_state_save_failure", "error="+fmt.Sprintf("%q", safeNeonError(err)))
		return err
	}
	logNeonAutoRaise("restore_success", "reason="+reason, "raised_seconds="+fmt.Sprintf("%d", state.RaisedSeconds))
	return nil
}

func (c *NeonAutoRaiseController) failSafeRestoreFromCache(ctx context.Context, now time.Time) error {
	state, ok := c.cachedState()
	if !ok || state.RaisedSince <= 0 {
		// Without a trusted in-memory raise window, inspect the provider
		// directly. If the endpoint is elevated while controller state cannot
		// be read, restore the default range rather than leave it unbounded.
		return c.failSafeRestoreUnknownEndpoint(ctx, now)
	}
	if now.Unix() < state.RaisedUntil && budgetRemainingSeconds(c.cfg, state, now) > 0 {
		return nil
	}
	return c.failSafePatchDefault(ctx, now, &state)
}

func (c *NeonAutoRaiseController) failSafeRestoreUnknownEndpoint(ctx context.Context, now time.Time) error {
	endpoint, err := c.getEndpoint(ctx)
	if err != nil {
		logNeonAutoRaise("failsafe_endpoint_read_error", "error="+fmt.Sprintf("%q", safeNeonError(err)))
		return err
	}
	if matchesRange(endpoint, c.cfg.DefaultMinCU, c.cfg.DefaultMaxCU) {
		return nil
	}
	logNeonAutoRaise("failsafe_endpoint_not_normal",
		"observed_min_cu="+fmt.Sprintf("%.2f", endpoint.MinCU),
		"observed_max_cu="+fmt.Sprintf("%.2f", endpoint.MaxCU))
	return c.failSafePatchDefault(ctx, now, nil)
}

func (c *NeonAutoRaiseController) failSafePatchDefault(ctx context.Context, now time.Time, state *storage.NeonAutoRaiseState) error {
	if err := c.patchEndpoint(ctx, c.cfg.DefaultMinCU, c.cfg.DefaultMaxCU); err != nil {
		logNeonAutoRaise("failsafe_restore_failure", "error="+fmt.Sprintf("%q", safeNeonError(err)))
		return err
	}
	verified, err := c.getEndpoint(ctx)
	if err != nil || !matchesRange(verified, c.cfg.DefaultMinCU, c.cfg.DefaultMaxCU) {
		if err != nil {
			logNeonAutoRaise("failsafe_restore_unverified", "error="+fmt.Sprintf("%q", safeNeonError(err)))
			return err
		}
		logNeonAutoRaise("failsafe_restore_unverified", "error=\"endpoint verification failed after restore\"")
		return fmt.Errorf("neon endpoint verification failed after restore")
	}
	logNeonAutoRaise("failsafe_restore_success")
	var updated storage.NeonAutoRaiseState
	if state != nil {
		updated = *state
	}
	updated.RaisedSince = 0
	updated.RaisedUntil = 0
	updated.BudgetAccruedAt = 0
	updated.ObservedMinCU = verified.MinCU
	updated.ObservedMaxCU = verified.MaxCU
	updated.ObservedState = verified.State
	updated.ObservedAt = now.Unix()
	c.rememberState(updated)
	return nil
}

// isDatabaseBackedLearningPath identifies learning API paths that normally
// query the primary database. Auth, billing, AI, admin, notification and
// static routes are deliberately excluded.
func isDatabaseBackedLearningPath(path string) bool {
	prefixes := []string{
		"/api/progress/",
		"/api/scores/",
		"/api/graph",
		"/api/curriculum/",
		"/api/leaderboard",
		"/api/leagues",
		"/api/courses",
		"/api/destinations",
		"/api/plans",
		"/api/transcript",
		"/api/attempts",
		"/api/learner/reports",
		"/api/reasoning/",
		"/api/goal",
		"/api/weaknesses",
		"/api/reviews/",
		"/api/timed-quiz",
		"/api/lessons",
		"/api/study/",
		"/api/next",
		"/api/learning-goal",
		"/api/settings",
		"/api/activity",
		"/api/efficacy",
		"/api/quiz/",
	}
	for _, prefix := range prefixes {
		if strings.HasSuffix(prefix, "/") {
			if strings.HasPrefix(path, prefix) {
				return true
			}
			continue
		}
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func databaseCapacityPressure(stats storage.DBQueryStats, thresholdMS float64) bool {
	return thresholdMS > 0 && stats.Count > 0 && stats.P95MS >= thresholdMS
}

// handleAdminInfrastructureNeonAutoRaise reports the persisted controller
// state and live database pressure metrics. It never returns credentials,
// project or endpoint identifiers or connection strings.
func (s *Server) handleAdminInfrastructureNeonAutoRaise(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	now := time.Now().UTC()
	cfg := loadNeonAutoRaiseConfig()
	role := s.processRole
	if role == "" {
		role = normalizeProcessRole(os.Getenv("MATHUA_ROLE"))
	}
	_, _, shedTotal := LoadShedStats()
	dbShed := LoadShedDBRejectedStats()
	dbQuery := storage.PeekDBQueryStats()

	type configuration struct {
		DefaultMinCU             float64 `json:"default_min_cu"`
		DefaultMaxCU             float64 `json:"default_max_cu"`
		RaisedMinCU              float64 `json:"raised_min_cu"`
		RaisedMaxCU              float64 `json:"raised_max_cu"`
		PollIntervalSeconds      int64   `json:"poll_interval_seconds"`
		LookbackSeconds          int64   `json:"lookback_seconds"`
		RejectionThreshold       int64   `json:"rejection_threshold"`
		DBLatencyThresholdMS     float64 `json:"db_latency_threshold_ms"`
		MaxRaisedDurationSeconds int64   `json:"max_raised_duration_seconds"`
		MinRaisedDurationSeconds int64   `json:"min_raised_duration_seconds"`
		QuietPeriodSeconds       int64   `json:"quiet_period_seconds"`
		CooldownSeconds          int64   `json:"cooldown_seconds"`
		MonthlyBudgetSeconds     int64   `json:"monthly_budget_seconds"`
		LeaseDurationSeconds     int64   `json:"lease_duration_seconds"`
	}
	type observed struct {
		MinCU      float64 `json:"min_cu"`
		MaxCU      float64 `json:"max_cu"`
		State      string  `json:"state"`
		ObservedAt string  `json:"observed_at,omitempty"`
	}
	type lease struct {
		Active       bool   `json:"active"`
		LeaseUntil   string `json:"lease_until,omitempty"`
		OwnerPresent bool   `json:"owner_present"`
	}
	type dbStats struct {
		QueryCount              int64   `json:"query_count"`
		QueryErrors             int64   `json:"query_errors"`
		LatencyAvgMS            float64 `json:"latency_avg_ms"`
		LatencyP50MS            float64 `json:"latency_p50_ms"`
		LatencyP95MS            float64 `json:"latency_p95_ms"`
		LatencyMaxMS            float64 `json:"latency_max_ms"`
		PoolUtilizationPermille int64   `json:"pool_utilization_permille"`
		PoolOpenConnections     int     `json:"pool_open_connections"`
		PoolInUse               int     `json:"pool_in_use"`
		PoolIdle                int     `json:"pool_idle"`
		PoolMaxOpen             int     `json:"pool_max_open_connections"`
		PoolWaitCount           int64   `json:"pool_wait_count"`
	}
	type response struct {
		GeneratedAt                string        `json:"generated_at"`
		Source                     string        `json:"source"`
		Role                       string        `json:"role"`
		Enabled                    bool          `json:"enabled"`
		Configured                 bool          `json:"configured"`
		Configuration              configuration `json:"configuration"`
		StateAvailable             bool          `json:"state_available"`
		StateError                 string        `json:"state_error,omitempty"`
		Raised                     bool          `json:"raised"`
		RaisedSince                string        `json:"raised_since,omitempty"`
		RaisedUntil                string        `json:"raised_until,omitempty"`
		RaisedDurationSeconds      int64         `json:"raised_duration_seconds"`
		RaisedSecondsTotal         int64         `json:"raised_seconds_total"`
		BudgetMonth                string        `json:"budget_month"`
		BudgetRemainingSeconds     int64         `json:"budget_remaining_seconds"`
		CooldownActive             bool          `json:"cooldown_active"`
		CooldownUntil              string        `json:"cooldown_until,omitempty"`
		CooldownRemainingSeconds   int64         `json:"cooldown_remaining_seconds"`
		TriggerCount               int64         `json:"trigger_count"`
		LastQualifyingRejections   int64         `json:"last_qualifying_rejections"`
		RecentQualifyingRejections int64         `json:"recent_qualifying_rejections"`
		RaiseAttempts              int64         `json:"raise_attempts"`
		RaiseFailures              int64         `json:"raise_failures"`
		RestoreAttempts            int64         `json:"restore_attempts"`
		RestoreFailures            int64         `json:"restore_failures"`
		LastAction                 string        `json:"last_action"`
		LastError                  string        `json:"last_error,omitempty"`
		Observed                   observed      `json:"observed_endpoint"`
		Lease                      lease         `json:"lease"`
		LoadShedTotal              uint64        `json:"load_shed_rejected_total"`
		LoadShedDBRejected         uint64        `json:"db_load_shed_rejected_total"`
		Database                   dbStats       `json:"database"`
	}

	resp := response{
		GeneratedAt:        now.Format(time.RFC3339),
		Source:             "persisted_state_and_live_process",
		Role:               role,
		Enabled:            cfg.Enabled,
		Configured:         cfg.valid(),
		LoadShedTotal:      shedTotal,
		LoadShedDBRejected: dbShed,
		Configuration: configuration{
			DefaultMinCU:             cfg.DefaultMinCU,
			DefaultMaxCU:             cfg.DefaultMaxCU,
			RaisedMinCU:              cfg.RaisedMinCU,
			RaisedMaxCU:              cfg.RaisedMaxCU,
			PollIntervalSeconds:      int64(cfg.PollInterval.Seconds()),
			LookbackSeconds:          int64(cfg.Lookback.Seconds()),
			RejectionThreshold:       cfg.RejectionThreshold,
			DBLatencyThresholdMS:     cfg.DBLatencyThresholdMS,
			MaxRaisedDurationSeconds: int64(cfg.MaxRaisedDuration.Seconds()),
			MinRaisedDurationSeconds: int64(cfg.MinRaisedDuration.Seconds()),
			QuietPeriodSeconds:       int64(cfg.QuietPeriod.Seconds()),
			CooldownSeconds:          int64(cfg.Cooldown.Seconds()),
			MonthlyBudgetSeconds:     int64(cfg.MonthlyBudget.Seconds()),
			LeaseDurationSeconds:     int64(cfg.effectiveLeaseDuration().Seconds()),
		},
		Database: dbStats{
			QueryCount:   dbQuery.Count,
			QueryErrors:  dbQuery.ErrorCount,
			LatencyAvgMS: dbQuery.AvgMS,
			LatencyP50MS: dbQuery.P50MS,
			LatencyP95MS: dbQuery.P95MS,
			LatencyMaxMS: dbQuery.MaxMS,
		},
	}
	if provider, ok := s.repo.(operationsDBStatsProvider); ok {
		st := provider.DBStats()
		resp.Database.PoolOpenConnections = st.OpenConnections
		resp.Database.PoolInUse = st.InUse
		resp.Database.PoolIdle = st.Idle
		resp.Database.PoolMaxOpen = st.MaxOpenConnections
		resp.Database.PoolWaitCount = st.WaitCount
		if st.MaxOpenConnections > 0 {
			resp.Database.PoolUtilizationPermille = int64(st.InUse) * 1000 / int64(st.MaxOpenConnections)
		}
	}

	controller := &NeonAutoRaiseController{repo: s.repo, cfg: cfg, now: func() time.Time { return now }}
	if rejections, err := controller.recentRejections(r.Context(), now); err == nil {
		resp.RecentQualifyingRejections = rejections
	}

	store, ok := s.repo.(storage.NeonAutoRaiseStore)
	if !ok {
		resp.StateError = "controller state store unavailable"
		writeJSON(w, resp)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	state, err := store.GetNeonAutoRaiseState(ctx)
	if err != nil {
		resp.StateError = "controller state unavailable"
		writeJSON(w, resp)
		return
	}
	resp.StateAvailable = true
	resp.Raised = state.RaisedSince > 0
	if state.RaisedSince > 0 {
		resp.RaisedSince = time.Unix(state.RaisedSince, 0).UTC().Format(time.RFC3339)
		resp.RaisedUntil = time.Unix(state.RaisedUntil, 0).UTC().Format(time.RFC3339)
		raisedDuration := now.Unix() - state.RaisedSince
		if raisedDuration < 0 {
			raisedDuration = 0
		}
		resp.RaisedDurationSeconds = raisedDuration
	}
	resp.RaisedSecondsTotal = state.RaisedSeconds
	if state.BudgetMonth == "" {
		resp.BudgetMonth = now.Format("2006-01")
	} else {
		resp.BudgetMonth = state.BudgetMonth
	}
	resp.BudgetRemainingSeconds = budgetRemainingSeconds(cfg, state, now)
	resp.CooldownActive = now.Unix() < state.CooldownUntil
	if state.CooldownUntil > 0 {
		resp.CooldownUntil = time.Unix(state.CooldownUntil, 0).UTC().Format(time.RFC3339)
		if remaining := state.CooldownUntil - now.Unix(); remaining > 0 {
			resp.CooldownRemainingSeconds = remaining
		}
	}
	resp.TriggerCount = state.TriggerCount
	resp.LastQualifyingRejections = state.LastQualifyingRejections
	resp.RaiseAttempts = state.RaiseAttempts
	resp.RaiseFailures = state.RaiseFailures
	resp.RestoreAttempts = state.RestoreAttempts
	resp.RestoreFailures = state.RestoreFailures
	resp.LastAction = state.LastAction
	resp.LastError = state.LastError
	resp.Observed = observed{
		MinCU: state.ObservedMinCU,
		MaxCU: state.ObservedMaxCU,
		State: state.ObservedState,
	}
	if state.ObservedAt > 0 {
		resp.Observed.ObservedAt = time.Unix(state.ObservedAt, 0).UTC().Format(time.RFC3339)
	}
	resp.Lease = lease{
		Active:       state.LeaseOwner != "" && state.LeaseUntil > now.Unix(),
		OwnerPresent: state.LeaseOwner != "",
	}
	if state.LeaseUntil > 0 {
		resp.Lease.LeaseUntil = time.Unix(state.LeaseUntil, 0).UTC().Format(time.RFC3339)
	}
	writeJSON(w, resp)
}
