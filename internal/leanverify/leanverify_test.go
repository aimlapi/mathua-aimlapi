package leanverify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestValidateBodyBlocksAdversarialEscapes(t *testing.T) {
	adversarial := []struct {
		name string
		body string
	}{
		{"empty", "   \n  -- only a comment\n"},
		{"sorry", "sorry"},
		{"admit", "admit"},
		{"custom_axiom", "exact by\naxiom cheat : False\nexact False.elim cheat"},
		{"unsafe", "unsafe def x := 1"},
		{"extern_attr", "@[extern \"system\"] def pwn := 0"},
		{"implemented_by", "@[implemented_by foo] def bar := 0"},
		{"eval_cmd", "#eval IO.println \"pwn\""},
		{"import_escape", "import Mathlib\nomega"},
		{"set_option_escape", "set_option maxHeartbeats 999999999\nomega"},
		{"io_access", "let _ := IO.FS.readFile \"/etc/passwd\"\nomega"},
		{"macro_escape", "macro \"boom\" : tactic => `(tactic| sorry)"},
		{"end_namespace_escape", "end MathuaSandbox\ntheorem fake : True := trivial"},
		{"unclosed_block_comment", "omega\n/- comment out footer"},
		{"nested_unclosed_comment", "/- outer /- inner -/ still open\nomega"},
		{"nul_byte", "omega\x00"},
		{"oversized_bytes", strings.Repeat("a", MaxBodyBytes+1)},
		{"oversized_lines", strings.Repeat("omega\n", MaxBodyLines+2)},
	}

	for _, tc := range adversarial {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateBody(tc.body); err == nil {
				t.Fatalf("ValidateBody(%q) unexpectedly passed", tc.name)
			}
		})
	}

	// Legitimate comments mentioning words must not trigger false positives.
	validBodies := []string{
		"-- Avoid sorry here; apply hpq directly\nexact hpq hp",
		"/- Nested /- comment mentioning #eval and axiom -/ -/\nrcases ha with ⟨k, rfl⟩\nomega",
		"induction n with\n| zero => rfl\n| succ k ih =>\n  simp only [triSum]\n  grind",
	}
	for _, body := range validBodies {
		if err := ValidateBody(body); err != nil {
			t.Fatalf("ValidateBody rejected legitimate body %q: %v", body, err)
		}
	}
}

func TestParseOutputMapsLinesGoalsAndAxioms(t *testing.T) {
	stdout := `<stdin>:8:4: error: unsolved goals
P Q : Prop
h : P ∧ Q
⊢ Q ∧ P

<stdin>:10:0: info: 'MathuaSandbox.and_comm_prop' depends on axioms: [propext]
`
	diags, goals, axioms, sawAxiom, disallowed := ParseOutput(stdout, "", "and_comm_prop", 7, 3)
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %+v", len(diags), diags)
	}
	if diags[0].Line != 2 || diags[0].Column != 2 || diags[0].Severity != "error" {
		t.Fatalf("unexpected diagnostic mapping: %+v", diags[0])
	}
	if len(goals) != 1 || goals[0].Target != "Q ∧ P" || len(goals[0].Hypotheses) != 2 {
		t.Fatalf("unexpected parsed goals: %+v", goals)
	}
	if !sawAxiom || len(disallowed) != 0 || len(axioms) != 1 || axioms[0] != "propext" {
		t.Fatalf("unexpected axioms: saw=%v axioms=%v disallowed=%v", sawAxiom, axioms, disallowed)
	}

	// Disallowed axiom detection (sorryAx / custom axiom / Lean.trustCompiler).
	badOut := `'MathuaSandbox.foo' depends on axioms: [propext, sorryAx, EvilAxiom]`
	_, _, _, saw2, bad := ParseOutput(badOut, "", "foo", 5, 2)
	if !saw2 || len(bad) != 2 {
		t.Fatalf("expected 2 disallowed axioms, got saw=%v bad=%v", saw2, bad)
	}
}

func TestRemoteVerifierADR006UnavailableAndCircuitBreaker(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if hits.Add(1) <= 15 {
			http.Error(w, "upstream overloaded", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(Result{Verified: true, Feedback: "ok"})
	}))
	defer srv.Close()

	client := NewRemoteVerifier(srv.URL, "test-secret")
	req := Request{
		Profile:     ProfileInitStd,
		Header:      "theorem t (P : Prop) (h : P) : P := by",
		TheoremName: "t",
		GoalType:    "∀ (P : Prop), P → P",
		Body:        "exact h",
	}

	// 5 failed calls should all return Unavailable=true (ADR-006) and open the circuit.
	for i := 0; i < remoteFailureThreshold; i++ {
		res := client.Verify(context.Background(), req)
		if !res.Unavailable || res.Verified {
			t.Fatalf("call %d: expected Unavailable=true, Verified=false; got %+v", i, res)
		}
	}
	beforeOpen := hits.Load()
	resOpen := client.Verify(context.Background(), req)
	if !resOpen.Unavailable {
		t.Fatalf("expected circuit-open Unavailable=true, got %+v", resOpen)
	}
	if hits.Load() != beforeOpen {
		t.Fatalf("circuit breaker did not short-circuit HTTP call")
	}

	// Static validation still rejects sorry locally without touching the remote service.
	badReq := req
	badReq.Body = "sorry"
	resBad := client.Verify(context.Background(), badReq)
	if resBad.Unavailable || resBad.Verified {
		t.Fatalf("static sorry rejection should not be Unavailable: %+v", resBad)
	}
}

func TestLocalVerifierLiveLean4AndAdversarialProbes(t *testing.T) {
	v := NewLocalVerifier(LocalConfig{ExecTimeout: 6 * time.Second})
	ok, ver, sandboxed, detail := v.Health()
	if !ok {
		t.Skipf("local Lean 4 / bwrap unavailable in this environment (%s); skipping live kernel test", detail)
	}
	t.Logf("live Lean 4 verifier ready: %s (bwrap=%v)", ver, sandboxed)

	// 1. Valid proof verifies with standard axioms only.
	validReq := Request{
		Profile:     ProfileInitStd,
		Header:      "theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by",
		TheoremName: "modus_ponens",
		GoalType:    "∀ (P Q : Prop), P → (P → Q) → Q",
		Body:        "exact hpq hp",
	}
	res := v.Verify(context.Background(), validReq)
	if !res.Verified || res.Unavailable {
		t.Fatalf("expected valid proof to verify; got %+v", res)
	}

	// 2. Incomplete proof returns structured unsolved goals (not Unavailable).
	incompleteReq := validReq
	incompleteReq.Body = "apply hpq"
	resInc := v.Verify(context.Background(), incompleteReq)
	if resInc.Verified || resInc.Unavailable {
		t.Fatalf("expected incomplete proof to fail cleanly; got %+v", resInc)
	}
	if len(resInc.Goals) == 0 || resInc.Goals[0].Target != "P" {
		t.Fatalf("expected parsed unsolved goal 'P', got goals=%+v diags=%+v", resInc.Goals, resInc.Diagnostics)
	}

	// 3. Invalid proof returns non-Unavailable error diagnostic.
	wrongReq := Request{
		Profile:     ProfileInitStd,
		Header:      "theorem add_comm_nat (a b : Nat) : a + b = b + a := by",
		TheoremName: "add_comm_nat",
		GoalType:    "∀ (a b : Nat), a + b = b + a",
		Body:        "rfl",
	}
	resWrong := v.Verify(context.Background(), wrongReq)
	if resWrong.Verified || resWrong.Unavailable || len(resWrong.Diagnostics) == 0 {
		t.Fatalf("expected clean diagnostic rejection for wrong proof; got %+v", resWrong)
	}

	// 4. Missing Lean binary fails open as ADR-006 Unavailable.
	missing := NewLocalVerifier(LocalConfig{LeanBin: "/nonexistent/lean"})
	resMiss := missing.Verify(context.Background(), validReq)
	if !resMiss.Unavailable || resMiss.Verified {
		t.Fatalf("expected Unavailable=true when Lean binary is missing; got %+v", resMiss)
	}
}

func TestValidateBodyWithDisallowedAndStats(t *testing.T) {
	if err := ValidateBodyWithDisallowed("omega", []string{"omega", "grind"}); err == nil {
		t.Fatalf("expected manual challenge mode to reject omega")
	}
	if err := ValidateBodyWithDisallowed("-- omega in comment\nexact rfl", []string{"omega", "grind"}); err != nil {
		t.Fatalf("comment mentioning disallowed tactic should pass: %v", err)
	}
	if err := ValidateBodyWithDisallowed("omega", nil); err != nil {
		t.Fatalf("omega should pass when disallowed list is empty: %v", err)
	}

	v := NewLocalVerifier(LocalConfig{LeanBin: "/nonexistent/lean"})
	_ = v.Verify(context.Background(), Request{
		Profile:     ProfileInitStd,
		Header:      "theorem t : True := by",
		TheoremName: "t",
		GoalType:    "True",
		Body:        "sorry",
	})
	_ = v.Verify(context.Background(), Request{
		Profile:     ProfileInitStd,
		Header:      "theorem t : True := by",
		TheoremName: "t",
		GoalType:    "True",
		Body:        "trivial",
	})
	st := v.Stats()
	if st.Mode != "local" || st.RejectedTotal != 1 || st.UnavailableTotal != 1 {
		t.Fatalf("unexpected local stats: %+v", st)
	}
}

func TestClassifyDiagnosticsFiveCategories(t *testing.T) {
	// 1. Verified
	cat, hint, _ := ClassifyDiagnostics(ProfileInitStd, "exact hpq hp", nil, nil, true)
	if cat != CategoryVerified || hint != "" {
		t.Fatalf("expected verified, got cat=%q hint=%q", cat, hint)
	}

	// 2. Missing Mathlib tactic (`by ring`) with cascading `unsolved goals`
	body := "rcases hab with ⟨k, hk⟩\nrcases hbc with ⟨m, hm⟩\nrefine ⟨k * m, ?_⟩\ncalc\n  c = b * m := hm\n  _ = (a * k) * m := by rw [hk]\n  _ = a * (k * m) := by ring"
	diags := []Diagnostic{
		{Line: 7, Column: 25, Severity: "error", Message: "unknown tactic"},
		{Line: 7, Column: 21, Severity: "error", Message: "unsolved goals\n⊢ a * k * m = a * (k * m)"},
	}
	goals := []Goal{{Target: "a * k * m = a * (k * m)"}}
	cat, hint, enriched := ClassifyDiagnostics(ProfileInitStd, body, diags, goals, false)
	if cat != CategoryMissingTactic {
		t.Fatalf("expected missing_tactic, got %q", cat)
	}
	if !strings.Contains(hint, "Mathlib") || !strings.Contains(hint, "grind") {
		t.Fatalf("expected actionable Init/Std replacement hint for ring, got %q", hint)
	}
	if len(enriched) != 2 || enriched[0].Category != CategoryMissingTactic || enriched[1].Category != CategoryUnsolvedGoal {
		t.Fatalf("unexpected enriched diagnostics: %+v", enriched)
	}

	// 3. Syntax error
	cat, _, enriched = ClassifyDiagnostics(ProfileInitStd, "exact (hp", []Diagnostic{{Line: 1, Column: 10, Severity: "error", Message: "unexpected end of input; expected ')'"}}, nil, false)
	if cat != CategorySyntaxError || enriched[0].Category != CategorySyntaxError {
		t.Fatalf("expected syntax_error, got cat=%q diag=%+v", cat, enriched)
	}

	// 4. Unsolved goal only
	cat, _, enriched = ClassifyDiagnostics(ProfileInitStd, "apply hpq", []Diagnostic{{Line: 1, Column: 1, Severity: "error", Message: "unsolved goals\n⊢ P"}}, []Goal{{Target: "P"}}, false)
	if cat != CategoryUnsolvedGoal || enriched[0].Category != CategoryUnsolvedGoal {
		t.Fatalf("expected unsolved_goal, got cat=%q diag=%+v", cat, enriched)
	}

	// 5. Proof/type error
	cat, _, enriched = ClassifyDiagnostics(ProfileInitStd, "exact hp", []Diagnostic{{Line: 1, Column: 7, Severity: "error", Message: "type mismatch\n  hp\nhas type\n  P\nbut is expected to have type\n  Q"}}, nil, false)
	if cat != CategoryProofError || enriched[0].Category != CategoryProofError {
		t.Fatalf("expected proof_error, got cat=%q diag=%+v", cat, enriched)
	}
}

func TestMathlibAssembleAndLocalSandbox(t *testing.T) {
	// Reject monolithic `import Mathlib` or imports on Init/Std.
	if _, _, err := AssembleSource(Request{
		Profile:     ProfileMathlib,
		Imports:     []string{"Mathlib"},
		Header:      "theorem t : True := by",
		TheoremName: "t",
		GoalType:    "True",
		Body:        "trivial",
	}); err == nil {
		t.Fatalf("expected monolithic Mathlib import to be rejected")
	}
	if _, _, err := AssembleSource(Request{
		Profile:     ProfileInitStd,
		Imports:     []string{"Mathlib.Tactic.Ring"},
		Header:      "theorem t : True := by",
		TheoremName: "t",
		GoalType:    "True",
		Body:        "trivial",
	}); err == nil {
		t.Fatalf("expected imports in Init/Std profile to be rejected")
	}

	v := NewLocalVerifier(LocalConfig{})
	ok, _, _, _ := v.Health()
	if !ok || !v.Stats().MathlibReady {
		t.Skip("local Lean 4 + Mathlib .olean cache unavailable in this environment")
	}

	res := v.Verify(context.Background(), Request{
		Profile:     ProfileMathlib,
		Imports:     []string{"Mathlib.Data.Real.Basic", "Mathlib.Tactic.Linarith"},
		Header:      "theorem am_gm_two (x y : ℝ) : 2 * x * y ≤ x ^ 2 + y ^ 2 := by",
		TheoremName: "am_gm_two",
		GoalType:    "∀ (x y : ℝ), 2 * x * y ≤ x ^ 2 + y ^ 2",
		Body:        "nlinarith [sq_nonneg (x - y)]",
	})
	if !res.Verified || res.Unavailable || res.StatusCategory != CategoryVerified {
		t.Fatalf("expected sandboxed Mathlib proof to verify cleanly; got %+v", res)
	}
}

func TestLocalVerifierCursorGoalInspectionAndFallback(t *testing.T) {
	v := NewLocalVerifier(LocalConfig{ExecTimeout: 8 * time.Second})
	if ok, _, _, detail := v.Health(); !ok {
		t.Skipf("local Lean 4 / bwrap unavailable in this environment (%s); skipping LSP cursor test", detail)
	}

	req := Request{
		Profile:      ProfileInitStd,
		Header:       "theorem divides_trans (a b c : Int) (hab : ∃ k : Int, b = a * k) (hbc : ∃ m : Int, c = b * m) : ∃ n : Int, c = a * n := by",
		TheoremName:  "divides_trans",
		GoalType:     "∀ (a b c : Int), (∃ k : Int, b = a * k) → (∃ m : Int, c = b * m) → ∃ n : Int, c = a * n",
		Body:         "rcases hab with ⟨k, rfl⟩\nrcases hbc with ⟨m, rfl⟩\nexact ⟨k * m, by grind⟩",
		CursorLine:   2,
		CursorColumn: 1,
	}
	res := v.CheckGoalAtCursor(context.Background(), req)
	if res.Unavailable {
		t.Fatalf("cursor check returned Unavailable: %+v", res)
	}
	if len(res.CursorGoals) == 0 {
		t.Fatalf("expected intermediate tactic state at line 2, got %+v", res)
	}

	// A malformed learner body must return diagnostics without poisoning the
	// worker; the next valid check must still return a cursor goal state.
	bad := req
	bad.Body = "rcases hab with ⟨k, rfl⟩\nthisTacticDoesNotExist"
	badRes := v.CheckGoalAtCursor(context.Background(), bad)
	if badRes.Unavailable || badRes.Verified || len(badRes.Diagnostics) == 0 {
		t.Fatalf("expected clean diagnostic rejection for bad body, got %+v", badRes)
	}
	again := v.CheckGoalAtCursor(context.Background(), req)
	if again.Unavailable || len(again.CursorGoals) == 0 {
		t.Fatalf("worker did not recover after bad input: %+v", again)
	}

	// Force worker creation failure and confirm clean stateless fallback.
	oldHook := startLSPWorkerHook
	startLSPWorkerHook = func(context.Context, *LocalVerifier, string) (*lspWorker, error) {
		return nil, context.DeadlineExceeded
	}
	defer func() { startLSPWorkerHook = oldHook }()
	fallbackVerifier := NewLocalVerifier(LocalConfig{ExecTimeout: 8 * time.Second})
	fallback := fallbackVerifier.CheckGoalAtCursor(context.Background(), req)
	if fallback.Unavailable || !fallback.Verified {
		t.Fatalf("expected stateless fallback to verify complete proof, got %+v", fallback)
	}
}

func TestRemoteVerifierRoundTripsMathlibFields(t *testing.T) {
	var seen Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&seen); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(Result{
			Verified:        false,
			StatusCategory:  CategoryMissingTactic,
			EnvironmentHint: "selective import missing",
			Feedback:        "missing tactic",
		})
	}))
	defer srv.Close()

	client := NewRemoteVerifier(srv.URL, "test-secret")
	req := Request{
		Profile:     ProfileMathlib,
		Imports:     []string{"Mathlib.Tactic.Ring", "Mathlib.Data.Real.Basic"},
		Header:      "theorem t (x y : ℝ) : (x + y)^2 = x^2 + 2*x*y + y^2 := by",
		TheoremName: "t",
		GoalType:    "∀ (x y : ℝ), (x + y)^2 = x^2 + 2*x*y + y^2",
		Body:        "ring",
	}
	res := client.Verify(context.Background(), req)
	if res.Unavailable || res.Verified {
		t.Fatalf("unexpected result: %+v", res)
	}
	if seen.Profile != ProfileMathlib || len(seen.Imports) != 2 || seen.Imports[1] != "Mathlib.Data.Real.Basic" {
		t.Fatalf("remote request lost profile/imports: %+v", seen)
	}
	if res.StatusCategory != CategoryMissingTactic || res.EnvironmentHint != "selective import missing" {
		t.Fatalf("remote result lost status classification: %+v", res)
	}

	bad := req
	bad.Body = "sorry"
	badRes := client.Verify(context.Background(), bad)
	if badRes.StatusCategory != CategoryProofError || badRes.Diagnostics == nil || badRes.Diagnostics[0].Category != CategoryProofError {
		t.Fatalf("local rejection did not run diagnostic classification: %+v", badRes)
	}
}

func TestRemoteVerifierRetriesRetryableUnavailable(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		var res Result
		if n == 1 {
			res = Result{
				Unavailable: true,
				Retryable:   true,
				Feedback:    "Lean 4 verification timed out; no attempt was penalized.",
			}
		} else {
			res = Result{Verified: true, Feedback: "ok"}
		}
		_ = json.NewEncoder(w).Encode(res)
	}))
	defer srv.Close()

	client := NewRemoteVerifier(srv.URL, "test-secret")
	req := Request{
		Profile:     ProfileInitStd,
		Header:      "theorem t (P : Prop) (h : P) : P := by",
		TheoremName: "t",
		GoalType:    "P",
		Body:        "exact h",
	}
	res := client.Verify(context.Background(), req)
	if !res.Verified || res.Unavailable {
		t.Fatalf("retryable unavailable was not retried to success: %+v", res)
	}
	if got := hits.Load(); got != 2 {
		t.Fatalf("attempts = %d, want 2", got)
	}
}

func TestRemoteVerifierDoesNotRetryNonRetryableUnavailable(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(Result{
			Unavailable: true,
			Feedback:    "Mathlib 4 verification environment is not configured.",
		})
	}))
	defer srv.Close()

	client := NewRemoteVerifier(srv.URL, "test-secret")
	req := Request{
		Profile:     ProfileInitStd,
		Header:      "theorem t (P : Prop) (h : P) : P := by",
		TheoremName: "t",
		GoalType:    "P",
		Body:        "exact h",
	}
	res := client.Verify(context.Background(), req)
	if !res.Unavailable || res.Verified {
		t.Fatalf("non-retryable unavailable should be returned: %+v", res)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestRemoteMathlibTimeoutExceedsServerExecTimeout(t *testing.T) {
	clientTimeout := remoteAttemptTimeoutFor(ProfileMathlib)
	if clientTimeout <= mathlibMinExecTimeout {
		t.Fatalf("remote mathlib timeout %s must exceed local mathlib timeout %s", clientTimeout, mathlibMinExecTimeout)
	}
}
