# Wave 12 proposal

Status: implemented on 2026-12-21.

Wave 12 raises the corpus from 3,030 to 3,080 concepts and creates the Mathematical Logic
and Foundations domain, `logic`, with one university course, `logic`.

## Allocation

| Domain | Tier | Now | Target | Add | Course |
|---|---|---:|---:|---:|---|
| logic | university | 0 | 50 | +50 | `logic` |
| **Total** | | | | **+50** | |

## Why Logic and Foundations

Logic and foundations connect the existing discrete-mathematics material, the proof-heavy
analysis and algebra domains, and the set-theoretic language used throughout the curriculum.
The existing corpus teaches propositional connectives, quantifiers, induction and basic
automata. It does not yet teach first-order semantics and completeness, model-theoretic
constructions, proof-theoretic incompleteness, ZFC and forcing, or the type-theoretic
correspondence between programs and proofs.

The domain is not a rename of `discrete_math.logic`. Its prerequisites are the existing
`discrete_math.{logic,sets,proof,automata}` concepts and `ra.order`, and every new concept
moves to a distinct formal question: models and satisfaction, elementary equivalence and
saturation, natural deduction and sequent calculus, incompleteness and undefinability,
ordinals and forcing, and computability with types.

## Course

The new course is `logic`, a university course. Its targets are chosen from the measured
prerequisite closures of the 50 concepts; all 50 concepts are reachable from the target set.
The course does not replace Discrete Math I or II. It gives a learner a path from the
propositional and quantifier prerequisites to first-order model theory, proof theory, set
theory and computability with dependent types.

## Quality gates

Wave 12 keeps the Stage 2 expansion contract.

- 50 concepts split across five subdomains of 10 concepts each.
- Three section-aligned question families per concept, 150 families in total.
- At least five distinct questions per ordinal in twelve draws and a recorded variety floor.
- Independent fact-based recomputation of every answer.
- A lesson over 1 KB with one H1, three aligned H2 sections, a theorem, a proof, a worked
  example, a counterexample and a common-mistake section.
- A three-entry knowledge-point shard with nine subgoals.
- A unique lesson-ledger row, a deliberate course target and the `logic` domain label.
- No baseline exemption. The post-Stage-1 3,030-concept additive baseline stays frozen.
- Mastery band width stays 3.

## Review order

The first ten are the first-order logic foundation:

1. `logic.first_order.syntax`
2. `logic.first_order.structures`
3. `logic.first_order.assignments`
4. `logic.first_order.satisfaction`
5. `logic.first_order.consequence`
6. `logic.first_order.soundness`
7. `logic.first_order.completeness`
8. `logic.first_order.compactness`
9. `logic.first_order.lowenheim`
10. `logic.first_order.ultraproduct`

They are authored and inspected before the remaining forty. If they expose a duplicate label,
a prerequisite error or a generator-shape problem, the process is corrected before the rest
of the wave is installed.

## Alternatives considered

**Deepen discrete mathematics only.** Adding 50 concepts to the existing discrete domain would
reuse its course, but it would not separate the research-level model, proof and set-theory
material from the introductory discrete syllabus.

**Combine logic with category theory.** Category theory depends on algebraic and topological
background that is planned for Wave 13, while logic is ready from the existing discrete and
order prerequisites. Keeping them as separate 50-concept waves keeps each review bounded.

**Add 100 concepts now.** A 100-concept first wave would double the review load before the
new domain has a measured defect record. The 50-concept contract is retained.
