package server

import (
	"context"
	"net/http"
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
