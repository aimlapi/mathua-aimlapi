package reasoning

import (
	"context"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/leanverify"
)

func TestDiagnoseAndSocraticHintAcrossAllKinds(t *testing.T) {
	all, err := Catalogue()
	if err != nil {
		t.Fatalf("Catalogue: %v", err)
	}

	var assumptionEx, counterEx, proofEx *Exercise
	for i := range all {
		switch all[i].Kind {
		case KindAssumption:
			if assumptionEx == nil {
				assumptionEx = &all[i]
			}
		case KindCounterexample:
			if counterEx == nil {
				counterEx = &all[i]
			}
		case KindProofOrder:
			if proofEx == nil {
				proofEx = &all[i]
			}
		}
	}
	if assumptionEx == nil || counterEx == nil || proofEx == nil {
		t.Fatalf("expected all three exercise kinds in catalogue")
	}

	// 1. Assumption: selecting an irrelevant option yields a non-spoiling Socratic hint.
	pubA := assumptionEx.Public()
	var irrelPubID string
	for _, opt := range assumptionEx.Options {
		if assumptionEx.AssumptionRoles[opt.ID] == RoleIrrelevant {
			for _, po := range pubA.Options {
				if po.Text == opt.Text {
					irrelPubID = po.ID
					break
				}
			}
			break
		}
	}
	if irrelPubID == "" {
		t.Fatalf("no irrelevant option found on %s", assumptionEx.ID)
	}
	resA := Grade(assumptionEx, Submission{Kind: KindAssumption, Selected: []string{irrelPubID}})
	if resA.Correct {
		t.Fatalf("expected irrelevant selection to be incorrect")
	}
	if resA.SocraticHint == "" {
		t.Fatalf("expected non-empty SocraticHint on assumption miss")
	}
	diagA := Diagnose(assumptionEx, Submission{Kind: KindAssumption, Selected: []string{irrelPubID}})
	if diagA.SocraticFeedback == "" || strings.Contains(diagA.SocraticFeedback, "Still missing:") {
		t.Fatalf("SocraticFeedback must not reveal exact missing options: %q", diagA.SocraticFeedback)
	}

	// 2. Counterexample: hypotheses-fail candidate vs conclusion-holds candidate.
	pubC := counterEx.Public()
	var badHypPubID, holdsPubID string
	for _, opt := range counterEx.Options {
		v := counterEx.CounterexampleVerdicts[opt.ID]
		for _, po := range pubC.Options {
			if po.Text != opt.Text {
				continue
			}
			if !v.HypothesesHold && badHypPubID == "" {
				badHypPubID = po.ID
			}
			if v.HypothesesHold && v.ConclusionHold && holdsPubID == "" {
				holdsPubID = po.ID
			}
		}
	}
	if badHypPubID != "" {
		diag := Diagnose(counterEx, Submission{Kind: KindCounterexample, CandidateID: badHypPubID})
		if diag.ErrorClass != "hypotheses_failed" || !strings.Contains(strings.ToLower(diag.SocraticHint), "hypothes") {
			t.Fatalf("unexpected hypotheses_failed diagnosis: %+v", diag)
		}
	}
	if holdsPubID != "" {
		diag := Diagnose(counterEx, Submission{Kind: KindCounterexample, CandidateID: holdsPubID})
		if diag.ErrorClass != "conclusion_still_holds" || !strings.Contains(strings.ToLower(diag.SocraticHint), "conclusion") {
			t.Fatalf("unexpected conclusion_still_holds diagnosis: %+v", diag)
		}
	}

	// 3. Proof order: reversed order produces a SocraticHint without listing the exact reversed pair.
	pubP := proofEx.Public()
	rev := make([]string, len(pubP.Steps))
	for i := range pubP.Steps {
		rev[i] = pubP.Steps[len(pubP.Steps)-1-i].ID
	}
	diagP := Diagnose(proofEx, Submission{Kind: KindProofOrder, Order: rev})
	if diagP.Correct {
		t.Fatalf("expected reversed proof order to be incorrect")
	}
	if diagP.ErrorClass != "reversed_dependency" || diagP.SocraticHint == "" {
		t.Fatalf("expected reversed_dependency with SocraticHint, got %+v", diagP)
	}
	if strings.Contains(diagP.SocraticFeedback, "These dependencies are reversed:") {
		t.Fatalf("SocraticFeedback must not leak exact reversed dependency pairs: %q", diagP.SocraticFeedback)
	}
}

type stubFormalVerifier struct {
	res leanverify.Result
}

func (s stubFormalVerifier) Verify(_ context.Context, _ leanverify.Request) leanverify.Result {
	return s.res
}

func TestDiagnoseFormalDistinguishesEnvironmentFromMathError(t *testing.T) {
	ex, ok := Lookup("reason.formal.divides_trans")
	if !ok {
		t.Fatalf("expected reason.formal.divides_trans in catalogue")
	}

	body := "rcases hab with ⟨k, hk⟩\nrcases hbc with ⟨m, hm⟩\nrefine ⟨k * m, ?_⟩\ncalc\n  c = b * m := hm\n  _ = (a * k) * m := by rw [hk]\n  _ = a * (k * m) := by ring"
	ver := stubFormalVerifier{res: leanverify.Result{
		Verified: false,
		Feedback: "Line 7: unknown tactic",
		Diagnostics: []leanverify.Diagnostic{
			{Line: 7, Column: 25, Severity: "error", Message: "unknown tactic"},
			{Line: 7, Column: 21, Severity: "error", Message: "unsolved goals"},
		},
		Goals: []leanverify.Goal{{Target: "a * k * m = a * (k * m)"}},
	}}

	diag := DiagnoseFormal(context.Background(), ver, ex, Submission{
		Kind:      KindFormalProof,
		ProofBody: body,
	})
	if diag.ErrorClass != "missing_tactic_or_theorem" {
		t.Fatalf("expected missing_tactic_or_theorem, got %+v", diag)
	}
	if !strings.Contains(diag.Summary, "Environment limitation") {
		t.Fatalf("expected Socratic summary to distinguish environment limitation, got %q", diag.Summary)
	}
	if !strings.Contains(diag.SocraticHint, "grind") {
		t.Fatalf("expected Init/Std replacement hint in SocraticHint, got %q", diag.SocraticHint)
	}
}
