# Wave 17 review

Status: implemented on 2026-12-21.

Wave 17 adds the Classical Mechanics material in `classical_mechanics` with 50 concepts and course `mech`.

## Delivered

- 50 concepts in `data/concepts/classical_mechanics.json` across 5 subdomains.
- 150 numeric families in `internal/generator/classicalmechanics`, registered through `internal/generator/all`.
- 50 authored lessons, 50 KP shards and 50 lesson rows.
- Course `mech` with 19 targets reaching all 50 concepts.
- Enrichment `encompasses` links for the new concepts.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Lesson bytes | min 3234, max 3714 |
| KPs | 150 |
| Targets | 19 |

## Independent recomputation

`TestWaveAnswersRecomputeFromFacts` recomputes every answer from its published facts through an independent switch, and `TestWaveOrdinalVariety` checks at least five distinct questions per ordinal in two hundred draws.

## Boundaries kept

No concept uses a theorem-name answer. Every graded item is numeric and no baseline exemption or variety-floor lowering was added.
