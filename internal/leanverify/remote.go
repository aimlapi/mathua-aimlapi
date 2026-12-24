package leanverify

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	remoteFailureThreshold = 5
	remoteCooldown         = 10 * time.Second
	remoteAttemptTimeout   = 12 * time.Second
	remoteMaxAttempts      = 3
	remoteRetryDelay       = 150 * time.Millisecond
)

// RemoteVerifier calls a standalone Fly.io `mathua-lean4` HTTP service with
// circuit-breaker protection, bounded cold-start retries and ADR-006
// Unavailable failover (mirroring internal/grader/sympy_remote.go).
type RemoteVerifier struct {
	endpoint     string
	goalEndpoint string
	token        string
	client       *http.Client

	mu                  sync.Mutex
	consecutiveFailures int
	openUntil           time.Time

	verifiedTotal      atomic.Uint64
	rejectedTotal      atomic.Uint64
	unavailableTotal   atomic.Uint64
	totalDurationNanos atomic.Uint64
}

// NewRemoteVerifier creates a remote HTTP Lean 4 verifier client.
func NewRemoteVerifier(baseURL, token string) *RemoteVerifier {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   2 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        64,
		MaxIdleConnsPerHost: 64,
		IdleConnTimeout:     90 * time.Second,
	}
	return &RemoteVerifier{
		endpoint:     base + "/verify",
		goalEndpoint: base + "/goal",
		token:        strings.TrimSpace(token),
		client:       &http.Client{Transport: transport},
	}
}

func (c *RemoteVerifier) isCircuitOpen(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.openUntil.IsZero() && now.Before(c.openUntil)
}

func (c *RemoteVerifier) recordSuccess() {
	c.mu.Lock()
	c.consecutiveFailures = 0
	c.openUntil = time.Time{}
	c.mu.Unlock()
}

func (c *RemoteVerifier) recordFailure(now time.Time) {
	c.mu.Lock()
	c.consecutiveFailures++
	if c.consecutiveFailures >= remoteFailureThreshold {
		c.openUntil = now.Add(remoteCooldown)
	}
	c.mu.Unlock()
}

func retryableHTTPStatus(status int) bool {
	return status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout
}

func waitRetry(ctx context.Context) bool {
	t := time.NewTimer(remoteRetryDelay)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func remoteAttemptTimeoutFor(profile string) time.Duration {
	if profile == ProfileMathlib {
		return 35 * time.Second
	}
	return remoteAttemptTimeout
}

// Verify posts a formal proof verification request to the remote Lean 4 service.
func (c *RemoteVerifier) Verify(ctx context.Context, req Request) Result {
	return c.verifyAt(ctx, req, c.endpoint, false)
}

// CheckGoalAtCursor posts an interactive cursor-line goal request to the
// remote /goal route and falls back to the ordinary verify route when an older
// verifier image does not expose that route.
func (c *RemoteVerifier) CheckGoalAtCursor(ctx context.Context, req Request) Result {
	if req.CursorLine <= 0 {
		return c.Verify(ctx, req)
	}
	return c.verifyAt(ctx, req, c.goalEndpoint, true)
}

func (c *RemoteVerifier) verifyAt(ctx context.Context, req Request, endpoint string, fallbackOnGoalMissing bool) Result {
	start := time.Now()
	// Run static body validation locally first to save round trips and fail fast
	// on obvious syntax/policy errors.
	if err := ValidateBodyWithDisallowed(req.Body, req.DisallowedTactics); err != nil {
		c.rejectedTotal.Add(1)
		diags := []Diagnostic{{
			Line:     1,
			Column:   1,
			Severity: "error",
			Message:  err.Error(),
		}}
		statusCat, envHint, enriched := ClassifyDiagnostics(req.Profile, req.Body, diags, nil, false)
		return Result{
			Verified:        false,
			StatusCategory:  statusCat,
			EnvironmentHint: envHint,
			Feedback:        err.Error(),
			Diagnostics:     enriched,
		}
	}

	now := time.Now()
	if c.isCircuitOpen(now) {
		c.unavailableTotal.Add(1)
		return Result{
			Verified:    false,
			Unavailable: true,
			Feedback:    "Lean 4 verifier service is temporarily unavailable.",
		}
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return Result{
			Verified:    false,
			Unavailable: true,
			Feedback:    "Could not encode Lean 4 verification request.",
		}
	}

	failureFeedback := "Lean 4 verifier service is temporarily unavailable."
	for attempt := 0; attempt < remoteMaxAttempts; attempt++ {
		if attempt > 0 && !waitRetry(ctx) {
			break
		}
		attemptCtx, cancel := context.WithTimeout(ctx, remoteAttemptTimeoutFor(req.Profile))
		httpReq, reqErr := http.NewRequestWithContext(attemptCtx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if reqErr != nil {
			cancel()
			break
		}
		httpReq.Header.Set("Content-Type", "application/json")
		if c.token != "" {
			httpReq.Header.Set("Authorization", "Bearer "+c.token)
		}
		resp, err := c.client.Do(httpReq)
		if err != nil {
			cancel()
			failureFeedback = "Lean 4 verifier service is unreachable."
			if ctx.Err() != nil || attempt+1 >= remoteMaxAttempts {
				break
			}
			continue
		}
		if fallbackOnGoalMissing && (resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed) {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			cancel()
			return c.Verify(ctx, req)
		}
		if retryableHTTPStatus(resp.StatusCode) {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			cancel()
			if attempt+1 < remoteMaxAttempts && ctx.Err() == nil {
				continue
			}
			break
		}
		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			cancel()
			break
		}
		var out Result
		decErr := json.NewDecoder(io.LimitReader(resp.Body, 128<<10)).Decode(&out)
		resp.Body.Close()
		cancel()
		if decErr != nil {
			failureFeedback = "Lean 4 verifier returned an unreadable response."
			break
		}
		if out.Unavailable {
			// A cold verifier can time out its first Mathlib attempt while the
			// machine and cache are still warming. Retry transient cold-start
			// failures inside the same call instead of returning Unavailable.
			if out.Retryable && attempt+1 < remoteMaxAttempts && ctx.Err() == nil {
				continue
			}
			c.totalDurationNanos.Add(uint64(time.Since(start).Nanoseconds()))
			c.recordFailure(time.Now())
			c.unavailableTotal.Add(1)
			return out
		}
		c.totalDurationNanos.Add(uint64(time.Since(start).Nanoseconds()))
		c.recordSuccess()
		if out.Verified {
			c.verifiedTotal.Add(1)
		} else {
			c.rejectedTotal.Add(1)
		}
		return out
	}

	c.totalDurationNanos.Add(uint64(time.Since(start).Nanoseconds()))
	c.recordFailure(time.Now())
	c.unavailableTotal.Add(1)
	return Result{
		Verified:    false,
		Unavailable: true,
		Feedback:    failureFeedback,
	}
}

// Stats reports remote verifier counters and circuit-breaker state.
func (c *RemoteVerifier) Stats() RuntimeStats {
	c.mu.Lock()
	open := !c.openUntil.IsZero() && time.Now().Before(c.openUntil)
	fails := int64(c.consecutiveFailures)
	c.mu.Unlock()
	return RuntimeStats{
		Mode:               "remote",
		Sandboxed:          true,
		CircuitOpen:        open,
		VerifiedTotal:      c.verifiedTotal.Load(),
		RejectedTotal:      c.rejectedTotal.Load(),
		UnavailableTotal:   c.unavailableTotal.Load(),
		TotalDurationNanos: c.totalDurationNanos.Load(),
		RemoteFailures:     fails,
	}
}

var (
	defaultMu        sync.Mutex
	defaultCachedURL string
	defaultInst      Verifier
)

// DefaultVerifier returns a RemoteVerifier when LEAN4_SERVICE_URL is configured,
// otherwise a LocalVerifier backed by Bubblewrap and the local Lean 4 toolchain.
func DefaultVerifier() Verifier {
	rawURL := strings.TrimRight(strings.TrimSpace(os.Getenv("LEAN4_SERVICE_URL")), "/")
	defaultMu.Lock()
	defer defaultMu.Unlock()
	if defaultInst != nil && defaultCachedURL == rawURL {
		return defaultInst
	}
	defaultCachedURL = rawURL
	if rawURL != "" {
		defaultInst = NewRemoteVerifier(rawURL, os.Getenv("LEAN4_AUTH_TOKEN"))
	} else {
		defaultInst = NewLocalVerifier(LocalConfig{})
	}
	return defaultInst
}

// Stats returns RuntimeStats for the active default verifier (local or remote).
func Stats() RuntimeStats {
	switch v := DefaultVerifier().(type) {
	case *RemoteVerifier:
		return v.Stats()
	case *LocalVerifier:
		return v.Stats()
	default:
		return RuntimeStats{Mode: "custom"}
	}
}
