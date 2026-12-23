package reasoning

import (
	"context"
	"fmt"
	"strings"

	"github.com/chuma-beep/mathua/internal/leanverify"
)

// Grade scores one public submission against the exercise's private key. It
// never returns the key. A malformed or unknown submission scores zero rather
// than becoming unavailable: the exercise exists, so the learner gets a verdict
// they can act on.
func Grade(e *Exercise, sub Submission) Result {
	return grade(e, sub, true)
}

// Replay scores a submission that is already in the catalogue's private ids.
// The server stores that form so an operator can reproduce a verdict from
// reasoning_attempts without the per-process public-id key.
func Replay(e *Exercise, sub Submission) Result {
	return grade(e, sub, false)
}

func grade(e *Exercise, sub Submission, translate bool) Result {
	if translate {
		sub = e.translate(sub)
	}
	kind := normalizeKind(sub.Kind)
	if kind == "" {
		kind = e.Kind
	}
	if kind != e.Kind {
		return Result{Feedback: "This submission is for a different kind of exercise."}
	}
	switch e.Kind {
	case KindAssumption:
		res := gradeAssumption(e, sub)
		return withExplanation(e, res)
	case KindCounterexample:
		res := gradeCounterexample(e, sub)
		return withExplanation(e, res)
	case KindProofOrder:
		res := gradeProofOrder(e, sub)
		return withExplanation(e, res)
	case KindFormalProof:
		return GradeFormal(context.Background(), leanverify.DefaultVerifier(), e, sub)
	default:
		return Result{Feedback: "This exercise has no grader."}
	}
}

// GradeFormal verifies a KindFormalProof submission through the provided Lean 4
// verifier. Per ADR-006, infrastructure failures return Unavailable=true and
// never score as a learner miss.
func GradeFormal(ctx context.Context, verifier leanverify.Verifier, e *Exercise, sub Submission) Result {
	kind := normalizeKind(sub.Kind)
	if kind == "" {
		kind = e.Kind
	}
	if kind != KindFormalProof || e.Kind != KindFormalProof || e.Formal == nil {
		return Result{Feedback: "This submission is for a different kind of exercise."}
	}
	if len(sub.Selected) > 0 || len(sub.Order) > 0 || sub.CandidateID != "" {
		return Result{Feedback: "This exercise is answered by writing a Lean 4 proof body."}
	}
	if strings.TrimSpace(sub.ProofBody) == "" {
		return Result{
			Feedback:     "Write at least one Lean 4 tactic before submitting.",
			SocraticHint: formalSocraticHint(e, leanverify.Result{}, "", ""),
		}
	}
	if verifier == nil {
		verifier = leanverify.DefaultVerifier()
	}
	var disallowed []string
	if sub.ManualChallenge && len(e.Formal.ManualDisallowed) > 0 {
		disallowed = append([]string(nil), e.Formal.ManualDisallowed...)
	}
	leanReq := leanverify.Request{
		Profile:           e.Formal.Profile,
		Imports:           e.Formal.Imports,
		Preamble:          e.Formal.Preamble,
		Header:            e.Formal.Header,
		TheoremName:       e.Formal.TheoremName,
		GoalType:          e.Formal.GoalType,
		Body:              sub.ProofBody,
		DisallowedTactics: disallowed,
		CursorLine:        sub.CursorLine,
		CursorColumn:      sub.CursorColumn,
	}
	var vres leanverify.Result
	if sub.CursorLine > 0 {
		if inspector, ok := verifier.(leanverify.CursorInspector); ok {
			vres = inspector.CheckGoalAtCursor(ctx, leanReq)
		} else {
			vres = verifier.Verify(ctx, leanReq)
		}
	} else {
		vres = verifier.Verify(ctx, leanReq)
	}
	if vres.Unavailable {
		return Result{
			Unavailable: true,
			Feedback:    vres.Feedback,
			ElapsedMs:   vres.ElapsedMs,
		}
	}
	if vres.Verified {
		return withExplanation(e, Result{
			Correct:        true,
			StatusCategory: leanverify.CategoryVerified,
			Score:          100,
			Feedback:       vres.Feedback,
			ReferenceProof: e.Formal.ReferenceProof,
			Diagnostics:    vres.Diagnostics,
			Goals:          vres.Goals,
			CursorGoals:    vres.CursorGoals,
			Axioms:         vres.Axioms,
			ElapsedMs:      vres.ElapsedMs,
		})
	}
	statusCat := vres.StatusCategory
	envHint := vres.EnvironmentHint
	diags := vres.Diagnostics
	if statusCat == "" {
		statusCat, envHint, diags = leanverify.ClassifyDiagnostics(e.Formal.Profile, sub.ProofBody, vres.Diagnostics, vres.Goals, false)
	}
	return Result{
		Correct:         false,
		StatusCategory:  statusCat,
		EnvironmentHint: envHint,
		Score:           0,
		Feedback:        vres.Feedback,
		SocraticHint:    formalSocraticHint(e, vres, statusCat, envHint),
		Diagnostics:     diags,
		Goals:           vres.Goals,
		CursorGoals:     vres.CursorGoals,
		Axioms:          vres.Axioms,
		ElapsedMs:       vres.ElapsedMs,
	}
}

func formalSocraticHint(e *Exercise, res leanverify.Result, statusCat, envHint string) string {
	if statusCat == leanverify.CategoryMissingTactic && envHint != "" {
		return envHint
	}
	if statusCat == leanverify.CategorySyntaxError {
		return "This is a Lean syntax error rather than a mathematical error. Check delimiters, indentation and tactic structure on the flagged line."
	}
	if e.Formal != nil && len(e.Formal.TacticHints) > 0 {
		if len(res.Goals) > 0 {
			return fmt.Sprintf("Inspect the remaining goal (%s). %s", res.Goals[0].Target, e.Formal.TacticHints[0])
		}
		return e.Formal.TacticHints[0]
	}
	if len(res.Goals) > 0 {
		return fmt.Sprintf("Focus on the remaining goal %q and check which hypothesis matches its shape.", res.Goals[0].Target)
	}
	return "Check the first Lean diagnostic line and verify that each tactic matches the current goal."
}

// withExplanation attaches the exercise's private reason to a correct verdict.
// A miss stays unexplained here: the server reveals the reason only after a
// second attempt, so the first try is still an honest attempt at the argument.
func withExplanation(e *Exercise, res Result) Result {
	if res.Correct {
		res.Explanation = e.Explanation
	}
	return res
}

func gradeAssumption(e *Exercise, sub Submission) Result {
	if len(sub.Order) > 0 || sub.CandidateID != "" {
		return Result{Feedback: "This exercise is answered by selecting assumptions."}
	}
	if len(sub.Selected) == 0 {
		return Result{Feedback: "Select at least one assumption."}
	}
	known := make(map[string]bool, len(e.Options))
	for _, o := range e.Options {
		known[o.ID] = true
	}
	seen := make(map[string]bool, len(sub.Selected))
	for _, id := range sub.Selected {
		if !known[id] {
			return Result{Feedback: "The selection contains an option that is not part of this exercise."}
		}
		if seen[id] {
			return Result{Feedback: "The selection contains the same option twice."}
		}
		seen[id] = true
	}

	necessaryTotal, necessaryChosen := 0, 0
	var missing, overstrong, irrelevant []string
	for _, o := range e.Options {
		role := e.AssumptionRoles[o.ID]
		if role == RoleNecessary {
			necessaryTotal++
		}
		if !seen[o.ID] {
			if role == RoleNecessary {
				missing = append(missing, o.Text)
			}
			continue
		}
		switch role {
		case RoleNecessary:
			necessaryChosen++
		case RoleSufficient:
			overstrong = append(overstrong, o.Text)
		case RoleIrrelevant:
			irrelevant = append(irrelevant, o.Text)
		}
	}

	score := 0
	if necessaryTotal > 0 {
		score = 100 * necessaryChosen / necessaryTotal
	}
	if necessaryChosen < necessaryTotal && score > 50 {
		score = 50
	}
	score -= 5 * len(overstrong)
	score -= 10 * len(irrelevant)
	score = clamp(score)

	var b strings.Builder
	fmt.Fprintf(&b, "You selected %d of %d necessary assumptions.", necessaryChosen, necessaryTotal)
	if len(missing) > 0 {
		fmt.Fprintf(&b, " Still missing: %s.", strings.Join(missing, "; "))
	}
	if len(overstrong) > 0 {
		fmt.Fprintf(&b, " Sufficient but not necessary: %s.", strings.Join(overstrong, "; "))
	}
	if len(irrelevant) > 0 {
		fmt.Fprintf(&b, " Irrelevant to the conclusion: %s.", strings.Join(irrelevant, "; "))
	}
	if score == 100 {
		b.WriteString(" That is the complete classification.")
	}
	hint := ""
	if score < 100 {
		hint = assumptionSocraticHint(len(missing), len(overstrong), len(irrelevant))
	}
	return Result{Correct: score == 100, Score: score, Feedback: b.String(), SocraticHint: hint}
}

func gradeCounterexample(e *Exercise, sub Submission) Result {
	if len(sub.Selected) > 0 || len(sub.Order) > 0 {
		return Result{Feedback: "This exercise is answered by choosing one example."}
	}
	if strings.TrimSpace(sub.CandidateID) == "" {
		return Result{Feedback: "Choose one example."}
	}
	verdict, ok := e.CounterexampleVerdicts[sub.CandidateID]
	if !ok {
		return Result{Feedback: "That example is not part of this exercise."}
	}
	if sub.CandidateID == e.CounterexampleAnswer {
		return Result{Correct: true, Score: 100, Feedback: "This example satisfies the hypotheses and the conclusion fails, so it is a counterexample."}
	}
	if !verdict.HypothesesHold {
		return Result{
			Score:        0,
			Feedback:     "This example does not satisfy the hypotheses, so it cannot disprove the claim.",
			SocraticHint: "Check the hypotheses first: which assumption in the claim does your chosen example fail to satisfy?",
		}
	}
	return Result{
		Score:        0,
		Feedback:     "This example satisfies the hypotheses and the conclusion still holds, so it is not a counterexample.",
		SocraticHint: "The assumptions hold for this example, so check the conclusion: does it actually break the claim, or does it confirm it?",
	}
}

func gradeProofOrder(e *Exercise, sub Submission) Result {
	if len(sub.Selected) > 0 || sub.CandidateID != "" {
		return Result{Feedback: "This exercise is answered by ordering the steps."}
	}
	known := make(map[string]bool, len(e.Steps))
	for _, s := range e.Steps {
		known[s.ID] = true
	}
	seen := make(map[string]bool, len(sub.Order))
	var unexpected, repeated []string
	for _, id := range sub.Order {
		if !known[id] {
			unexpected = append(unexpected, strings.TrimPrefix(id, unknownPublicID))
			continue
		}
		if seen[id] {
			repeated = append(repeated, stepText(e, id))
			continue
		}
		seen[id] = true
	}
	var missing []string
	for _, s := range e.Steps {
		if !seen[s.ID] {
			missing = append(missing, s.Text)
		}
	}
	if len(missing) > 0 || len(unexpected) > 0 || len(repeated) > 0 {
		var b strings.Builder
		b.WriteString("The order is not a complete proof.")
		if len(missing) > 0 {
			fmt.Fprintf(&b, " Still missing: %s.", strings.Join(missing, "; "))
		}
		if len(unexpected) > 0 {
			fmt.Fprintf(&b, " Not part of this proof: %s.", strings.Join(unexpected, "; "))
		}
		if len(repeated) > 0 {
			fmt.Fprintf(&b, " Repeated: %s.", strings.Join(repeated, "; "))
		}
		return Result{Score: 0, Feedback: b.String()}
	}
	position := make(map[string]int, len(sub.Order))
	for i, id := range sub.Order {
		position[id] = i
	}
	respected := 0
	var reversed []string
	var firstPrematureStep string
	for _, d := range e.Dependencies {
		if position[d.From] < position[d.To] {
			respected++
			continue
		}
		if firstPrematureStep == "" {
			firstPrematureStep = stepText(e, d.To)
		}
		reversed = append(reversed, stepText(e, d.From)+" before "+stepText(e, d.To))
	}
	score := 100
	if len(e.Dependencies) > 0 {
		score = 100 * respected / len(e.Dependencies)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "You respected %d of %d dependencies.", respected, len(e.Dependencies))
	if len(reversed) > 0 {
		fmt.Fprintf(&b, " These dependencies are reversed: %s.", strings.Join(reversed, "; "))
	}
	if score == 100 {
		b.WriteString(" The order is a valid proof.")
	}
	hint := ""
	if score < 100 && firstPrematureStep != "" {
		hint = proofOrderSocraticHint(firstPrematureStep)
	}
	return Result{Correct: score == 100, Score: score, Feedback: b.String(), SocraticHint: hint}
}

func assumptionSocraticHint(missingCount, overstrongCount, irrelevantCount int) string {
	switch {
	case missingCount > 0 && overstrongCount == 0 && irrelevantCount == 0:
		return "At least one required hypothesis is still missing. Imagine dropping conditions one by one: where could the conclusion fail?"
	case overstrongCount > 0:
		return "At least one condition you selected is stronger than needed. Does the theorem still hold if you weaken it?"
	case irrelevantCount > 0:
		return "One of your chosen conditions is never used in the proof. If you change it, does the conclusion break?"
	default:
		return "Test each option against the claim: is it required for the conclusion, stronger than required or unused?"
	}
}

func proofOrderSocraticHint(step string) string {
	trimmed := strings.TrimSpace(step)
	if len(trimmed) > 96 {
		trimmed = strings.TrimSpace(trimmed[:93]) + "..."
	}
	return fmt.Sprintf("Look at the step %q: what earlier fact does it rely on that has not been established yet?", trimmed)
}

// Diagnose analyzes one public submission and returns a non-spoiling diagnosis
// plus Socratic prompt and first-attempt feedback. It never returns private
// option IDs, answer keys or explanations.
func Diagnose(e *Exercise, sub Submission) Diagnosis {
	translated := e.translate(sub)
	res := grade(e, translated, false)
	d := Diagnosis{
		Correct:      res.Correct,
		Score:        res.Score,
		SocraticHint: res.SocraticHint,
	}
	if res.Correct {
		d.ErrorClass = "correct"
		d.Summary = "Learner submission is already correct."
		d.SocraticFeedback = res.Feedback
		return d
	}

	switch e.Kind {
	case KindAssumption:
		seen := make(map[string]bool, len(translated.Selected))
		for _, id := range translated.Selected {
			seen[id] = true
		}
		necessaryTotal, necessaryChosen, missingCount, overstrongCount, irrelevantCount := 0, 0, 0, 0, 0
		for _, o := range e.Options {
			role := e.AssumptionRoles[o.ID]
			if role == RoleNecessary {
				necessaryTotal++
			}
			if !seen[o.ID] {
				if role == RoleNecessary {
					missingCount++
				}
				continue
			}
			switch role {
			case RoleNecessary:
				necessaryChosen++
			case RoleSufficient:
				overstrongCount++
			case RoleIrrelevant:
				irrelevantCount++
			}
		}
		if len(translated.Selected) == 0 {
			d.ErrorClass = "empty_selection"
			d.Summary = "Learner has not selected any assumption yet."
			d.SocraticHint = "Start with the conclusion of the claim: which hypothesis is strictly required so the proof cannot break?"
			d.SocraticFeedback = res.Feedback
			return d
		}
		switch {
		case missingCount > 0 && (overstrongCount > 0 || irrelevantCount > 0):
			d.ErrorClass = "mixed_assumption_errors"
			d.Summary = fmt.Sprintf("Selected %d of %d necessary assumptions; %d missing, %d overstrong, %d irrelevant.", necessaryChosen, necessaryTotal, missingCount, overstrongCount, irrelevantCount)
		case missingCount > 0:
			d.ErrorClass = "missing_necessary"
			d.Summary = fmt.Sprintf("Selected %d of %d necessary assumptions; %d necessary assumption(s) still missing.", necessaryChosen, necessaryTotal, missingCount)
		case overstrongCount > 0:
			d.ErrorClass = "overstrong_assumption"
			d.Summary = fmt.Sprintf("Selected all necessary assumptions plus %d overstrong (sufficient but unnecessary) condition(s).", overstrongCount)
		case irrelevantCount > 0:
			d.ErrorClass = "irrelevant_assumption"
			d.Summary = fmt.Sprintf("Selected %d irrelevant condition(s) that are not needed for the claim.", irrelevantCount)
		default:
			d.ErrorClass = "assumption_mismatch"
			d.Summary = "Selection does not match the necessary assumptions."
		}
		d.SocraticFeedback = fmt.Sprintf("You selected %d of %d necessary assumptions. Use the guiding question below to refine your choices.", necessaryChosen, necessaryTotal)

	case KindCounterexample:
		verdict, ok := e.CounterexampleVerdicts[translated.CandidateID]
		if !ok {
			d.ErrorClass = "no_candidate"
			d.Summary = "Learner has not chosen a valid counterexample candidate yet."
			d.SocraticHint = "To disprove a universal claim, look for an example where every hypothesis holds while the conclusion fails."
			d.SocraticFeedback = res.Feedback
			return d
		}
		if !verdict.HypothesesHold {
			d.ErrorClass = "hypotheses_failed"
			d.Summary = "Learner chose a candidate that fails at least one hypothesis of the claim."
			d.SocraticFeedback = "Not a counterexample yet. Check whether every hypothesis holds for your choice."
		} else {
			d.ErrorClass = "conclusion_still_holds"
			d.Summary = "Learner chose a candidate where the hypotheses hold and the conclusion also holds."
			d.SocraticFeedback = "Not a counterexample yet. Check whether the conclusion actually fails for your choice."
		}

	case KindProofOrder:
		if len(translated.Order) != len(e.Steps) {
			d.ErrorClass = "incomplete_order"
			d.Summary = "Learner has not placed every step of the proof yet."
			d.SocraticHint = "Place all proof steps first, starting from the given assumptions and working toward the conclusion."
			d.SocraticFeedback = res.Feedback
			return d
		}
		position := make(map[string]int, len(translated.Order))
		for i, id := range translated.Order {
			position[id] = i
		}
		respected := 0
		for _, dep := range e.Dependencies {
			if position[dep.From] < position[dep.To] {
				respected++
			}
		}
		d.ErrorClass = "reversed_dependency"
		d.Summary = fmt.Sprintf("Respected %d of %d proof dependencies; at least one step appears before a fact it depends on.", respected, len(e.Dependencies))
		d.SocraticFeedback = fmt.Sprintf("You respected %d of %d proof dependencies. Use the guiding question below to check the order.", respected, len(e.Dependencies))

	case KindFormalProof:
		if strings.TrimSpace(translated.ProofBody) == "" {
			d.ErrorClass = "empty_proof"
			d.Summary = "Learner has not written a Lean 4 proof body yet."
			d.SocraticHint = formalSocraticHint(e, leanverify.Result{}, "", "")
			d.SocraticFeedback = "Write one or more Lean 4 tactics inside the proof body, then check the goal state."
			return d
		}
		d.ErrorClass = "formal_proof_incomplete"
		d.Summary = "Learner submitted a Lean 4 proof body that did not yet verify cleanly."
		d.SocraticFeedback = res.Feedback
		if d.SocraticHint == "" {
			d.SocraticHint = formalSocraticHint(e, leanverify.Result{Goals: res.Goals}, res.StatusCategory, res.EnvironmentHint)
		}
	}

	return d
}

// DiagnoseFormal analyzes a KindFormalProof submission using the live Lean 4
// verifier to produce a non-spoiling diagnosis summary (goals and diagnostic
// error classes) for Socratic coaching. It never exposes ReferenceProof and
// degrades cleanly to static hints if the verifier is unavailable (ADR-006).
func DiagnoseFormal(ctx context.Context, verifier leanverify.Verifier, e *Exercise, sub Submission) Diagnosis {
	if e == nil || e.Kind != KindFormalProof || e.Formal == nil {
		return Diagnose(e, sub)
	}
	if strings.TrimSpace(sub.ProofBody) == "" {
		return Diagnosis{
			ErrorClass:       "empty_proof",
			Summary:          "Learner has not written a Lean 4 tactic body yet.",
			SocraticHint:     formalSocraticHint(e, leanverify.Result{}, "", ""),
			SocraticFeedback: "Write one or more Lean 4 tactics inside the proof body, then check the goal state.",
		}
	}
	res := GradeFormal(ctx, verifier, e, sub)
	if res.Unavailable {
		return Diagnosis{
			ErrorClass:       "verifier_unavailable",
			Summary:          "Lean 4 verifier is temporarily unavailable; guide the learner conceptually from the theorem statement without revealing the exact proof.",
			SocraticHint:     formalSocraticHint(e, leanverify.Result{}, "", ""),
			SocraticFeedback: res.Feedback,
		}
	}
	if res.Correct {
		return Diagnosis{
			Correct:          true,
			Score:            100,
			ErrorClass:       "correct",
			Summary:          "Learner's Lean 4 proof already verifies cleanly with standard axioms.",
			SocraticFeedback: res.Feedback,
		}
	}
	errClass := classifyFormalFailure(res)
	var sum strings.Builder
	switch res.StatusCategory {
	case leanverify.CategoryMissingTactic:
		sum.WriteString("Environment limitation (not necessarily a mathematical error): learner used a tactic or theorem unavailable in Init/Std.")
		if res.EnvironmentHint != "" {
			sum.WriteString(" Guidance: " + res.EnvironmentHint)
		}
		if len(res.Goals) > 0 {
			fmt.Fprintf(&sum, " Remaining goal target is %q.", res.Goals[0].Target)
		}
	case leanverify.CategorySyntaxError:
		sum.WriteString("Lean syntax error (not a mathematical mistake).")
		if len(res.Diagnostics) > 0 {
			first := strings.SplitN(res.Diagnostics[0].Message, "\n", 2)[0]
			if len(first) > 140 {
				first = first[:137] + "..."
			}
			fmt.Fprintf(&sum, " Line %d: %s", res.Diagnostics[0].Line, first)
		}
	default:
		if len(res.Goals) > 0 {
			fmt.Fprintf(&sum, "Learner proof has %d remaining goal(s); first goal target is %q.", len(res.Goals), res.Goals[0].Target)
		} else if len(res.Diagnostics) > 0 {
			first := strings.SplitN(res.Diagnostics[0].Message, "\n", 2)[0]
			if len(first) > 140 {
				first = first[:137] + "..."
			}
			fmt.Fprintf(&sum, "Lean 4 reported an error on line %d: %s", res.Diagnostics[0].Line, first)
		} else {
			sum.WriteString("Learner submitted a Lean 4 proof body that did not verify yet.")
		}
	}
	return Diagnosis{
		ErrorClass:       errClass,
		Summary:          sum.String(),
		SocraticHint:     res.SocraticHint,
		SocraticFeedback: res.Feedback,
	}
}

func classifyFormalFailure(res Result) string {
	switch res.StatusCategory {
	case leanverify.CategoryMissingTactic:
		return "missing_tactic_or_theorem"
	case leanverify.CategorySyntaxError:
		return "syntax_error"
	case leanverify.CategoryUnsolvedGoal:
		return "unsolved_goals"
	}
	if len(res.Goals) > 0 {
		return "unsolved_goals"
	}
	if len(res.Diagnostics) == 0 {
		return "formal_proof_incomplete"
	}
	msg := strings.ToLower(res.Diagnostics[0].Message)
	switch {
	case strings.Contains(msg, "not permitted") || strings.Contains(msg, "forbids"):
		return "disallowed_construct"
	case strings.Contains(msg, "type mismatch"):
		return "type_mismatch"
	case strings.Contains(msg, "unknown identifier") || strings.Contains(msg, "unknown tactic"):
		return "missing_tactic_or_theorem"
	case strings.Contains(msg, "unexpected token") || strings.Contains(msg, "expected"):
		return "syntax_error"
	default:
		return "tactic_failed"
	}
}

func stepText(e *Exercise, id string) string {
	for _, s := range e.Steps {
		if s.ID == id {
			return s.Text
		}
	}
	return id
}

func clamp(score int) int {
	if score < 0 {
		return 0
	}
	if score > 100 {
		return 100
	}
	return score
}
