package grader

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRemoteSymPyHTTPGraderAndCircuitBreaker(t *testing.T) {
	var hits atomic.Int32
	var failMode atomic.Bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("Authorization") != "Bearer test-sympy-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if failMode.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var req sympyRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sympyResponse{
			ID:      req.ID,
			Correct: req.Expected == "x^2 + 2*x + 1" && req.Answer == "(x+1)^2",
		})
	}))
	defer ts.Close()

	t.Setenv("SYMPY_SERVICE_URL", ts.URL)
	t.Setenv("SYMPY_AUTH_TOKEN", "test-sympy-secret")
	// Reset cached remote client after test so other tests use local mode.
	t.Cleanup(func() {
		remoteSymPyMu.Lock()
		remoteSymPyInst = nil
		remoteSymPyCachedURL = ""
		remoteSymPyMu.Unlock()
	})

	// 1. Successful remote equivalence check.
	res := gradeSymPy("x^2 + 2*x + 1", "(x+1)^2")
	if !res.Correct || res.Unavailable {
		t.Fatalf("expected remote SymPy correct, got %+v", res)
	}
	if stats := SymPyStats(); stats.Mode != "remote" || stats.CircuitOpen {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// 2. Five consecutive failures open the circuit and return Unavailable (ADR-006).
	failMode.Store(true)
	rc := getRemoteSymPyClient()
	for i := 0; i < remoteSymPyFailureThreshold; i++ {
		r := rc.Grade(context.Background(), "x^2 + 1", "x^2 + 2")
		if !r.Unavailable || r.Correct {
			t.Fatalf("attempt %d: expected Unavailable=true, got %+v", i, r)
		}
	}
	beforeOpenHits := hits.Load()
	openRes := rc.Grade(context.Background(), "x^2 + 1", "x^2 + 2")
	if !openRes.Unavailable {
		t.Fatalf("open circuit must return Unavailable=true: %+v", openRes)
	}
	if hits.Load() != beforeOpenHits {
		t.Fatalf("open circuit should short-circuit without calling upstream (hits=%d before=%d)", hits.Load(), beforeOpenHits)
	}
	if stats := SymPyStats(); !stats.CircuitOpen {
		t.Fatalf("expected CircuitOpen=true in stats")
	}
}

func TestRemoteSymPyRetriesAfterWakeError(t *testing.T) {
	var hits atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			hj, ok := w.(http.Hijacker)
			if !ok {
				t.Error("test server cannot hijack connection")
				return
			}
			conn, _, err := hj.Hijack()
			if err != nil {
				t.Errorf("hijack: %v", err)
				return
			}
			conn.Close()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sympyResponse{ID: "1", Correct: true})
	}))
	defer ts.Close()
	t.Setenv("SYMPY_SERVICE_URL", ts.URL)
	t.Setenv("SYMPY_AUTH_TOKEN", "test")
	t.Cleanup(func() {
		remoteSymPyMu.Lock()
		remoteSymPyInst = nil
		remoteSymPyCachedURL = ""
		remoteSymPyMu.Unlock()
	})
	rc := getRemoteSymPyClient()
	res := rc.Grade(context.Background(), "x", "x")
	if !res.Correct || res.Unavailable {
		t.Fatalf("result = %+v", res)
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("hits = %d, want 2 retry attempts", got)
	}
}

func TestRemoteSymPyRetriesGatewayErrorBeforeSuccess(t *testing.T) {
	var hits atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sympyResponse{ID: "1", Correct: true})
	}))
	defer ts.Close()
	t.Setenv("SYMPY_SERVICE_URL", ts.URL)
	t.Setenv("SYMPY_AUTH_TOKEN", "test")
	t.Cleanup(func() {
		remoteSymPyMu.Lock()
		remoteSymPyInst = nil
		remoteSymPyCachedURL = ""
		remoteSymPyMu.Unlock()
	})
	res := getRemoteSymPyClient().Grade(context.Background(), "x", "x")
	if !res.Correct || res.Unavailable || hits.Load() != 2 {
		t.Fatalf("result = %+v hits = %d", res, hits.Load())
	}
}

func TestRemoteSymPyRetriesAttemptTimeoutAndDoesNotRetry500(t *testing.T) {
	var timeoutHits atomic.Int32
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if timeoutHits.Add(1) == 1 {
			time.Sleep(80 * time.Millisecond)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sympyResponse{ID: "1", Correct: true})
	}))
	defer slow.Close()
	rc := &remoteSymPyClient{endpoint: slow.URL, client: &http.Client{Timeout: 40 * time.Millisecond}}
	res := rc.Grade(context.Background(), "x", "x")
	if !res.Correct || res.Unavailable || timeoutHits.Load() != 2 {
		t.Fatalf("timeout retry result = %+v hits = %d", res, timeoutHits.Load())
	}

	var errorHits atomic.Int32
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errorHits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer broken.Close()
	rc = &remoteSymPyClient{endpoint: broken.URL, client: &http.Client{Timeout: time.Second}}
	res = rc.Grade(context.Background(), "x", "x")
	if !res.Unavailable || errorHits.Load() != 1 {
		t.Fatalf("non-retryable error result = %+v hits = %d", res, errorHits.Load())
	}
}

func TestRemoteSymPyRetryHonorsCanceledContext(t *testing.T) {
	var hits atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer ts.Close()
	rc := &remoteSymPyClient{endpoint: ts.URL, client: &http.Client{Timeout: time.Second}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res := rc.Grade(ctx, "x", "x")
	if !res.Unavailable || hits.Load() != 0 {
		t.Fatalf("canceled context result = %+v hits = %d", res, hits.Load())
	}
}
