# Wave 14 review

Status: implemented on 2026-12-21.

Wave 14 raises the corpus from 3,130 to 3,180 concepts and creates the Algebraic Geometry domain with one university course, `ag`.

## Delivered

- 50 concepts in `data/concepts/algebraic_geometry.json`, split across five subdomains: affine 10, projective 10, local geometry 10, curves 10 and sheaves with schemes 10.
- 150 numeric question families in `internal/generator/algebraicgeometry`, three per concept across 45 reusable numeric kinds, registered through `internal/generator/all`.
- 50 authored lessons in `data/lessons/authored/ag.*.md`, 50 KP shards in `data/lessons/kp/` and 50 unique rows in `data/lessons/lessons.json`.
- The `ag` course in `data/courses.json` with 22 measured targets whose prerequisite closure covers all 50 concepts.
- The `algebraic_geometry` domain label in `scripts/counts.py` and `web/next-app/lib/graphDomains.ts`, and its keyboard mode in `web/next-app/components/math/keyboards.ts`.
- Fifty `encompasses` links for the new concepts in `data/concepts/enrichment.json`, restoring the merged coverage above the 50 percent floor without changing existing concepts.
- Regenerated `data/mastery_units.json`, `web/next-app/data/concepts.json`, `web/next-app/data/flow.positions.json`, `web/next-app/data/graph.meta.json`, the graph artifacts, `docs/audit/academic-depth-baseline.json`, documentation counts and `data/curriculum-coverage.json`.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Distinct questions per ordinal in 12 draws | at least 5 in every family |
| Distinct questions per ordinal in 200 draws | checked by the package test |
| Variety baseline | recorded for all 50 new concepts; range 19 to 46 |
| Smallest lesson | 3,029 bytes |
| Largest lesson | 3,678 bytes |
| Lesson headings | one H1 and three aligned H2 KP sections in every lesson |
| KP shards | 50 files, three entries and nine subgoals each |
| Depth verdicts | 3,180 `strong`, 0 proof-band gaps |
| Solution schemas | none, because algebraic geometry is a university domain |
| Mastery bandwidth | 3 |
| Additive baseline | 3,030-concept snapshot unchanged; no exemption added |
| `make validate` | passes |
| `go test ./...` | passes |
| `npm test` | passes |

## Independent recomputation

`TestAlgGeomAnswersRecomputeFromFacts` in `internal/generator/algebraicgeometry/recompute_test.go` reads the published kind and parameters from `Facts`, derives the answer through an independent recomputation switch and compares it with the graded answer for every concept and ordinal. `TestAlgGeomOrdinalVariety` checks that each ordinal has at least five distinct questions in two hundred draws. The generic registry gates also check answer format, global quality guards, concept shipping contract and the variety floor.

## Defects found and fixed during the wave

- The initial `Presheaves` label collided with the existing category-theory `Presheaves` concept; the new concept is named `Presheaves on topological spaces`.
- The expanded graph fell below the 50 percent encompasses coverage floor after the new domain was added. All 50 algebraic-geometry concepts now publish `encompasses` links to their prerequisites in `data/concepts/enrichment.json`, raising the merged coverage above the floor.
- The target-table checker requires the `Add` column to equal `Target - Now`; the Wave 14 row was corrected to `50 | 50 | +0` before the sweep.

## Boundaries kept

`ag.affine` starts from affine algebraic sets and coordinate rings rather than repeating polynomial ring or ideal definitions from `abstract_algebra.rings`. Projective geometry focuses on homogeneous constructions, charts, embeddings and Bezout counts. Local geometry treats function fields, tangent spaces, local rings and normalization without duplicating the ring-theoretic theory. Curves cover valuations, divisors, genus, Riemann-Roch and elliptic curves. Sheaves and schemes introduce presheaves, sheafification, spectra and fiber products, leaving the categorical universal-property language in Wave 13. Existing algebraic-geometry glossary entries are reused, and every graded item is a numeric count or dimension from a finite algebraic construction.
