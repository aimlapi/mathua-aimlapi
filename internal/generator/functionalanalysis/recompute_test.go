package functionalanalysis

import (
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var funcAnalysisIDs = []string{
	"fa.topological_vs.locally_convex",
	"fa.topological_vs.seminorms",
	"fa.topological_vs.frechet",
	"fa.topological_vs.dual_pairs",
	"fa.topological_vs.weak_topology",
	"fa.topological_vs.weak_star_topology",
	"fa.topological_vs.alaoglu",
	"fa.topological_vs.krein_milman",
	"fa.topological_vs.extreme_points",
	"fa.topological_vs.reflexive",
	"fa.banach_algebras.banach_algebra",
	"fa.banach_algebras.units_group",
	"fa.banach_algebras.spectrum",
	"fa.banach_algebras.resolvent",
	"fa.banach_algebras.spectral_radius",
	"fa.banach_algebras.gelfand_transform",
	"fa.banach_algebras.characters",
	"fa.banach_algebras.functional_calculus",
	"fa.banach_algebras.cstar_algebra",
	"fa.banach_algebras.gelfand_naimark",
	"fa.compact_fredholm.compact_operators",
	"fa.compact_fredholm.finite_rank",
	"fa.compact_fredholm.riesz_schauder",
	"fa.compact_fredholm.essential_spectrum",
	"fa.compact_fredholm.fredholm_operators",
	"fa.compact_fredholm.fredholm_index",
	"fa.compact_fredholm.hilbert_schmidt",
	"fa.compact_fredholm.trace_class",
	"fa.compact_fredholm.schatten_classes",
	"fa.compact_fredholm.compact_svd",
	"fa.spectral_theory.adjoint_operator",
	"fa.spectral_theory.self_adjoint",
	"fa.spectral_theory.normal_operators",
	"fa.spectral_theory.unitary_operators",
	"fa.spectral_theory.symmetric_domain",
	"fa.spectral_theory.spectral_self_adjoint",
	"fa.spectral_theory.spectral_normal",
	"fa.spectral_theory.projection_valued",
	"fa.spectral_theory.unbounded_operators",
	"fa.spectral_theory.stone_theorem",
	"fa.distributions_sobolev.test_functions",
	"fa.distributions_sobolev.distributions",
	"fa.distributions_sobolev.distributional_derivative",
	"fa.distributions_sobolev.tempered_distributions",
	"fa.distributions_sobolev.fourier_tempered",
	"fa.distributions_sobolev.sobolev_spaces",
	"fa.distributions_sobolev.sobolev_embedding",
	"fa.distributions_sobolev.rellich_kondrachov",
	"fa.distributions_sobolev.lax_milgram",
	"fa.distributions_sobolev.semigroups_hille_yosida",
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

func recomputeFuncAnalysis(t *testing.T, facts map[string]string) int {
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
	case "scalar_degree":
		return get("a") * get("b")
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
	case "shift_linear":
		return get("a")*get("b") + 1
	case "exponential":
		return refPow(get("a"), get("n"))
	case "geo_sum":
		return (refPow(get("a"), get("n")) - 1) / (get("a") - 1)
	case "index":
		return get("a") - get("b")
	case "rank_sum":
		return get("a") + get("b")
	case "reg":
		return get("a") + get("b")
	case "order_mult":
		return get("a") * get("b")
	case "vanish":
		return get("n") - get("r")
	case "binom_small":
		return refChoose(get("n"), 2)
	case "half_cube":
		return get("n") * (get("n") + 1) * (get("n") + 2) / 6
	case "square_shift":
		return get("n")*get("n") + 1
	}
	t.Fatalf("unknown functional analysis kind %q", kind)
	return 0
}

func TestFuncAnalysisAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range funcAnalysisIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				want := recomputeFuncAnalysis(t, p.Facts)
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
	for _, id := range funcAnalysisIDs {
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
