package server

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/leanverify"
	"github.com/chuma-beep/mathua/internal/reasoning"
	"github.com/chuma-beep/mathua/internal/storage"
)

type stubLeanVerifier struct {
	fn func(ctx context.Context, req leanverify.Request) leanverify.Result
}

func (s stubLeanVerifier) Verify(ctx context.Context, req leanverify.Request) leanverify.Result {
	return s.fn(ctx, req)
}

func TestReasoningFormalCheckAndADR006UnavailableFailover(t *testing.T) {
	s, mux, pairA, _ := reasoningAuthMux(t)
	tokenA, studentA := splitToken(t, pairA)

	// 1. Live check returns goals/diagnostics and records ZERO reasoning_attempts.
	s.leanVerifier = stubLeanVerifier{fn: func(_ context.Context, req leanverify.Request) leanverify.Result {
		if req.TheoremName != "modus_ponens" {
			t.Errorf("unexpected theorem %q", req.TheoremName)
		}
		return leanverify.Result{
			Verified: false,
			Feedback: "Line 1: unsolved goals",
			Diagnostics: []leanverify.Diagnostic{
				{Line: 1, Column: 1, Severity: "error", Message: "unsolved goals\n⊢ P"},
			},
			Goals:     []leanverify.Goal{{Hypotheses: []string{"hp : P"}, Target: "P"}},
			ElapsedMs: 12,
		}
	}}

	status, body, raw := muxJSON(t, mux, http.MethodPost, "/api/reasoning/formal/check", tokenA, map[string]any{
		"exercise_id": "reason.formal.modus_ponens",
		"proof_body":  "apply hpq",
	})
	if status != http.StatusOK {
		t.Fatalf("formal check status = %d, body = %s", status, raw)
	}
	if body["verified"] != false || body["unavailable"] != false {
		t.Fatalf("unexpected formal check body: %v", body)
	}
	store := s.repo.(storage.ReasoningStore)
	if n, err := store.CountReasoningAttempts(studentA, "reason.formal.modus_ponens"); err != nil || n != 0 {
		t.Fatalf("live check must not record attempts; count=%d err=%v", n, err)
	}

	// 2. ADR-006: Unavailable verifier must NEVER record an attempt or penalize the learner.
	s.leanVerifier = stubLeanVerifier{fn: func(_ context.Context, _ leanverify.Request) leanverify.Result {
		return leanverify.Result{
			Verified:    false,
			Unavailable: true,
			Feedback:    "Lean 4 verifier service is temporarily unavailable.",
		}
	}}
	status, body, raw = muxJSON(t, mux, http.MethodPost, "/api/reasoning/attempts", tokenA, map[string]any{
		"exercise_id": "reason.formal.modus_ponens",
		"attempt_key": "formal-unavail-1",
		"submission": map[string]any{
			"v":          1,
			"kind":       string(reasoning.KindFormalProof),
			"proof_body": "exact hpq hp",
		},
	})
	if status != http.StatusOK {
		t.Fatalf("unavailable attempt status = %d, body = %s", status, raw)
	}
	if body["unavailable"] != true || body["correct"] != false {
		t.Fatalf("expected unavailable=true, correct=false; got %v", body)
	}
	if n, err := store.CountReasoningAttempts(studentA, "reason.formal.modus_ponens"); err != nil || n != 0 {
		t.Fatalf("ADR-006 violation: unavailable submission recorded %d attempt(s)", n)
	}

	// 3. Verified proof succeeds, records attempt and returns explanation + axioms.
	s.leanVerifier = stubLeanVerifier{fn: func(_ context.Context, _ leanverify.Request) leanverify.Result {
		return leanverify.Result{
			Verified:  true,
			Feedback:  "Lean 4 kernel verified the proof using standard axioms only.",
			Axioms:    []string{"propext"},
			ElapsedMs: 245,
		}
	}}
	status, body, raw = muxJSON(t, mux, http.MethodPost, "/api/reasoning/attempts", tokenA, map[string]any{
		"exercise_id": "reason.formal.modus_ponens",
		"attempt_key": "formal-ok-1",
		"submission": map[string]any{
			"v":          1,
			"kind":       string(reasoning.KindFormalProof),
			"proof_body": "exact hpq hp",
		},
	})
	if status != http.StatusOK {
		t.Fatalf("verified attempt status = %d, body = %s", status, raw)
	}
	if body["correct"] != true || body["score"] != float64(100) {
		t.Fatalf("expected correct=true score=100; got %v", body)
	}
	if body["explanation"] == "" {
		t.Fatalf("expected explanation on verified formal proof; got %v", body)
	}
	if n, err := store.CountReasoningAttempts(studentA, "reason.formal.modus_ponens"); err != nil || n != 1 {
		t.Fatalf("expected 1 recorded attempt; got %d err=%v", n, err)
	}
}

func TestReasoningFormalSamplerEntitlement(t *testing.T) {
	s := testServer(t)
	s.auth = auth.New(s.repo)
	s.writeLimiter = newRateLimiter(100000, 100000, 1, "")
	s.leanVerifier = stubLeanVerifier{fn: func(_ context.Context, _ leanverify.Request) leanverify.Result {
		return leanverify.Result{Verified: true, Feedback: "ok"}
	}}
	mux := http.NewServeMux()
	s.Register(mux)
	freeToken, _, err := s.auth.Signup("FreeLearner", "free_formal_learner", "Engine!n1")
	if err != nil {
		t.Fatal(err)
	}

	// Free learner can live-check the sampler formal drill.
	status, _, raw := muxJSON(t, mux, http.MethodPost, "/api/reasoning/formal/check", freeToken, map[string]any{
		"exercise_id": "reason.formal.modus_ponens",
		"proof_body":  "exact hpq hp",
	})
	if status != http.StatusOK {
		t.Fatalf("free sampler check status = %d, body = %s", status, raw)
	}

	// Non-sampler formal drill requires Mathua Plus (403).
	status, _, raw = muxJSON(t, mux, http.MethodPost, "/api/reasoning/formal/check", freeToken, map[string]any{
		"exercise_id": "reason.formal.induction_sum",
		"proof_body":  "rfl",
	})
	if status != http.StatusForbidden {
		t.Fatalf("free non-sampler check status = %d, want 403; body = %s", status, raw)
	}
}

func TestReasoningFormalEarnedReferenceProofManualChallengeAndSocratic(t *testing.T) {
	s, mux, pairA, _ := reasoningAuthMux(t)
	tokenA, _ := splitToken(t, pairA)

	var seenDisallowed []string
	s.leanVerifier = stubLeanVerifier{fn: func(_ context.Context, req leanverify.Request) leanverify.Result {
		seenDisallowed = append([]string(nil), req.DisallowedTactics...)
		if req.Body == "exact hpq hp" {
			return leanverify.Result{Verified: true, Feedback: "verified"}
		}
		return leanverify.Result{
			Verified: false,
			Feedback: "Line 1: unsolved goals",
			Goals:    []leanverify.Goal{{Hypotheses: []string{"hp : P"}, Target: "P"}},
			Diagnostics: []leanverify.Diagnostic{
				{Line: 1, Column: 1, Severity: "error", Message: "unsolved goals\n⊢ P"},
			},
		}
	}}

	// 1. Live check with manual_challenge=true forwards exercise's ManualDisallowed list.
	status, body, raw := muxJSON(t, mux, http.MethodPost, "/api/reasoning/formal/check", tokenA, map[string]any{
		"exercise_id":      "reason.formal.dot_product_comm",
		"proof_body":       "grind",
		"manual_challenge": true,
	})
	if status != http.StatusOK {
		t.Fatalf("manual check status = %d, body = %s", status, raw)
	}
	if len(seenDisallowed) == 0 {
		t.Fatalf("expected ManualDisallowed to be forwarded on manual_challenge=true")
	}
	if _, leaked := body["reference_proof"]; leaked {
		t.Fatalf("live check must never expose reference_proof")
	}

	// 2. Earned reference_proof reveal: absent on 1st and 2nd misses, revealed on 3rd miss.
	for attempt := 1; attempt <= 3; attempt++ {
		status, body, raw = muxJSON(t, mux, http.MethodPost, "/api/reasoning/attempts", tokenA, map[string]any{
			"exercise_id": "reason.formal.modus_ponens",
			"submission": map[string]any{
				"v":          1,
				"kind":       string(reasoning.KindFormalProof),
				"proof_body": "apply hpq",
			},
		})
		if status != http.StatusOK {
			t.Fatalf("attempt %d status = %d, body = %s", attempt, status, raw)
		}
		ref, _ := body["reference_proof"].(string)
		if attempt < 3 && ref != "" {
			t.Fatalf("attempt %d leaked reference_proof too early: %q", attempt, ref)
		}
		if attempt == 3 && ref == "" {
			t.Fatalf("attempt 3 should reveal reference_proof after two prior misses; body=%v", body)
		}
	}

	// 3. Lean-aware Socratic coaching uses live goal diagnosis without leaking ReferenceProof.
	status, body, raw = muxJSON(t, mux, http.MethodPost, "/api/socratic/turn", tokenA, map[string]any{
		"surface":     "reasoning",
		"exercise_id": "reason.formal.modus_ponens",
		"last_submission": map[string]any{
			"v":          1,
			"kind":       string(reasoning.KindFormalProof),
			"proof_body": "apply hpq",
		},
	})
	if status != http.StatusOK {
		t.Fatalf("socratic formal turn status = %d, body = %s", status, raw)
	}
	reply, _ := body["reply"].(string)
	if reply == "" {
		t.Fatalf("expected non-empty Socratic reply for formal proof; body=%v", body)
	}
	if reply == "exact hpq hp" {
		t.Fatalf("Socratic reply leaked exact ReferenceProof")
	}

	// 4. Prometheus /metrics exports Lean 4 counters.
	t.Setenv("MATHUA_METRICS_TOKEN", "test-metrics-token")
	metricsCode, _, metricsRaw := muxJSON(t, mux, http.MethodGet, "/metrics", "test-metrics-token", nil)
	if metricsCode != http.StatusOK {
		t.Fatalf("/metrics status = %d", metricsCode)
	}
	for _, want := range []string{
		"mathua_lean4_verified_total",
		"mathua_lean4_rejected_total",
		"mathua_lean4_unavailable_total",
	} {
		if !strings.Contains(metricsRaw, want) {
			t.Fatalf("/metrics missing %q", want)
		}
	}
}

type stubCursorVerifier struct {
	stubLeanVerifier
	cursorFn func(ctx context.Context, req leanverify.Request) leanverify.Result
}

func (s stubCursorVerifier) CheckGoalAtCursor(ctx context.Context, req leanverify.Request) leanverify.Result {
	return s.cursorFn(ctx, req)
}

func TestReasoningFormalCursorCheckForwardsCoordinatesWithoutRecording(t *testing.T) {
	s, mux, pairA, _ := reasoningAuthMux(t)
	tokenA, studentA := splitToken(t, pairA)
	var seen leanverify.Request
	s.leanVerifier = stubCursorVerifier{
		stubLeanVerifier: stubLeanVerifier{fn: func(context.Context, leanverify.Request) leanverify.Result {
			return leanverify.Result{Verified: false, Feedback: "stateless fallback"}
		}},
		cursorFn: func(_ context.Context, req leanverify.Request) leanverify.Result {
			seen = req
			return leanverify.Result{
				Verified:       false,
				StatusCategory: leanverify.CategoryUnsolvedGoal,
				Feedback:       "Line 2: unsolved goals",
				Diagnostics:    []leanverify.Diagnostic{{Line: 2, Column: 1, Severity: "error", Message: "unsolved goals"}},
				CursorGoals:    []leanverify.Goal{{Hypotheses: []string{"h : P"}, Target: "P"}},
				ElapsedMs:      15,
			}
		},
	}
	status, body, raw := muxJSON(t, mux, http.MethodPost, "/api/reasoning/formal/check", tokenA, map[string]any{
		"exercise_id":   "reason.formal.divides_trans",
		"proof_body":    "rcases hab with ⟨k, rfl⟩\nrcases hbc with ⟨m, rfl⟩",
		"cursor_line":   2,
		"cursor_column": 5,
	})
	if status != http.StatusOK {
		t.Fatalf("cursor formal check status = %d, body = %s", status, raw)
	}
	if seen.CursorLine != 2 || seen.CursorColumn != 5 {
		t.Fatalf("cursor coordinates not forwarded: %+v", seen)
	}
	if body["cursor_line"] != float64(2) {
		t.Fatalf("response missing cursor_line: %v", body)
	}
	goals, _ := body["cursor_goals"].([]any)
	if len(goals) != 1 {
		t.Fatalf("response missing cursor_goals: %v", body)
	}
	store := s.repo.(storage.ReasoningStore)
	if n, err := store.CountReasoningAttempts(studentA, "reason.formal.divides_trans"); err != nil || n != 0 {
		t.Fatalf("cursor check recorded %d attempt(s), err=%v", n, err)
	}
}
