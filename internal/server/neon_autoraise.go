package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

const neonAutoRaiseDefaultBaseURL = "https://console.neon.tech/api/v2"

// NeonAutoRaiseConfig controls a guarded temporary Neon range raise. The
// endpoint's default range stays at the configured normal values unless
// sustained load-shedding pressure is observed.
type NeonAutoRaiseConfig struct {
	Enabled            bool
	APIKey             string
	ProjectID          string
	EndpointID         string
	BaseURL            string
	DefaultMinCU       float64
	DefaultMaxCU       float64
	RaisedMinCU        float64
	RaisedMaxCU        float64
	PollInterval       time.Duration
	Lookback           time.Duration
	RejectionThreshold int64
	MaxRaisedDuration  time.Duration
	MinRaisedDuration  time.Duration
	QuietPeriod        time.Duration
	Cooldown           time.Duration
	MonthlyBudget      time.Duration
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
		Enabled:            envBool("MATHUA_NEON_AUTORAISE_ENABLED"),
		APIKey:             apiKey,
		ProjectID:          projectID,
		EndpointID:         strings.TrimSpace(os.Getenv("MATHUA_NEON_AUTORAISE_ENDPOINT_ID")),
		BaseURL:            baseURL,
		DefaultMinCU:       envFloat64("MATHUA_NEON_AUTORAISE_DEFAULT_MIN_CU", 0.25),
		DefaultMaxCU:       envFloat64("MATHUA_NEON_AUTORAISE_DEFAULT_MAX_CU", 8),
		RaisedMinCU:        envFloat64("MATHUA_NEON_AUTORAISE_MIN_CU", 8),
		RaisedMaxCU:        envFloat64("MATHUA_NEON_AUTORAISE_MAX_CU", 16),
		PollInterval:       envDurationDefault("MATHUA_NEON_AUTORAISE_POLL_INTERVAL", time.Minute),
		Lookback:           envDurationDefault("MATHUA_NEON_AUTORAISE_LOOKBACK", 2*time.Minute),
		RejectionThreshold: int64(envIntDefault("MATHUA_NEON_AUTORAISE_REJECTION_THRESHOLD", 25)),
		MaxRaisedDuration:  envDurationDefault("MATHUA_NEON_AUTORAISE_MAX_DURATION", 20*time.Minute),
		MinRaisedDuration:  envDurationDefault("MATHUA_NEON_AUTORAISE_MIN_DURATION", 2*time.Minute),
		QuietPeriod:        envDurationDefault("MATHUA_NEON_AUTORAISE_QUIET_PERIOD", 5*time.Minute),
		Cooldown:           envDurationDefault("MATHUA_NEON_AUTORAISE_COOLDOWN", 10*time.Minute),
		MonthlyBudget:      envDurationDefault("MATHUA_NEON_AUTORAISE_MONTHLY_BUDGET", time.Hour),
	}
}

func (c NeonAutoRaiseConfig) valid() bool {
	return c.APIKey != "" && c.ProjectID != "" && c.EndpointID != "" && c.BaseURL != "" &&
		c.DefaultMinCU > 0 && c.DefaultMaxCU >= c.DefaultMinCU &&
		c.RaisedMinCU >= c.DefaultMinCU && c.RaisedMaxCU >= c.RaisedMinCU &&
		c.PollInterval > 0 && c.Lookback > 0 && c.RejectionThreshold > 0 &&
		c.MaxRaisedDuration > 0 && c.MinRaisedDuration > 0 &&
		c.QuietPeriod > 0 && c.Cooldown > 0 && c.MonthlyBudget > 0
}

type NeonAutoRaiseController struct {
	repo   storage.Repository
	cfg    NeonAutoRaiseConfig
	client *http.Client
	now    func() time.Time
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

func (c *NeonAutoRaiseController) Run(ctx context.Context) {
	if !c.Configured() {
		return
	}
	run := func() {
		if err := c.RunOnce(ctx); err != nil && ctx.Err() == nil {
			log.Printf("neon auto-raise: %v", err)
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

type neonEndpointUpdateRequest struct {
	Endpoint struct {
		AutoscalingLimitMinCU float64 `json:"autoscaling_limit_min_cu"`
		AutoscalingLimitMaxCU float64 `json:"autoscaling_limit_max_cu"`
	} `json:"endpoint"`
}

func (c *NeonAutoRaiseController) patchEndpoint(ctx context.Context, minCU, maxCU float64) error {
	var payload neonEndpointUpdateRequest
	payload.Endpoint.AutoscalingLimitMinCU = minCU
	payload.Endpoint.AutoscalingLimitMaxCU = maxCU
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode endpoint update: %w", err)
	}
	endpoint := strings.TrimRight(c.cfg.BaseURL, "/") +
		"/projects/" + url.PathEscape(c.cfg.ProjectID) +
		"/endpoints/" + url.PathEscape(c.cfg.EndpointID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build endpoint update: %w", err)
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

func (c *NeonAutoRaiseController) recentRejections(ctx context.Context, now time.Time) (int64, error) {
	history, ok := c.repo.(storage.OperationsHistoryStore)
	if !ok {
		return 0, nil
	}
	samples, err := history.OperationProcessSamples(ctx, now.Add(-c.cfg.Lookback))
	if err != nil {
		return 0, fmt.Errorf("read pressure samples: %w", err)
	}
	var total int64
	for _, sample := range samples {
		if sample.SampledAt.After(now.Add(-c.cfg.Lookback)) && !sample.SampledAt.After(now) {
			total += sample.LoadShedRejected
		}
	}
	return total, nil
}

// RunOnce evaluates one controller interval. It is exported for tests and for
// callers that want to drive the controller on their own schedule.
func (c *NeonAutoRaiseController) RunOnce(ctx context.Context) error {
	if !c.Configured() {
		return nil
	}
	store := c.repo.(storage.NeonAutoRaiseStore)
	state, err := store.GetNeonAutoRaiseState(ctx)
	if err != nil {
		return err
	}
	now := c.now().UTC()
	month := now.Format("2006-01")
	monthChanged := state.BudgetMonth != month
	if monthChanged {
		state.RaisedSeconds = 0
		state.BudgetMonth = month
	}

	rejections, err := c.recentRejections(ctx, now)
	if err != nil {
		return err
	}
	pressure := rejections >= c.cfg.RejectionThreshold
	raised := state.RaisedSince > 0

	if raised {
		dirty := monthChanged
		if pressure {
			state.LastPressureAt = now.Unix()
			dirty = true
		}
		lastPressure := time.Unix(state.LastPressureAt, 0).UTC()
		raisedSince := time.Unix(state.RaisedSince, 0).UTC()
		shouldRestore := now.Unix() >= state.RaisedUntil ||
			(!pressure && now.Sub(lastPressure) >= c.cfg.QuietPeriod && now.Sub(raisedSince) >= c.cfg.MinRaisedDuration)
		if shouldRestore {
			if err := c.patchEndpoint(ctx, c.cfg.DefaultMinCU, c.cfg.DefaultMaxCU); err != nil {
				return err
			}
			elapsed := now.Unix() - state.RaisedSince
			if elapsed > 0 {
				state.RaisedSeconds += elapsed
			}
			state.RaisedSince = 0
			state.RaisedUntil = 0
			state.CooldownUntil = now.Add(c.cfg.Cooldown).Unix()
			state.LastAction = "restored"
			state.UpdatedAt = now.Unix()
			if err := store.SaveNeonAutoRaiseState(ctx, state); err != nil {
				return err
			}
			return nil
		}
		if dirty {
			state.UpdatedAt = now.Unix()
			return store.SaveNeonAutoRaiseState(ctx, state)
		}
		return nil
	}

	if !c.cfg.Enabled {
		if monthChanged {
			state.UpdatedAt = now.Unix()
			return store.SaveNeonAutoRaiseState(ctx, state)
		}
		return nil
	}
	if now.Unix() < state.CooldownUntil || !pressure {
		if monthChanged {
			state.UpdatedAt = now.Unix()
			return store.SaveNeonAutoRaiseState(ctx, state)
		}
		return nil
	}
	if state.RaisedSeconds >= int64(c.cfg.MonthlyBudget.Seconds()) {
		return nil
	}

	previous := state
	state.RaisedSince = now.Unix()
	state.RaisedUntil = now.Add(c.cfg.MaxRaisedDuration).Unix()
	state.LastPressureAt = now.Unix()
	state.LastAction = "raising"
	state.UpdatedAt = now.Unix()
	if err := store.SaveNeonAutoRaiseState(ctx, state); err != nil {
		return err
	}
	if err := c.patchEndpoint(ctx, c.cfg.RaisedMinCU, c.cfg.RaisedMaxCU); err != nil {
		_ = store.SaveNeonAutoRaiseState(ctx, previous)
		return err
	}
	state.LastAction = "raised"
	state.UpdatedAt = now.Unix()
	if err := store.SaveNeonAutoRaiseState(ctx, state); err != nil {
		return err
	}
	log.Printf("neon auto-raise: raised endpoint range to %.2f-%.2f CU after %d rejections in %s",
		c.cfg.RaisedMinCU, c.cfg.RaisedMaxCU, rejections, c.cfg.Lookback)
	return nil
}
