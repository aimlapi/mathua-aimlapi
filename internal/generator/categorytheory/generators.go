// Package categorytheory generates the Wave 13 Category Theory domain.
// Every family computes a numeric count so the numeric grader can check every answer.

package categorytheory

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

type categoryGen struct {
	id, label string
	kinds     [3]string
}

var categoryConcepts = []categoryGen{
	{id: "cat.basics.category", label: "Categories and composition", kinds: [3]string{"hom_total", "composable_pairs", "iso_bijections"}},
	{id: "cat.basics.morphisms", label: "Monomorphisms and epimorphisms", kinds: [3]string{"mono_injections", "epi_surjections", "hom_total"}},
	{id: "cat.basics.isomorphisms", label: "Isomorphisms and split morphisms", kinds: [3]string{"iso_bijections", "mono_injections", "groupoid_inverse_pairs"}},
	{id: "cat.basics.opposite", label: "Opposite categories", kinds: [3]string{"dual_composable", "hom_total", "iso_bijections"}},
	{id: "cat.basics.subcategory", label: "Subcategories and full subcategories", kinds: [3]string{"subsets_objects", "slice_objects", "hom_total"}},
	{id: "cat.basics.concrete", label: "Concrete categories", kinds: [3]string{"mono_injections", "iso_bijections", "hom_total"}},
	{id: "cat.basics.slice", label: "Slice and coslice categories", kinds: [3]string{"slice_objects", "hom_total", "subsets_objects"}},
	{id: "cat.basics.universal", label: "Universal properties", kinds: [3]string{"product_size", "coproduct_size", "slice_objects"}},
	{id: "cat.basics.thin", label: "Thin categories and monoids", kinds: [3]string{"thin_morphisms", "order_preserving_maps", "subsets_objects"}},
	{id: "cat.basics.groupoid", label: "Groupoids", kinds: [3]string{"groupoid_inverse_pairs", "iso_bijections", "hom_total"}},
	{id: "cat.functors.functor", label: "Covariant functors", kinds: [3]string{"functor_choices", "order_preserving_maps", "iso_bijections"}},
	{id: "cat.functors.contravariant", label: "Contravariant functors", kinds: [3]string{"contravariant_maps", "functor_choices", "order_preserving_maps"}},
	{id: "cat.functors.faithful", label: "Faithful functors", kinds: [3]string{"mono_injections", "functor_choices", "order_preserving_maps"}},
	{id: "cat.functors.full", label: "Full functors", kinds: [3]string{"epi_surjections", "functor_choices", "order_preserving_maps"}},
	{id: "cat.functors.essentially_surjective", label: "Essentially surjective functors", kinds: [3]string{"epi_surjections", "iso_bijections", "functor_choices"}},
	{id: "cat.functors.natural_transformation", label: "Natural transformations", kinds: [3]string{"natural_pairs", "order_preserving_maps", "functor_choices"}},
	{id: "cat.functors.natural_iso", label: "Natural isomorphisms", kinds: [3]string{"natural_iso_pairs", "iso_bijections", "functor_choices"}},
	{id: "cat.functors.functor_category", label: "Functor categories", kinds: [3]string{"functor_category_objects", "natural_pairs", "natural_iso_pairs"}},
	{id: "cat.functors.equivalence", label: "Equivalence of categories", kinds: [3]string{"equivalence_data", "epi_surjections", "iso_bijections"}},
	{id: "cat.functors.skeleton", label: "Skeletons of categories", kinds: [3]string{"skeleton_classes", "subsets_objects", "equivalence_data"}},
	{id: "cat.yoneda.hom_functor", label: "Hom functors", kinds: [3]string{"hom_functor_size", "slice_objects", "hom_total"}},
	{id: "cat.yoneda.representable", label: "Representable functors", kinds: [3]string{"representable_choices", "yoneda_transformations", "hom_functor_size"}},
	{id: "cat.yoneda.universal_element", label: "Universal elements", kinds: [3]string{"yoneda_transformations", "representable_choices", "slice_objects"}},
	{id: "cat.yoneda.yoneda_lemma", label: "Yoneda lemma", kinds: [3]string{"yoneda_transformations", "natural_pairs", "representable_choices"}},
	{id: "cat.yoneda.yoneda_embedding", label: "Yoneda embedding", kinds: [3]string{"functor_category_objects", "functor_choices", "representable_choices"}},
	{id: "cat.yoneda.presheaf", label: "Presheaves", kinds: [3]string{"presheaf_assignments", "contravariant_maps", "natural_pairs"}},
	{id: "cat.yoneda.presheaf_category", label: "Presheaf categories", kinds: [3]string{"presheaf_assignments", "functor_category_objects", "natural_pairs"}},
	{id: "cat.yoneda.fully_faithful", label: "Fully faithful Yoneda embedding", kinds: [3]string{"mono_injections", "epi_surjections", "functor_category_objects"}},
	{id: "cat.yoneda.cayley", label: "Cayley embedding via Yoneda", kinds: [3]string{"iso_bijections", "functor_choices", "subsets_objects"}},
	{id: "cat.yoneda.dedekind", label: "Dedekind-MacNeille completion via Yoneda", kinds: [3]string{"subsets_objects", "natural_pairs", "yoneda_transformations"}},
	{id: "cat.limits.initial_terminal", label: "Initial and terminal objects", kinds: [3]string{"iso_bijections", "hom_total", "slice_objects"}},
	{id: "cat.limits.product", label: "Categorical products", kinds: [3]string{"product_size", "cone_components", "slice_objects"}},
	{id: "cat.limits.coproduct", label: "Categorical coproducts", kinds: [3]string{"coproduct_size", "colimit_size", "product_size"}},
	{id: "cat.limits.equalizer", label: "Equalizers", kinds: [3]string{"equalizer_size", "mono_injections", "hom_total"}},
	{id: "cat.limits.coequalizer", label: "Coequalizers", kinds: [3]string{"coequalizer_size", "epi_surjections", "coproduct_size"}},
	{id: "cat.limits.pullback", label: "Pullbacks", kinds: [3]string{"pullback_size", "product_size", "equalizer_size"}},
	{id: "cat.limits.pushout", label: "Pushouts", kinds: [3]string{"pushout_size", "coproduct_size", "coequalizer_size"}},
	{id: "cat.limits.cone", label: "Cones and categorical limits", kinds: [3]string{"cone_components", "limit_preserved", "product_size"}},
	{id: "cat.limits.colimit", label: "Cocones and colimits", kinds: [3]string{"colimit_size", "coproduct_size", "coequalizer_size"}},
	{id: "cat.limits.preserves_limits", label: "Preservation of limits", kinds: [3]string{"limit_preserved", "cone_components", "product_size"}},
	{id: "cat.adjunctions_monads.adjunction", label: "Adjoint functors", kinds: [3]string{"yoneda_transformations", "natural_pairs", "hom_functor_size"}},
	{id: "cat.adjunctions_monads.unit_counit", label: "Unit and counit of an adjunction", kinds: [3]string{"natural_iso_pairs", "natural_pairs", "iso_bijections"}},
	{id: "cat.adjunctions_monads.hom_set", label: "Hom-set definition of adjunction", kinds: [3]string{"hom_functor_size", "yoneda_transformations", "iso_bijections"}},
	{id: "cat.adjunctions_monads.free_forgetful", label: "Free-forgetful adjunctions", kinds: [3]string{"functor_choices", "mono_injections", "iso_bijections"}},
	{id: "cat.adjunctions_monads.rapl_lacc", label: "Right adjoints preserve limits", kinds: [3]string{"limit_preserved", "product_size", "coproduct_size"}},
	{id: "cat.adjunctions_monads.kan_extension", label: "Kan extensions", kinds: [3]string{"functor_choices", "functor_category_objects", "natural_pairs"}},
	{id: "cat.adjunctions_monads.monad", label: "Monads", kinds: [3]string{"functor_choices", "natural_pairs", "natural_iso_pairs"}},
	{id: "cat.adjunctions_monads.kleisli", label: "Kleisli category of a monad", kinds: [3]string{"hom_total", "composable_pairs", "functor_choices"}},
	{id: "cat.adjunctions_monads.eilenberg_moore", label: "Eilenberg-Moore category", kinds: [3]string{"functor_category_objects", "hom_functor_size", "product_size"}},
	{id: "cat.adjunctions_monads.abelian", label: "Additive functors and abelian categories", kinds: [3]string{"hom_total", "pullback_size", "coequalizer_size"}},
}

func Register(reg *generator.Registry) {
	for i := range categoryConcepts {
		g := &categoryConcepts[i]
		reg.Register(g.id, g)
	}
}

func (g *categoryGen) Generate(ctx generator.GeneratorContext) generator.Problem {
	label := g.label
	kp := ctx.KPOrdinal
	if kp < 1 || kp > 3 {
		kp = 1 + rand.Intn(3)
	}
	kind := g.kinds[kp-1]
	switch kind {
	case "hom_total":
		n := limit(2, 8)
		k := limit(1, 4)
		ans := n + n*(n-1)*k
		return mk(kind, label, kp, fmt.Sprintf("A finite category for %s has %d objects and exactly %d morphisms in each hom-set between distinct objects. How many morphisms does the category have in total? (enter a number)", label, n, k), ans, fmt.Sprintf("There are %d identity morphisms and %d times %d minus 1 ordered pairs of distinct objects, each with %d morphisms. That gives %d plus %d times %d minus 1 times %d = %d morphisms.", n, n, n, k, n, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "composable_pairs":
		n := limit(3, 8)
		k := limit(1, 3)
		ans := n * (n - 1) * (n - 2) * k * k
		return mk(kind, label, kp, fmt.Sprintf("A finite category for %s has %d objects and %d morphisms in each hom-set between distinct objects. How many composable pairs of nonidentity morphisms start at one object, pass through a second and end at a third, with all three objects distinct? (enter a number)", label, n, k), ans, fmt.Sprintf("Choose the three distinct objects in order in %d times %d minus 1 times %d minus 2 ways, then choose each of the two morphisms in %d ways. The count is %d.", n, n, n, k, ans), map[string]int{"n": n, "k": k})
	case "slice_objects":
		n := limit(2, 9)
		k := limit(1, 4)
		ans := 1 + (n-1)*k
		return mk(kind, label, kp, fmt.Sprintf("A finite category for %s has %d objects and %d morphisms in each hom-set between distinct objects. How many objects does the slice category over a fixed object have? (enter a number)", label, n, k), ans, fmt.Sprintf("An object of the slice category is a morphism into the fixed object. There is one identity morphism and %d minus 1 other source objects with %d morphisms each, so the total is %d.", n, k, ans), map[string]int{"n": n, "k": k})
	case "subsets_objects":
		n := limit(2, 14)
		ans := ipow(2, n)
		return mk(kind, label, kp, fmt.Sprintf("A finite category for %s has %d objects. How many full subcategories does it have? (enter a number)", label, n), ans, fmt.Sprintf("A full subcategory is determined by choosing any subset of the %d objects, so there are 2 to the %d = %d full subcategories.", n, n, ans), map[string]int{"n": n})
	case "thin_morphisms":
		n := limit(2, 15)
		ans := n * (n + 1) / 2
		return mk(kind, label, kp, fmt.Sprintf("In a thin category for %s whose objects form a linear order with %d elements, how many morphisms are there in total? (enter a number)", label, n), ans, fmt.Sprintf("A thin category has at most one morphism between any two objects. There are %d identity morphisms plus %d times %d minus 1 divided by 2 strict comparisons, giving %d morphisms.", n, n, n, ans), map[string]int{"n": n})
	case "groupoid_inverse_pairs":
		n := limit(2, 8)
		k := limit(1, 4)
		ans := n * (n - 1) / 2 * k
		return mk(kind, label, kp, fmt.Sprintf("A finite groupoid for %s has %d objects and exactly %d morphisms from each object to each other object. How many unordered inverse pairs of morphisms are there? (enter a number)", label, n, k), ans, fmt.Sprintf("Choose an unordered pair of distinct objects in %d times %d minus 1 divided by 2 ways, then choose a morphism in one direction in %d ways. Its inverse is determined, so there are %d inverse pairs.", n, n, k, ans), map[string]int{"n": n, "k": k})
	case "functor_choices":
		n := limit(2, 5)
		m := limit(2, 5)
		ans := ipow(m, n)
		return mk(kind, label, kp, fmt.Sprintf("How many functors are there from the discrete category on %d objects to a discrete category with %d objects in a check for %s? (enter a number)", n, m, label), ans, fmt.Sprintf("A discrete category has only identity morphisms, so a functor chooses one of the %d target objects for each of the %d source objects. That gives %d to the %d = %d functors.", m, n, m, n, ans), map[string]int{"n": n, "m": m})
	case "order_preserving_maps":
		m := limit(2, 7)
		n := limit(2, 7)
		ans := choose(m+n-1, m)
		return mk(kind, label, kp, fmt.Sprintf("A covariant functor for %s between thin categories is an order-preserving map. How many order-preserving maps go from a chain of %d elements to a chain of %d elements? (enter a number)", label, m, n), ans, fmt.Sprintf("Order-preserving maps from a chain of %d elements to a chain of %d elements are counted by the binomial coefficient C(%d + %d - 1, %d) = %d.", m, n, m, n, m, ans), map[string]int{"m": m, "n": n})
	case "contravariant_maps":
		m := limit(2, 7)
		n := limit(2, 7)
		ans := choose(m+n-1, m)
		return mk(kind, label, kp, fmt.Sprintf("A contravariant functor for %s between thin categories is an order-reversing map. How many order-reversing maps go from a chain of %d elements to a chain of %d elements? (enter a number)", label, m, n), ans, fmt.Sprintf("Reversing the target chain turns an order-reversing map into an order-preserving one, and the number is C(%d + %d - 1, %d) = %d.", m, n, m, ans), map[string]int{"m": m, "n": n})
	case "mono_injections":
		m := limit(2, 4)
		n := limit(4, 9)
		ans := falling(n, m)
		return mk(kind, label, kp, fmt.Sprintf("In the category of finite sets, how many monomorphisms go from a %d-element set to an %d-element set in a check for %s? (enter a number)", m, n, label), ans, fmt.Sprintf("A monomorphism in the category of sets is an injection. Choose distinct images for the %d elements in order: %d times %d minus 1 and so on for %d factors, giving %d injections.", m, n, n, m, ans), map[string]int{"m": m, "n": n})
	case "epi_surjections":
		k := limit(2, 4)
		n := k + limit(0, 3)
		ans := countSurjections(n, k)
		return mk(kind, label, kp, fmt.Sprintf("In the category of finite sets, how many epimorphisms go from an %d-element set to a %d-element set in a check for %s? (enter a number)", n, k, label), ans, fmt.Sprintf("An epimorphism in the category of sets is a surjection. Counting all functions and subtracting those that miss one or more of the %d target elements gives %d surjections.", k, ans), map[string]int{"n": n, "k": k})
	case "iso_bijections":
		n := limit(2, 8)
		ans := fact(n)
		return mk(kind, label, kp, fmt.Sprintf("In the category of finite sets, how many isomorphisms go from an %d-element set to itself in a check for %s? (enter a number)", n, label), ans, fmt.Sprintf("Isomorphisms in the category of sets are bijections, and an %d-element set has %d factorial = %d bijections to itself.", n, n, ans), map[string]int{"n": n})
	case "dual_composable":
		n := limit(3, 8)
		k := limit(1, 3)
		ans := n * (n - 1) * (n - 2) * k * k
		return mk(kind, label, kp, fmt.Sprintf("A finite category for %s has %d objects and %d morphisms in each hom-set between distinct objects. How many composable pairs of nonidentity morphisms with all three objects distinct are there in its opposite category? (enter a number)", label, n, k), ans, fmt.Sprintf("Opposite categories reverse every morphism, so the ordered triples of distinct objects and the two morphism choices are counted the same way. The count is %d.", ans), map[string]int{"n": n, "k": k})
	case "product_size":
		n := limit(2, 6)
		k := limit(2, 5)
		ans := ipow(k, n)
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, a product for %s is formed from %d sets each of size %d. What is the cardinality of the product? (enter a number)", label, n, k), ans, fmt.Sprintf("A tuple in the product chooses one of the %d elements of each of the %d sets independently, giving %d to the %d = %d tuples.", k, n, k, n, ans), map[string]int{"n": n, "k": k})
	case "coproduct_size":
		n := limit(2, 10)
		k := limit(2, 7)
		ans := n * k
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, a coproduct for %s is formed from %d sets each of size %d. What is the cardinality of the coproduct? (enter a number)", label, n, k), ans, fmt.Sprintf("A coproduct in the category of sets is a disjoint union. The %d disjoint sets of size %d have %d times %d = %d elements.", n, k, n, k, ans), map[string]int{"n": n, "k": k})
	case "equalizer_size":
		e := limit(1, 4)
		m := e + limit(1, 6)
		ans := e
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, two functions from an %d-element set to a target agree on exactly %d elements in a check for %s. What is the cardinality of their equalizer? (enter a number)", m, e, label), ans, fmt.Sprintf("The equalizer is the subset where the two functions agree. It contains exactly %d elements, so its cardinality is %d.", e, ans), map[string]int{"m": m, "e": e})
	case "coequalizer_size":
		c := limit(1, 4)
		n := c + limit(1, 7)
		ans := c
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, the equivalence relation generated by a parallel pair for %s has %d classes on an %d-element set. What is the cardinality of the coequalizer? (enter a number)", label, c, n), ans, fmt.Sprintf("The coequalizer is the quotient by the generated equivalence relation. Its elements are the equivalence classes, so it has %d = %d elements.", c, ans), map[string]int{"n": n, "c": c})
	case "pullback_size":
		c := limit(2, 5)
		p := limit(1, 4)
		q := limit(1, 4)
		ans := c * p * q
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, two maps for %s have fiber sizes %d and %d over each of %d base points. What is the cardinality of their pullback? (enter a number)", label, p, q, c), ans, fmt.Sprintf("Over each of the %d base points the fiber sizes %d and %d form %d times %d pairs, and summing over the base gives %d times %d times %d = %d.", c, p, q, p, q, c, p, q, ans), map[string]int{"c": c, "p": p, "q": q})
	case "pushout_size":
		c := limit(1, 4)
		a := c + limit(1, 5)
		b := c + limit(1, 5)
		ans := a + b - c
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, two inclusions for %s share an intersection of %d elements while the larger sets have sizes %d and %d. What is the cardinality of their pushout? (enter a number)", label, c, a, b), ans, fmt.Sprintf("The pushout is the union of the two sets with the shared part identified. Its size is %d + %d - %d = %d.", a, b, c, ans), map[string]int{"c": c, "a": a, "b": b})
	case "cone_components":
		n := limit(2, 6)
		k := limit(2, 5)
		ans := ipow(k, n)
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, a cone for %s over a discrete diagram of %d sets each of size %d from a singleton apex is determined by choosing one element from each set. How many such cones are there? (enter a number)", label, n, k), ans, fmt.Sprintf("For each of the %d sets choose one of its %d elements independently. The number of cones is %d to the %d = %d.", n, k, k, n, ans), map[string]int{"n": n, "k": k})
	case "colimit_size":
		n := limit(2, 8)
		k := limit(2, 4)
		ans := n * k
		return mk(kind, label, kp, fmt.Sprintf("In the category of sets, a colimit for %s that is a coproduct of %d sets each of size %d has how many elements? (enter a number)", label, n, k), ans, fmt.Sprintf("The coproduct is a disjoint union of the %d sets, so its cardinality is %d times %d = %d.", n, n, k, ans), map[string]int{"n": n, "k": k})
	case "limit_preserved":
		n := limit(2, 6)
		k := limit(2, 5)
		ans := ipow(k, n)
		return mk(kind, label, kp, fmt.Sprintf("A limit-preserving functor for %s sends a discrete diagram of %d sets each of size %d in the category of sets to a limit with how many elements? (enter a number)", label, n, k), ans, fmt.Sprintf("The limit of a discrete diagram of sets is their product. Choosing one element from each of the %d sets of size %d gives %d to the %d = %d tuples.", n, k, k, n, ans), map[string]int{"n": n, "k": k})
	case "hom_functor_size":
		n := limit(2, 8)
		k := limit(1, 4)
		ans := 1 + (n-1)*k
		return mk(kind, label, kp, fmt.Sprintf("A finite category for %s has %d objects and %d morphisms in each hom-set between distinct objects. Across all objects, how many morphisms appear in the covariant hom functor at a fixed first object? (enter a number)", label, n, k), ans, fmt.Sprintf("The hom functor at a fixed object collects all morphisms from it. There is the identity and %d minus 1 other targets with %d morphisms each, giving %d morphisms.", n, k, ans), map[string]int{"n": n, "k": k})
	case "presheaf_assignments":
		n := limit(2, 4)
		k := limit(1, 4)
		ans := ipow(2, n*k)
		return mk(kind, label, kp, fmt.Sprintf("A presheaf for %s on a discrete category with %d objects assigns to each object a subset of a fixed %d-element set. How many such assignments are there? (enter a number)", label, n, k), ans, fmt.Sprintf("Each of the %d objects chooses one of 2 to the %d subsets, and the choices are independent. The number of assignments is 2 to the %d times %d = %d.", n, k, n, k, ans), map[string]int{"n": n, "k": k})
	case "yoneda_transformations":
		k := limit(2, 12)
		ans := k
		return mk(kind, label, kp, fmt.Sprintf("By the Yoneda lemma for %s, a functor takes value of size %d at a representing object. How many natural transformations go from the corresponding representable functor to that functor? (enter a number)", label, k), ans, fmt.Sprintf("The Yoneda lemma identifies those natural transformations with elements of the value set. Since that set has %d = %d elements, there are %d natural transformations.", k, ans, ans), map[string]int{"k": k})
	case "representable_choices":
		n := limit(2, 8)
		k := limit(1, 4)
		ans := 1 + (n-1)*k
		return mk(kind, label, kp, fmt.Sprintf("A representable functor for %s on a finite category with %d objects has %d morphisms in each hom-set between distinct objects. Across all objects, how many elements does the representable functor have? (enter a number)", label, n, k), ans, fmt.Sprintf("A representable functor is isomorphic to a hom functor. Its total number of elements is the identity plus %d minus 1 other targets with %d morphisms each, giving %d.", n, k, ans), map[string]int{"n": n, "k": k})
	case "natural_pairs":
		n := limit(2, 5)
		m := limit(2, 6)
		ans := ipow(m*(m+1)/2, n)
		return mk(kind, label, kp, fmt.Sprintf("A natural transformation for %s between functors from the discrete category on %d objects to a chain of %d elements exists when the first value is at most the second at every object. How many pairs of functors admit such a natural transformation? (enter a number)", label, n, m), ans, fmt.Sprintf("At each object there are %d times %d plus 1 divided by 2 ordered pairs with first value at most second. The %d objects choose independently, giving %d pairs.", m, m, n, ans), map[string]int{"n": n, "m": m})
	case "natural_iso_pairs":
		n := limit(2, 5)
		m := limit(2, 7)
		ans := ipow(m, n)
		return mk(kind, label, kp, fmt.Sprintf("A natural isomorphism for %s between functors from the discrete category on %d objects to a chain of %d elements requires equal values at every object. How many pairs of functors are naturally isomorphic? (enter a number)", label, n, m), ans, fmt.Sprintf("Each of the %d objects chooses one common value among the %d chain elements, so there are %d to the %d = %d pairs.", n, m, m, n, ans), map[string]int{"n": n, "m": m})
	case "functor_category_objects":
		n := limit(2, 5)
		m := limit(2, 5)
		ans := ipow(m, n)
		return mk(kind, label, kp, fmt.Sprintf("A functor category for %s has as objects functors from the discrete category on %d objects to a discrete category with %d objects. How many objects does the functor category have? (enter a number)", label, n, m), ans, fmt.Sprintf("Each of the %d source objects chooses one of the %d target objects, and there are no morphism constraints. The functor category therefore has %d to the %d = %d objects.", n, m, m, n, ans), map[string]int{"n": n, "m": m})
	case "equivalence_data":
		n := limit(2, 8)
		ans := fact(n)
		return mk(kind, label, kp, fmt.Sprintf("An equivalence of discrete categories for %s on %d objects is determined by a bijection on objects. How many such equivalences are there on a fixed set of %d objects? (enter a number)", label, n, n), ans, fmt.Sprintf("A bijection on %d objects is a permutation, and there are %d factorial = %d such maps.", n, n, ans), map[string]int{"n": n})
	case "skeleton_classes":
		c := limit(1, 4)
		n := c + limit(1, 6)
		ans := c
		return mk(kind, label, kp, fmt.Sprintf("A finite category for %s has %d objects partitioned into %d isomorphism classes. How many objects does its skeleton have? (enter a number)", label, n, c), ans, fmt.Sprintf("A skeleton has exactly one object from each isomorphism class, so %d classes give %d objects.", c, ans), map[string]int{"n": n, "c": c})
	}
	return mk(kind, g.label, kp, "Unknown category theory family", 0, "No family was selected.", nil)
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

func stirling2(n, k int) int {
	if k == 0 {
		if n == 0 {
			return 1
		}
		return 0
	}
	if n == 0 || k > n {
		return 0
	}
	prev := make([]int, k+1)
	prev[0] = 1
	for i := 1; i <= n; i++ {
		next := make([]int, k+1)
		for j := 1; j <= k && j <= i; j++ {
			next[j] = prev[j-1] + j*prev[j]
		}
		prev = next
	}
	return prev[k]
}

func countSurjections(n, k int) int {
	if k < 0 || n < k {
		return 0
	}
	return fact(k) * stirling2(n, k)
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
