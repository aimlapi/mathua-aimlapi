# Wave 13 proposal

Status: implemented on 2026-12-21.

Wave 13 raises the corpus from 3,080 to 3,130 concepts and creates the Category Theory
domain, `category_theory`, with one university course, `cat`.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| category_theory | university | 0 | 50 | +50 | `cat` |
| **Total** | | | | **+50** | |

## Why Category Theory

Category theory is the common language behind the existing abstract algebra and algebraic
topology material and the prerequisite for the planned algebraic geometry, functional
analysis, differential geometry, algebraic topology and mathematical physics waves. The
existing corpus teaches exact sequences, Ext and Tor, derived functors, spectral sequences and
homological calculations without naming the categorical constructions that organize them.

The new domain does not repeat those calculations. It teaches categories and universal
properties, functors and natural transformations, the Yoneda lemma, limits and colimits,
adjunctions, monads and additive functors. Existing homological material is referenced as
concrete instances inside these concepts.

## Subdomains

1. `cat.basics` - categories, monomorphisms and epimorphisms, isomorphisms and split
   morphisms, opposite categories, subcategories, concrete, slice and universal properties,
   thin categories and monoids, groupoids.
2. `cat.functors` - covariant and contravariant functors, faithful, full and essentially
   surjective functors, natural transformations and isomorphisms, functor categories,
   equivalences and skeletons.
3. `cat.yoneda` - hom functors, representable functors, universal elements, the Yoneda lemma
   and embedding, presheaves and presheaf categories, full faithfulness and the Cayley and
   Dedekind-MacNeille instances.
4. `cat.limits` - initial and terminal objects, products and coproducts, equalizers and
   coequalizers, pullbacks and pushouts, cones, limits, colimits and their preservation.
5. `cat.adjunctions_monads` - adjoint functors in hom-set and unit-counit form, free-forgetful
   adjunctions, right adjoints preserving limits, Kan extensions, monads, Kleisli and
   Eilenberg-Moore categories, and additive functors with abelian categories.

## Prerequisites and overlap boundary

The domain is anchored in `abstract.structures.module_hom`, `topo.hom.chain_complex`,
`abstract.structures.exact_functor`, `abstract.group.def`, `abstract.structures.galois`,
`abstract.group.cayley` and `discrete.sets.partial_order`. It references existing
`abstract.structures.{exact_sequence,ext,derived_functor,spectral_sequence}` and `topo.hom.*`
as concrete instances rather than duplicating homological calculations.

## Quality gates

- 50 concepts split across five subdomains of 10 concepts each.
- Three section-aligned numeric families per concept, 150 families in total.
- At least five distinct questions per ordinal in twelve draws and a recorded variety floor.
- Independent fact-based recomputation of every answer.
- A proof-band lesson over 1 KB with one H1, three aligned H2 sections, definitions, a theorem,
  a proof, a worked example, a counterexample and a common-mistake section.
- A three-entry knowledge-point shard with nine subgoals.
- A unique lesson-ledger row, a deliberate course target and the `category_theory` domain label.
- No baseline exemption. The post-Stage-1 3,030-concept additive baseline stays frozen.
- Mastery band width stays 3.

## Review order

The first ten concepts are the basic category and morphism foundation:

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

They are installed and inspected before the remaining forty. The pilot check verified the
subdomain prefix rule, enrichment metadata density, lesson alignment and answer recomputation
before the rest of the wave was installed.

## Alternatives considered

**Merge into abstract algebra.** Adding 50 concepts to `abstract_algebra` would reuse its
course, but it would mix the categorical language needed by algebraic geometry and topology
with the existing group, ring and module syllabus.

**Combine with algebraic geometry.** Algebraic geometry depends on category theory for sheaves
and schemes, while category theory is ready from the existing module and chain-complex
prerequisites. Keeping them as separate 50-concept waves keeps each review bounded.
