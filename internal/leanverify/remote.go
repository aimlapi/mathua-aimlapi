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
	remoteAttemptTimeout   = 9 * time.Second
	remoteMaxAttempts      = 3
	remoteRetryDelay       = 150 * time.Millisecond
)

// RemoteVerifier calls a standalone Fly.io `mathua-lean4` HTTP service with
// circuit-breaker protection, bounded cold-start retries and ADR-006
// Unavailable failover (mirroring internal/grader/sympy_remote.go).
type RemoteVerifier struct {
	endpoint string
	token    string
	client   *http.Client

	mu                  sync.Mutex
	consecutiveFailures int
	openUntil           time.Time

	verifiedTotal    atomic.Uint64
	unavailableTotal atomic.Uint64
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
		endpoint: base + "/verify",
		token:    strings.TrimSpace(token),
		client:   &http.Client{Transport: transport, Timeout: remoteAttemptTimeout},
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

// Verify posts a formal proof verification request to the remote Lean 4 service.
func (c *RemoteVerifier) Verify(ctx context.Context, req Request) Result {
	// Run static body validation locally first to save round trips and fail fast
	// on obvious syntax/policy errors.
	if err := ValidateBody(req.Body); err != nil {
		return Result{
			Verified: false,
			Feedback: err.Error(),
			Diagnostics: []Diagnostic{{
				Line:     1,
				Column:   1,
				Severity: "error",
				Message:  err.Error(),
			}},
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
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
		if err != nil {
			break
		}
		httpReq.Header.Set("Content-Type", "application/json")
		if c.token != "" {
			httpReq.Header.Set("Authorization", "Bearer "+c.token)
		}
		resp, err := c.client.Do(httpReq)
		if err != nil {
			failureFeedback = "Lean 4 verifier service is unreachable."
			if ctx.Err() != nil || attempt+1 >= remoteMaxAttempts {
				break
			}
			continue
		}
		if retryableHTTPStatus(resp.StatusCode) {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			if attempt+1 < remoteMaxAttempts && ctx.Err() == nil {
				continue
			}
			break
		}
		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			break
		}
		var out Result
		decErr := json.NewDecoder(io.LimitReader(resp.Body, 128<<10)).Decode(&out)
		resp.Body.Close()
		if decErr != nil {
			failureFeedback = "Lean 4 verifier returned an unreadable response."
			break
		}
		if out.Unavailable {
			c.recordFailure(time.Now())
			c.unavailableTotal.Add(1)
			return out
		}
		c.recordSuccess()
		if out.Verified {
			c.verifiedTotal.Add(1)
		}
		return out
	}

	c.recordFailure(time.Now())
	c.unavailableTotal.Add(1)
	return Result{
		Verified:    false,
		Unavailable: true,
		Feedback:    failureFeedback,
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
