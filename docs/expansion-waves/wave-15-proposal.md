# Wave 15 proposal

Status: implemented on 2026-12-21.

Wave 15 raises the corpus from 3,180 to 3,230 concepts and creates the Functional Analysis
and Operator Theory domain, `functional_analysis`, with one university course, `fa`.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| functional_analysis | university | 0 | 50 | +50 | `fa` |
| **Total** | | | | **+50** | |

## Why Functional Analysis and Operator Theory

Functional analysis is the bridge from the measure, metric and Hilbert-space foundations in
`real_analysis` to the operator methods used in quantum mechanics, partial differential
equations and mathematical physics. The existing corpus teaches Banach and Hilbert spaces,
bounded linear operators, the Riesz representation theorem, weak convergence, Hahn-Banach,
the open mapping theorem, the closed graph theorem and the uniform boundedness principle. It
also contains weak derivatives, Sobolev spaces, weak elliptic solutions and the multivariable
Fourier transform.

The new domain starts strictly above those foundations. It develops locally convex duality,
Banach-algebra spectral theory, compact and Fredholm operators, the spectral theorem for
bounded and unbounded operators, distributions and Sobolev embedding. The course does not
repeat the Hahn-Banach or open-mapping material already taught in `real_analysis.metric`.

## Subdomains

1. `fa.topological_vs` - locally convex spaces, seminorms and gauges, Frechet spaces, dual
   pairs, weak and weak-star topologies, Banach-Alaoglu, Krein-Milman, extreme points and
   reflexive spaces.
2. `fa.banach_algebras` - Banach algebras, the invertible group, spectrum and resolvent,
   spectral radius, the Gelfand transform, characters, holomorphic functional calculus,
   C-star algebras and Gelfand-Naimark.
3. `fa.compact_fredholm` - compact operators, finite-rank approximation, Riesz-Schauder
   theory, essential spectrum, Fredholm operators and index, Hilbert-Schmidt and trace-class
   operators, Schatten classes and compact singular value decomposition.
4. `fa.spectral_theory` - adjoints, self-adjoint and normal operators, unitary operators,
   symmetric versus self-adjoint domain conditions, spectral theorems, projection-valued
   measures, unbounded operators and Stone's theorem.
5. `fa.distributions_sobolev` - test functions, distributions, distributional derivatives,
   tempered distributions, Fourier transform on tempered distributions, Sobolev spaces,
   Sobolev embedding, Rellich-Kondrachov, Lax-Milgram and strongly continuous semigroups
   with Hille-Yosida.

## Prerequisites and overlap boundary

The domain is anchored in `real_analysis.metric` and `real_analysis.measure`,
`linear_algebra.functional`, `complex_numbers` through `complex.adv.analytic` and
`complex.adv.exponential`, and `topology.compact`. Hahn-Banach, Open Mapping, Closed Graph,
Uniform Boundedness, Banach and Hilbert basics and Lp inequalities stay in
`real_analysis.metric`; the new domain begins at locally convex duality and operator theory.
Existing weak-derivative, Sobolev and Fourier material in `calc.multi` is reused as
prerequisite context rather than duplicated.

## Quality gates

- 50 concepts split across five subdomains of 10 concepts each.
- Three section-aligned numeric families per concept, 150 families in total across 27 reusable
  numeric kinds.
- At least five distinct questions per ordinal in twelve draws and a recorded variety floor.
- Independent fact-based recomputation of every answer.
- A lesson over 1 KB with one H1, three aligned H2 sections, a theorem, a proof, a worked
  example, a counterexample and a common-mistake section.
- A three-entry knowledge-point shard with nine subgoals.
- A unique lesson-ledger row, a deliberate course target and the `functional_analysis` domain
  label.
- Encompasses coverage at or above the 50 percent floor through new enrichment links.
- No baseline exemption. The post-Stage-1 3,030-concept additive baseline stays frozen.
- Mastery band width stays 3.

## Review order

The first ten are the locally convex foundation:

1. `fa.topological_vs.locally_convex`
2. `fa.topological_vs.seminorms`
3. `fa.topological_vs.frechet`
4. `fa.topological_vs.dual_pairs`
5. `fa.topological_vs.weak_topology`
6. `fa.topological_vs.weak_star_topology`
7. `fa.topological_vs.alaoglu`
8. `fa.topological_vs.krein_milman`
9. `fa.topological_vs.extreme_points`
10. `fa.topological_vs.reflexive`

## Alternatives considered

**Extend real analysis only.** Adding 50 concepts to `real_analysis` would reuse its course,
but it would mix the metric measure-theory foundations with the duality, operator and
spectral theory that build on them.

**Combine with differential geometry.** Differential geometry depends on smooth manifolds,
multilinear algebra and representation theory planned for Wave 16, while functional analysis
is ready from the existing real analysis and linear algebra prerequisites. Keeping them as
separate 50-concept waves keeps each review bounded.
