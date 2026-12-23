// Command lean4-verifier runs the standalone autoscaled Lean 4 verification
// HTTP microservice (deployed via deploy/fly.lean4.toml). It executes every
// untrusted learner proof body inside a Bubblewrap-isolated Init/Std Lean 4
// process with deterministic heartbeat, memory and wall-clock limits.
package main

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/leanverify"
)

func main() {
	host := strings.TrimSpace(os.Getenv("LEAN4_HOST"))
	if host == "" {
		host = "::"
	}
	port := strings.TrimSpace(os.Getenv("LEAN4_PORT"))
	if port == "" {
		port = "8091"
	}
	authToken := strings.TrimSpace(os.Getenv("LEAN4_AUTH_TOKEN"))

	verifier := leanverify.NewLocalVerifier(leanverify.LocalConfig{})
	ok, ver, sandboxed, detail := verifier.Health()
	mathlibReady := verifier.Stats().MathlibReady
	log.Printf("lean4-verifier starting on %s (ready=%v sandboxed=%v mathlib_ready=%v version=%q detail=%q)",
		net.JoinHostPort(host, port), ok, sandboxed, mathlibReady, ver, detail)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ready, leanVer, bwrapOn, note := verifier.Health()
		w.Header().Set("Content-Type", "application/json")
		if !ready {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":            ready,
			"sandboxed":     bwrapOn,
			"mathlib_ready": verifier.Stats().MathlibReady,
			"lean_version":  leanVer,
			"detail":        note,
		})
	})

	handleVerify := func(goal bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if authToken != "" {
				got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				if subtle.ConstantTimeCompare([]byte(got), []byte(authToken)) != 1 {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
			}
			var req leanverify.Request
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
			if err := dec.Decode(&req); err != nil {
				http.Error(w, "invalid request body", http.StatusBadRequest)
				return
			}
			var res leanverify.Result
			if goal {
				res = verifier.CheckGoalAtCursor(r.Context(), req)
			} else {
				res = verifier.Verify(r.Context(), req)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(res)
		}
	}
	mux.HandleFunc("/verify", handleVerify(false))
	mux.HandleFunc("/goal", handleVerify(true))

	srv := &http.Server{
		Addr:              net.JoinHostPort(host, port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      25 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("lean4-verifier failed: %v", err)
	}
}
