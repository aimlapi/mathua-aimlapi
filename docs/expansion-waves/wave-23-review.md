# Wave 23 review

Status: implemented on 2026-12-21.

Wave 23 adds the Continuum Mechanics and Fluid Dynamics material in `continuum_fluid_mechanics` with 50 concepts and course `fluids`.

## Delivered

- 50 concepts in `data/concepts/continuum_fluid_mechanics.json` across 5 subdomains.
- 150 numeric families in `internal/generator/continuumfluids`, registered through `internal/generator/all`.
- 50 authored lessons, 50 KP shards and 50 lesson rows.
- Course `fluids` with 17 targets reaching all 50 concepts.
- Enrichment `encompasses` links for the new concepts.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Lesson bytes | min 3289, max 3788 |
| KPs | 150 |
| Targets | 17 |

## Independent recomputation

`TestWaveAnswersRecomputeFromFacts` recomputes every answer from its published facts through an independent switch, and `TestWaveOrdinalVariety` checks at least five distinct questions per ordinal in two hundred draws.

## Boundaries kept

No concept uses a theorem-name answer. Every graded item is numeric and no baseline exemption or variety-floor lowering was added.
