# Completeness roadmap and execution direction

This document is the master plan and operational direction for taking Mathua from its current
3,030-concept corpus to comprehensive coverage across **pure mathematics, physics, applied
mathematics and mathematical physics**, while closing the remaining quality debt in the existing
catalog.

It is an **analytical-tier** document (`AGENTS.md` section 6): it records measured baselines,
overlap boundaries and multi-wave execution rules rather than short procedural steps, so
`scripts/check_ste.py` does not cover it. Every rule in `AGENTS.md` still applies: no emoji
(section 1), no hardcoded drift against code or corpus counts (section 7), American spelling
(`scripts/check_docs.py`) and no Oxford comma in lists (section 8).

---

## 1. Strategic direction

1. **Mathua is not mathematics-only.** Physics is explicitly in scope and is built **before**
   Mathematical Physics. Learners encounter physical phenomena and models (mechanics,
   electromagnetism, thermodynamics, waves, optics and introductory quantum mechanics) before
   formalizing them with symplectic manifolds, unbounded self-adjoint operators, Riemannian
   geometry and gauge bundles.
2. **All major mathematical fields are in scope.** Pure mathematics, applied mathematics and
   foundational computer science algorithms are all included rather than narrowed to a single
   audience.
3. **Physics is not too big when decomposed into waves.** Rather than treating physics as one
   monolithic domain, this roadmap splits it into **four 50-concept foundation domains** (200
   initial concepts, expandable to 120 concepts per domain in a second pass just like the
   existing math domains), plus a **50-concept Mathematical Physics capstone** once both Physics
   and upper-division pure math are in place. That matches Mathua's proven 50-concept wave unit
   (established in `docs/expansion-waves/wave-11-proposal.md`) and works cleanly with Mathua's
   symbolic, numeric, expression, tuple and ordering problem generators without requiring
   experimental lab equipment.
4. **Hardening comes before expansion.** Closing the small, measured quality debts in the
   existing 3,030 concepts prevents copying structural defects into 19 new waves.

---

## 2. Verified starting baseline (2026-12-21)

Every figure below was verified directly against the repository guards (`scripts/counts.py --check`,
`scripts/check_docs.py`, `scripts/audit_lessons.py`, `go run scripts/validate_graph.go` and
`scripts/audit_depth.py --check`):

| Metric | Measured value | Owner / guard |
|---|---:|---|
| Concepts | 4,035 | `data/concepts/*.json`, `scripts/validate_graph.go` |
| Subject domains | 43 | `data/concepts/*.json` (excluding `enrichment.json`) |
| Courses | 50 | `data/courses.json`, `scripts/counts.py --check` |
| Course-reachable concepts | 4,035 / 4,035 (0 unreachable) | `scripts/check_docs.py` |
| Lesson mappings | 4,035 entries across 4,035 unique source files | `data/lessons/lessons.json`, `scripts/audit_lessons.py` |
| Shared lesson files | 0 source files serving 0 extra mappings | `data/lessons/lessons.json` |
| Byte-identical distinct lesson files | 0 groups | `data/lessons/teaching/` |
| Knowledge-point shards | 4,035 files, 12,105 KPs (3 per concept) | `data/lessons/kp/`, `scripts/audit_lessons.py` |
| Academic-depth structural verdicts | 4,035 `strong`; every applicable dimension `adequate` or `not_applicable` | `docs/audit/academic-depth-baseline.json` |
| Remaining per-domain expansion slots | 0 | `docs/content-expansion.md` section 5.5 |
| Dropped-figure orphan caption candidates | 0 paragraphs across 0 lessons | `docs/lesson-media.md`, `scripts/audit_lesson_media.py` |
| Generator packages with recompute tests | 42 of 42 | `internal/generator/*/*_test.go` |

### Existing coverage that future waves must not duplicate

Several advanced fields already have real multi-concept subdomains inside the corpus.
Every wave proposal must record an explicit overlap boundary against these existing clusters:

- **Differential geometry pieces** already in `calc3` (`calc.vec.christoffel`,
  `calc.vec.covariant_derivative`, `calc.vec.riemann_tensor`, `calc.vec.connection_form`,
  `calc.vec.geodesic`, `calc.vec.differential_form`, `calc.vec.wedge_product`,
  `calc.vec.exterior_derivative`, `calc.vec.pullback`, `calc.vec.hodge_star`,
  `calc.vec.de_rham`, `calc.vec.stokes_manifold`), `topology.differential` (10 concepts) and
  `topology.manifolds` (6 concepts including `topo.fiber_bundle`). Zero Lie groups or Lie algebras
  exist today.
- **Homological algebra** already in `topology.homological` (10 concepts: chain complexes, long
  exact sequences, snake lemma, five lemma, Kunneth, universal coefficient theorem,
  Euler-Poincare, homology of spheres, projective spaces and tori), `topology.algebraic` (16
  concepts) and `abstract_algebra.structures` (exact sequences, Ext and Tor, projective and
  injective modules, free resolutions, chain homotopies, exact and derived functors, spectral
  sequences, direct limits) plus `abstract.group.cohomology`.
- **Functional analysis foundations** already in `real_analysis.metric` (25 concepts: Lp spaces,
  Holder and Minkowski, Banach and Hilbert spaces, bounded linear operators, Riesz
  representation, orthogonal projection, Uniform Boundedness Principle, Open Mapping, Closed
  Graph, Hahn-Banach, weak convergence), `linear_algebra.functional` (10 concepts),
  `calc.multi.{weak_derivative,sobolev,weak_solution,green_function}`,
  `ode.integral.{fredholm,resolvent}` and `ml.kernel.rkhs`.
- **Commutative algebra foundations** already in `abstract_algebra.rings` (Noetherian and
  Artinian rings, localization, Krull dimension, regular local rings, primary decomposition,
  Groebner bases, DVRs, completions) plus `nt.adv.elliptic_curve` and `nt.app.ecc`.
- **Representation theory** already in `abstract_algebra.representations` (13 concepts:
  representations, characters, Maschke, Schur, induced representations, orthogonality, regular
  representation, tensor products, Frobenius reciprocity, Young tableaux, Burnside pq theorem).
- **Coding theory and information basics** already in `discrete_math.coding` (10 concepts:
  Shannon entropy, linear, Hamming, cyclic, BCH, Reed-Solomon, convolutional and LDPC codes,
  generator and parity-check matrices, Singleton bound), `discrete.alg.huffman` and
  `probability_theory.information` (`prob.info.entropy`, `prob.info.kl`).
- **Classical mechanics, PDEs, control and stochastic calculus** already in
  `differential_equations.variational` (10 concepts: Euler-Lagrange, Legendre transform,
  Hamilton's equations, Noether's theorem, geodesics), `differential_equations.{pde,pde_theory}`
  (17 concepts), `optimization.control` (10 concepts: HJB, LQR, Riccati, MPC, costate,
  bang-bang) and `probability_theory.{processes,stochastic_calculus}` (23 concepts: Markov
  chains, martingales, Brownian motion, Ito formula and isometry, Girsanov, Fokker-Planck,
  Kalman filter).
- **Algorithms inside discrete math** already in `discrete_math.algorithms` (9 concepts:
  quicksort, merge sort, binary search (rather than the diagnostic's info-gain CAT), Dijkstra,
  dynamic programming, greedy, Huffman, backtracking, branch-and-bound), alongside
  `data_structures_algorithms` (15 concepts).

---

## 3. Master task list

### Stage 1 — Harden the existing 3,030 concepts

Complete these tasks before opening Wave 12 so the existing corpus sets the exact quality bar
that every new wave inherits.

- [x] **Task 1.1 — Bring `arith.place.base_five` from `adequate` to `strong`.**
  - File: `data/lessons/authored/arith.place.base_five.md` (currently missing a `misconception`
    marker under the `foundations` band rubric; note `docs/audit/depth-campaign-progress.md`
    records open community PR 481 touching this lesson—check PR status first so work is not
    duplicated).
  - Verify: `python3 scripts/audit_depth.py` reports `3,030 strong, 0 adequate, 0 thin, 0 missing`.

- [x] **Task 1.2 — Fix the `enrichment` domain leak in `scripts/audit_depth.py`.**
  - In `scripts/audit_depth.py` (`concepts()`), `data/concepts/enrichment.json` is not skipped;
    because `enrichment.json` carries more keys for `ml.regularization.dropout` than
    `data/concepts/machine_learning.json`, `len(item) > len(current)` overwrites its domain with
    the filename fallback `enrichment`, causing the baseline to report 26 domains instead of 25.
  - Skip `enrichment.json` inside `audit_depth.concepts()` (matching `scripts/counts.py` and
    `scripts/scaffold-wave.py`), regenerate `docs/audit/academic-depth-baseline.json` and verify
    every script reports **25 domains**.

- [x] **Task 1.3 — Eliminate duplicate and shared lesson source mappings.**
  - Replace the 5 `stat.prob.*` lessons (`stat.prob.basic`, `stat.prob.complement`,
    `stat.prob.compound`, `stat.prob.counting`, `stat.prob.sample_space`) that share copies of
    OpenStax Prealgebra section 5.5 with genuinely distinct, concept-specific lesson files.
  - Separate the byte-identical trio `teaching/calc.deriv.product_rule.md`,
    `teaching/calc.deriv.quotient_rule.md` and `teaching/calc.deriv.sum_rule.md` into focused
    single-concept lessons.
  - Systematically split the remaining 57 shared lesson files (101 shared mappings concentrated
    in `calc1` [33], `calc2` [23], `precalculus` [22], `algebra` [20], `linear_algebra` [14],
    `prealgebra` [12], `calc3` [8], `arithmetic` [5], `trigonometry` [5] and smaller counts in
    five other domains) so every concept owns a dedicated lesson source (`3,030` sources for
    `3,030` concepts), regenerating KP shards only where headings change and preserving third-party
    attribution rules (`docs/academic-depth.md`).

- [x] **Task 1.4 — Resolve all 31 dropped-figure caption candidates.**
  - Work through `docs/lesson-media.md` (31 paragraphs across 17 lessons: 0 certain, 30 strong,
    1 likely).
  - For each instance, either bind a verified diagram asset in `data/diagrams/meta.json` (with
    license and concept mapping) or remove the orphaned caption paragraph if no figure is needed.
  - Verify: `python3 scripts/audit_lesson_media.py` and `python3 scripts/check_docs.py` pass with
    zero remaining orphan candidates.

- [x] **Task 1.5 — Raise per-dimension structural depth across the existing 3,030 lessons.**
  - `docs/audit/academic-depth-baseline.json` currently shows gaps in individual dimensions even
    where band-level verdicts pass:
    - `notation`: 121 `missing`
    - `misconceptions`: 852 `thin`
    - `intuition`: 1,495 `missing`
    - `derivations`: 2,142 `missing`, 360 `thin`
    - `definition`: 2,652 `missing`
    - `connections`: 3,004 `thin`
  - Remediate in priority order: `notation` -> `misconceptions` -> `definition` -> `intuition`
    -> `derivations` -> `connections`. Calibrate regex/heading detection in
    `scripts/audit_depth.py` whenever a human review finds a false negative, recording the rule
    change alongside the regenerated baseline.

- [x] **Task 1.6 — Expand independent fact-recomputation tests across all generator packages.**
  - Add independent recomputation tests to the two packages that currently lack any
    (`internal/generator/combinatorics/` and `internal/generator/dsa/`).
  - Audit the other 22 packages so every computed (`numeric`, `symbolic`, `expression`, `complex`,
    `tuple`, `polynomial`) family parses its inputs from the generated prompt or `Facts` and
    recomputes the answer independently of the generator body, closing the class of wrong-answer
    defects documented in `docs/expansion-waves/wave-11-review.md`.

- [x] **Task 1.7 — Close the `trigonometry` course gap.**
  - `trigonometry` (120 concepts) is currently the only domain without its own dedicated course
    (reached only through `a2` and `pc`). Add a `trig` course to `data/courses.json`, verify
    course targets close over all 120 trigonometry concepts and run `scripts/counts.py --write`
    and `scripts/check_docs.py` to keep course counts synchronized.

---

#### Stage 1 completion record (2026-12-21)

All seven Stage 1 tasks are complete and the recorded structural checks pass:

- `arith.place.base_five` now includes a named misconception and a related-concepts section, so the 3,030-concept Stage 1 snapshot was `strong`.
- `scripts/audit_depth.py` skips `enrichment.json`; the depth baseline reports 25 domains and 3,030 concepts.
- The 57 shared lesson sources serving 158 concepts were split into 101 new dedicated authored files. Every concept now owns one unique source, the five `stat.prob.*` lessons are distinct concept-specific files, and the three derivative rule lessons are separate focused lessons. Attribution records stay keyed by concept, and `data/expansion-baseline.json` records the intentional Stage 1 remapping.
- All 31 orphan caption candidates were resolved by converting 29 `Solution` labels to bold headings and removing two stripped graph captions; `docs/lesson-media.md` and `data/lessons/figure-audit.json` now report 0 candidates.
- Structural depth coverage is complete: the baseline has 0 `missing` and 0 `thin` dimension entries. The audit added orientation intros, explicit definitions, notation sections, concept-specific common mistakes and graph-derived related-concepts sections where needed. `scripts/audit_depth.py` calibration now recognizes plural definition and misconception headings, bold-term definitions and procedural theorem or proof evidence; foundation and proof bands mark derivations `not_applicable` per the band rubric, and the rule change is recorded in `docs/academic-depth.md`.
- Independent recomputation tests were added to `internal/generator/combinatorics/` and `internal/generator/dsa/`, bringing the corpus to 24 of 24 generator packages with recomputation coverage.
- The `trig` course now covers all 120 trigonometry concepts, bringing the catalog to 31 courses; README and documentation counts are synchronized.

---

### Stage 2 — Lock the completeness taxonomy and guardrails

- [x] **Task 2.1 — Build a machine-checked MSC2020 + Physics coverage ledger.**
  - Create `data/curriculum-coverage.json` (modeled on
    `web/next-app/scripts/glossary-coverage.json`) listing every MSC2020 top-level mathematics
    classification (00–97) and every Physics subject area (classical mechanics, electromagnetism,
    thermodynamics and statistical mechanics, waves and optics, quantum mechanics, relativity,
    mathematical physics).
  - Map every existing concept/subdomain and every planned wave (Waves 12–30) to its taxonomy
    bucket, with explicit statuses (`covered`, `partial_subdomain`, `planned`, `out_of_scope_with_reason`).

- [x] **Task 2.2 — Enforce the coverage ledger in CI checks.**
  - Add a validation pass in `scripts/check_docs.py` (or a dedicated script called from
    `Makefile` `validate`) confirming every domain in `data/concepts/*.json` is registered in
    `data/curriculum-coverage.json` and that `docs/completeness-roadmap.md` agrees with live
    counts.
  - Register `docs/completeness-roadmap.md` in `DOCS` inside `scripts/check_docs.py` once Stage 1
    and Stage 2 land.

- [x] **Task 2.3 — Standardize wave sizing and additive baselines.**
  - Keep the **50-concept initial wave** contract per new domain (with a mandatory **10-concept
    pilot review** before authoring the remaining 40).
  - Once a new domain proves a clean defect rate at 50 concepts, authorize a follow-up wave to
    bring it to 120 concepts (matching the standard domain floor in `docs/content-expansion.md`).
  - Freeze the post-Stage-1 3,030-concept snapshot in `data/expansion-baseline.json` (or a
    versioned baseline) so `scripts/check_additive.py` guarantees zero regressions across all
    future waves.

---

#### Stage 2 completion record (2026-12-21)

All three Stage 2 tasks are complete:

- `data/curriculum-coverage.json` lists every MSC2020 top-level classification and the seven Physics subject areas, maps every live concept subdomain to one MSC2020 bucket and maps Waves 12–30 to their MSC2020 buckets and physics areas. The 19 planned waves add a 1,005-concept extension across 18 new domains to reach the planned 4,035-concept target across a 43-domain structure.
- `scripts/check_docs.py` validates the ledger in `check_curriculum_coverage()`, including statuses, live subdomain coverage, bucket and wave consistency, the Physics areas and the roadmap baseline counts and projection. `docs/completeness-roadmap.md` is registered in `DOCS`.
- `data/curriculum-coverage.json` records the wave policy (`50` initial new-domain concepts, a `10`-concept pilot and a `120`-concept follow-up target). `scripts/scaffold-wave.py` enforces `pilot_size` 10 and the initial 50-concept and follow-up 70-concept contracts for Waves 12 and later. `data/expansion-baseline.json` is frozen at the post-Stage-1 3,030-concept snapshot with 3,030 lessons, and `scripts/check_additive.py` validates future waves against it.

---

### Stage 3 — Pure Mathematics completion (Waves 12–16)

Ordered by prerequisite readiness in the current DAG and unifying leverage across existing
domains. Every domain in Stage 3 uses the `proof` band in `scripts/audit_depth.py` (requiring
definitions, theorem statements, proofs or proof sketches, worked examples and counterexamples).

- [x] **Task 3.1 — Wave 12: Mathematical Logic & Foundations (`logic`, course `logic`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `logic.first_order` — syntax, structures, Tarski semantics, soundness, Godel completeness,
       compactness, Lowenheim-Skolem, ultraproducts intro
    2. `logic.model_theory` — elementary equivalence and embeddings, quantifier elimination,
       categoricity, types, saturated models, o-minimality intro
    3. `logic.proof_theory` — natural deduction, sequent calculus, cut elimination, Peano
       arithmetic, Godel's first and second incompleteness theorems, Tarski undefinability, Lob's
       theorem
    4. `logic.set_theory` — ZFC axioms, ordinals and transfinite induction, cardinal arithmetic
       and cofinality, Axiom of Choice equivalents, constructible universe L, forcing and
       independence of CH
    5. `logic.computability_types` — recursive functions, Rice's theorem, Turing degrees and
       arithmetical hierarchy, untyped and simply typed lambda calculus, Curry-Howard
       correspondence, dependent types intro
  - **Prerequisites:** `discrete_math.{logic,sets,proof,automata}`, `real_analysis.order`.
  - **Overlap boundary:** Do not repeat truth tables, basic quantifiers, DFA/NFA/CFG or NP
    completeness already in `discrete_math`.

#### Wave 12 completion record (2026-12-21)

Wave 12 is complete. It adds the `logic` domain with 50 concepts across five subdomains, the `logic` course with 19 measured targets that reach all 50 concepts, 150 numeric families in `internal/generator/logic`, 50 authored lessons and 50 KP shards. The package has independent recomputation tests. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 12 as delivered and `docs/expansion-waves/wave-12-review.md` records the wave review.

- [x] **Task 3.2 — Wave 13: Category Theory (`category_theory`, course `cat`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `cat.basics` — categories, morphisms (mono/epi/iso/split), opposite categories,
       subcategories, concrete and slice categories, universal properties
    2. `cat.functors` — covariant and contravariant functors, full/faithful/essentially
       surjective, natural transformations, functor categories, equivalence of categories
    3. `cat.yoneda` — representable functors, Yoneda lemma, Yoneda embedding, presheaves,
       universal elements, Cayley and Dedekind as Yoneda instances
    4. `cat.limits` — initial/terminal objects, products and coproducts, equalizers and
       coequalizers, pullbacks and pushouts, cones and general limits/colimits, preservation of
       limits
    5. `cat.adjunctions_monads` — adjoint functors (unit/counit and hom-set forms), free-forgetful
       adjunctions, RAPL/LACC, Kan extensions intro, monads and Kleisli/Eilenberg-Moore
       categories, abelian categories and additive functors
  - **Prerequisites:** `abstract_algebra.{groups,rings,structures}`, `topology.{basics,homological}`.
  - **Overlap boundary:** Reference existing `abstract.structures.{exact_sequence,ext,derived_functor,spectral_sequence}` and `topo.hom.*` as concrete instances rather than duplicating homological calculations.

#### Wave 13 completion record (2026-12-21)

Wave 13 is complete. It adds the `category_theory` domain with 50 concepts across five subdomains, the `cat` course with 16 measured targets that reach all 50 concepts, 150 numeric families in `internal/generator/categorytheory`, 50 authored lessons and 50 KP shards. The package has independent recomputation tests. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 13 as delivered and `docs/expansion-waves/wave-13-review.md` records the wave review.

- [x] **Task 3.3 — Wave 14: Algebraic Geometry (`algebraic_geometry`, course `ag`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `ag.affine` — affine algebraic sets, Zariski topology, coordinate rings, Hilbert's
       Nullstellensatz, irreducible varieties, polynomial maps and morphisms
    2. `ag.projective` — projective space, homogeneous ideals, projective varieties,
       homogenization and affine charts, Segre and Veronese embeddings, Bezout's theorem
    3. `ag.local_geometry` — function fields, rational maps and birational equivalence, blowing
       up, dimension of varieties, Zariski tangent space, smooth vs singular points
    4. `ag.curves` — algebraic curves, valuations and local rings on smooth curves, Weil and
       Cartier divisors, linear equivalence, genus, Riemann-Roch theorem, elliptic curves as
       group varieties
    5. `ag.sheaves_schemes` — presheaves and sheaves, stalks and sheafification, ringed spaces,
       Spec(R) and affine schemes, general schemes, fiber products, coherent sheaves and
       sheaf cohomology intro
  - **Prerequisites:** `abstract_algebra.rings` (Noetherian, localization, Krull dimension,
    regular local rings, DVRs, Groebner bases), `category_theory`, `topology.basics`.
  - **Overlap boundary:** Reuse the 10 algebraic-geometry glossary entries already in
    `web/next-app/data/glossary/advanced.json`; do not duplicate ring-theoretic definitions
    already in `abstract_algebra.rings`.

#### Wave 14 completion record (2026-12-21)

Wave 14 is complete. It adds the `algebraic_geometry` domain with 50 concepts across five subdomains, the `ag` course with 22 measured targets that reach all 50 concepts, 150 numeric families in `internal/generator/algebraicgeometry`, 45 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests, the enrichment overlay publishes `encompasses` links for the 50 new concepts and the generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 14 as delivered and `docs/expansion-waves/wave-14-review.md` records the wave review.

- [x] **Task 3.4 — Wave 15: Functional Analysis & Operator Theory (`functional_analysis`, course `fa`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `fa.topological_vs` — locally convex spaces, seminorms, Frechet spaces, dual pairs,
       weak and weak-* topologies, Banach-Alaoglu, Krein-Milman, reflexive spaces
    2. `fa.banach_algebras` — Banach algebras, invertible group, spectrum and resolvent set,
       spectral radius formula, Gelfand transform, C*-algebras and Gelfand-Naimark intro
    3. `fa.compact_fredholm` — compact operators, Riesz-Schauder theory, Fredholm operators and
       index, Hilbert-Schmidt and trace-class operators, singular value decomposition for compact
       operators
    4. `fa.spectral_theory` — adjoint, normal, unitary and self-adjoint operators, symmetric vs
       self-adjoint domain distinction, spectral theorem for bounded self-adjoint/normal
       operators, projection-valued measures, unbounded operators and Stone's theorem
    5. `fa.distributions_sobolev` — test functions and distributions, distributional derivatives,
       tempered distributions and Fourier transform, Sobolev embedding and Rellich-Kondrachov,
       Lax-Milgram theorem, strongly continuous semigroups (Hille-Yosida)
  - **Prerequisites:** `real_analysis.{metric,measure}`, `linear_algebra.functional`,
    `complex_numbers`, `topology.compact`.
  - **Overlap boundary:** Keep Hahn-Banach, Open Mapping, Closed Graph, Uniform Boundedness,
    Banach/Hilbert basics and Lp inequalities inside `real_analysis.metric`; `functional_analysis`
    starts strictly above them.

#### Wave 15 completion record (2026-12-21)

Wave 15 is complete. It adds the `functional_analysis` domain with 50 concepts across five subdomains, the `fa` course with 21 measured targets that reach all 50 concepts, 150 numeric families in `internal/generator/functionalanalysis` across 27 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests, the enrichment overlay publishes `encompasses` links for the 50 new concepts and the generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 15 as delivered and `docs/expansion-waves/wave-15-review.md` records the wave review.

- [x] **Task 3.5 — Wave 16: Differential Geometry & Lie Theory (`differential_geometry`, course `diffgeo`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `diffgeo.manifolds` — smooth atlases and transitions, smooth maps, immersions and
       submersions, submanifolds, partitions of unity, cotangent bundle, Lie derivative and
       Frobenius theorem
    2. `diffgeo.riemannian` — Riemannian metrics, musical isomorphisms, length and distance,
       Levi-Civita connection, parallel transport, exponential map, normal coordinates,
       Hopf-Rinow theorem
    3. `diffgeo.curvature` — sectional, Ricci and scalar curvature, Bianchi identities, Jacobi
       fields, Gauss-Bonnet theorem, second fundamental form, minimal surfaces, comparison
       theorems (Bonnet-Myers)
    4. `diffgeo.bundles` — vector bundles, sections and frames, principal G-bundles, Ehresmann
       connections and curvature forms, holonomy, characteristic classes intro (Chern and Euler
       classes)
    5. `diffgeo.lie` — matrix and abstract Lie groups, Lie algebras and exponential map,
       Baker-Campbell-Hausdorff, Lie group homomorphisms and Lie's theorems, adjoint
       representation, Killing form, semisimple Lie algebras and root systems
  - **Prerequisites:** `calc3` (`calculus.vector`), `topology.{differential,manifolds}`,
    `linear_algebra.multilinear`, `abstract_algebra.{groups,representations}`.
  - **Overlap boundary:** Build on (do not repeat) `calc.vec.{differential_form,wedge_product,exterior_derivative,christoffel,riemann_tensor,connection_form}` and `topo.diff.*`, treating them as coordinate/calculus prerequisites to global intrinsic geometry and Lie theory.

#### Wave 16 completion record (2026-12-21)

Wave 16 is complete. It adds the `differential_geometry` domain with 50 concepts, the `diffgeo` course with 18 measured targets that reach all 50 concepts, 150 numeric families in `internal/generator/differentialgeometry` across 23 reusable kinds, 50 authored lessons and 50 KP shards. The Lie material is split between `diffgeo.lie` for Lie groups and `diffgeo.lie_algebras` for Lie algebras so Lie groups map to MSC 22 and Lie algebras map to MSC 17, with `diffgeo.manifolds`, `diffgeo.riemannian`, `diffgeo.curvature` and `diffgeo.bundles` under MSC 53. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 16 as delivered and `docs/expansion-waves/wave-16-review.md` records the wave review.

---

### Stage 4 — Physics foundations (Waves 17–20)

Physics is built **before** Mathematical Physics so every formalism in Stage 6 has concrete
physical models underneath it. Each Physics domain uses the `procedural` band in
`scripts/audit_depth.py` (worked examples, derivations or laws, dimensional consistency,
misconceptions and computed problem generators).

- [x] **Task 4.1 — Wave 17: Classical Mechanics (`classical_mechanics`, course `mech`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `mech.kinematics` — 1D/3D kinematics, projectile and circular motion, polar/cylindrical
       velocity and acceleration, relative motion, dimensional analysis
    2. `mech.newtonian` — Newton's laws, free-body analysis, friction and drag, constrained
       motion, center of mass, systems of particles
    3. `mech.conservation` — work-energy theorem, conservative forces and potential energy,
       linear momentum, elastic and inelastic collisions, variable-mass systems (rocket equation)
    4. `mech.rotation_gravity` — torque, moment of inertia and parallel-axis theorem, angular
       momentum, rigid-body dynamics and Euler's equations, non-inertial frames (Coriolis and
       centrifugal), Newtonian gravitation and Kepler orbits
    5. `mech.oscillations_analytical` — simple, damped and driven harmonic oscillators, resonance,
       coupled oscillators and normal modes, generalized coordinates and constraints, Lagrangian
       mechanics, Hamiltonian formulation and phase space, special relativity kinematics and
       4-momentum
  - **Prerequisites:** `calc1`–`calc3`, `linear_algebra`, `differential_equations`.
  - **Overlap boundary:** Keep pure variational math in `differential_equations.variational`
    (`ode.variational.euler_lagrange`, `hamilton_equations`, `noether`); `classical_mechanics`
    focuses on physical modeling, generalized coordinates, constraints, units and real physical
    systems.

#### Wave 17 completion record (2026-12-21)

Wave 17 is complete. It adds 50 concepts in `classical_mechanics`, course `mech` with 19 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/classicalmechanics` across 22 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 17 as delivered and `docs/expansion-waves/wave-17-review.md` records the wave review.

- [x] **Task 4.2 — Wave 18: Electromagnetism (`electromagnetism`, course `em`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `em.electrostatics` — Coulomb's law, electric field, Gauss's law, electric potential,
       electrostatic energy, conductors and shielding, multipole expansion, method of images in
       electrostatics
    2. `em.dielectrics_circuits` — capacitance, polarization and bound charges, electric
       displacement D, Ohm's law and continuity equation, Kirchhoff's laws, RC, RL and RLC
       transient and AC impedance circuits
    3. `em.magnetostatics` — Lorentz force, Biot-Savart law, Ampere's law, magnetic vector
       potential, magnetic dipoles, magnetization and auxiliary field H, ferromagnetism basics
    4. `em.electrodynamics` — Faraday's law of induction, Lenz's law, self and mutual inductance,
       displacement current, full Maxwell equations (integral and differential), Poynting
       theorem and electromagnetic momentum
    5. `em.waves_relativity` — electromagnetic wave equation, plane waves and polarization,
       reflection/refraction and Fresnel equations, waveguides and cavities, retarded potentials
       and dipole radiation, relativistic field tensor F_uv
  - **Prerequisites:** `calc3` vector calculus (`curl`, `divergence`, `greens_theorem`, `stokes`,
    `divergence_theorem`), `differential_equations.pde`, `classical_mechanics`.

#### Wave 18 completion record (2026-12-21)

Wave 18 is complete. It adds 50 concepts in `electromagnetism`, course `em` with 11 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/electromagnetism` across 25 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 18 as delivered and `docs/expansion-waves/wave-18-review.md` records the wave review.

- [x] **Task 4.3 — Wave 19: Thermodynamics & Statistical Mechanics (`thermodynamics_statmech`, course `thermo`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `thermo.laws` — temperature and zeroth law, equations of state (ideal and van der Waals),
       work and heat, first law, heat capacities, adiabatic and isothermal processes, enthalpy
    2. `thermo.entropy_engines` — second law, Carnot cycle and efficiency, Clausius inequality,
       entropy changes, third law, refrigerators and heat pumps
    3. `thermo.potentials` — Helmholtz and Gibbs free energy, thermodynamic identities and
       Maxwell relations, chemical potential, Clausius-Clapeyron equation, phase diagrams and
       critical points
    4. `thermo.kinetic_ensembles` — kinetic theory of gases, Maxwell-Boltzmann distribution,
       mean free path and transport, microstates and Boltzmann entropy, microcanonical, canonical
       and grand-canonical ensembles, partition functions
    5. `thermo.quantum_stat` — equipartition and its failure, density of states, Fermi-Dirac
       statistics and Fermi gas, Bose-Einstein statistics and condensation, blackbody radiation
       (Planck law), Ising model and mean-field phase transitions
  - **Prerequisites:** `calc3`, `probability_theory`, `classical_mechanics`.

#### Wave 19 completion record (2026-12-21)

Wave 19 is complete. It adds 50 concepts in `thermodynamics_statmech`, course `thermo` with 16 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/thermostatmech` across 29 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 19 as delivered and `docs/expansion-waves/wave-19-review.md` records the wave review.

- [x] **Task 4.4 — Wave 20: Waves, Optics & Quantum Mechanics (`quantum_mechanics`, course `qm`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `qm.waves_optics` — traveling and standing waves, superposition and beats, Doppler effect,
       group vs phase velocity, geometric optics (Snell, mirrors, thin lenses), interference
       (double-slit, thin films), Fraunhofer diffraction and Rayleigh criterion
    2. `qm.foundations` — blackbody/photoelectric/Compton effects, de Broglie waves, wave
       packets and Heisenberg uncertainty, time-dependent and time-independent Schrodinger
       equation, probability current and Ehrenfest's theorem
    3. `qm.one_d` — infinite and finite square wells, potential barrier and quantum tunneling,
       delta-function potentials, quantum harmonic oscillator (analytic and ladder operators),
       scattering matrix and transmission coefficients
    4. `qm.formalism_3d` — Dirac bra-ket notation, observables and commutators, generalized
       uncertainty, orbital angular momentum and spherical harmonics, central potentials,
       hydrogen atom spectrum and radial wavefunctions
    5. `qm.spin_approx` — electron spin and Pauli matrices, Stern-Gerlach, addition of angular
       momentum (Clebsch-Gordan), identical particles and Pauli exclusion, time-independent
       perturbation theory, variational principle, WKB approximation, Fermi's golden rule and
       entanglement/Bell inequalities
  - **Prerequisites:** `linear_algebra`, `complex_numbers`, `differential_equations`,
    `electromagnetism`, `thermodynamics_statmech`.

#### Wave 20 completion record (2026-12-21)

Wave 20 is complete. It adds 50 concepts in `quantum_mechanics`, course `qm` with 17 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/quantummechanics` across 28 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 20 as delivered and `docs/expansion-waves/wave-20-review.md` records the wave review.

---

### Stage 5 — Applied Mathematics pillars (Waves 21–29)

Every applied pillar below is included in the master curriculum.

- [x] **Task 5.1 — Wave 21: Game Theory & Mechanism Design (`game_theory`, course `games`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `games.normal_form` — strategic form, strict and weak dominance, iterated elimination,
       pure Nash equilibrium, mixed strategies, support-enumeration and indifference principle,
       correlated equilibrium
    2. `games.extensive_form` — game trees, backward induction, subgame-perfect equilibrium,
       credible threats, finitely and infinitely repeated games, folk theorem, bargaining
       (Rubinstein)
    3. `games.incomplete_info` — Bayesian games, Bayes-Nash equilibrium, signaling games,
       perfect Bayesian equilibrium, screening and adverse selection, moral hazard
    4. `games.cooperative` — transferable-utility games, the core, Bondareva-Shapley theorem,
       Shapley value, nucleolus, stable matching (Gale-Shapley), coalition formation
    5. `games.mechanisms_auctions` — social choice and Arrow's impossibility, Gibbard-Satterthwaite,
       revelation principle, first-price/second-price/English/Dutch auctions, revenue equivalence,
       Myerson optimal auctions, VCG mechanisms
  - **Prerequisites:** `optimization.saddle`, `probability_theory`.
  - **Overlap boundary:** Keep zero-sum saddle optimization in `optimization.saddle`
    (`optim.zero_sum_game`, `optim.minimax`) and build general multi-player strategic theory here.

#### Wave 21 completion record (2026-12-21)

Wave 21 is complete. It adds 50 concepts in `game_theory`, course `games` with 19 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/gametheory` across 24 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 21 as delivered and `docs/expansion-waves/wave-21-review.md` records the wave review.

- [x] **Task 5.2 — Wave 22: Information Theory (`information_theory`, course `infotheory`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `info.measures` — joint and conditional entropy, chain rules, mutual information and
       conditional mutual information, KL divergence, Gibbs' inequality, Jensen and log-sum
       inequalities, data-processing inequality, Fano's inequality
    2. `info.source_coding` — asymptotic equipartition property (AEP), typical sets, prefix codes
       and Kraft-McMillan inequality, Shannon source coding theorem, optimal Huffman and
       arithmetic coding, Lempel-Ziv universal compression
    3. `info.channel_capacity` — discrete memoryless channels (BSC, BEC, symmetric), channel
       capacity, jointly typical sequences, Shannon's noisy-channel coding theorem, feedback
       capacity, channel coding converse
    4. `info.continuous` — differential entropy, Gaussian maximizes entropy, additive white
       Gaussian noise (AWGN) channel, Shannon-Hartley theorem, parallel Gaussian channels and
       water-filling, colored Gaussian noise
    5. `info.advanced` — rate-distortion theory and Blahut-Arimoto, Fisher information and
       de Bruijn/Cramer-Rao links, maximum-entropy distributions, method of types and Sanov's
       theorem, multi-user channels (MAC, broadcast, Slepian-Wolf)
  - **Prerequisites:** `probability_theory.information`, `discrete_math.coding`, `statistics`.
  - **Overlap boundary:** Algebraic error-correcting code constructions remain in
    `discrete_math.coding`; `information_theory` owns fundamental limits, asymptotics and
    channel/source theorems.

#### Wave 22 completion record (2026-12-21)

Wave 22 is complete. It adds 50 concepts in `information_theory`, course `infotheory` with 19 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/informationtheory` across 23 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 22 as delivered and `docs/expansion-waves/wave-22-review.md` records the wave review.

- [x] **Task 5.3 — Wave 23: Continuum Mechanics & Fluid Dynamics (`continuum_fluid_mechanics`, course `fluids`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `fluids.kinematics` — Lagrangian vs Eulerian descriptions, material derivative, deformation
       gradient, strain and rate-of-strain tensors, vorticity and circulation, streamlines and
       pathlines
    2. `fluids.conservation` — Reynolds transport theorem, continuity equation, Cauchy stress
       tensor and Cauchy momentum equation, angular momentum symmetry, energy balance and
       constitutive laws
    3. `fluids.elasticity` — linear elasticity, Hooke's law and Lame parameters, Navier-Cauchy
       equations, compatibility conditions, torsion/bending beams, elastic P and S waves
    4. `fluids.inviscid_viscous` — Euler equations, Bernoulli's equation, Kelvin's circulation
       theorem, potential flow and complex potentials, Kutta-Joukowski lift, Newtonian fluids
       and Navier-Stokes equations, exact viscous flows (Couette, Poiseuille, Stokes)
    5. `fluids.boundary_turbulence` — dimensional analysis and Buckingham Pi theorem, Reynolds,
       Mach and Froude numbers, Prandtl boundary layer and Blasius solution, hydrodynamic
       stability (Rayleigh, Orr-Sommerfeld), compressible gas dynamics and shocks, Kolmogorov
       turbulence scaling
  - **Prerequisites:** `calc3`, `complex_numbers`, `differential_equations.{pde,pde_theory}`,
    `classical_mechanics`.

#### Wave 23 completion record (2026-12-21)

Wave 23 is complete. It adds 50 concepts in `continuum_fluid_mechanics`, course `fluids` with 17 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/continuumfluids` across 19 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 23 as delivered and `docs/expansion-waves/wave-23-review.md` records the wave review.

- [x] **Task 5.4 — Wave 24: Financial Mathematics & Quantitative Finance (`financial_math`, course `finmath`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `finmath.fixed_income` — compounding conventions, present value and cash flows, bond
       pricing, yield to maturity, duration and convexity, term structure, spot and forward rates,
       swaps
    2. `finmath.portfolio` — mean-variance optimization, efficient frontier, two-fund separation,
       CAPM, Sharpe and Sortino ratios, factor models (APT), utility theory and risk aversion,
       Kelly criterion
    3. `finmath.discrete_derivatives` — forwards and futures, put-call parity, one-step and
       multi-step binomial trees, replication and no-arbitrage, risk-neutral probability,
       Fundamental Theorems of Asset Pricing (discrete), American options and early exercise
    4. `finmath.black_scholes` — geometric Brownian motion, Black-Scholes PDE and closed-form
       pricing, change of numeraire and Girsanov pricing, Greeks (Delta, Gamma, Vega, Theta, Rho),
       delta-gamma hedging, implied volatility and volatility smile
    5. `finmath.rates_risk` — short-rate models (Vasicek, CIR, Hull-White), Heath-Jarrow-Morton
       framework, exotic options (barrier, Asian, lookback), local and stochastic volatility
       (Heston), credit risk (Merton structural and reduced-form intensity models), Monte Carlo
       option pricing
  - **Prerequisites:** `probability_theory.{processes,stochastic_calculus}`,
    `optimization.conic_apps`, `differential_equations.pde`, `numerical_analysis`.

#### Wave 24 completion record (2026-12-21)

Wave 24 is complete. It adds 50 concepts in `financial_math`, course `finmath` with 18 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/financialmath` across 19 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 24 as delivered and `docs/expansion-waves/wave-24-review.md` records the wave review.

- [x] **Task 5.5 — Wave 25: Actuarial Mathematics & Risk Theory (`actuarial_math`, course `actuarial`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `act.survival` — future lifetime random variables, survival and hazard functions (force of
       mortality), curtate future lifetime, life tables and fractional-age assumptions (UDD,
       constant force), Gompertz-Makeham laws, select-and-ultimate tables
    2. `act.life_contingencies` — whole-life, term and endowment insurances, life annuities
       (due, immediate, continuous), actuarial present value and variance, multiple-life
       (joint-life, last-survivor) and multiple-decrement models
    3. `act.premiums_reserves` — equivalence principle, net and gross premiums, loss-at-issue
       random variables, prospective and retrospective policy values, Thiele's differential
       equation, Hattendorff's theorem, Markov multi-state insurance models
    4. `act.loss_models` — frequency-severity decomposition, collective vs individual risk models,
       compound Poisson and compound negative binomial distributions, Panjer recursion,
       deductibles, policy limits and reinsurance (excess-of-loss, quota-share)
    5. `act.credibility_ruin` — limited fluctuation credibility, Buhlmann and Buhlmann-Straub
       credibility, classical Cramer-Lundberg surplus process, adjustment coefficient, Lundberg
       inequality and ruin probabilities, Value-at-Risk (VaR), Tail-VaR and coherent risk measures
  - **Prerequisites:** `probability_theory`, `statistics`, `financial_math`.

#### Wave 25 completion record (2026-12-21)

Wave 25 is complete. It adds 50 concepts in `actuarial_math`, course `actuarial` with 17 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/actuarialmath` across 18 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 25 as delivered and `docs/expansion-waves/wave-25-review.md` records the wave review.

- [x] **Task 5.6 — Wave 26: Mathematical Biology & Epidemiology (`math_biology`, course `mathbio`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `bio.populations` — exponential and logistic growth, Allee effect, harvesting and
       bifurcations, discrete maps (Ricker, Beverton-Holt, logistic chaos), age- and
       stage-structured Leslie matrices
    2. `bio.interacting` — Lotka-Volterra predator-prey and competition, Holling functional
       responses, Rosenzweig-MacArthur limit cycles, mutualism, metapopulations (Levins) and
       food-web stability
    3. `bio.epidemiology` — SIR, SIS and SEIR compartmental models, basic reproduction number
       R_0 and next-generation matrix, final-size relation, herd immunity and vaccination
       thresholds, endemic equilibria, stochastic branching outbreaks
    4. `bio.biochem_neuro` — law of mass action, Michaelis-Menten enzyme kinetics and
       quasi-steady-state approximation, Hill cooperativity, genetic toggle switches and
       repressilator, Hodgkin-Huxley and FitzHugh-Nagumo excitable dynamics
    5. `bio.spatial_evolution` — Fisher-KPP traveling waves, chemotaxis (Keller-Segel),
       reaction-diffusion systems and Turing instability, Hardy-Weinberg equilibrium, selection
       and mutation-selection balance, Wright-Fisher genetic drift, replicator equations and
       evolutionarily stable strategies (ESS)
  - **Prerequisites:** `differential_equations.{dynamical,pde}`, `probability_theory`,
    `linear_algebra`, `game_theory`.

#### Wave 26 completion record (2026-12-21)

Wave 26 is complete. It adds 50 concepts in `math_biology`, course `mathbio` with 23 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/mathbiology` across 20 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 26 as delivered and `docs/expansion-waves/wave-26-review.md` records the wave review.

- [x] **Task 5.7 — Wave 27: Signal Processing & Control Theory (`signal_control`, course `sigctrl`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `sigctrl.lti` — continuous and discrete signals, LTI systems, impulse response and
       convolution, causality and BIBO stability, difference and differential system equations
    2. `sigctrl.transforms` — continuous and discrete Fourier transforms (CTFT, DTFT, DFT/FFT),
       Laplace and Z-transforms, regions of convergence, poles, zeros and frequency response
    3. `sigctrl.sampling_filters` — Nyquist-Shannon sampling theorem, aliasing and reconstruction,
       windowing and spectral leakage, FIR and IIR digital filter design (Butterworth, Chebyshev),
       power spectral density and Wiener filtering, wavelets and short-time Fourier analysis
    4. `sigctrl.classical_control` — feedback loops, transfer functions and sensitivity, Routh-Hurwitz
       stability, root locus, Bode and Nyquist plots, gain and phase margins, PID tuning
    5. `sigctrl.state_space` — state-space realizations, controllability and observability
       Gramians and Kalman rank tests, pole placement (Ackermann), Luenberger observers and
       separation principle, Lyapunov stability for control, Kalman-Bucy filter and H-infinity
       robustness intro
  - **Prerequisites:** `linear_algebra`, `complex_numbers`, `differential_equations.transforms`,
    `optimization.control`, `probability_theory.processes`.
  - **Overlap boundary:** Keep optimal-control optimization methods (`hjb`, `lqr`, `mpc`,
    `collocation`, `bang_bang`) in `optimization.control`; `signal_control` owns transforms,
    filtering, classical frequency-domain design and state-space estimation/feedback theory.

#### Wave 27 completion record (2026-12-21)

Wave 27 is complete. It adds 50 concepts in `signal_control`, course `sigctrl` with 15 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/signalcontrol` across 20 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 27 as delivered and `docs/expansion-waves/wave-27-review.md` records the wave review.

- [x] **Task 5.8 — Wave 28: Operations Research & Stochastic Modeling (`operations_research`, course `or`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `or.network_flows` — minimum-cost flow, multi-commodity flow, project scheduling
       (CPM/PERT), vehicle routing and traveling-salesman formulations, facility location
    2. `or.inventory_supply` — EOQ and quantity discounts, dynamic lot sizing (Wagner-Whitin),
       newsvendor model, (s, S) and base-stock policies, bullwhip effect and multi-echelon
       inventory
    3. `or.queueing` — Kendall notation, Little's law, M/M/1, M/M/c and M/M/c/K queues, Erlang B
       and C formulas, M/G/1 and Pollaczek-Khinchine formula, priority queues, Jackson and
       closed queueing networks
    4. `or.mdp_dp` — finite-horizon dynamic programming, infinite-horizon discounted MDPs,
       Bellman optimality, value and policy iteration, average-reward MDPs, optimal stopping and
       multi-armed bandits
    5. `or.reliability_sim` — coherent systems and structure functions, series/parallel/k-out-of-n
       reliability, renewal-reward maintenance policies, discrete-event simulation, random-variate
       generation, common random numbers and antithetic/stratified variance reduction
  - **Prerequisites:** `optimization`, `graph_theory`, `probability_theory.processes`.

#### Wave 28 completion record (2026-12-21)

Wave 28 is complete. It adds 50 concepts in `operations_research`, course `or` with 22 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/operationsresearch` across 22 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 28 as delivered and `docs/expansion-waves/wave-28-review.md` records the wave review.

- [x] **Task 5.9 — Wave 29: Expand Data Structures & Algorithms (`data_structures_algorithms`, course `dsa1` + `dsa2`, +105 concepts, 15 -> 120)**
  - Brings the one undersized existing domain from 15 concepts up to the 120-concept standard
    floor, organized into clean subdomains (with a second course `dsa2` for advanced algorithms):
    1. Amortized analysis and classic structures (dynamic arrays, deque, skip lists, treaps,
       red-black trees, B-trees, splay trees, binary/binomial/Fibonacci heaps, disjoint-set
       union with path compression)
    2. Hashing and probabilistic structures (universal and perfect hashing, cuckoo hashing,
       Bloom filters, Count-Min sketch, HyperLogLog)
    3. Range and spatial queries (prefix sums, Fenwick/BIT, segment trees, lazy propagation,
       sparse tables, persistent trees, kd-trees, quadtrees)
    4. String algorithms (tries, KMP, Rabin-Karp, Z-algorithm, Aho-Corasick, suffix arrays,
       LCP arrays, suffix trees, Burrows-Wheeler transform)
    5. Graph and flow algorithms (Bellman-Ford, Floyd-Warshall, Johnson, Tarjan SCC, bridges
       and articulation points, Kruskal/Prim MST, Ford-Fulkerson/Edmonds-Karp/Dinic max flow,
       min-cost max-flow, Hopcroft-Karp bipartite matching, 2-SAT)
    6. Computational geometry and advanced paradigms (convex hull, line-segment intersection,
       closest pair, Voronoi/Delaunay, sweep line, FFT polynomial multiplication, randomized
       algorithms, streaming and online algorithms, competitive analysis, cache-oblivious and
       parallel work-span models)
  - **Prerequisites:** Existing 15 `dsa.*` concepts, `discrete_math.{algorithms,complexity}`,
    `graph_theory`.
  - **Overlap boundary:** Do not duplicate the 9 concepts in `discrete_math.algorithms`; link to
    them as prerequisites or specialize into data-structure/implementation analysis.

#### Wave 29 completion record (2026-12-21)

Wave 29 is complete. It adds 105 concepts in `data_structures_algorithms` (bringing the domain from 15 to 120), course `dsa2` with 61 measured targets covering the expansion, 315 numeric families in `internal/generator/dsa` using 21 reusable kinds, 105 authored lessons and 105 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 105 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 29 as delivered and `docs/expansion-waves/wave-29-review.md` records the wave review.

---

### Stage 6 — Mathematical Physics capstone (Wave 30)

Built **only after** Stage 3 (`functional_analysis`, `differential_geometry`) and Stage 4 (all
four Physics domains) are complete. Uses the `proof` band in `scripts/audit_depth.py`.

- [x] **Task 6.1 — Wave 30: Mathematical Physics (`mathematical_physics`, course `mathphys`, +50 concepts)**
  - **Subdomains (10 concepts each):**
    1. `mathphys.symplectic` — symplectic manifolds, Darboux theorem, Hamiltonian vector fields,
       Poisson brackets, canonical transformations, Liouville integrability and action-angle
       variables, momentum maps and Marsden-Weinstein symplectic reduction
    2. `mathphys.quantum_spectral` — Hilbert-space axioms of quantum mechanics, Stone's theorem
       and unitary evolution, essential self-adjointness (Kato-Rellich), spectral decomposition
       of Schrodinger operators, min-max principle, scattering theory (Moller wave operators),
       path integrals and Feynman-Kac formula
    3. `mathphys.symmetry_reps` — Wigner's theorem, projective representations, SU(2) and SO(3)
       spinor double cover, Wigner-Eckart theorem, Lorentz and Poincare groups, Wigner
       classification of particles, Dirac equation and Clifford algebras
    4. `mathphys.statmech_rigorous` — Gibbs measures and DLR equations, thermodynamic limit,
       transfer-matrix solution of the Ising model, Peierls argument and phase transitions,
       correlation inequalities (FKG, Griffiths), renormalization group fixed points
    5. `mathphys.relativity_gauge` — Lorentzian manifolds and causal structure, geodesics and
       energy conditions, Einstein field equations, Schwarzschild and Kerr metrics, singularity
       theorems intro, principal bundles and gauge fields, Yang-Mills equations, instantons and
       topological invariants
  - **Prerequisites:** `functional_analysis`, `differential_geometry`, `classical_mechanics`,
    `electromagnetism`, `thermodynamics_statmech`, `quantum_mechanics`.

#### Wave 30 completion record (2026-12-21)

Wave 30 is complete. It adds 50 concepts in `mathematical_physics`, course `mathphys` with 18 measured targets reaching all 50 new concepts, 150 numeric families in `internal/generator/mathematicalphysics` across 24 reusable kinds, 50 authored lessons and 50 KP shards. The package has independent recomputation tests and the enrichment overlay publishes `encompasses` links for the 50 new concepts. The generated graph, mastery units, web concept data, flow positions and depth baseline were regenerated. `make validate`, generator tests and corpus checks pass; `data/curriculum-coverage.json` records Wave 30 as delivered and `docs/expansion-waves/wave-30-review.md` records the wave review.

---

## 4. Per-wave execution direction (agent and contributor playbook)

Use this exact sequence for every wave from Wave 12 through Wave 30. Do not skip the 10-concept
pilot or widen any baseline to mask a failure.

### Step 1 — Proposal and overlap audit

1. Create `docs/expansion-waves/wave-<N>-proposal.md` (modeled on
   `docs/expansion-waves/wave-11-proposal.md`) naming the domain slug, tier, target count, course
   ID, subdomain breakdown, prerequisite anchors and explicit overlap boundaries against existing
   domains.
2. Create `docs/expansion-waves/wave-<N>-candidates.md` listing all 50 candidate concept IDs,
   labels, subdomains, prerequisites, grading types and the first-10 pilot order.
3. Update the section 5.5 target table in `docs/content-expansion.md` with the new domain's target
   row (or updated target for Wave 29).

### Step 2 — Manifest validation

1. Write the wave manifest JSON (`docs/expansion-waves/wave-<N>.json`).
2. Run `python3 scripts/scaffold-wave.py --manifest docs/expansion-waves/wave-<N>.json`.
   Fix every reported prerequisite, ID, heading or target error before authoring any files.

### Step 3 — Mandatory 10-concept pilot

Author and fully inspect the first 10 concepts end-to-end before authoring the remaining 40. For
each concept:

1. **Concept node** in `data/concepts/<domain>.json` (valid `id`, `label`, `domain`, `subdomain`,
   `grading_type`, `prerequisites`, `mastery_threshold`).
2. **Enrichment** in `data/concepts/enrichment.json` (`key_prerequisites` so curriculum
   key-prerequisite coverage stays above its 80 percent floor).
3. **Go generator** in `internal/generator/<domain>/`, registered in
   `internal/generator/all/all.go`:
   - 3 section-aligned question families per concept.
   - At least 5 distinct questions per ordinal in 12 draws and design target of 20 distinct per
     ordinal in 200 draws.
   - Publish inputs and expected answer in `Facts`.
   - Write **independent fact-recomputation tests** (`recompute_test.go`) that recompute every
     graded answer independently of the generator logic.
   - Update `internal/generator/all/variety_baseline.json` for the new concepts only.
4. **Authored lesson** in `data/lessons/authored/<concept_id>.md`:
   - Over 1 KB, exactly one H1 and three H2 sections aligned to the 3 KP shards.
   - Satisfies its band rubric in `scripts/audit_depth.py` from day one (`proof` band for Stage 3
     and Stage 6; `procedural` band for Stage 4 and Stage 5), including explicit notation,
     worked examples, derivations or proofs, misconceptions and cross-concept connections.
   - Zero emoji, no enclosed-alphanumeric glyphs (`scripts/audit_lessons.py` rule 17), American
     spelling and no Oxford comma.
5. **KP shard** in `data/lessons/kp/<concept_id>.json` (3 entries, at least 6 total subgoals,
   every `section` resolving to a real H2 heading in the lesson).
6. **Lesson index** row in `data/lessons/lessons.json` pointing to its own unique source file.
7. **Course wiring** in `data/courses.json` (measured targets whose transitive closure covers
   100 percent of the domain) and domain display name in `DOMAIN_LABELS` inside
   `scripts/counts.py`.
8. **Glossary entries** in `web/next-app/data/glossary/` for any new symbols or specialist terms
   introduced by the domain, with opened-source provenance logged in
   `docs/glossary-provenance.md`.

Stop after the 10-concept pilot, run the full validation gate below and fix any systematic
generator, phrasing or prerequisite pattern before authoring concepts 11–50.

### Step 4 — Remaining 40 concepts and regeneration

1. Author concepts 11–50 using the corrected pilot template.
2. Regenerate derived artifacts (`data/mastery_units.json`, `data/lessons/mapping.json`,
   `web/next-app/data/concepts.json`, graph/flow layouts, `docs/audit/academic-depth-baseline.json`,
   `data/curriculum-coverage.json` and `README.md` counts via `scripts/counts.py --write` /
   `scripts/sweep_counts.py`).

### Step 5 — Mandatory verification gate (zero baseline widening)

Every wave must pass all commands below cleanly from the repository root:

```bash
go run scripts/validate_graph.go
python3 scripts/audit_lessons.py
python3 scripts/counts.py --check
python3 scripts/check_docs.py
python3 scripts/check_additive.py
python3 scripts/audit_depth.py --check
python3 scripts/check_oxford_comma.py
go test ./...
git diff --check
```

Also run the frontend icon and no-emoji guard inside `web/next-app`:

```bash
npm --prefix web/next-app test -- test/noEmoji.test.ts test/glossaryData.test.ts
```

### Step 6 — Wave review record

Write `docs/expansion-waves/wave-<N>-review.md` (modeled on
`docs/expansion-waves/wave-11-review.md`) recording delivered counts, variety measurements,
independent recomputation coverage, defects caught and fixed, boundaries kept and an honest
account of any limits.

---

## 5. Summary projection

| Stage | Scope | Waves | New domains | New concepts (initial) | Running total |
|---|---|---|---:|---:|---:|
| Baseline + Stage 1 | Existing 25 domains hardened | — | 0 | 0 | 3,030 |
| Stage 3 | Pure Mathematics completion | 12–16 | +5 | +250 | 3,280 |
| Stage 4 | Physics foundations | 17–20 | +4 | +200 | 3,480 |
| Stage 5 | All 9 Applied Math pillars + DSA expansion | 21–29 | +8 | +505 | 3,985 |
| Stage 6 | Mathematical Physics capstone | 30 | +1 | +50 | 4,035 |

After Wave 30 reaches the planned **4,035-concept target across a 43-domain structure**, a second
expansion pass can lift any 50-concept domain to the 120-concept depth standard in the same wave
cadence, guided by the MSC2020 + Physics coverage ledger from Stage 2.
