package differentialgeometry

import (
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var diffGeoIDs = []string{
	"diffgeo.manifolds.smooth_atlas",
	"diffgeo.manifolds.smooth_maps",
	"diffgeo.manifolds.tangent_map",
	"diffgeo.manifolds.immersions_submersions",
	"diffgeo.manifolds.submanifolds",
	"diffgeo.manifolds.partitions_unity",
	"diffgeo.manifolds.cotangent_bundle",
	"diffgeo.manifolds.tensor_forms",
	"diffgeo.manifolds.lie_derivative",
	"diffgeo.manifolds.frobenius",
	"diffgeo.riemannian.metric",
	"diffgeo.riemannian.musical_iso",
	"diffgeo.riemannian.length_distance",
	"diffgeo.riemannian.levi_civita",
	"diffgeo.riemannian.parallel_transport",
	"diffgeo.riemannian.geodesics",
	"diffgeo.riemannian.exponential_map",
	"diffgeo.riemannian.normal_coordinates",
	"diffgeo.riemannian.completeness",
	"diffgeo.riemannian.hopf_rinow",
	"diffgeo.curvature.tensor",
	"diffgeo.curvature.sectional",
	"diffgeo.curvature.ricci",
	"diffgeo.curvature.scalar",
	"diffgeo.curvature.bianchi",
	"diffgeo.curvature.jacobi",
	"diffgeo.curvature.second_fundamental",
	"diffgeo.curvature.minimal",
	"diffgeo.curvature.gauss_bonnet",
	"diffgeo.curvature.comparison",
	"diffgeo.bundles.vector_bundles",
	"diffgeo.bundles.sections_frames",
	"diffgeo.bundles.principal",
	"diffgeo.bundles.associated",
	"diffgeo.bundles.connection",
	"diffgeo.bundles.curvature_form",
	"diffgeo.bundles.holonomy",
	"diffgeo.bundles.characteristic_classes",
	"diffgeo.bundles.chern_classes",
	"diffgeo.bundles.euler_class",
	"diffgeo.lie.matrix_groups",
	"diffgeo.lie.groups",
	"diffgeo.lie.exponential_group",
	"diffgeo.lie.homomorphisms",
	"diffgeo.lie.lies_theorems",
	"diffgeo.lie.algebras",
	"diffgeo.lie.bch",
	"diffgeo.lie.adjoint",
	"diffgeo.lie.killing_form",
	"diffgeo.lie.root_systems",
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

func recomputeDiffGeo(t *testing.T, facts map[string]string) int {
	t.Helper()
	kind := facts["kind"]
	get := func(k string) int { return factInt(t, facts, k) }
	switch kind {
	case "subsets":
		return refPow(2, get("n"))
	case "functions":
		return refPow(get("b"), get("a"))
	case "pairs":
		return get("a") * get("b")
	case "linear":
		return get("a")*get("n") + get("b")
	case "quadratic":
		return get("a")*get("n")*get("n") + get("b")
	case "sum_n":
		return get("n") * (get("n") + 1) / 2
	case "sum_sq":
		return get("n") * (get("n") + 1) * (2*get("n") + 1) / 6
	case "choose_k":
		return refChoose(get("n"), get("k"))
	case "power":
		return refPow(get("b"), get("n"))
	case "multiples":
		return get("n") / get("d")
	case "disjoint":
		return get("a") + get("b")
	case "difference":
		return get("n") - get("k")
	case "grid":
		return get("a") * get("b")
	case "symmetric":
		return get("n") * (get("n") + 1) / 2
	case "poly_dim":
		return get("n") + 1
	case "vector_norm":
		return get("a")*get("a") + get("b")*get("b")
	case "sum_three":
		return get("a") + get("b") + get("c")
	case "product_three":
		return get("a") * get("b") * get("c")
	case "squares":
		return get("n") * get("n")
	case "double_plus":
		return 2*get("n") + 1
	case "exponential":
		return refPow(get("a"), get("n"))
	case "geo_sum":
		return (refPow(get("a"), get("n")) - 1) / (get("a") - 1)
	case "binom_small":
		return refChoose(get("n"), 2)
	case "half_cube":
		return get("n") * (get("n") + 1) * (get("n") + 2) / 6
	case "square_shift":
		return get("n")*get("n") + 1
	case "skew_dim":
		return get("n") * (get("n") - 1) / 2
	case "riemann_components":
		return get("n") * get("n") * (get("n")*get("n") - 1) / 12
	case "rank_index":
		return get("a") - get("b")
	}
	t.Fatalf("unknown differential geometry kind %q", kind)
	return 0
}

func TestFuncAnalysisAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range diffGeoIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				want := recomputeDiffGeo(t, p.Facts)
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

func TestFuncAnalysisOrdinalVariety(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range diffGeoIDs {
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
