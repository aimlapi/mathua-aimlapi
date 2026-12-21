# Wave 15 review

Status: implemented on 2026-12-21.

Wave 15 raises the corpus from 3,180 to 3,230 concepts and creates the Functional Analysis and Operator Theory domain with one university course, `fa`.

## Delivered

- 50 concepts in `data/concepts/functional_analysis.json`, split across five subdomains: locally convex spaces 10, Banach algebras 10, compact and Fredholm operators 10, spectral theory 10 and distributions with Sobolev spaces 10.
- 150 numeric question families in `internal/generator/functionalanalysis`, three per concept across 27 reusable numeric kinds, registered through `internal/generator/all`.
- 50 authored lessons in `data/lessons/authored/fa.*.md`, 50 KP shards in `data/lessons/kp/` and 50 unique rows in `data/lessons/lessons.json`.
- The `fa` course in `data/courses.json` with 21 measured targets whose prerequisite closure covers all 50 concepts.
- The `functional_analysis` domain label in `scripts/counts.py` and `web/next-app/lib/graphDomains.ts`, and its keyboard mode in `web/next-app/components/math/keyboards.ts`.
- Fifty `encompasses` links for the new concepts in `data/concepts/enrichment.json`, restoring the merged coverage above the 50 percent floor without changing existing concepts.
- Regenerated `data/mastery_units.json`, `web/next-app/data/concepts.json`, `web/next-app/data/flow.positions.json`, `web/next-app/data/graph.meta.json`, the graph artifacts, `docs/audit/academic-depth-baseline.json`, documentation counts and `data/curriculum-coverage.json`.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Distinct questions per ordinal in 12 draws | at least 5 in every family |
| Distinct questions per ordinal in 200 draws | checked by the package test |
| Variety baseline | recorded for all 50 new concepts; range 33 to 58 |
| Smallest lesson | 2,962 bytes |
| Largest lesson | 3,577 bytes |
| Lesson headings | one H1 and three aligned H2 KP sections in every lesson |
| KP shards | 50 files, three entries and nine subgoals each |
| Depth verdicts | 3,230 `strong`, 0 proof-band gaps |
| Solution schemas | none, because functional analysis is a university domain |
| Mastery bandwidth | 3 |
| Additive baseline | 3,030-concept snapshot unchanged; no exemption added |
| `make validate` | passes |
| `go test ./...` | passes |
| `npm test` | passes |

## Independent recomputation

`TestFuncAnalysisAnswersRecomputeFromFacts` in `internal/generator/functionalanalysis/recompute_test.go` reads the published kind and parameters from `Facts`, derives the answer through an independent recomputation switch and compares it with the graded answer for every concept and ordinal. `TestFuncAnalysisOrdinalVariety` checks that each ordinal has at least five distinct questions in two hundred draws. The generic registry gates also check answer format, global quality guards, concept shipping contract and the variety floor.

## Defects found and fixed during the wave

- The initial prerequisite list named `complex.adv.conjugate`, which is not a corpus id; the correct id is `complex.ops.conjugate`.
- The manifest initially wrote wave number 14 because the builder reused the previous wave template; it was corrected to wave 15 before validation.
- The count sweep and docs checks caught stale corpus, course, domain and registry figures in `README.md` and `docs/system-design.md`; all were aligned to the live corpus before commit.

## Boundaries kept

`fa.topological_vs` begins at locally convex duality rather than repeating Banach or Hilbert fundamentals from `real_analysis.metric`. Banach algebras cover spectrum, resolvent, Gelfand theory and C-star basics without repeating complex analysis. Compact and Fredholm operators add index theory, Schatten classes and singular value decomposition. Spectral theory treats adjoints, domain conditions, projection-valued measures and unbounded generators. Distributions and Sobolev spaces begin with test functions and distributional derivatives, then cover embeddings, variational Lax-Milgram and semigroup generation. Every graded item is a numeric count, dimension or index from a finite construction.
