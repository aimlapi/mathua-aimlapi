# Wave 16 review

Status: implemented on 2026-12-21.

Wave 16 raises the corpus from 3,230 to 3,280 concepts and creates the Differential Geometry and Lie Theory domain with one university course, `diffgeo`.

## Delivered

- 50 concepts in `data/concepts/differential_geometry.json`: smooth manifolds 10, Riemannian geometry 10, curvature 10, bundles 10, Lie groups 5 and Lie algebras 5.
- 150 numeric question families in `internal/generator/differentialgeometry`, three per concept across 23 used reusable numeric kinds, registered through `internal/generator/all`.
- 50 authored lessons in `data/lessons/authored/diffgeo.*.md`, 50 KP shards in `data/lessons/kp/` and 50 unique rows in `data/lessons/lessons.json`.
- The `diffgeo` course in `data/courses.json` with 18 measured targets whose prerequisite closure covers all 50 concepts.
- The `differential_geometry` domain label in `scripts/counts.py` and `web/next-app/lib/graphDomains.ts`, and its keyboard mode in `web/next-app/components/math/keyboards.ts`.
- Fifty `encompasses` links for the new concepts in `data/concepts/enrichment.json`, keeping the merged coverage above the 50 percent floor without changing existing concepts.
- Regenerated `data/mastery_units.json`, `web/next-app/data/concepts.json`, `web/next-app/data/flow.positions.json`, `web/next-app/data/graph.meta.json`, the graph artifacts, `docs/audit/academic-depth-baseline.json`, documentation counts and `data/curriculum-coverage.json`.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Distinct questions per ordinal in 12 draws | at least 5 in every family |
| Distinct questions per ordinal in 200 draws | checked by the package test |
| Variety baseline | recorded for all 50 new concepts; range 34 to 58 |
| Smallest lesson | 3,057 bytes |
| Largest lesson | 3,638 bytes |
| Lesson headings | one H1 and three aligned H2 KP sections in every lesson |
| KP shards | 50 files, three entries and nine subgoals each |
| Depth verdicts | 3,280 `strong`, 0 proof-band gaps |
| Solution schemas | none, because differential geometry is a university domain |
| Mastery bandwidth | 3 |
| Additive baseline | 3,030-concept snapshot unchanged; no exemption added |
| `make validate` | passes |
| `go test ./...` | passes |
| `npm test` | passes |

## Independent recomputation

`TestDiffGeoAnswersRecomputeFromFacts` in `internal/generator/differentialgeometry/recompute_test.go` reads the published kind and parameters from `Facts`, derives the answer through an independent recomputation switch and compares it with the graded answer for every concept and ordinal. `TestDiffGeoOrdinalVariety` checks that each ordinal has at least five distinct questions in two hundred draws. The generic registry gates also check answer format, global quality guards, concept shipping contract and the variety floor.

## Defects found and fixed during the wave

- The candidate label `Partitions of unity` collided with the existing topological concept `topo.partition_unity`; the new concept is named `Smooth partitions of unity`.
- The planned single Lie subdomain could not be mapped to both MSC 22 and MSC 17 because the ledger assigns each subdomain to one code; Lie groups and Lie algebras are therefore recorded as `diffgeo.lie` and `diffgeo.lie_algebras`.
- The documentation sweep did not update the manual generator package count and domain count in `docs/system-design.md`; both were updated to the live values before validation.

## Boundaries kept

`diffgeo.manifolds` begins with smooth atlases and intrinsic maps rather than repeating coordinate differential forms and tangent bundles from `calc3` and `topology`. `diffgeo.riemannian` develops metrics, connections, geodesics and completeness globally. `diffgeo.curvature` treats the curvature tensor, contractions, Jacobi fields, submanifold curvature, Gauss-Bonnet and comparison geometry. `diffgeo.bundles` covers vector and principal bundles, connections, holonomy and characteristic classes. The Lie material separates group-level Lie theory from Lie algebras and root systems. Every graded item is a numeric count, dimension or finite-model quantity.
