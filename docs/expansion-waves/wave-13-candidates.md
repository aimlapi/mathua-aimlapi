# Wave 13 candidate ledger

Status: implemented on 2026-12-21.

Wave 13 adds 50 concepts in the `category_theory` domain and the `cat` course. Every id was
checked against the existing corpus before installation. The first ten form the pilot review
order.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| category_theory | university | 50 | 50 | +0 | `cat` |
| **Total** | | | | **+0** | |

## Subdomains

| Subdomain | Concepts |
|---|---:|
| `cat.adjunctions_monads` | 10 |
| `cat.basics` | 10 |
| `cat.functors` | 10 |
| `cat.limits` | 10 |
| `cat.yoneda` | 10 |

## Candidate concepts

### `cat.adjunctions_monads`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `cat.adjunctions_monads.adjunction` | Adjoint functors | `cat.functors.functor`, `cat.yoneda.universal_element` | yoneda_transformations, natural_pairs, hom_functor_size |
| `cat.adjunctions_monads.unit_counit` | Unit and counit of an adjunction | `cat.adjunctions_monads.adjunction`, `cat.functors.natural_transformation` | natural_iso_pairs, natural_pairs, iso_bijections |
| `cat.adjunctions_monads.hom_set` | Hom-set definition of adjunction | `cat.adjunctions_monads.adjunction`, `cat.yoneda.hom_functor` | hom_functor_size, yoneda_transformations, iso_bijections |
| `cat.adjunctions_monads.free_forgetful` | Free-forgetful adjunctions | `cat.adjunctions_monads.adjunction`, `cat.basics.concrete` | functor_choices, mono_injections, iso_bijections |
| `cat.adjunctions_monads.rapl_lacc` | Right adjoints preserve limits | `cat.adjunctions_monads.adjunction`, `cat.limits.preserves_limits` | limit_preserved, product_size, coproduct_size |
| `cat.adjunctions_monads.kan_extension` | Kan extensions | `cat.adjunctions_monads.adjunction`, `cat.functors.functor_category` | functor_choices, functor_category_objects, natural_pairs |
| `cat.adjunctions_monads.monad` | Monads | `cat.adjunctions_monads.adjunction`, `cat.functors.functor_category` | functor_choices, natural_pairs, natural_iso_pairs |
| `cat.adjunctions_monads.kleisli` | Kleisli category of a monad | `cat.adjunctions_monads.monad` | hom_total, composable_pairs, functor_choices |
| `cat.adjunctions_monads.eilenberg_moore` | Eilenberg-Moore category | `cat.adjunctions_monads.monad`, `cat.adjunctions_monads.kleisli` | functor_category_objects, hom_functor_size, product_size |
| `cat.adjunctions_monads.abelian` | Additive functors and abelian categories | `cat.functors.functor`, `cat.limits.preserves_limits`, `abstract.structures.exact_functor` | hom_total, pullback_size, coequalizer_size |

### `cat.basics`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `cat.basics.category` | Categories and composition | `abstract.structures.module_hom`, `topo.hom.chain_complex` | hom_total, composable_pairs, iso_bijections |
| `cat.basics.morphisms` | Monomorphisms and epimorphisms | `cat.basics.category` | mono_injections, epi_surjections, hom_total |
| `cat.basics.isomorphisms` | Isomorphisms and split morphisms | `cat.basics.morphisms` | iso_bijections, mono_injections, groupoid_inverse_pairs |
| `cat.basics.opposite` | Opposite categories | `cat.basics.category` | dual_composable, hom_total, iso_bijections |
| `cat.basics.subcategory` | Subcategories and full subcategories | `cat.basics.category` | subsets_objects, slice_objects, hom_total |
| `cat.basics.concrete` | Concrete categories | `cat.basics.subcategory`, `abstract.group.def` | mono_injections, iso_bijections, hom_total |
| `cat.basics.slice` | Slice and coslice categories | `cat.basics.category` | slice_objects, hom_total, subsets_objects |
| `cat.basics.universal` | Universal properties | `cat.basics.isomorphisms` | product_size, coproduct_size, slice_objects |
| `cat.basics.thin` | Thin categories and monoids | `cat.basics.category`, `discrete.sets.partial_order` | thin_morphisms, order_preserving_maps, subsets_objects |
| `cat.basics.groupoid` | Groupoids | `cat.basics.isomorphisms`, `abstract.group.def` | groupoid_inverse_pairs, iso_bijections, hom_total |

### `cat.functors`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `cat.functors.functor` | Covariant functors | `cat.basics.category`, `abstract.structures.exact_functor` | functor_choices, order_preserving_maps, iso_bijections |
| `cat.functors.contravariant` | Contravariant functors | `cat.functors.functor`, `cat.basics.opposite` | contravariant_maps, functor_choices, order_preserving_maps |
| `cat.functors.faithful` | Faithful functors | `cat.functors.functor` | mono_injections, functor_choices, order_preserving_maps |
| `cat.functors.full` | Full functors | `cat.functors.functor` | epi_surjections, functor_choices, order_preserving_maps |
| `cat.functors.essentially_surjective` | Essentially surjective functors | `cat.functors.functor` | epi_surjections, iso_bijections, functor_choices |
| `cat.functors.natural_transformation` | Natural transformations | `cat.functors.functor` | natural_pairs, order_preserving_maps, functor_choices |
| `cat.functors.natural_iso` | Natural isomorphisms | `cat.functors.natural_transformation` | natural_iso_pairs, iso_bijections, functor_choices |
| `cat.functors.functor_category` | Functor categories | `cat.functors.natural_transformation`, `cat.functors.functor` | functor_category_objects, natural_pairs, natural_iso_pairs |
| `cat.functors.equivalence` | Equivalence of categories | `cat.functors.full`, `cat.functors.faithful`, `cat.functors.essentially_surjective` | equivalence_data, epi_surjections, iso_bijections |
| `cat.functors.skeleton` | Skeletons of categories | `cat.functors.equivalence` | skeleton_classes, subsets_objects, equivalence_data |

### `cat.limits`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `cat.limits.initial_terminal` | Initial and terminal objects | `cat.basics.universal`, `cat.basics.category` | iso_bijections, hom_total, slice_objects |
| `cat.limits.product` | Categorical products | `cat.basics.universal`, `cat.limits.initial_terminal` | product_size, cone_components, slice_objects |
| `cat.limits.coproduct` | Categorical coproducts | `cat.limits.product`, `cat.basics.opposite` | coproduct_size, colimit_size, product_size |
| `cat.limits.equalizer` | Equalizers | `cat.limits.product`, `cat.basics.morphisms` | equalizer_size, mono_injections, hom_total |
| `cat.limits.coequalizer` | Coequalizers | `cat.limits.equalizer`, `cat.basics.opposite` | coequalizer_size, epi_surjections, coproduct_size |
| `cat.limits.pullback` | Pullbacks | `cat.limits.product`, `cat.limits.equalizer` | pullback_size, product_size, equalizer_size |
| `cat.limits.pushout` | Pushouts | `cat.limits.pullback`, `cat.limits.coproduct` | pushout_size, coproduct_size, coequalizer_size |
| `cat.limits.cone` | Cones and categorical limits | `cat.functors.functor`, `cat.limits.product`, `cat.limits.equalizer` | cone_components, limit_preserved, product_size |
| `cat.limits.colimit` | Cocones and colimits | `cat.limits.cone`, `cat.limits.coproduct`, `cat.limits.coequalizer` | colimit_size, coproduct_size, coequalizer_size |
| `cat.limits.preserves_limits` | Preservation of limits | `cat.limits.cone`, `cat.limits.colimit` | limit_preserved, cone_components, product_size |

### `cat.yoneda`

| id | Label | Prerequisite | Families |
|---|---|---|---|
| `cat.yoneda.hom_functor` | Hom functors | `cat.functors.functor`, `cat.basics.opposite` | hom_functor_size, slice_objects, hom_total |
| `cat.yoneda.representable` | Representable functors | `cat.yoneda.hom_functor`, `cat.functors.natural_iso` | representable_choices, yoneda_transformations, hom_functor_size |
| `cat.yoneda.universal_element` | Universal elements | `cat.basics.universal`, `cat.yoneda.representable` | yoneda_transformations, representable_choices, slice_objects |
| `cat.yoneda.yoneda_lemma` | Yoneda lemma | `cat.yoneda.representable`, `cat.functors.natural_transformation` | yoneda_transformations, natural_pairs, representable_choices |
| `cat.yoneda.yoneda_embedding` | Yoneda embedding | `cat.yoneda.yoneda_lemma`, `cat.functors.functor_category` | functor_category_objects, functor_choices, representable_choices |
| `cat.yoneda.presheaf` | Presheaves | `cat.functors.contravariant`, `cat.functors.functor_category` | presheaf_assignments, contravariant_maps, natural_pairs |
| `cat.yoneda.presheaf_category` | Presheaf categories | `cat.yoneda.presheaf`, `cat.functors.functor_category` | presheaf_assignments, functor_category_objects, natural_pairs |
| `cat.yoneda.fully_faithful` | Fully faithful Yoneda embedding | `cat.yoneda.yoneda_embedding`, `cat.functors.full`, `cat.functors.faithful` | mono_injections, epi_surjections, functor_category_objects |
| `cat.yoneda.cayley` | Cayley embedding via Yoneda | `cat.yoneda.yoneda_embedding`, `abstract.group.cayley` | iso_bijections, functor_choices, subsets_objects |
| `cat.yoneda.dedekind` | Dedekind-MacNeille completion via Yoneda | `cat.yoneda.yoneda_embedding`, `abstract.structures.galois` | subsets_objects, natural_pairs, yoneda_transformations |

## Pilot order

1. `cat.basics.category`
2. `cat.basics.morphisms`
3. `cat.basics.isomorphisms`
4. `cat.basics.opposite`
5. `cat.basics.subcategory`
6. `cat.basics.concrete`
7. `cat.basics.slice`
8. `cat.basics.universal`
9. `cat.basics.thin`
10. `cat.basics.groupoid`
