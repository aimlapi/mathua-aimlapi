# Wave 12 review

Status: implemented on 2026-12-21.

Wave 12 raises the corpus from 3,030 to 3,080 concepts and creates the Mathematical Logic and Foundations domain with one university course, `logic`.

## Delivered

- 50 concepts in `data/concepts/logic.json`, split across five subdomains: first-order 10, model theory 10, proof theory 10, set theory 10 and computability with types 10.
- 150 numeric question families in `internal/generator/logic`, three per concept, registered through `internal/generator/all`.
- 50 authored lessons in `data/lessons/authored/logic.*.md`, 50 KP shards in `data/lessons/kp/` and 50 unique rows in `data/lessons/lessons.json`.
- The `logic` course in `data/courses.json` with 19 measured targets whose prerequisite closure covers all 50 concepts.
- The `logic` domain label in `scripts/counts.py` and `web/next-app/lib/graphDomains.ts`.
- Regenerated `data/mastery_units.json`, `web/next-app/data/concepts.json`, `web/next-app/data/flow.positions.json`, `web/next-app/data/graph.meta.json`, the graph artifacts, `docs/audit/academic-depth-baseline.json`, documentation counts and `data/curriculum-coverage.json`.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Distinct questions per ordinal in 12 draws | at least 5 in every family |
| Distinct questions per ordinal in 200 draws | checked by the package test |
| Variety baseline | recorded for all 50 new concepts; minimum 26 |
| Smallest lesson | 2,795 bytes |
| Largest lesson | 3,453 bytes |
| Lesson headings | one H1 and three aligned H2 KP sections in every lesson |
| KP shards | 50 files, three entries and nine subgoals each |
| Depth verdicts | 3,080 `strong`, 0 proof-band gaps |
| Solution schemas | none, because logic is a university domain |
| Mastery bandwidth | 3 |
| Additive baseline | 3,030-concept snapshot unchanged; no exemption added |
| `make validate` | passes |
| `go test ./...` | passes |
| `npm test` | passes, 2,115 tests |

## Independent recomputation

`TestLogicAnswersRecomputeFromFacts` in `internal/generator/logic/recompute_test.go` reads the published kind and parameters from `Facts`, derives the answer through an independent recomputation switch and compares it with the graded answer for every concept and ordinal. `TestLogicOrdinalVariety` checks that each ordinal has at least five distinct questions in two hundred draws. The generic registry gates also check answer format, global quality guards, concept shipping contract and the variety floor.

## Defects found and fixed during the wave

- The initial generator draft referenced a loop-local label variable instead of the concept label; the generated package test caught it before installation.
- The prereq spelling checker caught six `real_analysis.order.*` references that should use the existing `ra.order.*` ids.
- The graph validator caught a duplicate label `Cardinal arithmetic` with `ra.order.cardinal`; the new concept is named `Cardinal arithmetic of sets`.
- The documentation sweep caught stale corpus counts and a missing row for the new domain in the course-reach table; both were corrected.
- The prose LaTeX guard caught raw math in the `quadratic_eval` and `godel_pair` question templates; both templates and their worked-example lessons now wrap the notation in `$...$`.
- The frontend domain authority test caught `web/next-app/components/math/keyboards.ts` omitting the new `logic` domain from `DOMAIN_MODES`; `logic` now maps to the algebra keyboard.

## Boundaries kept

`logic.first_order` starts after `discrete.logic.predicates` and formalises semantics, soundness and meta-theorems rather than truth tables. Model theory does not repeat quantifier negation drills from discrete math; it studies elementary equivalence, types and saturation. Proof theory covers proof calculi and incompleteness rather than intuitive proof templates. Set theory adds ZFC, ordinals, forcing and independence beyond the discrete set operations. Computability with types starts from the existing Turing-machine concept and adds degrees, hierarchy, lambda calculi and Curry-Howard. No concept uses a theorem-name answer; every graded item is a numeric count, code or finite-model quantity.
