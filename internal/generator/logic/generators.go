// Package logic generates the Wave 12 Mathematical Logic and Foundations domain.
// Every family computes a numeric count, code or finite-model quantity so the
// numeric grader can check every answer.

package logic

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type logicGen struct {
	id, label string
	kinds     [3]string
}

var logicConcepts = []logicGen{
	{id: "logic.first_order.syntax", label: "Syntax of first-order logic", kinds: [3]string{"free_variables", "formula_nodes", "binary_strings"}},
	{id: "logic.first_order.structures", label: "Structures and interpretations", kinds: [3]string{"functions", "binary_relations", "ordered_pairs"}},
	{id: "logic.first_order.assignments", label: "Variable assignments", kinds: [3]string{"functions", "subsets", "ordered_pairs"}},
	{id: "logic.first_order.satisfaction", label: "Tarski satisfaction and truth", kinds: [3]string{"implication_models", "conjunction_models", "truth_assignments"}},
	{id: "logic.first_order.consequence", label: "Validity and semantic consequence", kinds: [3]string{"truth_assignments", "implication_models", "conjunction_models"}},
	{id: "logic.first_order.soundness", label: "Soundness of proof systems", kinds: [3]string{"proof_nodes", "formula_nodes", "truth_assignments"}},
	{id: "logic.first_order.completeness", label: "Godel completeness theorem", kinds: [3]string{"truth_assignments", "subsets", "choose"}},
	{id: "logic.first_order.compactness", label: "Compactness theorem", kinds: [3]string{"choose", "subsets", "sum_range"}},
	{id: "logic.first_order.lowenheim", label: "Lowenheim-Skolem theorem", kinds: [3]string{"binary_relations", "subsets", "functions"}},
	{id: "logic.first_order.ultraproduct", label: "Ultraproducts and Los theorem", kinds: [3]string{"ordered_pairs", "functions", "choice_functions"}},
	{id: "logic.model_theory.elem_equivalence", label: "Elementary equivalence", kinds: [3]string{"binary_relations", "binary_strings", "truth_assignments"}},
	{id: "logic.model_theory.embeddings", label: "Elementary embeddings and substructures", kinds: [3]string{"injections", "ordered_pairs", "choose"}},
	{id: "logic.model_theory.quantifier_elim", label: "Quantifier elimination", kinds: [3]string{"truth_assignments", "conjunction_models", "implication_models"}},
	{id: "logic.model_theory.back_and_forth", label: "Back-and-forth method", kinds: [3]string{"injections", "ordered_pairs", "functions"}},
	{id: "logic.model_theory.categoricity", label: "Categoricity in cardinalities", kinds: [3]string{"factorial", "choose", "binary_relations"}},
	{id: "logic.model_theory.types", label: "Types and type spaces", kinds: [3]string{"truth_assignments", "subsets", "choose"}},
	{id: "logic.model_theory.saturated", label: "Saturated models", kinds: [3]string{"functions", "injections", "subsets"}},
	{id: "logic.model_theory.ominality", label: "O-minimal structures", kinds: [3]string{"divisible_count", "sum_range", "choose"}},
	{id: "logic.model_theory.definable_sets", label: "Definable sets", kinds: [3]string{"subsets", "truth_assignments", "binary_relations"}},
	{id: "logic.model_theory.decidable_theory", label: "Decidable and complete theories", kinds: [3]string{"binary_strings", "truth_assignments", "proof_nodes"}},
	{id: "logic.proof_theory.natural_deduction", label: "Natural deduction", kinds: [3]string{"proof_nodes", "formula_nodes", "sum_range"}},
	{id: "logic.proof_theory.sequent_calculus", label: "Sequent calculus", kinds: [3]string{"tree_leaves", "proof_nodes", "formula_nodes"}},
	{id: "logic.proof_theory.cut_elimination", label: "Cut elimination", kinds: [3]string{"tree_leaves", "binary_strings", "proof_nodes"}},
	{id: "logic.proof_theory.peano_axioms", label: "Peano axioms", kinds: [3]string{"linear_eval", "sum_range", "ordinal_sum"}},
	{id: "logic.proof_theory.representability", label: "Representability of recursive functions", kinds: [3]string{"godel_pair", "formula_nodes", "proof_nodes"}},
	{id: "logic.proof_theory.godel_numbering", label: "Godel numbering and diagonalization", kinds: [3]string{"godel_pair", "binary_strings", "factorial"}},
	{id: "logic.proof_theory.first_incompleteness", label: "Godel first incompleteness theorem", kinds: [3]string{"binary_strings", "truth_assignments", "formula_nodes"}},
	{id: "logic.proof_theory.second_incompleteness", label: "Godel second incompleteness theorem", kinds: [3]string{"proof_nodes", "tree_leaves", "godel_pair"}},
	{id: "logic.proof_theory.tarski_undefinability", label: "Tarski undefinability theorem", kinds: [3]string{"truth_assignments", "choose", "subsets"}},
	{id: "logic.proof_theory.lob_theorem", label: "Lob theorem", kinds: [3]string{"proof_nodes", "tree_leaves", "formula_nodes"}},
	{id: "logic.set_theory.zfc_axioms", label: "ZFC axioms", kinds: [3]string{"subsets", "ordered_pairs", "disjoint_union"}},
	{id: "logic.set_theory.ordinals", label: "Ordinals and well-ordering", kinds: [3]string{"ordinal_sum", "sum_range", "linear_eval"}},
	{id: "logic.set_theory.transfinite_induction", label: "Transfinite induction and recursion", kinds: [3]string{"linear_eval", "sum_range", "quadratic_eval"}},
	{id: "logic.set_theory.cardinals", label: "Cardinal arithmetic of sets", kinds: [3]string{"subsets", "functions", "disjoint_union"}},
	{id: "logic.set_theory.cofinality", label: "Cofinality and regular cardinals", kinds: [3]string{"choose", "sum_range", "divisible_count"}},
	{id: "logic.set_theory.axiom_of_choice", label: "Axiom of choice and equivalents", kinds: [3]string{"choice_functions", "functions", "injections"}},
	{id: "logic.set_theory.continuum_hypothesis", label: "Continuum hypothesis", kinds: [3]string{"subsets", "truth_assignments", "binary_strings"}},
	{id: "logic.set_theory.constructible", label: "Constructible universe L", kinds: [3]string{"subsets", "binary_strings", "factorial"}},
	{id: "logic.set_theory.forcing", label: "Forcing and generic extensions", kinds: [3]string{"downsets_linear", "choose", "subsets"}},
	{id: "logic.set_theory.independence_ch", label: "Independence of the continuum hypothesis", kinds: [3]string{"truth_assignments", "binary_strings", "choose"}},
	{id: "logic.computability_types.recursive_functions", label: "Recursive and computable functions", kinds: [3]string{"linear_eval", "sum_range", "quadratic_eval"}},
	{id: "logic.computability_types.turing_machines", label: "Turing machines and computability", kinds: [3]string{"tree_leaves", "binary_strings", "linear_eval"}},
	{id: "logic.computability_types.halting_problem", label: "Halting problem undecidability", kinds: [3]string{"subsets", "tree_leaves", "binary_strings"}},
	{id: "logic.computability_types.rice_theorem", label: "Rice theorem", kinds: [3]string{"choose", "subsets", "truth_assignments"}},
	{id: "logic.computability_types.turing_degrees", label: "Turing degrees", kinds: [3]string{"injections", "binary_strings", "functions"}},
	{id: "logic.computability_types.arithmetical_hierarchy", label: "Arithmetical hierarchy", kinds: [3]string{"formula_nodes", "truth_assignments", "conjunction_models"}},
	{id: "logic.computability_types.lambda_untyped", label: "Untyped lambda calculus", kinds: [3]string{"linear_eval", "formula_nodes", "binary_strings"}},
	{id: "logic.computability_types.lambda_typed", label: "Simply typed lambda calculus", kinds: [3]string{"type_cardinality", "functions", "injections"}},
	{id: "logic.computability_types.curry_howard", label: "Curry-Howard correspondence", kinds: [3]string{"proof_nodes", "formula_nodes", "type_cardinality"}},
	{id: "logic.computability_types.dependent_types", label: "Dependent types and proof assistants", kinds: [3]string{"vector_count", "type_cardinality", "functions"}},
}

func Register(reg *generator.Registry) {
	for i := range logicConcepts {
		g := &logicConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *logicGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "subsets":
		n := limit(2, 20)
		ans := 1 << n
		return mk(kind, label, kp, fmt.Sprintf("In a finite setting for %s, a set has %d elements. How many subsets does it have? (enter a number)", label, n), ans, fmt.Sprintf("A set of %d elements has 2^%d = %d subsets because each element is either included or excluded.", n, n, ans), map[string]int{"n": n})
	case "ordered_pairs":
		a := limit(2, 12)
		b := limit(2, 12)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("In a finite construction for %s, there are %d choices for the first coordinate and %d choices for the second. How many ordered pairs can be formed? (enter a number)", label, a, b), ans, fmt.Sprintf("Independent choices multiply: %d times %d = %d ordered pairs.", a, b, ans), map[string]int{"a": a, "b": b})
	case "functions":
		a := limit(2, 6)
		b := limit(2, 7)
		ans := ipow(b, a)
		return mk(kind, label, kp, fmt.Sprintf("A finite structure for %s has domain size %d and codomain size %d. How many functions are there from the domain to the codomain? (enter a number)", label, a, b), ans, fmt.Sprintf("Each of the %d inputs chooses one of %d outputs independently, giving %d to the power %d, which is %d functions.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "injections":
		n := limit(4, 14)
		k := limit(2, 4)
		ans := falling(n, k)
		return mk(kind, label, kp, fmt.Sprintf("How many injective maps go from a %d-element set into an %d-element set in a check for %s? (enter a number)", k, n, label), ans, fmt.Sprintf("Choose distinct images for the %d inputs: %d times %d minus 1 and so on for %d factors. That gives %d injections.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "binary_relations":
		n := limit(2, 5)
		k := limit(1, 4)
		ans := choose(n*n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite structure for %s has %d labeled elements. How many binary relations on it contain exactly %d ordered pairs? (enter a number)", label, n, k), ans, fmt.Sprintf("There are %d times %d possible ordered pairs, and the relation chooses %d of them, giving C(%d times %d, %d) = %d relations.", n, n, k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "truth_assignments":
		n := limit(2, 14)
		ans := 1 << n
		return mk(kind, label, kp, fmt.Sprintf("How many truth assignments are there to %d proposition letters in a case analysis for %s? (enter a number)", n, label), ans, fmt.Sprintf("Each of the %d letters is true or false, so there are 2 to the %d, which is %d assignments.", n, n, ans), map[string]int{"n": n})
	case "implication_models":
		n := limit(2, 14)
		ans := 3 * (1 << (n - 2))
		return mk(kind, label, kp, fmt.Sprintf("How many truth assignments to %d proposition letters make the formula P1 implies P2 true in a check for %s? (enter a number)", n, label), ans, fmt.Sprintf("One of the four rows for P1 and P2 violates the implication, so 3 choices remain there and the other letters are free; the count is %d.", ans), map[string]int{"n": n})
	case "conjunction_models":
		n := limit(2, 14)
		ans := 1 << (n - 2)
		return mk(kind, label, kp, fmt.Sprintf("How many truth assignments to %d proposition letters make both P1 and P2 true in a check for %s? (enter a number)", n, label), ans, fmt.Sprintf("P1 and P2 are both true and the remaining letters are free, giving %d assignments.", ans), map[string]int{"n": n})
	case "linear_eval":
		a := limit(2, 12)
		b := limit(1, 20)
		n := limit(2, 25)
		ans := a*n + b
		return mk(kind, label, kp, fmt.Sprintf("A counting rule for %s assigns value %dk + %d to a finite object of size k. What is the value at k = %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute k = %d: %d times %d plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "quadratic_eval":
		a := limit(1, 6)
		b := limit(1, 20)
		n := limit(2, 16)
		ans := a*n*n + b
		return mk(kind, label, kp, fmt.Sprintf("A measure in %s is $%dk^2 + %d$ for an object of size $k$. What is its value at $k = %d$? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute k = %d: %d times %d squared plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "sum_range":
		n := limit(5, 45)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A finite argument for %s sums the integers from 1 through %d. What is the sum? (enter a number)", label, n), ans, fmt.Sprintf("The arithmetic sum is n(n+1)/2 with n = %d, which is %d.", n, ans), map[string]int{"n": n})
	case "sum_squares":
		n := limit(3, 20)
		ans := n * (n + 1) * (2*n + 1) / 6
		return mk(kind, label, kp, fmt.Sprintf("A count in %s adds the first %d squares. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d squares is n(n+1)(2n+1)/6 = %d.", n, ans), map[string]int{"n": n})
	case "factorial":
		n := limit(3, 12)
		ans := fact(n)
		return mk(kind, label, kp, fmt.Sprintf("A finite check for %s orders %d distinct objects in a row. How many orders are possible? (enter a number)", label, n), ans, fmt.Sprintf("There are %d factorial = %d orderings.", n, ans), map[string]int{"n": n})
	case "choose":
		n := limit(6, 22)
		k := limit(2, 5)
		ans := choose(n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite set in %s has %d elements. How many subsets of size %d does it contain? (enter a number)", label, n, k), ans, fmt.Sprintf("Choose %d of the %d elements: C(%d, %d) = %d.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "binary_strings":
		n := limit(3, 14)
		ans := 1 << n
		return mk(kind, label, kp, fmt.Sprintf("A finite encoding for %s uses binary strings of length %d. How many strings are there? (enter a number)", label, n), ans, fmt.Sprintf("Each of the %d positions is 0 or 1, so there are 2 to the %d, which is %d strings.", n, n, ans), map[string]int{"n": n})
	case "divisible_count":
		n := limit(12, 120)
		d := limit(2, 9)
		ans := n / d
		return mk(kind, label, kp, fmt.Sprintf("In a finite universe of size %d used for %s, how many integers from 1 through %d are divisible by %d? (enter a number)", n, label, n, d), ans, fmt.Sprintf("Those are the multiples %d, 2 times %d, and so on up to floor(%d/%d) times %d, which gives %d numbers.", d, d, n, d, d, ans), map[string]int{"n": n, "d": d})
	case "free_variables":
		total := limit(5, 18)
		bound := limit(1, 4)
		ans := total - bound
		return mk(kind, label, kp, fmt.Sprintf("A formula studied under %s uses %d variable symbols and binds %d of them. How many variable symbols are free? (enter a number)", label, total, bound), ans, fmt.Sprintf("%d minus %d = %d free variable symbols.", total, bound, ans), map[string]int{"total": total, "bound": bound})
	case "formula_nodes":
		n := limit(2, 20)
		ans := 2*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A binary formula tree used in %s has %d internal connective nodes. How many nodes does the whole tree have? (enter a number)", label, n), ans, fmt.Sprintf("A full binary tree with %d internal nodes has %d plus 1 leaves and 2 times %d plus 1 = %d nodes in all.", n, n, n, ans), map[string]int{"n": n})
	case "proof_nodes":
		n := limit(2, 22)
		ans := 2*n - 1
		return mk(kind, label, kp, fmt.Sprintf("A binary proof tree for %s has %d leaves. How many nodes does it have in total? (enter a number)", label, n), ans, fmt.Sprintf("A full binary tree with %d leaves has %d minus 1 internal nodes, so 2 times %d minus 1 = %d nodes.", n, n, n, ans), map[string]int{"n": n})
	case "tree_leaves":
		h := limit(2, 12)
		ans := 1 << h
		return mk(kind, label, kp, fmt.Sprintf("A complete binary proof tree of height %d is used in %s. How many leaves does it have? (enter a number)", h, label), ans, fmt.Sprintf("Each level doubles the number of leaves, so height %d gives 2 to the %d, which is %d leaves.", h, h, ans), map[string]int{"h": h})
	case "ordinal_sum":
		a := limit(2, 20)
		b := limit(2, 20)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("Evaluate the sum of the finite ordinals %d + %d in the notation of %s. What is the resulting ordinal? (enter a number)", a, b, label), ans, fmt.Sprintf("On finite ordinals ordinal addition agrees with ordinary addition, so %d + %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "disjoint_union":
		a := limit(2, 22)
		b := limit(2, 22)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("Two disjoint sets in a construction for %s have sizes %d and %d. What is the size of their union? (enter a number)", label, a, b), ans, fmt.Sprintf("Disjointness makes the union size %d + %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "godel_pair":
		a := limit(1, 3)
		b := limit(1, 3)
		c := limit(1, 3)
		ans := ipow(2, a) * ipow(3, b) * ipow(5, c)
		return mk(kind, label, kp, fmt.Sprintf("Under the Godel coding used in %s, the triple $(%d, %d, %d)$ receives code $2^a \\cdot 3^b \\cdot 5^c$. What is the code? (enter a number)", label, a, b, c), ans, fmt.Sprintf("2 to the %d times 3 to the %d times 5 to the %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "compositions":
		n := limit(3, 14)
		ans := 1 << (n - 1)
		return mk(kind, label, kp, fmt.Sprintf("How many ways can a sequence of %d positions be cut into nonempty consecutive blocks in %s? (enter a number)", n, label), ans, fmt.Sprintf("There are %d minus 1 gaps where a cut may be placed, so 2 raised to %d minus 1 gives %d partitions into consecutive blocks.", n, n, ans), map[string]int{"n": n})
	case "choice_functions":
		a := limit(2, 6)
		b := limit(2, 6)
		c := limit(2, 6)
		ans := a * b * c
		return mk(kind, label, kp, fmt.Sprintf("A finite family in %s has three nonempty sets of sizes %d, %d and %d. How many choice functions select one element from each? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Independent choices multiply: %d times %d times %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "downsets_linear":
		n := limit(3, 22)
		ans := n + 1
		return mk(kind, label, kp, fmt.Sprintf("A linear forcing order for %s has %d conditions. How many downward-closed subsets does it have? (enter a number)", label, n), ans, fmt.Sprintf("A downward-closed subset of a chain is an initial segment, and there are %d plus 1 = %d choices including the empty set.", n, ans), map[string]int{"n": n})
	case "programs":
		n := limit(3, 14)
		ans := 1 << n
		return mk(kind, label, kp, fmt.Sprintf("There are %d programs in a fixed-length enumeration for %s. How many properties, that is subsets of programs, can be formed? (enter a number)", n, label), ans, fmt.Sprintf("A property chooses any subset of the %d programs, giving 2 to the %d = %d properties.", n, n, ans), map[string]int{"n": n})
	case "type_cardinality":
		a := limit(2, 6)
		b := limit(2, 7)
		ans := ipow(b, a)
		return mk(kind, label, kp, fmt.Sprintf("A function type in %s maps an %d-element type to a %d-element type. How many functions inhabit it? (enter a number)", label, a, b), ans, fmt.Sprintf("Each of the %d inputs chooses one of %d values, giving %d to the %d = %d functions.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "vector_count":
		n := limit(2, 5)
		k := limit(2, 6)
		ans := ipow(k, n)
		return mk(kind, label, kp, fmt.Sprintf("A dependent family in %s has vectors of length %d over an alphabet of %d values. How many vectors are there? (enter a number)", label, n, k), ans, fmt.Sprintf("Each of the %d positions has %d choices, so %d to the %d = %d vectors.", n, k, k, n, ans), map[string]int{"n": n, "k": k})
	case "pairs_less":
		n := limit(4, 22)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("How many unordered pairs of distinct elements can be selected from a set of %d elements in a check for %s? (enter a number)", n, label), ans, fmt.Sprintf("Choosing an unordered pair from %d elements gives C(%d, 2) = %d pairs.", n, n, ans), map[string]int{"n": n})
	}
	return mk(kind, g.label, kp, "Unknown logic family", 0, "No family was selected.", nil)
}

func limit(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + rand.Intn(hi-lo+1)
}

func ipow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func fact(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func choose(n, k int) int {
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

func falling(n, k int) int {
	out := 1
	for i := 0; i < k; i++ {
		out *= n - i
	}
	return out
}

func mk(kind, label string, kp int, question string, answer int, explanation string, params map[string]int) generator.Problem {
	facts := map[string]string{
		"kind":   kind,
		"answer": strconv.Itoa(answer),
	}
	for k, v := range params {
		facts[k] = strconv.Itoa(v)
	}
	return generator.Problem{
		Question:    question,
		Answer:      strconv.Itoa(answer),
		Explanation: explanation,
		Facts:       facts,
		KPOrdinal:   kp,
	}
}
