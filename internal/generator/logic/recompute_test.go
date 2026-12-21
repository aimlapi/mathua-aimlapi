package logic

import (
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var logicIDs = []string{
	"logic.first_order.syntax",
	"logic.first_order.structures",
	"logic.first_order.assignments",
	"logic.first_order.satisfaction",
	"logic.first_order.consequence",
	"logic.first_order.soundness",
	"logic.first_order.completeness",
	"logic.first_order.compactness",
	"logic.first_order.lowenheim",
	"logic.first_order.ultraproduct",
	"logic.model_theory.elem_equivalence",
	"logic.model_theory.embeddings",
	"logic.model_theory.quantifier_elim",
	"logic.model_theory.back_and_forth",
	"logic.model_theory.categoricity",
	"logic.model_theory.types",
	"logic.model_theory.saturated",
	"logic.model_theory.ominality",
	"logic.model_theory.definable_sets",
	"logic.model_theory.decidable_theory",
	"logic.proof_theory.natural_deduction",
	"logic.proof_theory.sequent_calculus",
	"logic.proof_theory.cut_elimination",
	"logic.proof_theory.peano_axioms",
	"logic.proof_theory.representability",
	"logic.proof_theory.godel_numbering",
	"logic.proof_theory.first_incompleteness",
	"logic.proof_theory.second_incompleteness",
	"logic.proof_theory.tarski_undefinability",
	"logic.proof_theory.lob_theorem",
	"logic.set_theory.zfc_axioms",
	"logic.set_theory.ordinals",
	"logic.set_theory.transfinite_induction",
	"logic.set_theory.cardinals",
	"logic.set_theory.cofinality",
	"logic.set_theory.axiom_of_choice",
	"logic.set_theory.continuum_hypothesis",
	"logic.set_theory.constructible",
	"logic.set_theory.forcing",
	"logic.set_theory.independence_ch",
	"logic.computability_types.recursive_functions",
	"logic.computability_types.turing_machines",
	"logic.computability_types.halting_problem",
	"logic.computability_types.rice_theorem",
	"logic.computability_types.turing_degrees",
	"logic.computability_types.arithmetical_hierarchy",
	"logic.computability_types.lambda_untyped",
	"logic.computability_types.lambda_typed",
	"logic.computability_types.curry_howard",
	"logic.computability_types.dependent_types",
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func refFact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func refChoose(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 0; i < k; i++ {
		out = out * (n - i) / (i + 1)
	}
	return out
}

func refFalling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func factInt(t *testing.T, facts map[string]string, key string) int {
	t.Helper()
	raw, ok := facts[key]
	if !ok {
		t.Fatalf("missing fact %q in %v", key, facts)
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("bad fact %s=%q: %v", key, raw, err)
	}
	return v
}

func recomputeLogic(t *testing.T, facts map[string]string) int {
	t.Helper()
	kind := facts["kind"]
	get := func(k string) int { return factInt(t, facts, k) }
	switch kind {
	case "subsets":
		return 1 << get("n")
	case "ordered_pairs":
		return get("a") * get("b")
	case "functions":
		return refPow(get("b"), get("a"))
	case "injections":
		return refFalling(get("n"), get("k"))
	case "binary_relations":
		return refChoose(get("n")*get("n"), get("k"))
	case "truth_assignments":
		return 1 << get("n")
	case "implication_models":
		return 3 * (1 << (get("n") - 2))
	case "conjunction_models":
		return 1 << (get("n") - 2)
	case "linear_eval":
		return get("a")*get("n") + get("b")
	case "quadratic_eval":
		return get("a")*get("n")*get("n") + get("b")
	case "sum_range":
		return get("n") * (get("n") + 1) / 2
	case "sum_squares":
		return get("n") * (get("n") + 1) * (2*get("n") + 1) / 6
	case "factorial":
		return refFact(get("n"))
	case "choose":
		return refChoose(get("n"), get("k"))
	case "binary_strings":
		return 1 << get("n")
	case "divisible_count":
		return get("n") / get("d")
	case "free_variables":
		return get("total") - get("bound")
	case "formula_nodes":
		return 2*get("n") + 1
	case "proof_nodes":
		return 2*get("n") - 1
	case "tree_leaves":
		return 1 << get("h")
	case "ordinal_sum":
		return get("a") + get("b")
	case "disjoint_union":
		return get("a") + get("b")
	case "godel_pair":
		return refPow(2, get("a")) * refPow(3, get("b")) * refPow(5, get("c"))
	case "compositions":
		return 1 << (get("n") - 1)
	case "choice_functions":
		return get("a") * get("b") * get("c")
	case "downsets_linear":
		return get("n") + 1
	case "programs":
		return 1 << get("n")
	case "type_cardinality":
		return refPow(get("b"), get("a"))
	case "vector_count":
		return refPow(get("k"), get("n"))
	case "pairs_less":
		return get("n") * (get("n") - 1) / 2
	}
	t.Fatalf("unknown logic kind %q", kind)
	return 0
}

func TestLogicAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range logicIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				want := recomputeLogic(t, p.Facts)
				if p.Answer != strconv.Itoa(want) {
					t.Fatalf("%s kp%d: answer %q, recomputed %d (facts %v, question %q)", id, kp, p.Answer, want, p.Facts, p.Question)
				}
				if p.Explanation == "" || p.Question == "" {
					t.Fatalf("%s kp%d: empty question or explanation", id, kp)
				}
			}
		}
	}
}

func TestLogicOrdinalVariety(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range logicIDs {
		for kp := 1; kp <= 3; kp++ {
			seen := map[string]bool{}
			for draw := 0; draw < 200; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				seen[p.Question] = true
			}
			if len(seen) < 5 {
				t.Errorf("%s kp%d: %d distinct questions in 200 draws", id, kp, len(seen))
			}
		}
	}
}
