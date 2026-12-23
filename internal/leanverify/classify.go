package leanverify

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Five-way verdict and diagnostic classification so learners and the Socratic
// Coach can distinguish an environment limitation (e.g. a Mathlib tactic in an
// Init/Std drill) or syntax slip from an actual mathematical proof error.
const (
	CategoryVerified      = "verified"
	CategoryUnsolvedGoal  = "unsolved_goal"
	CategoryMissingTactic = "missing_tactic"
	CategorySyntaxError   = "syntax_error"
	CategoryProofError    = "proof_error"
)

type envTacticHint struct {
	displayName string
	hint        string
}

// mathlibOnlyTactics maps well-known Mathlib tactics and commands that learners
// commonly try inside Init/Std drills to clear, actionable Init/Std guidance.
var mathlibOnlyTactics = map[string]envTacticHint{
	"ring": {
		displayName: "ring",
		hint:        "`ring` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind`, or apply standard lemmas such as `Int.mul_assoc`, `Int.mul_comm`, `Nat.add_comm` or `Nat.mul_add`.",
	},
	"ring_nf": {
		displayName: "ring_nf",
		hint:        "`ring_nf` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind` or explicit `rw` steps with `Int`/`Nat` lemmas.",
	},
	"linarith": {
		displayName: "linarith",
		hint:        "`linarith` belongs to Mathlib and is not loaded in this Init/Std drill. Try `omega` for linear arithmetic over `Nat` and `Int`, or `grind`.",
	},
	"nlinarith": {
		displayName: "nlinarith",
		hint:        "`nlinarith` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind` or `omega`.",
	},
	"norm_num": {
		displayName: "norm_num",
		hint:        "`norm_num` belongs to Mathlib and is not loaded in this Init/Std drill. Try `decide`, `omega` or `rfl`.",
	},
	"tauto": {
		displayName: "tauto",
		hint:        "`tauto` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind`, or prove the step directly with `intro`, `cases`, `constructor` and `exact`.",
	},
	"itauto": {
		displayName: "itauto",
		hint:        "`itauto` belongs to Mathlib and is not loaded in this Init/Std drill. Try `intro`, `cases`, `constructor` and `exact`.",
	},
	"use": {
		displayName: "use",
		hint:        "`use` belongs to Mathlib and is not loaded in this Init/Std drill. Supply an existential witness with `refine ⟨witness, ?_⟩` or `exact ⟨witness, proof⟩`.",
	},
	"obtain": {
		displayName: "obtain",
		hint:        "`obtain` belongs to Mathlib and is not loaded in this Init/Std drill. Unpack existential or conjunction hypotheses with `rcases h with ⟨x, hx⟩`.",
	},
	"push_neg": {
		displayName: "push_neg",
		hint:        "`push_neg` belongs to Mathlib and is not loaded in this Init/Std drill. Work directly with `intro` and `contradiction` or `cases`.",
	},
	"by_contra": {
		displayName: "by_contra",
		hint:        "`by_contra` belongs to Mathlib and is not loaded in this Init/Std drill. Use `Classical.byContradiction` or prove the goal directly with `intro` and `exfalso`.",
	},
	"contrapose": {
		displayName: "contrapose",
		hint:        "`contrapose` belongs to Mathlib and is not loaded in this Init/Std drill. Use `intro` to assume the negation and derive `False`.",
	},
	"field_simp": {
		displayName: "field_simp",
		hint:        "`field_simp` belongs to Mathlib and is not loaded in this Init/Std drill. Use `grind` or rewrite with explicit `Nat`/`Int` lemmas.",
	},
	"positivity": {
		displayName: "positivity",
		hint:        "`positivity` belongs to Mathlib and is not loaded in this Init/Std drill. Try `omega`.",
	},
	"abel": {
		displayName: "abel",
		hint:        "`abel` belongs to Mathlib and is not loaded in this Init/Std drill. Try `omega` or `grind`.",
	},
	"aesop": {
		displayName: "aesop",
		hint:        "`aesop` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind` or explicit tactic steps.",
	},
	"ext": {
		displayName: "ext",
		hint:        "`ext` belongs to Mathlib and is not loaded in this Init/Std drill. Try `funext` or `apply` with an extensionality lemma.",
	},
	"polyrith": {
		displayName: "polyrith",
		hint:        "`polyrith` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind`.",
	},
	"lia": {
		displayName: "lia",
		hint:        "`lia` is not loaded in this Init/Std drill. Try `omega` for linear arithmetic over `Nat` and `Int`.",
	},
}

var (
	unknownIdentRe = regexp.MustCompile("(?i)unknown (?:identifier|constant|tactic|namespace|field)\\s+`?'?([A-Za-z_][A-Za-z0-9_.']*)`?'?")
)

// tokenAtLineCol extracts the Lean identifier starting at (1-based) line and
// column in body, tolerating slight column drift around whitespace or `by `.
func tokenAtLineCol(body string, line, col int) string {
	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if line < 1 || line > len(lines) {
		return ""
	}
	runes := []rune(lines[line-1])
	if len(runes) == 0 {
		return ""
	}
	idx := col - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(runes) {
		idx = len(runes) - 1
	}
	// If column lands on whitespace or punctuation, advance to the next ident char.
	for idx < len(runes) && !isLeanIdentRune(runes[idx]) {
		idx++
	}
	if idx >= len(runes) {
		return ""
	}
	// Walk backward if we landed inside an identifier.
	start := idx
	for start > 0 && isLeanIdentRune(runes[start-1]) {
		start--
	}
	end := idx
	for end < len(runes) && isLeanIdentRune(runes[end]) {
		end++
	}
	return string(runes[start:end])
}

func isLeanIdentRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '\'' || r == '.'
}

// ClassifyDiagnostics annotates each diagnostic with one of the five
// categories (verified, unsolved_goal, missing_tactic, syntax_error,
// proof_error) plus actionable Init/Std replacement hints when a learner invokes
// a Mathlib tactic or unavailable theorem, and returns the overall verdict
// category and top environment hint.
func ClassifyDiagnostics(profile, body string, diags []Diagnostic, goals []Goal, verified bool) (statusCategory string, envHint string, enriched []Diagnostic) {
	if verified {
		return CategoryVerified, "", diags
	}
	isInitStd := profile == "" || profile == ProfileInitStd

	enriched = make([]Diagnostic, len(diags))
	hasMissingTactic := false
	hasSyntaxError := false
	hasProofError := false
	hasUnsolvedGoal := len(goals) > 0

	for i, d := range diags {
		item := d
		cat, suggestion := classifySingleDiagnostic(isInitStd, body, d)
		item.Category = cat
		item.Suggestion = suggestion
		enriched[i] = item

		switch cat {
		case CategoryMissingTactic:
			hasMissingTactic = true
			if envHint == "" && suggestion != "" {
				envHint = suggestion
			}
		case CategorySyntaxError:
			hasSyntaxError = true
		case CategoryUnsolvedGoal:
			hasUnsolvedGoal = true
		case CategoryProofError:
			hasProofError = true
		}
	}

	// Priority: an unavailable tactic/theorem (such as `by ring` in Init/Std)
	// often cascades into a trailing `unsolved goals` diagnostic. Surface
	// missing_tactic first so the learner knows their math is not being blamed
	// for an environment boundary.
	switch {
	case hasMissingTactic:
		statusCategory = CategoryMissingTactic
	case hasSyntaxError:
		statusCategory = CategorySyntaxError
	case hasProofError:
		statusCategory = CategoryProofError
	case hasUnsolvedGoal:
		statusCategory = CategoryUnsolvedGoal
	default:
		statusCategory = CategoryProofError
	}
	return statusCategory, envHint, enriched
}

func classifySingleDiagnostic(isInitStd bool, body string, d Diagnostic) (category string, suggestion string) {
	lower := strings.ToLower(d.Message)

	if strings.Contains(lower, "unsolved goals") {
		return CategoryUnsolvedGoal, ""
	}

	if strings.Contains(lower, "unknown tactic") ||
		strings.Contains(lower, "unknown identifier") ||
		strings.Contains(lower, "unknown constant") ||
		strings.Contains(lower, "unknown namespace") {
		tok := ""
		if m := unknownIdentRe.FindStringSubmatch(d.Message); len(m) > 1 {
			tok = m[1]
		}
		if tok == "" {
			tok = tokenAtLineCol(body, d.Line, d.Column)
		}
		if isInitStd && tok != "" {
			if known, ok := mathlibOnlyTactics[tok]; ok {
				return CategoryMissingTactic, known.hint
			}
			if strings.Contains(lower, "unknown tactic") {
				return CategoryMissingTactic, fmt.Sprintf("`%s` is not available as a tactic in this Init/Std environment. Check the unlocked tactics palette above.", tok)
			}
			return CategoryMissingTactic, fmt.Sprintf("`%s` is not in scope in this Init/Std environment. Check hypothesis names in the theorem header or standard `Nat`/`Int` lemmas.", tok)
		}
		if strings.Contains(lower, "unknown tactic") {
			return CategoryMissingTactic, "This tactic is not available in the active Lean 4 environment. Check the unlocked tactics palette above."
		}
		return CategoryMissingTactic, "This identifier or theorem is not in scope in the active Lean 4 environment."
	}

	if strings.Contains(lower, "unexpected token") ||
		strings.Contains(lower, "unexpected end of input") ||
		strings.Contains(lower, "expected token") ||
		strings.Contains(lower, "expected command") ||
		strings.Contains(lower, "expected ':='") ||
		strings.Contains(lower, "expected '=>'") ||
		strings.Contains(lower, "unclosed block comment") ||
		strings.Contains(lower, "invalid indentation") {
		return CategorySyntaxError, ""
	}

	return CategoryProofError, ""
}
