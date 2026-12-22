# Wave 21 review

Status: implemented on 2026-12-21.

Wave 21 adds the Game Theory and Mechanism Design material in `game_theory` with 50 concepts and course `games`.

## Delivered

- 50 concepts in `data/concepts/game_theory.json` across 5 subdomains.
- 150 numeric families in `internal/generator/gametheory`, registered through `internal/generator/all`.
- 50 authored lessons, 50 KP shards and 50 lesson rows.
- Course `games` with 19 targets reaching all 50 concepts.
- Enrichment `encompasses` links for the new concepts.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Lesson bytes | min 3195, max 3697 |
| KPs | 150 |
| Targets | 19 |

## Independent recomputation

`TestWaveAnswersRecomputeFromFacts` recomputes every answer from its published facts through an independent switch, and `TestWaveOrdinalVariety` checks at least five distinct questions per ordinal in two hundred draws.

## Boundaries kept

No concept uses a theorem-name answer. Every graded item is numeric and no baseline exemption or variety-floor lowering was added.
