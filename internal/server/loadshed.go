package server

import (
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

const defaultMaxInFlightRequests = 1000

var (
	loadShedInFlight   atomic.Int64
	loadShedMax        atomic.Int64
	loadShedRejected   atomic.Uint64
	loadShedDBRejected atomic.Uint64
	loadShedClassMu    sync.RWMutex
	loadShedDBClassify func(*http.Request) bool
)

// SetLoadShedDBClassifier installs the classifier that marks only
// database-capacity-related load-shed rejections for Neon auto-raise.
func SetLoadShedDBClassifier(fn func(*http.Request) bool) {
	loadShedClassMu.Lock()
	loadShedDBClassify = fn
	loadShedClassMu.Unlock()
}

func isDatabaseCapacityLoadShed(r *http.Request) bool {
	loadShedClassMu.RLock()
	fn := loadShedDBClassify
	loadShedClassMu.RUnlock()
	return fn != nil && fn(r)
}

func resolveMaxInFlight() int64 {
	raw := strings.TrimSpace(os.Getenv("MATHUA_MAX_INFLIGHT"))
	if raw == "" {
		return defaultMaxInFlightRequests
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 10 {
		return defaultMaxInFlightRequests
	}
	return v
}

// LoadShedMiddleware caps simultaneous in-flight API requests per web replica
// and fails fast with 503 + Retry-After when saturated, protecting tail latency
// and preventing cascading timeouts under extreme bursts. Health probes and
// Prometheus scrapes are always exempt.
func LoadShedMiddleware(maxInFlight int64, next http.Handler) http.Handler {
	if maxInFlight <= 0 {
		maxInFlight = resolveMaxInFlight()
	}
	loadShedMax.Store(maxInFlight)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		cur := loadShedInFlight.Add(1)
		defer loadShedInFlight.Add(-1)
		if cur > maxInFlight {
			loadShedRejected.Add(1)
			if isDatabaseCapacityLoadShed(r) {
				loadShedDBRejected.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"server busy, retry shortly"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LoadShedStats returns current in-flight count, configured cap and total shed requests.
func LoadShedStats() (inflight, max int64, rejected uint64) {
	return loadShedInFlight.Load(), loadShedMax.Load(), loadShedRejected.Load()
}

// LoadShedDBRejectedStats returns only the load-shed rejections classified as
// database-capacity related.
func LoadShedDBRejectedStats() uint64 {
	return loadShedDBRejected.Load()
}

// ResetLoadShedStats clears counters for tests.
func resetLoadShedStatsForTest() {
	loadShedInFlight.Store(0)
	loadShedMax.Store(0)
	loadShedRejected.Store(0)
	loadShedDBRejected.Store(0)
}
