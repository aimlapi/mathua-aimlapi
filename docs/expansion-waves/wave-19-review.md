# Wave 19 review

Status: implemented on 2026-12-21.

Wave 19 adds the Thermodynamics and Statistical Mechanics material in `thermodynamics_statmech` with 50 concepts and course `thermo`.

## Delivered

- 50 concepts in `data/concepts/thermodynamics_statmech.json` across 5 subdomains.
- 150 numeric families in `internal/generator/thermostatmech`, registered through `internal/generator/all`.
- 50 authored lessons, 50 KP shards and 50 lesson rows.
- Course `thermo` with 16 targets reaching all 50 concepts.
- Enrichment `encompasses` links for the new concepts.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Lesson bytes | min 3238, max 3910 |
| KPs | 150 |
| Targets | 16 |

## Independent recomputation

`TestWaveAnswersRecomputeFromFacts` recomputes every answer from its published facts through an independent switch, and `TestWaveOrdinalVariety` checks at least five distinct questions per ordinal in two hundred draws.

## Boundaries kept

No concept uses a theorem-name answer. Every graded item is numeric and no baseline exemption or variety-floor lowering was added.
