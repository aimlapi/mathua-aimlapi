package algebraicgeometry

import (
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var algGeomIDs = []string{
	"ag.affine.variety",
	"ag.affine.zariski",
	"ag.affine.coordinate_ring",
	"ag.affine.nullstellensatz",
	"ag.affine.irreducible",
	"ag.affine.morphisms",
	"ag.affine.hypersurface",
	"ag.affine.linear_variety",
	"ag.affine.vanishing_ideal",
	"ag.affine.groebner_geometry",
	"ag.projective.space",
	"ag.projective.charts",
	"ag.projective.projective_subspaces",
	"ag.projective.homogeneous_ideal",
	"ag.projective.projective_variety",
	"ag.projective.homogenization",
	"ag.projective.bezout",
	"ag.projective.segre",
	"ag.projective.veronese",
	"ag.projective.quadrics",
	"ag.local_geometry.function_field",
	"ag.local_geometry.rational_map",
	"ag.local_geometry.blowup",
	"ag.local_geometry.dimension",
	"ag.local_geometry.tangent_space",
	"ag.local_geometry.smooth",
	"ag.local_geometry.local_ring",
	"ag.local_geometry.multiplicity",
	"ag.local_geometry.normalization",
	"ag.local_geometry.singular_locus",
	"ag.curves.curve",
	"ag.curves.valuations",
	"ag.curves.weil_divisor",
	"ag.curves.cartier_divisor",
	"ag.curves.linear_equivalence",
	"ag.curves.genus",
	"ag.curves.riemann_roch",
	"ag.curves.elliptic",
	"ag.curves.differentials",
	"ag.curves.singular_curve",
	"ag.sheaves_schemes.presheaf",
	"ag.sheaves_schemes.sheaf",
	"ag.sheaves_schemes.stalks",
	"ag.sheaves_schemes.sheafification",
	"ag.sheaves_schemes.ringed_space",
	"ag.sheaves_schemes.spec",
	"ag.sheaves_schemes.scheme",
	"ag.sheaves_schemes.fiber_product",
	"ag.sheaves_schemes.coherent_sheaves",
	"ag.sheaves_schemes.sheaf_cohomology",
}

func refPow(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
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

func recomputeAlgGeom(t *testing.T, facts map[string]string) int {
	t.Helper()
	kind := facts["kind"]
	get := func(k string) int { return factInt(t, facts, k) }
	switch kind {
	case "monomials_leq":
		return refChoose(get("n")+get("d"), get("d"))
	case "monomials_exact":
		return refChoose(get("n")+get("d")-1, get("d"))
	case "projective_points":
		return (refPow(get("q"), get("n")+1) - 1) / (get("q") - 1)
	case "affine_points":
		return refPow(get("q"), get("n"))
	case "linear_affine":
		return refPow(get("q"), get("n")-1)
	case "two_linear_affine":
		return refPow(get("q"), get("n")-2)
	case "line_avoid_roots":
		return get("q") - get("r")
	case "line_arrangement_components":
		return get("k")
	case "composition_degree":
		return get("a") * get("b")
	case "poly_maps_fp":
		return refPow(get("q"), get("d")+1)
	case "quotient_basis_dim":
		return get("a") * get("b")
	case "interpolation_dim":
		return get("d") + 1 - get("r")
	case "cross_points":
		return 2*get("q") - 1
	case "solution_dim":
		return get("n") - get("r")
	case "closed_subsets_line":
		return refPow(2, get("q"))
	case "homogenized_monomials":
		return refChoose(get("d")+2, 2)
	case "bezout_degree":
		return get("a") * get("b")
	case "segre_ambient":
		return (get("m")+1)*(get("n")+1) - 1
	case "veronese_ambient":
		return refChoose(get("n")+get("d"), get("d")) - 1
	case "quadratic_monomials":
		return get("n") * (get("n") + 1) / 2
	case "variety_dim":
		return get("n") - get("r")
	case "tangent_dim":
		return get("n") - get("r")
	case "arrangement_singularities":
		return get("k") * (get("k") - 1) / 2
	case "local_ring_dim":
		return get("d")
	case "vanishing_order_sum":
		return get("a") + get("b")
	case "branches_count":
		return get("m")
	case "plane_curve_genus":
		return (get("d") - 1) * (get("d") - 2) / 2
	case "effective_divisor_count":
		return get("n") + 1
	case "divisor_degree_sum":
		return get("a") + get("b") + get("c")
	case "riemann_roch_l":
		return get("g") + get("e") + 1
	case "torsion_points":
		return get("n") * get("n")
	case "canonical_degree":
		return 2*get("g") - 2
	case "singular_genus":
		return (get("d")-1)*(get("d")-2)/2 - get("delta")
	case "discrete_sheaf_sections":
		return refPow(get("k"), get("n"))
	case "constant_stalk":
		return get("k")
	case "spec_prime_factors":
		return get("r")
	case "fiber_product_points_fq":
		return get("a") * get("b")
	case "h0_line_bundle_sum":
		return get("a") + get("b") + 2
	case "cohomology_h0_p1":
		return get("n") + 1
	case "cohomology_h1_p1":
		return get("k") - 1
	case "sheaf_gluing_count":
		return refPow(get("k"), get("n"))
	case "ringed_space_sections":
		return refPow(get("k"), get("n"))
	case "scheme_points_fq":
		return refPow(get("q"), get("n"))
	case "blowup_charts":
		return get("n")
	case "holomorphic_differentials":
		return get("g")
	}
	t.Fatalf("unknown algebraic geometry kind %q", kind)
	return 0
}

func TestAlgGeomAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range algGeomIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				want := recomputeAlgGeom(t, p.Facts)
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

func TestAlgGeomOrdinalVariety(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range algGeomIDs {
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
