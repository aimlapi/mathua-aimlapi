// Package differentialgeometry generates the Wave 16 Differential Geometry and Lie Theory domain.
// Every family computes a numeric count so the numeric grader can check every answer.

package differentialgeometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type diffGeoGen struct {
	id, label string
	kinds     [3]string
}

var diffGeoConcepts = []diffGeoGen{
	{id: "diffgeo.manifolds.smooth_atlas", label: "Smooth atlases and transition maps", kinds: [3]string{"grid", "functions", "difference"}},
	{id: "diffgeo.manifolds.smooth_maps", label: "Smooth maps and diffeomorphisms", kinds: [3]string{"functions", "pairs", "squares"}},
	{id: "diffgeo.manifolds.tangent_map", label: "Tangent maps and differentials", kinds: [3]string{"linear", "vector_norm", "pairs"}},
	{id: "diffgeo.manifolds.immersions_submersions", label: "Immersions and submersions", kinds: [3]string{"rank_index", "difference", "grid"}},
	{id: "diffgeo.manifolds.submanifolds", label: "Embedded submanifolds and level sets", kinds: [3]string{"difference", "quadratic", "grid"}},
	{id: "diffgeo.manifolds.partitions_unity", label: "Smooth partitions of unity", kinds: [3]string{"subsets", "sum_n", "choose_k"}},
	{id: "diffgeo.manifolds.cotangent_bundle", label: "Cotangent bundle", kinds: [3]string{"grid", "linear", "pairs"}},
	{id: "diffgeo.manifolds.tensor_forms", label: "Tensor bundles and differential forms", kinds: [3]string{"product_three", "grid", "symmetric"}},
	{id: "diffgeo.manifolds.lie_derivative", label: "Lie derivative and flows", kinds: [3]string{"linear", "vector_norm", "sum_n"}},
	{id: "diffgeo.manifolds.frobenius", label: "Frobenius theorem and distributions", kinds: [3]string{"choose_k", "difference", "grid"}},
	{id: "diffgeo.riemannian.metric", label: "Riemannian metrics", kinds: [3]string{"symmetric", "grid", "vector_norm"}},
	{id: "diffgeo.riemannian.musical_iso", label: "Musical isomorphisms", kinds: [3]string{"pairs", "functions", "vector_norm"}},
	{id: "diffgeo.riemannian.length_distance", label: "Length and distance", kinds: [3]string{"sum_n", "linear", "quadratic"}},
	{id: "diffgeo.riemannian.levi_civita", label: "Levi-Civita connection", kinds: [3]string{"grid", "symmetric", "linear"}},
	{id: "diffgeo.riemannian.parallel_transport", label: "Parallel transport", kinds: [3]string{"linear", "vector_norm", "pairs"}},
	{id: "diffgeo.riemannian.geodesics", label: "Geodesics on Riemannian manifolds", kinds: [3]string{"sum_sq", "quadratic", "vector_norm"}},
	{id: "diffgeo.riemannian.exponential_map", label: "Exponential map of a Riemannian manifold", kinds: [3]string{"exponential", "power", "double_plus"}},
	{id: "diffgeo.riemannian.normal_coordinates", label: "Normal coordinates and Gauss lemma", kinds: [3]string{"linear", "quadratic", "grid"}},
	{id: "diffgeo.riemannian.completeness", label: "Metric completeness of Riemannian manifolds", kinds: [3]string{"subsets", "sum_n", "choose_k"}},
	{id: "diffgeo.riemannian.hopf_rinow", label: "Hopf-Rinow theorem", kinds: [3]string{"choose_k", "disjoint", "grid"}},
	{id: "diffgeo.curvature.tensor", label: "Curvature tensor on a manifold", kinds: [3]string{"riemann_components", "quadratic", "skew_dim"}},
	{id: "diffgeo.curvature.sectional", label: "Sectional curvature", kinds: [3]string{"quadratic", "symmetric", "grid"}},
	{id: "diffgeo.curvature.ricci", label: "Ricci curvature", kinds: [3]string{"symmetric", "riemann_components", "linear"}},
	{id: "diffgeo.curvature.scalar", label: "Scalar curvature", kinds: [3]string{"riemann_components", "grid", "sum_n"}},
	{id: "diffgeo.curvature.bianchi", label: "Bianchi identities", kinds: [3]string{"sum_three", "pairs", "skew_dim"}},
	{id: "diffgeo.curvature.jacobi", label: "Jacobi fields", kinds: [3]string{"linear", "quadratic", "vector_norm"}},
	{id: "diffgeo.curvature.second_fundamental", label: "Second fundamental form", kinds: [3]string{"grid", "symmetric", "pairs"}},
	{id: "diffgeo.curvature.minimal", label: "Minimal submanifolds and mean curvature", kinds: [3]string{"sum_n", "vector_norm", "quadratic"}},
	{id: "diffgeo.curvature.gauss_bonnet", label: "Gauss-Bonnet theorem", kinds: [3]string{"sum_n", "disjoint", "riemann_components"}},
	{id: "diffgeo.curvature.comparison", label: "Comparison theorems and Bonnet-Myers", kinds: [3]string{"choose_k", "sum_sq", "grid"}},
	{id: "diffgeo.bundles.vector_bundles", label: "Vector bundles", kinds: [3]string{"linear", "product_three", "grid"}},
	{id: "diffgeo.bundles.sections_frames", label: "Sections and local frames", kinds: [3]string{"functions", "grid", "sum_three"}},
	{id: "diffgeo.bundles.principal", label: "Principal G-bundles", kinds: [3]string{"grid", "pairs", "disjoint"}},
	{id: "diffgeo.bundles.associated", label: "Associated bundles and representations", kinds: [3]string{"product_three", "linear", "sum_three"}},
	{id: "diffgeo.bundles.connection", label: "Ehresmann connections on principal bundles", kinds: [3]string{"difference", "linear", "pairs"}},
	{id: "diffgeo.bundles.curvature_form", label: "Curvature forms on bundles", kinds: [3]string{"grid", "skew_dim", "sum_three"}},
	{id: "diffgeo.bundles.holonomy", label: "Holonomy of connections", kinds: [3]string{"linear", "vector_norm", "pairs"}},
	{id: "diffgeo.bundles.characteristic_classes", label: "Characteristic classes introduction", kinds: [3]string{"subsets", "choose_k", "pairs"}},
	{id: "diffgeo.bundles.chern_classes", label: "Chern classes and Chern-Weil theory", kinds: [3]string{"sum_n", "grid", "power"}},
	{id: "diffgeo.bundles.euler_class", label: "Euler class and Gauss-Bonnet", kinds: [3]string{"disjoint", "choose_k", "quadratic"}},
	{id: "diffgeo.lie.matrix_groups", label: "Matrix Lie groups", kinds: [3]string{"skew_dim", "symmetric", "grid"}},
	{id: "diffgeo.lie.groups", label: "Abstract Lie groups", kinds: [3]string{"grid", "pairs", "linear"}},
	{id: "diffgeo.lie.exponential_group", label: "Exponential map of a Lie group", kinds: [3]string{"exponential", "power", "sum_n"}},
	{id: "diffgeo.lie.homomorphisms", label: "Lie group homomorphisms and Lie functor", kinds: [3]string{"functions", "pairs", "linear"}},
	{id: "diffgeo.lie.lies_theorems", label: "Lie's three theorems", kinds: [3]string{"functions", "grid", "subsets"}},
	{id: "diffgeo.lie.algebras", label: "Lie algebras and Lie bracket", kinds: [3]string{"skew_dim", "binom_small", "sum_three"}},
	{id: "diffgeo.lie.bch", label: "Baker-Campbell-Hausdorff formula", kinds: [3]string{"sum_three", "pairs", "product_three"}},
	{id: "diffgeo.lie.adjoint", label: "Adjoint and coadjoint representations", kinds: [3]string{"linear", "grid", "pairs"}},
	{id: "diffgeo.lie.killing_form", label: "Killing form and semisimple Lie algebras", kinds: [3]string{"symmetric", "grid", "vector_norm"}},
	{id: "diffgeo.lie.root_systems", label: "Root systems and Cartan matrices", kinds: [3]string{"pairs", "skew_dim", "choose_k"}},
}

func Register(reg *generator.Registry) {
	for i := range diffGeoConcepts {
		g := &diffGeoConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *diffGeoGen) Generate(ctx generator.GeneratorContext) generator.Problem {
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
		return mk(kind, label, kp, fmt.Sprintf("In a finite chart model for %s, a set has %d open sets. How many subsets does it have? (enter a number)", label, n), ans, fmt.Sprintf("Each of the %d open sets is either included or excluded, so there are 2 to the %d = %d subsets.", n, n, ans), map[string]int{"n": n})
	case "functions":
		a := limit(2, 6)
		b := limit(2, 7)
		ans := ipow(b, a)
		return mk(kind, label, kp, fmt.Sprintf("A finite coordinate map associated with %s has domain size %d and codomain size %d. How many functions are there? (enter a number)", label, a, b), ans, fmt.Sprintf("Each of the %d inputs chooses one of %d outputs independently, giving %d to the %d = %d functions.", a, b, b, a, ans), map[string]int{"a": a, "b": b})
	case "pairs":
		a := limit(2, 14)
		b := limit(2, 14)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A frame construction in %s offers %d choices for the first slot and %d choices for the second slot. How many ordered pairs can be formed? (enter a number)", label, a, b), ans, fmt.Sprintf("The slots are chosen independently, so the number of ordered pairs is %d times %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "linear":
		a := limit(2, 12)
		b := limit(1, 20)
		n := limit(2, 25)
		ans := a*n + b
		return mk(kind, label, kp, fmt.Sprintf("A finite metric growth rule in %s has value %d times the radius plus %d. What is the value when the radius is %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the radius %d: %d times %d plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "quadratic":
		a := limit(1, 6)
		b := limit(1, 20)
		n := limit(2, 16)
		ans := a*n*n + b
		return mk(kind, label, kp, fmt.Sprintf("A finite quadratic count in %s has value %d times the square of the dimension plus %d. What is the value at dimension %d? (enter a number)", label, a, b, n), ans, fmt.Sprintf("Substitute the dimension %d: %d times %d squared plus %d = %d.", n, a, n, b, ans), map[string]int{"a": a, "b": b, "n": n})
	case "sum_n":
		n := limit(5, 45)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A finite chart index sum in %s adds the integers from 1 through %d. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The arithmetic sum formula gives %d times %d plus 1 divided by 2 = %d.", n, n, ans), map[string]int{"n": n})
	case "sum_sq":
		n := limit(3, 20)
		ans := n * (n + 1) * (2*n + 1) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite norm count in %s adds the squares of the first %d positive integers. What is the total? (enter a number)", label, n), ans, fmt.Sprintf("The sum of the first %d squares is %d times %d plus 1 times twice %d plus 1 divided by 6 = %d.", n, n, n, n, ans), map[string]int{"n": n})
	case "choose_k":
		n := limit(6, 22)
		k := limit(2, 5)
		ans := choose(n, k)
		return mk(kind, label, kp, fmt.Sprintf("A finite coordinate set in %s has %d elements. How many subsets of size %d does it contain? (enter a number)", label, n, k), ans, fmt.Sprintf("Choosing %d elements from %d gives the binomial coefficient for %d choose %d, which is %d.", k, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "power":
		b := limit(2, 7)
		n := limit(2, 8)
		ans := ipow(b, n)
		return mk(kind, label, kp, fmt.Sprintf("A finite local encoding in %s uses words of length %d over an alphabet of %d symbols. How many words are there? (enter a number)", label, n, b), ans, fmt.Sprintf("Each of the %d positions has %d choices, giving %d to the %d = %d words.", n, b, b, n, ans), map[string]int{"b": b, "n": n})
	case "multiples":
		n := limit(12, 120)
		d := limit(2, 9)
		ans := n / d
		return mk(kind, label, kp, fmt.Sprintf("In a finite grid of size %d for %s, how many positive indices up to %d are divisible by %d? (enter a number)", n, label, n, d), ans, fmt.Sprintf("The divisible indices are the multiples of %d up to %d, and there are %d such multiples.", d, n, ans), map[string]int{"n": n, "d": d})
	case "disjoint":
		a := limit(2, 22)
		b := limit(2, 22)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("Two disjoint pieces of a construction in %s have sizes %d and %d. What is the size of their union? (enter a number)", label, a, b), ans, fmt.Sprintf("Disjointness makes the union size %d plus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "difference":
		n := limit(6, 30)
		k := limit(1, 4)
		ans := n - k
		return mk(kind, label, kp, fmt.Sprintf("A manifold model in %s has dimension %d and %d independent constraints are imposed. What is the resulting dimension? (enter a number)", label, n, k), ans, fmt.Sprintf("Each independent constraint lowers the dimension by one, so the result is %d minus %d = %d.", n, k, ans), map[string]int{"n": n, "k": k})
	case "grid":
		a := limit(2, 12)
		b := limit(2, 12)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A finite coordinate array associated with %s has %d rows and %d columns. How many entries does it have? (enter a number)", label, a, b), ans, fmt.Sprintf("The entries fill %d rows of %d columns, giving %d times %d = %d entries.", a, b, a, b, ans), map[string]int{"a": a, "b": b})
	case "symmetric":
		n := limit(2, 14)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A symmetric tensor in a finite check for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A symmetric tensor is fixed by its diagonal and upper triangle, giving %d times %d plus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "poly_dim":
		n := limit(2, 25)
		ans := n + 1
		return mk(kind, label, kp, fmt.Sprintf("A polynomial space in %s consists of polynomials of degree at most %d. What is its dimension? (enter a number)", label, n), ans, fmt.Sprintf("Coefficients run from degree 0 through degree %d, which gives %d plus 1 = %d basis monomials.", n, n, ans), map[string]int{"n": n})
	case "vector_norm":
		a := limit(1, 12)
		b := limit(1, 12)
		ans := a*a + b*b
		return mk(kind, label, kp, fmt.Sprintf("A tangent vector in a finite coordinate model for %s has coordinates %d and %d. What is its squared Euclidean norm? (enter a number)", label, a, b), ans, fmt.Sprintf("Sum the squares of the coordinates: %d squared plus %d squared = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "sum_three":
		a := limit(1, 10)
		b := limit(1, 10)
		c := limit(1, 10)
		ans := a + b + c
		return mk(kind, label, kp, fmt.Sprintf("A decomposition in %s splits a bundle into three pieces of ranks %d, %d and %d. What is the total rank? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Ranks add across a direct sum, so the total is %d plus %d plus %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "product_three":
		a := limit(2, 8)
		b := limit(2, 8)
		c := limit(2, 8)
		ans := a * b * c
		return mk(kind, label, kp, fmt.Sprintf("A finite family in %s has three independent label sets of sizes %d, %d and %d. How many combined labels are possible? (enter a number)", label, a, b, c), ans, fmt.Sprintf("Independent choices multiply: %d times %d times %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "squares":
		n := limit(2, 15)
		ans := n * n
		return mk(kind, label, kp, fmt.Sprintf("A finite frame model for %s has %d basis vectors in each of %d directions. How many ordered basis pairs are there? (enter a number)", label, n, n), ans, fmt.Sprintf("%d choices in each of two slots gives %d times %d = %d pairs.", n, n, n, ans), map[string]int{"n": n})
	case "double_plus":
		n := limit(2, 25)
		ans := 2*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite index band in %s runs from minus %d through %d. How many indices are there? (enter a number)", label, n, n), ans, fmt.Sprintf("There are %d negative indices, one zero index and %d positive indices, giving 2 times %d plus 1 = %d indices.", n, n, n, ans), map[string]int{"n": n})
	case "exponential":
		a := limit(2, 6)
		n := limit(2, 7)
		ans := ipow(a, n)
		return mk(kind, label, kp, fmt.Sprintf("An iterated finite construction in %s splits a branch into %d branches for %d stages. How many leaves are produced? (enter a number)", label, a, n), ans, fmt.Sprintf("Each of the %d stages multiplies the count by %d, giving %d to the %d = %d leaves.", n, a, a, n, ans), map[string]int{"a": a, "n": n})
	case "geo_sum":
		a := limit(2, 6)
		n := limit(2, 7)
		ans := (ipow(a, n) - 1) / (a - 1)
		return mk(kind, label, kp, fmt.Sprintf("A geometric series in %s sums the powers of %d from exponent 0 through exponent %d minus 1. What is the sum? (enter a number)", label, a, n), ans, fmt.Sprintf("The geometric sum is one plus %d plus up to %d to the %d minus 1, which equals %d.", a, a, n, ans), map[string]int{"a": a, "n": n})
	case "binom_small":
		n := limit(3, 15)
		ans := choose(n, 2)
		return mk(kind, label, kp, fmt.Sprintf("A finite bracket table in %s chooses an unordered pair from %d labeled basis elements. How many pairs are possible? (enter a number)", label, n), ans, fmt.Sprintf("The number of unordered pairs from %d elements is %d times %d minus 1 divided by 2 = %d.", n, n, n, ans), map[string]int{"n": n})
	case "half_cube":
		n := limit(2, 10)
		ans := n * (n + 1) * (n + 2) / 6
		return mk(kind, label, kp, fmt.Sprintf("A finite simplex count in %s chooses a triple of nonnegative integers summing to %d. How many triples are there? (enter a number)", label, n), ans, fmt.Sprintf("Stars and bars for a triple summing to %d gives %d plus 2 choose 2, which equals %d.", n, n, ans), map[string]int{"n": n})
	case "square_shift":
		n := limit(2, 12)
		ans := n*n + 1
		return mk(kind, label, kp, fmt.Sprintf("A finite model for %s has %d modes in each of two directions and one distinguished zero mode. How many total modes are there? (enter a number)", label, n), ans, fmt.Sprintf("The two directions contribute %d times %d modes and the distinguished mode adds one, giving %d modes.", n, n, ans), map[string]int{"n": n})
	case "skew_dim":
		n := limit(2, 14)
		ans := n * (n - 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A skew-symmetric matrix in a finite model for %s has %d rows and %d columns. How many independent entries does it have? (enter a number)", label, n, n), ans, fmt.Sprintf("A skew-symmetric matrix is fixed by its strict upper triangle, giving %d times %d minus 1 divided by 2 = %d entries.", n, n, ans), map[string]int{"n": n})
	case "riemann_components":
		n := limit(2, 12)
		ans := n * n * (n*n - 1) / 12
		return mk(kind, label, kp, fmt.Sprintf("In dimension %d, how many independent components does the curvature tensor have in a finite coordinate check for %s? (enter a number)", n, label), ans, fmt.Sprintf("The symmetry count gives %d squared times %d squared minus 1 divided by 12 = %d components.", n, n, ans), map[string]int{"n": n})
	case "rank_index":
		a := limit(4, 15)
		b := limit(1, 3)
		ans := a - b
		return mk(kind, label, kp, fmt.Sprintf("A finite linear map in %s has domain dimension %d and kernel dimension %d. What is its rank? (enter a number)", label, a, b), ans, fmt.Sprintf("Rank equals domain dimension minus kernel dimension, so %d minus %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	}
	return mk(kind, g.label, kp, "Unknown differential geometry family", 0, "No family was selected.", nil)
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
