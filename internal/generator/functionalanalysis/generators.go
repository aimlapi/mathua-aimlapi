// Package functionalanalysis generates the Wave 15 Functional Analysis and Operator Theory domain.
// Every family computes a numeric count so the numeric grader can check every answer.

package functionalanalysis

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type funcAnalysisGen struct {
	id, label string
	kinds     [3]string
}

var funcAnalysisConcepts = []funcAnalysisGen{
	{id: "fa.topological_vs.locally_convex", label: "Locally convex spaces", kinds: [3]string{"linear", "disjoint", "choose_k"}},
	{id: "fa.topological_vs.seminorms", label: "Seminorms and gauges", kinds: [3]string{"symmetric", "vector_norm", "grid"}},
	{id: "fa.topological_vs.frechet", label: "Frechet spaces", kinds: [3]string{"product_three", "sum_n", "power"}},
	{id: "fa.topological_vs.dual_pairs", label: "Dual pairs", kinds: [3]string{"pairs", "functions", "grid"}},
	{id: "fa.topological_vs.weak_topology", label: "Weak topology", kinds: [3]string{"subsets", "double_plus", "linear"}},
	{id: "fa.topological_vs.weak_star_topology", label: "Weak-star topology", kinds: [3]string{"functions", "pairs", "sum_n"}},
	{id: "fa.topological_vs.alaoglu", label: "Banach-Alaoglu theorem", kinds: [3]string{"double_plus", "subsets", "product_three"}},
	{id: "fa.topological_vs.krein_milman", label: "Krein-Milman theorem", kinds: [3]string{"choose_k", "sum_three", "disjoint"}},
	{id: "fa.topological_vs.extreme_points", label: "Extreme points and faces", kinds: [3]string{"difference", "choose_k", "pairs"}},
	{id: "fa.topological_vs.reflexive", label: "Reflexive Banach spaces", kinds: [3]string{"quadratic", "functions", "subsets"}},
	{id: "fa.banach_algebras.banach_algebra", label: "Banach algebras", kinds: [3]string{"product_three", "linear", "choose_k"}},
	{id: "fa.banach_algebras.units_group", label: "Invertible group of a Banach algebra", kinds: [3]string{"power", "product_three", "difference"}},
	{id: "fa.banach_algebras.spectrum", label: "Spectrum of an element", kinds: [3]string{"subsets", "linear", "double_plus"}},
	{id: "fa.banach_algebras.resolvent", label: "Resolvent set and resolvent", kinds: [3]string{"grid", "shift_linear", "sum_n"}},
	{id: "fa.banach_algebras.spectral_radius", label: "Spectral radius formula", kinds: [3]string{"exponential", "geo_sum", "power"}},
	{id: "fa.banach_algebras.gelfand_transform", label: "Gelfand transform", kinds: [3]string{"functions", "sum_n", "pairs"}},
	{id: "fa.banach_algebras.characters", label: "Characters and maximal ideals", kinds: [3]string{"choose_k", "symmetric", "linear"}},
	{id: "fa.banach_algebras.functional_calculus", label: "Holomorphic functional calculus", kinds: [3]string{"poly_dim", "sum_sq", "quadratic"}},
	{id: "fa.banach_algebras.cstar_algebra", label: "C-star algebras", kinds: [3]string{"vector_norm", "product_three", "symmetric"}},
	{id: "fa.banach_algebras.gelfand_naimark", label: "Gelfand-Naimark theorem", kinds: [3]string{"subsets", "functions", "grid"}},
	{id: "fa.compact_fredholm.compact_operators", label: "Compact operators", kinds: [3]string{"vector_norm", "grid", "sum_n"}},
	{id: "fa.compact_fredholm.finite_rank", label: "Finite-rank approximation", kinds: [3]string{"grid", "difference", "double_plus"}},
	{id: "fa.compact_fredholm.riesz_schauder", label: "Riesz-Schauder theory", kinds: [3]string{"subsets", "sum_three", "poly_dim"}},
	{id: "fa.compact_fredholm.essential_spectrum", label: "Essential spectrum", kinds: [3]string{"difference", "sum_n", "linear"}},
	{id: "fa.compact_fredholm.fredholm_operators", label: "Fredholm operators", kinds: [3]string{"grid", "difference", "pairs"}},
	{id: "fa.compact_fredholm.fredholm_index", label: "Fredholm index", kinds: [3]string{"index", "linear", "double_plus"}},
	{id: "fa.compact_fredholm.hilbert_schmidt", label: "Hilbert-Schmidt operators", kinds: [3]string{"sum_sq", "squares", "grid"}},
	{id: "fa.compact_fredholm.trace_class", label: "Trace-class operators", kinds: [3]string{"sum_n", "geo_sum", "product_three"}},
	{id: "fa.compact_fredholm.schatten_classes", label: "Schatten classes", kinds: [3]string{"power", "sum_sq", "exponential"}},
	{id: "fa.compact_fredholm.compact_svd", label: "Singular value decomposition of compact operators", kinds: [3]string{"squares", "double_plus", "sum_three"}},
	{id: "fa.spectral_theory.adjoint_operator", label: "Adjoint operators", kinds: [3]string{"vector_norm", "pairs", "grid"}},
	{id: "fa.spectral_theory.self_adjoint", label: "Self-adjoint operators", kinds: [3]string{"symmetric", "squares", "linear"}},
	{id: "fa.spectral_theory.normal_operators", label: "Normal operators", kinds: [3]string{"vector_norm", "product_three", "sum_three"}},
	{id: "fa.spectral_theory.unitary_operators", label: "Unitary operators", kinds: [3]string{"vector_norm", "double_plus", "squares"}},
	{id: "fa.spectral_theory.symmetric_domain", label: "Symmetric operators and domain conditions", kinds: [3]string{"difference", "quadratic", "grid"}},
	{id: "fa.spectral_theory.spectral_self_adjoint", label: "Spectral theorem for bounded self-adjoint operators", kinds: [3]string{"sum_sq", "choose_k", "linear"}},
	{id: "fa.spectral_theory.spectral_normal", label: "Spectral theorem for normal operators", kinds: [3]string{"functions", "squares", "sum_n"}},
	{id: "fa.spectral_theory.projection_valued", label: "Projection-valued measures", kinds: [3]string{"subsets", "choose_k", "symmetric"}},
	{id: "fa.spectral_theory.unbounded_operators", label: "Unbounded operators", kinds: [3]string{"linear", "vector_norm", "double_plus"}},
	{id: "fa.spectral_theory.stone_theorem", label: "Stone's theorem", kinds: [3]string{"exponential", "double_plus", "pairs"}},
	{id: "fa.distributions_sobolev.test_functions", label: "Test functions", kinds: [3]string{"vanish", "poly_dim", "sum_n"}},
	{id: "fa.distributions_sobolev.distributions", label: "Distributions", kinds: [3]string{"linear", "choose_k", "pairs"}},
	{id: "fa.distributions_sobolev.distributional_derivative", label: "Distributional derivatives", kinds: [3]string{"order_mult", "difference", "linear"}},
	{id: "fa.distributions_sobolev.tempered_distributions", label: "Tempered distributions", kinds: [3]string{"poly_dim", "double_plus", "grid"}},
	{id: "fa.distributions_sobolev.fourier_tempered", label: "Fourier transform of tempered distributions", kinds: [3]string{"double_plus", "sum_n", "pairs"}},
	{id: "fa.distributions_sobolev.sobolev_spaces", label: "Sobolev spaces on domains", kinds: [3]string{"reg", "squares", "grid"}},
	{id: "fa.distributions_sobolev.sobolev_embedding", label: "Sobolev embedding theorem", kinds: [3]string{"reg", "poly_dim", "linear"}},
	{id: "fa.distributions_sobolev.rellich_kondrachov", label: "Rellich-Kondrachov theorem", kinds: [3]string{"multiples", "difference", "choose_k"}},
	{id: "fa.distributions_sobolev.lax_milgram", label: "Lax-Milgram theorem", kinds: [3]string{"quadratic", "vector_norm", "symmetric"}},
	{id: "fa.distributions_sobolev.semigroups_hille_yosida", label: "Strongly continuous semigroups and Hille-Yosida", kinds: [3]string{"exponential", "geo_sum", "sum_n"}},
}

func Register(reg *generator.Registry) {
	for i := range funcAnalysisConcepts {
		g := &funcAnalysisConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *funcAnalysisGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "subsets":
		n := limit(2, 20)
		ans := ipow(2, n)
		return mk(kind, label, kp, fmt.Sprintf("In a finite model for %s, a set has %d elements. How many subsets does it have? (enter a number)", label, n), ans, fmt.Sprintf("Each of the %d elements is either included or excluded, so there are 2 to the %d = %d subsets.", n, n, ans), map[string]int{"n": n})
	case "functions":
		a := limit(2, 6)
		b := limit(2, 7)
		ans := ipow(b, a)
		return mk(kind, label, kp, fmt.Sprintf("A finite map associated with %s has domain size %d and codomain size %d. How many functions are there? (enter a number)", label, a, b), ans, fmt.Sprintf("Each of the %d inputs chooses one of %d outputs independently, giving %d to the %d = %d functions.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "pairs":
		a := limit(2, 14)
		b := limit(2, 14)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A pairing construction in %s offers %d choices for the first slot and %d choices for the second slot. How many ordered pairs can be formed? (enter a number)", label, a, b), ans, fmt.Sprintf("The slots are chosen independently, so the number of ordered pairs is %d times %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "linear":
		a := limit(2, 12)
		b := limit(1, 20)
		n := limit(2, 25)
		ans := a*n + b
		return mk(kind, label, kp, fmt.Sprintf("A finite growth rule in %s has value %d times the size plus %d. What is the value when the size is %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the size %d: %d times %d plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "quadratic":
		a := limit(1, 6)
		b := limit(1, 20)
		n := limit(2, 16)
		ans := a*n*n + b
		return mk(kind, label, kp, fmt.Sprintf("A finite quadratic count in %s has value %d times the square of the size plus %d. What is the value at size %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the size %d: %d times %d squared plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "sum_n":
		n := limit(5, 45)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A finite sum in %s adds the integers from 1 through %d. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The arithmetic sum formula gives %d times %d plus 1 divided by 2 = %d.", n, n, ans), map[string]int{"n": n})
	case "sum_sq":
		n := limit(3, 20)
		ans := n * (n + 1) * (2*n + 1) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite energy count in %s adds the squares of the first %d positive integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d squares is %d times %d plus 1 times twice %d plus 1 divided by 6 = %d.", n, n, n, n, ans), map[string]int{"n": n})
	case "choose_k":
		n := limit(6, 22)
		k := limit(2, 5)
		ans := choose(n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite set in %s has %d elements. How many subsets of size %d does it contain? (enter a number)", label, n, k), ans, fmt.Sprintf("Choosing %d elements from %d gives the binomial coefficient for %d choose %d, which is %d.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "power":
		b := limit(2, 7)
		n := limit(2, 8)
		ans := ipow(b, n)
		return mk(kind, label, kp, fmt.Sprintf("A finite encoding in %s uses strings of length %d over an alphabet of %d symbols. How many strings are there? (enter a number)", label, n, b), ans, fmt.Sprintf("Each of the %d positions has %d choices, giving %d to the %d = %d strings.", n, b, b, n, ans), map[string]int{"b": b, "n": n})
	case "multiples":
		n := limit(12, 120)
		d := limit(2, 9)
		ans := n / d
		return mk(kind, label, kp, fmt.Sprintf("In a finite model of size %d for %s, how many positive integers up to %d are divisible by %d? (enter a number)", n, label, n, d), ans, fmt.Sprintf("The divisible integers are the multiples of %d up to %d, and there are %d such multiples.", d, n, ans), map[string]int{"n": n, "d": d})
	case "disjoint":
		a := limit(2, 22)
		b := limit(2, 22)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("Two disjoint parts of a construction in %s have sizes %d and %d. What is the size of their union? (enter a number)", label, a, b), ans, fmt.Sprintf("Disjointness makes the union size %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "difference":
		n := limit(6, 30)
		k := limit(1, 4)
		ans := n - k
		return mk(kind, label, kp, fmt.Sprintf("A space in %s has dimension %d and %d independent conditions are imposed. What is the resulting dimension? (enter a number)", label, n, k), ans, fmt.Sprintf("Each independent condition lowers the dimension by one, so the result is %d minus %d = %d.", n, k, ans), map[string]int{"n": n, "k": k})
	case "grid":
		a := limit(2, 12)
		b := limit(2, 12)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A finite array associated with %s has %d rows and %d columns. How many entries does it have? (enter a number)", label, a, b), ans, fmt.Sprintf("The entries fill %d rows of %d columns, giving %d times %d = %d entries.", a, b, a, b, ans), map[string]int{"a": a, "b": b})
	case "symmetric":
		n := limit(2, 14)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A symmetric matrix in a finite check for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A symmetric matrix is fixed by its diagonal and upper triangle, giving %d times %d plus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "poly_dim":
		n := limit(2, 25)
		ans := n + 1
		return mk(kind, label, kp, fmt.Sprintf("A polynomial space in %s consists of polynomials of degree at most %d. What is its dimension? (enter a number)", label, n), ans, fmt.Sprintf("Coefficients run from degree 0 through degree %d, which gives %d plus 1 = %d basis monomials.", n, n, ans), map[string]int{"n": n})
	case "scalar_degree":
		a := limit(2, 9)
		b := limit(2, 9)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A symbol in %s transforms with weight %d in one factor and weight %d in a second factor. What is the combined weight? (enter a number)", label, a, b), ans, fmt.Sprintf("Weights add when symbols combine into a tensor product, so the combined weight is %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "vector_norm":
		a := limit(1, 12)
		b := limit(1, 12)
		ans := a*a + b*b
		return mk(kind, label, kp, fmt.Sprintf("A vector in a finite coordinate model for %s has coordinates %d and %d. What is its squared Euclidean norm? (enter a number)", label, a, b), ans, fmt.Sprintf("Sum the squares of the coordinates: %d squared plus %d squared = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "sum_three":
		a := limit(1, 10)
		b := limit(1, 10)
		c := limit(1, 10)
		ans := a + b + c
		return mk(kind, label, kp, fmt.Sprintf("A decomposition in %s splits a space into three parts of dimensions %d, %d and %d. What is the total dimension? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Dimensions add across a direct sum, so the total is %d plus %d plus %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "product_three":
		a := limit(2, 8)
		b := limit(2, 8)
		c := limit(2, 8)
		ans := a * b * c
		return mk(kind, label, kp, fmt.Sprintf("A finite family in %s has three independent label sets of sizes %d, %d and %d. How many combined labels are possible? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Independent choices multiply: %d times %d times %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "squares":
		n := limit(2, 15)
		ans := n * n
		return mk(kind, label, kp, fmt.Sprintf("A finite operator model for %s acts on a space with %d basis vectors in each of %d directions. How many ordered basis pairs are there? (enter a number)", label, n, n), ans, fmt.Sprintf("%d choices in each of two slots gives %d times %d = %d pairs.", n, n, n, ans), map[string]int{"n": n})
	case "double_plus":
		n := limit(2, 25)
		ans := 2*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite band in %s has mode indices from minus %d through %d. How many indices are there? (enter a number)", label, n, n), ans, fmt.Sprintf("There are %d negative indices, one zero index and %d positive indices, giving 2 times %d plus 1 = %d indices.", n, n, n, ans), map[string]int{"n": n})
	case "shift_linear":
		a := limit(2, 12)
		b := limit(2, 12)
		ans := a*b + 1
		return mk(kind, label, kp, fmt.Sprintf("A shifted state count in %s multiplies %d modes by %d channels and adds one vacuum state. How many states are there? (enter a number)", label, a, b), ans, fmt.Sprintf("Multiply the mode count by the channel count and add the vacuum: %d times %d plus 1 = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "exponential":
		a := limit(2, 6)
		n := limit(2, 7)
		ans := ipow(a, n)
		return mk(kind, label, kp, fmt.Sprintf("An iterated finite construction in %s doubles a branch into %d branches for %d stages. How many leaves are produced? (enter a number)", label, a, n), ans, fmt.Sprintf("Each of the %d stages multiplies the count by %d, giving %d to the %d = %d leaves.", n, a, a, n, ans), map[string]int{"a": a, "n": n})
	case "geo_sum":
		a := limit(2, 6)
		n := limit(2, 7)
		ans := (ipow(a, n) - 1) / (a - 1)
		return mk(kind, label, kp, fmt.Sprintf("A geometric series in %s sums the powers of %d from exponent 0 through exponent %d minus 1. What is the sum? (enter a number)", label, a, n), ans, fmt.Sprintf("The geometric sum is one plus %d plus up to %d to the %d minus 1, which equals %d.", a, a, n, ans), map[string]int{"a": a, "n": n})
	case "index":
		a := limit(2, 15)
		b := limit(2, 15)
		ans := a - b
		return mk(kind, label, kp, fmt.Sprintf("A Fredholm-type map in %s has kernel dimension %d and cokernel dimension %d. What is its index? (enter a number)", label, a, b), ans, fmt.Sprintf("The index is kernel dimension minus cokernel dimension, so %d minus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "rank_sum":
		a := limit(2, 15)
		b := limit(1, 5)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("A finite operator in %s has rank %d and a nullity contribution of %d. What is the sum of the two counts? (enter a number)", label, a, b), ans, fmt.Sprintf("Add the two counts: %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "reg":
		a := limit(1, 8)
		b := limit(1, 6)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("A derivative estimate in %s trades %d derivative orders for %d orders of integrability gain. What is the resulting regularity order? (enter a number)", label, b, a), ans, fmt.Sprintf("Add the two regularity contributions: %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "order_mult":
		a := limit(1, 10)
		b := limit(1, 6)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A distributional derivative in %s applies order %d to a test function with %d vanishing factors. How many total derivative factors result? (enter a number)", label, b, a), ans, fmt.Sprintf("Multiply the order by the factor count: %d times %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "vanish":
		n := limit(5, 20)
		r := limit(1, 4)
		ans := n - r
		return mk(kind, label, kp, fmt.Sprintf("A test function in %s has %d independent coefficients and %d vanishing conditions are imposed. How many free coefficients remain? (enter a number)", label, n, r), ans, fmt.Sprintf("Remove one degree of freedom per condition: %d minus %d = %d free coefficients.", n, r, ans), map[string]int{"n": n, "r": r})
	case "binom_small":
		n := limit(3, 15)
		ans := choose(n, 2)
		return mk(kind, label, kp, fmt.Sprintf("A finite family in %s chooses an unordered pair from %d labeled states. How many pairs are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of unordered pairs from %d states is %d times %d minus 1 divided by 2 = %d.", n, n, n, ans), map[string]int{"n": n})
	case "half_cube":
		n := limit(2, 10)
		ans := n * (n + 1) * (n + 2) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite simplex count in %s chooses a triple of nonnegative integers summing to %d. How many triples are there? (enter a number)", label, n), ans, fmt.Sprintf("Stars and bars for a triple summing to %d gives %d plus 2 choose 2, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "square_shift":
		n := limit(2, 12)
		ans := n*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d modes in each of two directions and one distinguished zero mode. How many total modes are there? (enter a number)", label, n), ans, fmt.Sprintf("The two directions contribute %d times %d modes and the distinguished mode adds one, giving %d modes.", n, n, ans), map[string]int{"n": n})
	}
	return mk(kind, g.label, kp, "Unknown functional analysis family", 0, "No family was selected.", nil)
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
