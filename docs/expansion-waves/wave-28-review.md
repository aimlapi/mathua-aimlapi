# Wave 28 review

Status: implemented on 2026-12-21.

Wave 28 adds the Operations Research and Stochastic Modeling material in `operations_research` with 50 concepts and course `or`.

## Delivered

- 50 concepts in `data/concepts/operations_research.json` across 5 subdomains.
- 150 numeric families in `internal/generator/operationsresearch`, registered through `internal/generator/all`.
- 50 authored lessons, 50 KP shards and 50 lesson rows.
- Course `or` with 22 targets reaching all 50 concepts.
- Enrichment `encompasses` links for the new concepts.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Lesson bytes | min 3240, max 3782 |
| KPs | 150 |
| Targets | 22 |

## Independent recomputation

`TestWaveAnswersRecomputeFromFacts` recomputes every answer from its published facts through an independent switch, and `TestWaveOrdinalVariety` checks at least five distinct questions per ordinal in two hundred draws.

## Boundaries kept

No concept uses a theorem-name answer. Every graded item is numeric and no baseline exemption or variety-floor lowering was added.
