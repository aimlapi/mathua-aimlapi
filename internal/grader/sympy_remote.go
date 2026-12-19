package grader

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

// SymPyRuntimeStats exposes runtime metrics for Prometheus scraping.
type SymPyRuntimeStats struct {
	Mode             string
	PoolSize         int
	IdleWorkers      int
	CircuitOpen      bool
	GradedTotal      uint64
	UnavailableTotal uint64
	QueueWaitNanos   uint64
	RemoteFailures   int64
}

var (
	sympyGradedTotal      atomic.Uint64
	sympyUnavailableTotal atomic.Uint64
	sympyQueueWaitNanos   atomic.Uint64
)

type remoteSymPyClient struct {
	endpoint string
	token    string
	client   *http.Client

	mu                  sync.Mutex
	consecutiveFailures int
	openUntil           time.Time
}

const (
	remoteSymPyFailureThreshold = 5
	remoteSymPyCooldown         = 10 * time.Second
	// One attempt covers normal grading plus the HTTP service's own 2s CAS
	// timeout. The overall bound leaves room for a Fly Proxy cold start (the
	// measured wake is 2.3-2.8s) and two bounded retries before the server's
	// 20s grading deadline. Retrying is safe because /grade is pure.
	remoteSymPyAttemptTimeout = 2 * time.Second
	remoteSymPyTimeout        = 6 * time.Second
	remoteSymPyMaxAttempts    = 3
	remoteSymPyRetryDelay     = 100 * time.Millisecond
)

var (
	remoteSymPyMu        sync.Mutex
	remoteSymPyCachedURL string
	remoteSymPyInst      *remoteSymPyClient
)

func getRemoteSymPyClient() *remoteSymPyClient {
	rawURL := strings.TrimRight(strings.TrimSpace(os.Getenv("SYMPY_SERVICE_URL")), "/")
	if rawURL == "" {
		return nil
	}
	remoteSymPyMu.Lock()
	defer remoteSymPyMu.Unlock()
	if remoteSymPyInst != nil && remoteSymPyCachedURL == rawURL {
		return remoteSymPyInst
	}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   1500 * time.Millisecond,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 200,
		IdleConnTimeout:     90 * time.Second,
	}
	remoteSymPyCachedURL = rawURL
	remoteSymPyInst = &remoteSymPyClient{
		endpoint: rawURL + "/grade",
		token:    strings.TrimSpace(os.Getenv("SYMPY_AUTH_TOKEN")),
		client:   &http.Client{Transport: transport, Timeout: remoteSymPyAttemptTimeout},
	}
	return remoteSymPyInst
}

func (c *remoteSymPyClient) isCircuitOpen(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.openUntil.IsZero() && now.Before(c.openUntil)
}

func (c *remoteSymPyClient) recordSuccess() {
	c.mu.Lock()
	c.consecutiveFailures = 0
	c.openUntil = time.Time{}
	c.mu.Unlock()
}

func (c *remoteSymPyClient) recordFailure(now time.Time) {
	c.mu.Lock()
	c.consecutiveFailures++
	if c.consecutiveFailures >= remoteSymPyFailureThreshold {
		c.openUntil = now.Add(remoteSymPyCooldown)
	}
	c.mu.Unlock()
}

func remoteSymPyRetryableStatus(status int) bool {
	return status == http.StatusBadGateway || status == http.StatusGatewayTimeout
}

func waitRemoteSymPyRetry(ctx context.Context) bool {
	timer := time.NewTimer(remoteSymPyRetryDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func (c *remoteSymPyClient) Grade(ctx context.Context, expected, answer string) Result {
	now := time.Now()
	if c.isCircuitOpen(now) {
		sympyUnavailableTotal.Add(1)
		return Result{Correct: false, Score: 0, Feedback: "Grading service temporarily unavailable", Unavailable: true}
	}

	payload, err := json.Marshal(sympyRequest{
		ID:       "1",
		Expected: expected,
		Answer:   answer,
	})
	if err != nil {
		return Result{Correct: false, Score: 0, Feedback: "Internal error"}
	}

	start := time.Now()
	failureFeedback := "Grading service error"
	for attempt := 0; attempt < remoteSymPyMaxAttempts; attempt++ {
		if attempt > 0 && !waitRemoteSymPyRetry(ctx) {
			break
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
		if err != nil {
			failureFeedback = "Grading service unavailable"
			break
		}
		req.Header.Set("Content-Type", "application/json")
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		resp, err := c.client.Do(req)
		if err != nil {
			failureFeedback = "Grading service unreachable"
			if ctx.Err() != nil {
				break
			}
			if attempt+1 < remoteSymPyMaxAttempts {
				continue
			}
			break
		}
		if remoteSymPyRetryableStatus(resp.StatusCode) {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			failureFeedback = "Grading service error"
			if attempt+1 < remoteSymPyMaxAttempts && ctx.Err() == nil {
				continue
			}
			break
		}
		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
			resp.Body.Close()
			failureFeedback = "Grading service error"
			break
		}
		var out sympyResponse
		decodeErr := json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if decodeErr != nil {
			failureFeedback = "Grading service response error"
			break
		}
		sympyQueueWaitNanos.Add(uint64(time.Since(start).Nanoseconds()))
		c.recordSuccess()
		sympyGradedTotal.Add(1)
		if out.Correct {
			return Result{Correct: true, Score: 1}
		}
		fb := out.Feedback
		if fb == "" {
			fb = "Incorrect"
		}
		return Result{Correct: false, Score: 0, Feedback: fb}
	}
	sympyQueueWaitNanos.Add(uint64(time.Since(start).Nanoseconds()))
	c.recordFailure(time.Now())
	sympyUnavailableTotal.Add(1)
	return Result{Correct: false, Score: 0, Feedback: failureFeedback, Unavailable: true}
}

// SymPyStats reports current SymPy grader utilization and circuit state for /metrics.
func SymPyStats() SymPyRuntimeStats {
	if rc := getRemoteSymPyClient(); rc != nil {
		rc.mu.Lock()
		open := !rc.openUntil.IsZero() && time.Now().Before(rc.openUntil)
		fails := int64(rc.consecutiveFailures)
		rc.mu.Unlock()
		return SymPyRuntimeStats{
			Mode:             "remote",
			CircuitOpen:      open,
			GradedTotal:      sympyGradedTotal.Load(),
			UnavailableTotal: sympyUnavailableTotal.Load(),
			QueueWaitNanos:   sympyQueueWaitNanos.Load(),
			RemoteFailures:   fails,
		}
	}
	stats := SymPyRuntimeStats{
		Mode:             "local",
		GradedTotal:      sympyGradedTotal.Load(),
		UnavailableTotal: sympyUnavailableTotal.Load(),
		QueueWaitNanos:   sympyQueueWaitNanos.Load(),
	}
	if poolInstance != nil {
		stats.PoolSize = poolInstance.size
		stats.IdleWorkers = len(poolInstance.idleWorkers)
	}
	return stats
}
