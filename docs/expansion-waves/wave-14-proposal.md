# Wave 14 proposal

Status: implemented on 2026-12-21.

Wave 14 raises the corpus from 3,130 to 3,180 concepts and creates the Algebraic Geometry
domain, `algebraic_geometry`, with one university course, `ag`.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| algebraic_geometry | university | 0 | 50 | +50 | `ag` |
| **Total** | | | | **+50** | |

## Why Algebraic Geometry

Algebraic geometry is the meeting point of the algebraic structures already taught in abstract
algebra and the categorical language installed in Wave 13. The existing corpus teaches rings,
ideals, localization, Noetherian rings, Krull dimension, discrete valuation rings, Groebner
bases and regular local rings. It also contains ten algebraic-geometry glossary entries in
`web/next-app/data/glossary/advanced.json`: affine variety, projective variety, Zariski
topology, dimension of a variety, singular and nonsingular points, scheme, sheaf and stalk.

The new domain turns that vocabulary into a structured path through affine and projective
varieties, local geometry, curves, sheaves and schemes. It does not repeat the ring-theoretic
definitions from abstract algebra or the categorical definitions from category theory; it
reuses them as prerequisites.

## Subdomains

1. `ag.affine` - affine algebraic sets, Zariski topology, coordinate rings, Nullstellensatz,
   irreducibility, polynomial maps, hypersurfaces, linear varieties, vanishing ideals and
   Groebner geometry.
2. `ag.projective` - projective space, affine charts, projective subspaces, homogeneous ideals,
   projective varieties, homogenization, Bezout's theorem, Segre and Veronese embeddings, and
   quadrics.
3. `ag.local_geometry` - function fields, rational maps and birational equivalence, blowups,
   dimension, Zariski tangent spaces, smooth and singular points, local rings, intersection
   multiplicity, normalization and the singular locus.
4. `ag.curves` - curves, valuations, Weil and Cartier divisors, linear equivalence, genus,
   Riemann-Roch, elliptic curves, canonical divisors, differentials and singular curves.
5. `ag.sheaves_schemes` - presheaves, sheaves and gluing, stalks, sheafification, ringed spaces,
   spectra, schemes, fiber products, coherent sheaves and sheaf cohomology.

## Prerequisites and overlap boundary

The domain is anchored in `abstract.rings.{def,ideal,polynomial,noetherian,localization}`,
`abstract.rings.{prime_ideal,groebner,krull,local,dvr,integral_closure}`,
`category_theory` through `cat.basics.category`, `cat.functors.contravariant`,
`cat.limits.pullback`, and `topology.basics`. Existing algebraic-geometry glossary entries are
reused and ring-theoretic definitions remain in `abstract_algebra.rings`.

## Quality gates

- 50 concepts split across five subdomains of 10 concepts each.
- Three section-aligned numeric families per concept, 150 families in total across 45 reusable
  numeric kinds.
- At least five distinct questions per ordinal in twelve draws and a recorded variety floor.
- Independent fact-based recomputation of every answer.
- A lesson over 1 KB with one H1, three aligned H2 sections, a theorem, a proof, a worked
  example, a counterexample and a common-mistake section.
- A three-entry knowledge-point shard with nine subgoals.
- A unique lesson-ledger row, a deliberate course target and the `algebraic_geometry` domain
  label.
- Encompasses coverage at or above the 50 percent floor through new enrichment links.
- No baseline exemption. The post-Stage-1 3,030-concept additive baseline stays frozen.
- Mastery band width stays 3.

## Review order

The first ten are the affine foundation:

1. `ag.affine.variety`
2. `ag.affine.zariski`
3. `ag.affine.coordinate_ring`
4. `ag.affine.nullstellensatz`
5. `ag.affine.irreducible`
6. `ag.affine.morphisms`
7. `ag.affine.hypersurface`
8. `ag.affine.linear_variety`
9. `ag.affine.vanishing_ideal`
10. `ag.affine.groebner_geometry`

## Alternatives considered

**Extend abstract algebra only.** Adding 50 concepts to `abstract_algebra` would reuse its
course, but it would blur commutative algebra with the geometric constructions that motivate
it.

**Combine with functional analysis.** Functional analysis is analytic and topological while
algebraic geometry is algebraic and categorical. Keeping them as separate 50-concept waves
keeps each review bounded and preserves clear prerequisite boundaries.
