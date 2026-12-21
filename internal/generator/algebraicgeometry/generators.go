// Package algebraicgeometry generates the Wave 14 Algebraic Geometry domain.
// Every family computes a numeric count so the numeric grader can check every answer.

package algebraicgeometry

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type algGeomGen struct {
	id, label string
	kinds     [3]string
}

var algGeomConcepts = []algGeomGen{
	{id: "ag.affine.variety", label: "Affine algebraic sets", kinds: [3]string{"monomials_leq", "two_linear_affine", "linear_affine"}},
	{id: "ag.affine.zariski", label: "Zariski topology on affine space", kinds: [3]string{"closed_subsets_line", "line_avoid_roots", "affine_points"}},
	{id: "ag.affine.coordinate_ring", label: "Coordinate rings of affine varieties", kinds: [3]string{"quotient_basis_dim", "monomials_exact", "linear_affine"}},
	{id: "ag.affine.nullstellensatz", label: "Hilbert Nullstellensatz", kinds: [3]string{"two_linear_affine", "affine_points", "line_avoid_roots"}},
	{id: "ag.affine.irreducible", label: "Irreducible varieties and components", kinds: [3]string{"line_arrangement_components", "variety_dim", "monomials_exact"}},
	{id: "ag.affine.morphisms", label: "Polynomial maps and morphisms", kinds: [3]string{"poly_maps_fp", "composition_degree", "affine_points"}},
	{id: "ag.affine.hypersurface", label: "Affine hypersurfaces", kinds: [3]string{"variety_dim", "cross_points", "monomials_leq"}},
	{id: "ag.affine.linear_variety", label: "Linear varieties and affine subspaces", kinds: [3]string{"solution_dim", "linear_affine", "two_linear_affine"}},
	{id: "ag.affine.vanishing_ideal", label: "Vanishing ideals and ideal-variety correspondence", kinds: [3]string{"interpolation_dim", "quotient_basis_dim", "monomials_leq"}},
	{id: "ag.affine.groebner_geometry", label: "Groebner bases and normal forms", kinds: [3]string{"quotient_basis_dim", "monomials_leq", "monomials_exact"}},
	{id: "ag.projective.space", label: "Projective space", kinds: [3]string{"projective_points", "affine_points", "line_avoid_roots"}},
	{id: "ag.projective.charts", label: "Affine charts of projective space", kinds: [3]string{"affine_points", "projective_points", "linear_affine"}},
	{id: "ag.projective.projective_subspaces", label: "Projective subspaces and incidence", kinds: [3]string{"solution_dim", "projective_points", "two_linear_affine"}},
	{id: "ag.projective.homogeneous_ideal", label: "Homogeneous ideals and graded coordinate rings", kinds: [3]string{"monomials_exact", "quotient_basis_dim", "monomials_leq"}},
	{id: "ag.projective.projective_variety", label: "Projective varieties", kinds: [3]string{"projective_points", "closed_subsets_line", "linear_affine"}},
	{id: "ag.projective.homogenization", label: "Homogenization and dehomogenization", kinds: [3]string{"homogenized_monomials", "projective_points", "line_avoid_roots"}},
	{id: "ag.projective.bezout", label: "Bezout theorem", kinds: [3]string{"bezout_degree", "composition_degree", "projective_points"}},
	{id: "ag.projective.segre", label: "Segre embeddings", kinds: [3]string{"segre_ambient", "affine_points", "monomials_exact"}},
	{id: "ag.projective.veronese", label: "Veronese embeddings", kinds: [3]string{"veronese_ambient", "monomials_exact", "projective_points"}},
	{id: "ag.projective.quadrics", label: "Conics and quadrics", kinds: [3]string{"quadratic_monomials", "projective_points", "bezout_degree"}},
	{id: "ag.local_geometry.function_field", label: "Function fields of varieties", kinds: [3]string{"variety_dim", "monomials_exact", "interpolation_dim"}},
	{id: "ag.local_geometry.rational_map", label: "Rational maps and birational equivalence", kinds: [3]string{"composition_degree", "poly_maps_fp", "projective_points"}},
	{id: "ag.local_geometry.blowup", label: "Blowing up and exceptional divisors", kinds: [3]string{"projective_points", "blowup_charts", "composition_degree"}},
	{id: "ag.local_geometry.dimension", label: "Dimension of varieties", kinds: [3]string{"variety_dim", "solution_dim", "local_ring_dim"}},
	{id: "ag.local_geometry.tangent_space", label: "Zariski tangent space", kinds: [3]string{"tangent_dim", "solution_dim", "local_ring_dim"}},
	{id: "ag.local_geometry.smooth", label: "Smooth and singular points", kinds: [3]string{"arrangement_singularities", "tangent_dim", "cross_points"}},
	{id: "ag.local_geometry.local_ring", label: "Local rings of varieties", kinds: [3]string{"local_ring_dim", "tangent_dim", "vanishing_order_sum"}},
	{id: "ag.local_geometry.multiplicity", label: "Intersection multiplicity", kinds: [3]string{"vanishing_order_sum", "bezout_degree", "arrangement_singularities"}},
	{id: "ag.local_geometry.normalization", label: "Normalization of curves and varieties", kinds: [3]string{"branches_count", "plane_curve_genus", "arrangement_singularities"}},
	{id: "ag.local_geometry.singular_locus", label: "Singular locus and Jacobian ideal", kinds: [3]string{"arrangement_singularities", "tangent_dim", "variety_dim"}},
	{id: "ag.curves.curve", label: "Algebraic curves", kinds: [3]string{"plane_curve_genus", "projective_points", "bezout_degree"}},
	{id: "ag.curves.valuations", label: "Valuations and local rings on curves", kinds: [3]string{"vanishing_order_sum", "local_ring_dim", "branches_count"}},
	{id: "ag.curves.weil_divisor", label: "Weil divisors", kinds: [3]string{"effective_divisor_count", "divisor_degree_sum", "vanishing_order_sum"}},
	{id: "ag.curves.cartier_divisor", label: "Cartier divisors and line bundles", kinds: [3]string{"divisor_degree_sum", "effective_divisor_count", "h0_line_bundle_sum"}},
	{id: "ag.curves.linear_equivalence", label: "Linear equivalence and divisor class groups", kinds: [3]string{"divisor_degree_sum", "effective_divisor_count", "canonical_degree"}},
	{id: "ag.curves.genus", label: "Genus of a curve", kinds: [3]string{"plane_curve_genus", "canonical_degree", "riemann_roch_l"}},
	{id: "ag.curves.riemann_roch", label: "Riemann-Roch theorem", kinds: [3]string{"riemann_roch_l", "canonical_degree", "effective_divisor_count"}},
	{id: "ag.curves.elliptic", label: "Elliptic curves as group varieties", kinds: [3]string{"torsion_points", "plane_curve_genus", "bezout_degree"}},
	{id: "ag.curves.differentials", label: "Canonical divisors and differentials", kinds: [3]string{"holomorphic_differentials", "canonical_degree", "riemann_roch_l"}},
	{id: "ag.curves.singular_curve", label: "Singular curves and geometric genus", kinds: [3]string{"singular_genus", "arrangement_singularities", "branches_count"}},
	{id: "ag.sheaves_schemes.presheaf", label: "Presheaves on topological spaces", kinds: [3]string{"discrete_sheaf_sections", "constant_stalk", "monomials_exact"}},
	{id: "ag.sheaves_schemes.sheaf", label: "Sheaves and gluing", kinds: [3]string{"discrete_sheaf_sections", "sheaf_gluing_count", "fiber_product_points_fq"}},
	{id: "ag.sheaves_schemes.stalks", label: "Stalks and germs", kinds: [3]string{"constant_stalk", "vanishing_order_sum", "local_ring_dim"}},
	{id: "ag.sheaves_schemes.sheafification", label: "Sheafification", kinds: [3]string{"sheaf_gluing_count", "constant_stalk", "discrete_sheaf_sections"}},
	{id: "ag.sheaves_schemes.ringed_space", label: "Ringed spaces", kinds: [3]string{"ringed_space_sections", "discrete_sheaf_sections", "quotient_basis_dim"}},
	{id: "ag.sheaves_schemes.spec", label: "Spectrum of a ring", kinds: [3]string{"spec_prime_factors", "affine_points", "closed_subsets_line"}},
	{id: "ag.sheaves_schemes.scheme", label: "Schemes and affine schemes", kinds: [3]string{"scheme_points_fq", "projective_points", "affine_points"}},
	{id: "ag.sheaves_schemes.fiber_product", label: "Fiber products of schemes", kinds: [3]string{"fiber_product_points_fq", "affine_points", "projective_points"}},
	{id: "ag.sheaves_schemes.coherent_sheaves", label: "Coherent sheaves", kinds: [3]string{"h0_line_bundle_sum", "cohomology_h0_p1", "monomials_leq"}},
	{id: "ag.sheaves_schemes.sheaf_cohomology", label: "Sheaf cohomology", kinds: [3]string{"cohomology_h0_p1", "cohomology_h1_p1", "h0_line_bundle_sum"}},
}

func Register(reg *generator.Registry) {
	for i := range algGeomConcepts {
		g := &algGeomConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *algGeomGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "monomials_leq":
		n := limit(2, 5)
		d := limit(1, 4)
		ans := choose(n+d, d)
		return mk(kind, label, kp, fmt.Sprintf("A coordinate ring in %s uses monomials in %d variables of total degree at most %d. How many such monomials are there? (enter a number)", label, n, d), ans, fmt.Sprintf("The number of monomials in %d variables of total degree at most %d is C(%d + %d, %d) = %d.", n, d, n, d, d, ans), map[string]int{"n": n, "d": d})
	case "monomials_exact":
		n := limit(2, 5)
		d := limit(1, 4)
		ans := choose(n+d-1, d)
		return mk(kind, label, kp, fmt.Sprintf("A graded piece of the homogeneous coordinate ring for %s has degree %d in %d variables. How many monomials of exact degree %d are there? (enter a number)", label, d, n, d), ans, fmt.Sprintf("Monomials of exact degree %d in %d variables correspond to weak compositions of %d into %d parts, giving C(%d + %d - 1, %d) = %d.", d, n, d, n, n, d, d, ans), map[string]int{"n": n, "d": d})
	case "projective_points":
		q := limit(2, 5)
		n := limit(1, 4)
		ans := (ipow(q, n+1) - 1) / (q - 1)
		return mk(kind, label, kp, fmt.Sprintf("The projective space in %s has dimension %d over a finite field with %d elements. How many projective points does it contain? (enter a number)", label, n, q), ans, fmt.Sprintf("Projective dimension %d has 1 + %d + ... + %d to the %d points over a field of %d elements, which is %d.", n, q, q, n, q, ans), map[string]int{"q": q, "n": n})
	case "affine_points":
		q := limit(2, 6)
		n := limit(1, 4)
		ans := ipow(q, n)
		return mk(kind, label, kp, fmt.Sprintf("An affine space in %s has dimension %d over a finite field with %d elements. How many affine points does it contain? (enter a number)", label, n, q), ans, fmt.Sprintf("Each of the %d coordinates chooses one of %d field elements independently, giving %d to the %d = %d points.", n, q, q, n, ans), map[string]int{"q": q, "n": n})
	case "linear_affine":
		q := limit(2, 7)
		n := limit(2, 4)
		ans := ipow(q, n-1)
		return mk(kind, label, kp, fmt.Sprintf("A nonzero linear equation in %d variables over a finite field with %d elements defines a hyperplane for %s. How many solutions does it have? (enter a number)", n, q, label), ans, fmt.Sprintf("Choose %d minus 1 coordinates freely in %d ways each and solve for the last coordinate, giving %d to the %d minus 1 = %d solutions.", n, q, q, n, ans), map[string]int{"q": q, "n": n})
	case "two_linear_affine":
		q := limit(2, 5)
		n := limit(3, 5)
		ans := ipow(q, n-2)
		return mk(kind, label, kp, fmt.Sprintf("Two independent linear equations in %d variables over a finite field with %d elements define an affine subspace for %s. How many points does it contain? (enter a number)", n, q, label), ans, fmt.Sprintf("Two independent equations remove two degrees of freedom, leaving %d minus 2 free coordinates, so the solution space has %d to the %d minus 2 = %d points.", n, q, n, ans), map[string]int{"q": q, "n": n})
	case "line_avoid_roots":
		q := limit(5, 13)
		r := limit(1, 3)
		ans := q - r
		return mk(kind, label, kp, fmt.Sprintf("A principal open set in %s is the affine line over a field with %d elements with a polynomial having %d distinct roots removed. How many points remain? (enter a number)", label, q, r), ans, fmt.Sprintf("The line has %d points and the polynomial vanishes at %d of them, leaving %d minus %d = %d points in the principal open set.", q, r, q, r, ans), map[string]int{"q": q, "r": r})
	case "line_arrangement_components":
		k := limit(3, 9)
		ans := k
		return mk(kind, label, kp, fmt.Sprintf("A reducible hypersurface in %s is the union of %d distinct linear hyperplanes over an algebraically closed field. How many irreducible components does it have? (enter a number)", label, k), ans, fmt.Sprintf("A finite union of distinct irreducible hyperplanes has one irreducible component for each hyperplane, so there are %d = %d components.", k, ans), map[string]int{"k": k})
	case "composition_degree":
		a := limit(2, 7)
		b := limit(2, 7)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A polynomial map of degree %d in %s is composed with a polynomial map of degree %d. What is the degree of the composite? (enter a number)", a, label, b), ans, fmt.Sprintf("Leading terms multiply under composition, so the degrees multiply: %d times %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "poly_maps_fp":
		q := limit(5, 11)
		d := limit(1, 3)
		ans := ipow(q, d+1)
		return mk(kind, label, kp, fmt.Sprintf("A family of polynomial maps for %s consists of polynomials of degree at most %d over a field with %d elements, with %d smaller than %d. How many such polynomials are there? (enter a number)", label, d, q, d, q), ans, fmt.Sprintf("A polynomial of degree at most %d has %d plus 1 coefficients, each chosen from %d field elements, giving %d to the %d plus 1 = %d polynomials.", d, d, q, q, d, ans), map[string]int{"q": q, "d": d})
	case "quotient_basis_dim":
		a := limit(2, 6)
		b := limit(2, 6)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("A zero-dimensional quotient ring in %s has ideal generated by the %dth and %dth powers of two variables. What is its vector space dimension over the base field? (enter a number)", label, a, b), ans, fmt.Sprintf("Standard monomials have first exponent from 0 to %d minus 1 and second exponent from 0 to %d minus 1, giving %d times %d = %d basis monomials.", a, b, a, b, ans), map[string]int{"a": a, "b": b})
	case "interpolation_dim":
		d := limit(4, 12)
		r := limit(1, 3)
		ans := d + 1 - r
		return mk(kind, label, kp, fmt.Sprintf("In %s, consider polynomials of degree at most %d vanishing at %d distinct points of the affine line over an infinite field. What is the dimension of this vector space? (enter a number)", label, d, r), ans, fmt.Sprintf("Polynomials of degree at most %d have dimension %d plus 1, and each independent vanishing condition removes one dimension, giving %d.", d, d, ans), map[string]int{"d": d, "r": r})
	case "cross_points":
		q := limit(2, 12)
		ans := 2*q - 1
		return mk(kind, label, kp, fmt.Sprintf("The union of two distinct coordinate axes in %s is considered over a finite field with %d elements. How many points does this affine variety have? (enter a number)", label, q), ans, fmt.Sprintf("The first axis has %d points and the second axis has %d points with one shared origin, giving %d + %d minus 1 = %d points.", q, q, q, q, ans), map[string]int{"q": q})
	case "solution_dim":
		n := limit(4, 12)
		r := limit(1, 3)
		ans := n - r
		return mk(kind, label, kp, fmt.Sprintf("A linear variety in %s is cut out by %d independent linear equations in affine %d-space. What is its dimension? (enter a number)", label, r, n), ans, fmt.Sprintf("Each independent linear equation lowers the dimension by one, so dimension is %d minus %d = %d.", n, r, ans), map[string]int{"n": n, "r": r})
	case "closed_subsets_line":
		q := limit(2, 7)
		ans := ipow(2, q)
		return mk(kind, label, kp, fmt.Sprintf("The Zariski topology on the affine line over a finite field with %d elements has %d points and every subset is closed. How many closed subsets are there? (enter a number)", q, q), ans, fmt.Sprintf("Every subset of the %d points is closed, so the number of closed subsets is 2 to the %d = %d.", q, q, ans), map[string]int{"q": q})
	case "homogenized_monomials":
		d := limit(2, 6)
		ans := choose(d+2, 2)
		return mk(kind, label, kp, fmt.Sprintf("A homogenized polynomial in %s has degree %d in three homogeneous variables. How many monomials of degree %d can appear? (enter a number)", label, d, d), ans, fmt.Sprintf("The number of monomials of degree %d in three variables is C(%d + 2, 2) = %d.", d, d, ans), map[string]int{"d": d})
	case "bezout_degree":
		a := limit(2, 7)
		b := limit(2, 7)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("Two plane projective curves in %s have degrees %d and %d with no common component over an algebraically closed field. How many intersection points does Bezout's theorem predict when counted with multiplicity? (enter a number)", label, a, b), ans, fmt.Sprintf("Bezout's theorem gives the product of the degrees when there is no common component: %d times %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "segre_ambient":
		m := limit(1, 4)
		n := limit(1, 4)
		ans := (m+1)*(n+1) - 1
		return mk(kind, label, kp, fmt.Sprintf("The Segre embedding in %s maps the product of projective spaces of dimensions %d and %d into a single projective space. What is the dimension of the ambient projective space? (enter a number)", label, m, n), ans, fmt.Sprintf("The tensor product of vector spaces of dimensions %d plus 1 and %d plus 1 has dimension the product, and projectivising subtracts one, giving %d.", m, n, ans), map[string]int{"m": m, "n": n})
	case "veronese_ambient":
		n := limit(1, 3)
		d := limit(2, 4)
		ans := choose(n+d, d) - 1
		return mk(kind, label, kp, fmt.Sprintf("The Veronese embedding in %s maps projective %d-space by all monomials of degree %d. What is the dimension of the target projective space? (enter a number)", label, n, d), ans, fmt.Sprintf("There are C(%d + %d, %d) monomials of degree %d in %d plus 1 variables, so the target projective space has dimension C(%d + %d, %d) minus 1 = %d.", n, d, d, d, n, n, d, d, ans), map[string]int{"n": n, "d": d})
	case "quadratic_monomials":
		n := limit(2, 9)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A quadratic form in %s lives in %d affine variables. How many quadratic monomials can appear in such a form? (enter a number)", label, n), ans, fmt.Sprintf("Quadratic monomials are indexed by unordered pairs with repetition from %d variables, giving %d times %d plus 1 divided by 2 = %d monomials.", n, n, n, ans), map[string]int{"n": n})
	case "variety_dim":
		n := limit(3, 10)
		r := limit(1, 3)
		ans := n - r
		return mk(kind, label, kp, fmt.Sprintf("A variety in %s is cut out by %d independent hypersurface equations in affine %d-space. What is its dimension? (enter a number)", label, r, n), ans, fmt.Sprintf("Each independent equation lowers the dimension by one, so the variety has dimension %d minus %d = %d.", n, r, ans), map[string]int{"n": n, "r": r})
	case "tangent_dim":
		n := limit(3, 9)
		r := limit(1, 3)
		ans := n - r
		return mk(kind, label, kp, fmt.Sprintf("At a point of a variety in %s embedded in affine %d-space, the Jacobian matrix of the defining equations has rank %d. What is the dimension of the Zariski tangent space? (enter a number)", label, n, r), ans, fmt.Sprintf("The Zariski tangent space is the kernel of the Jacobian map, so its dimension is %d minus the rank %d, giving %d.", n, r, ans), map[string]int{"n": n, "r": r})
	case "arrangement_singularities":
		k := limit(3, 9)
		ans := k * (k - 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("A plane curve in %s is the union of %d distinct lines in general position over an algebraically closed field. How many pairwise intersection points are there? (enter a number)", label, k), ans, fmt.Sprintf("Every unordered pair of distinct lines meets once and general position avoids triple points, giving k times k minus 1 divided by 2 with k = %d, which is %d.", k, ans), map[string]int{"k": k})
	case "local_ring_dim":
		d := limit(1, 8)
		ans := d
		return mk(kind, label, kp, fmt.Sprintf("The local ring at a smooth point of a %d-dimensional variety in %s has what Krull dimension? (enter a number)", d, label), ans, fmt.Sprintf("Localisation at a smooth point preserves the dimension of the variety, so the local ring has dimension %d = %d.", d, ans), map[string]int{"d": d})
	case "vanishing_order_sum":
		a := limit(1, 6)
		b := limit(1, 6)
		ans := a + b
		return mk(kind, label, kp, fmt.Sprintf("In %s, a rational function has a zero of order %d at a point and another has a zero of order %d at the same point. What is the vanishing order of their product? (enter a number)", label, a, b), ans, fmt.Sprintf("Valuations add under multiplication, so the product vanishes to order %d + %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "branches_count":
		m := limit(2, 8)
		ans := m
		return mk(kind, label, kp, fmt.Sprintf("A singular curve point in %s is an ordinary %d-fold point over an algebraically closed field. How many analytic branches meet there? (enter a number)", label, m), ans, fmt.Sprintf("An ordinary point of multiplicity %d has one smooth branch for each distinct tangent direction, so it has %d = %d branches.", m, m, ans), map[string]int{"m": m})
	case "plane_curve_genus":
		d := limit(3, 11)
		ans := (d - 1) * (d - 2) / 2
		return mk(kind, label, kp, fmt.Sprintf("A smooth plane projective curve in %s has degree %d. What is its genus? (enter a number)", label, d), ans, fmt.Sprintf("The genus formula for a smooth plane curve of degree %d is d minus 1 times d minus 2 divided by 2, which evaluates to %d.", d, ans), map[string]int{"d": d})
	case "effective_divisor_count":
		n := limit(1, 25)
		ans := n + 1
		return mk(kind, label, kp, fmt.Sprintf("On the projective line viewed inside %s, how many effective divisors of degree %d are there? (enter a number)", label, n), ans, fmt.Sprintf("An effective divisor of degree %d on the projective line is a monomial of degree %d in two homogeneous coordinates, and there are %d plus 1 = %d such monomials.", n, n, n, ans), map[string]int{"n": n})
	case "divisor_degree_sum":
		a := limit(1, 5)
		b := limit(1, 5)
		c := limit(1, 5)
		ans := a + b + c
		return mk(kind, label, kp, fmt.Sprintf("A divisor in %s is a formal sum of three points with coefficients %d, %d and %d. What is its degree? (enter a number)", label, a, b, c), ans, fmt.Sprintf("The degree of a divisor is the sum of its coefficients, which is %d + %d + %d = %d.", a, b, c, ans), map[string]int{"a": a, "b": b, "c": c})
	case "riemann_roch_l":
		g := limit(1, 6)
		e := limit(0, 5)
		ans := g + e + 1
		return mk(kind, label, kp, fmt.Sprintf("A divisor D in %s on a smooth projective curve of genus %d has degree 2 times %d plus %d. What is the dimension of the space of sections of D? (enter a number)", label, g, g, e), ans, fmt.Sprintf("The degree is at least 2g minus 1, so Riemann-Roch gives dimension equal to degree plus 1 minus genus, which is %d + %d + 1 = %d.", g, e, ans), map[string]int{"g": g, "e": e})
	case "torsion_points":
		n := limit(2, 12)
		ans := n * n
		return mk(kind, label, kp, fmt.Sprintf("An elliptic curve in %s is considered over an algebraically closed field. How many points satisfy the %d-torsion equation? (enter a number)", label, n), ans, fmt.Sprintf("The multiplication-by-%d map on an elliptic curve has degree %d squared, and over an algebraically closed field all preimages of the identity are defined, giving %d squared = %d torsion points.", n, n, n, ans), map[string]int{"n": n})
	case "canonical_degree":
		g := limit(2, 12)
		ans := 2*g - 2
		return mk(kind, label, kp, fmt.Sprintf("A smooth projective curve in %s has genus %d. What is the degree of its canonical divisor? (enter a number)", label, g), ans, fmt.Sprintf("The canonical divisor on a smooth projective curve of genus %d has degree 2g minus 2, which is %d.", g, ans), map[string]int{"g": g})
	case "singular_genus":
		d := limit(4, 10)
		delta := limit(1, 3)
		ans := (d-1)*(d-2)/2 - delta
		return mk(kind, label, kp, fmt.Sprintf("A plane curve in %s of degree %d has total delta invariant %d. What is its geometric genus? (enter a number)", label, d, delta), ans, fmt.Sprintf("Arithmetic genus is d minus 1 times d minus 2 divided by 2, and subtracting delta = %d gives %d.", delta, ans), map[string]int{"d": d, "delta": delta})
	case "discrete_sheaf_sections":
		n := limit(2, 5)
		k := limit(2, 5)
		ans := ipow(k, n)
		return mk(kind, label, kp, fmt.Sprintf("A sheaf for %s on a discrete space with %d points has stalks of size %d. How many global sections does it have? (enter a number)", label, n, k), ans, fmt.Sprintf("A global section on a discrete space is an independent choice of a stalk element at each of the %d points, giving %d to the %d = %d sections.", n, k, n, ans), map[string]int{"n": n, "k": k})
	case "constant_stalk":
		k := limit(2, 15)
		ans := k
		return mk(kind, label, kp, fmt.Sprintf("A constant presheaf for %s assigns a set of %d elements on a connected space. What is the size of the stalk at a point after sheafification? (enter a number)", label, k), ans, fmt.Sprintf("Sheafification of a constant presheaf on a connected space has the same stalk value everywhere, so a set of %d elements gives a stalk of size %d = %d.", k, k, ans), map[string]int{"k": k})
	case "spec_prime_factors":
		r := limit(2, 8)
		ans := r
		return mk(kind, label, kp, fmt.Sprintf("In %s, the spectrum of a finite product of %d fields is considered. How many points does the spectrum have? (enter a number)", label, r), ans, fmt.Sprintf("The prime ideals of a product of %d fields are the kernels of the %d coordinate projections, giving %d = %d points.", r, r, r, ans), map[string]int{"r": r})
	case "fiber_product_points_fq":
		a := limit(2, 9)
		b := limit(2, 9)
		ans := a * b
		return mk(kind, label, kp, fmt.Sprintf("In %s, two affine schemes over a field have %d and %d rational points. How many rational points does their fiber product over the base field have? (enter a number)", label, a, b), ans, fmt.Sprintf("A rational point of the fiber product is a pair of rational points over the common base point, so the count multiplies to %d times %d = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "h0_line_bundle_sum":
		a := limit(0, 6)
		b := limit(0, 6)
		ans := a + b + 2
		return mk(kind, label, kp, fmt.Sprintf("In %s, a direct sum of two line bundles on the projective line has twists %d and %d. What is the dimension of its space of global sections? (enter a number)", label, a, b), ans, fmt.Sprintf("Sections of the degree n line bundle on the projective line have dimension n plus 1 for nonnegative n, so the two twists give %d + 1 plus %d + 1 = %d.", a, b, ans), map[string]int{"a": a, "b": b})
	case "cohomology_h0_p1":
		n := limit(0, 20)
		ans := n + 1
		return mk(kind, label, kp, fmt.Sprintf("For sheaf cohomology in %s, the line bundle of degree %d on the projective line is considered. What is the dimension of its zeroth cohomology group? (enter a number)", label, n), ans, fmt.Sprintf("The degree %d line bundle on the projective line has %d plus 1 global sections, so the zeroth cohomology group has dimension %d.", n, n, ans), map[string]int{"n": n})
	case "cohomology_h1_p1":
		k := limit(2, 12)
		ans := k - 1
		return mk(kind, label, kp, fmt.Sprintf("For sheaf cohomology in %s, the line bundle of degree minus %d on the projective line is considered. What is the dimension of its first cohomology group? (enter a number)", label, k), ans, fmt.Sprintf("For a negative twist minus %d with k at least 2, the first cohomology group on the projective line has dimension k minus 1 = %d.", k, ans), map[string]int{"k": k})
	case "sheaf_gluing_count":
		n := limit(2, 5)
		k := limit(2, 5)
		ans := ipow(k, n)
		return mk(kind, label, kp, fmt.Sprintf("A sheaf for %s on a cover of a space by %d disjoint open sets assigns one of %d sections to each open set. How many compatible families are there? (enter a number)", label, n, k), ans, fmt.Sprintf("Disjoint open sets have no compatibility conditions between them, so each of the %d opens chooses one of %d sections independently, giving %d to the %d = %d families.", n, k, k, n, ans), map[string]int{"n": n, "k": k})
	case "ringed_space_sections":
		n := limit(2, 5)
		k := limit(2, 5)
		ans := ipow(k, n)
		return mk(kind, label, kp, fmt.Sprintf("A ringed space for %s has a structure sheaf whose value on each of %d disjoint affine opens has %d elements. How many sections does the structure sheaf assign to their union? (enter a number)", label, n, k), ans, fmt.Sprintf("On disjoint opens the sheaf condition glues independently, so the number of sections is %d to the %d = %d.", k, n, ans), map[string]int{"n": n, "k": k})
	case "scheme_points_fq":
		q := limit(2, 5)
		n := limit(1, 3)
		ans := ipow(q, n)
		return mk(kind, label, kp, fmt.Sprintf("An affine scheme for %s has coordinate ring given by polynomials in %d variables over a field with %d elements. How many points does its affine space have over that field? (enter a number)", label, n, q), ans, fmt.Sprintf("Each of the %d coordinates takes one of %d field values, giving %d to the %d = %d points.", n, q, q, n, ans), map[string]int{"q": q, "n": n})
	case "blowup_charts":
		n := limit(2, 8)
		ans := n
		return mk(kind, label, kp, fmt.Sprintf("The blowup of affine %d-space at the origin in %s is covered by standard affine charts. How many such charts are in the standard cover? (enter a number)", n, label), ans, fmt.Sprintf("A blowup of affine %d-space at the origin projects from projective %d minus 1 space, whose standard affine cover has one chart for each coordinate direction, giving %d = %d charts.", n, n, n, ans), map[string]int{"n": n})
	case "holomorphic_differentials":
		g := limit(1, 12)
		ans := g
		return mk(kind, label, kp, fmt.Sprintf("For a smooth projective curve of genus %d studied in %s, what is the dimension of the space of holomorphic differentials? (enter a number)", g, label), ans, fmt.Sprintf("The space of holomorphic differentials on a smooth projective curve of genus %d has dimension equal to the genus, which is %d = %d.", g, g, ans), map[string]int{"g": g})
	}
	return mk(kind, g.label, kp, "Unknown algebraic geometry family", 0, "No family was selected.", nil)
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
