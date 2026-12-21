package categorytheory

import (
	"strconv"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var categoryIDs = []string{
	"cat.basics.category",
	"cat.basics.morphisms",
	"cat.basics.isomorphisms",
	"cat.basics.opposite",
	"cat.basics.subcategory",
	"cat.basics.concrete",
	"cat.basics.slice",
	"cat.basics.universal",
	"cat.basics.thin",
	"cat.basics.groupoid",
	"cat.functors.functor",
	"cat.functors.contravariant",
	"cat.functors.faithful",
	"cat.functors.full",
	"cat.functors.essentially_surjective",
	"cat.functors.natural_transformation",
	"cat.functors.natural_iso",
	"cat.functors.functor_category",
	"cat.functors.equivalence",
	"cat.functors.skeleton",
	"cat.yoneda.hom_functor",
	"cat.yoneda.representable",
	"cat.yoneda.universal_element",
	"cat.yoneda.yoneda_lemma",
	"cat.yoneda.yoneda_embedding",
	"cat.yoneda.presheaf",
	"cat.yoneda.presheaf_category",
	"cat.yoneda.fully_faithful",
	"cat.yoneda.cayley",
	"cat.yoneda.dedekind",
	"cat.limits.initial_terminal",
	"cat.limits.product",
	"cat.limits.coproduct",
	"cat.limits.equalizer",
	"cat.limits.coequalizer",
	"cat.limits.pullback",
	"cat.limits.pushout",
	"cat.limits.cone",
	"cat.limits.colimit",
	"cat.limits.preserves_limits",
	"cat.adjunctions_monads.adjunction",
	"cat.adjunctions_monads.unit_counit",
	"cat.adjunctions_monads.hom_set",
	"cat.adjunctions_monads.free_forgetful",
	"cat.adjunctions_monads.rapl_lacc",
	"cat.adjunctions_monads.kan_extension",
	"cat.adjunctions_monads.monad",
	"cat.adjunctions_monads.kleisli",
	"cat.adjunctions_monads.eilenberg_moore",
	"cat.adjunctions_monads.abelian",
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

func refSurjections(n, k int) int {
	if k < 0 || n < k {
		return 0
	}
	total := 0
	for i := 0; i <= k; i++ {
		term := refChoose(k, i) * refPow(k-i, n)
		if i%2 == 0 {
			total += term
		} else {
			total -= term
		}
	}
	return total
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

func recomputeCategory(t *testing.T, facts map[string]string) int {
	t.Helper()
	kind := facts["kind"]
	get := func(k string) int { return factInt(t, facts, k) }
	switch kind {
	case "hom_total":
		return get("n") + get("n")*(get("n")-1)*get("k")
	case "composable_pairs":
		return get("n") * (get("n") - 1) * (get("n") - 2) * get("k") * get("k")
	case "slice_objects":
		return 1 + (get("n")-1)*get("k")
	case "subsets_objects":
		return refPow(2, get("n"))
	case "thin_morphisms":
		return get("n") * (get("n") + 1) / 2
	case "groupoid_inverse_pairs":
		return get("n") * (get("n") - 1) / 2 * get("k")
	case "functor_choices":
		return refPow(get("m"), get("n"))
	case "order_preserving_maps":
		return refChoose(get("m")+get("n")-1, get("m"))
	case "contravariant_maps":
		return refChoose(get("m")+get("n")-1, get("m"))
	case "mono_injections":
		return refFalling(get("n"), get("m"))
	case "epi_surjections":
		return refSurjections(get("n"), get("k"))
	case "iso_bijections":
		return refFact(get("n"))
	case "dual_composable":
		return get("n") * (get("n") - 1) * (get("n") - 2) * get("k") * get("k")
	case "product_size":
		return refPow(get("k"), get("n"))
	case "coproduct_size":
		return get("n") * get("k")
	case "equalizer_size":
		return get("e")
	case "coequalizer_size":
		return get("c")
	case "pullback_size":
		return get("c") * get("p") * get("q")
	case "pushout_size":
		return get("a") + get("b") - get("c")
	case "cone_components":
		return refPow(get("k"), get("n"))
	case "colimit_size":
		return get("n") * get("k")
	case "limit_preserved":
		return refPow(get("k"), get("n"))
	case "hom_functor_size":
		return 1 + (get("n")-1)*get("k")
	case "presheaf_assignments":
		return refPow(2, get("n")*get("k"))
	case "yoneda_transformations":
		return get("k")
	case "representable_choices":
		return 1 + (get("n")-1)*get("k")
	case "natural_pairs":
		return refPow(get("m")*(get("m")+1)/2, get("n"))
	case "natural_iso_pairs":
		return refPow(get("m"), get("n"))
	case "functor_category_objects":
		return refPow(get("m"), get("n"))
	case "equivalence_data":
		return refFact(get("n"))
	case "skeleton_classes":
		return get("c")
	}
	t.Fatalf("unknown category theory kind %q", kind)
	return 0
}

func TestCategoryAnswersRecomputeFromFacts(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range categoryIDs {
		for kp := 1; kp <= 3; kp++ {
			for draw := 0; draw < 30; draw++ {
				p, err := reg.GenerateContext(id, generator.GeneratorContext{Difficulty: 0.5, KPOrdinal: kp})
				if err != nil {
					t.Fatalf("%s kp%d: %v", id, kp, err)
				}
				if p.KPOrdinal != kp {
					t.Fatalf("%s reported kp%d for kp%d", id, p.KPOrdinal, kp)
				}
				want := recomputeCategory(t, p.Facts)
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

func TestCategoryOrdinalVariety(t *testing.T) {
	reg := generator.NewRegistry()
	Register(reg)
	for _, id := range categoryIDs {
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
