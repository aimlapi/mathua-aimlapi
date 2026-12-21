# Wave 13 review

Status: implemented on 2026-12-21.

Wave 13 raises the corpus from 3,080 to 3,130 concepts and creates the Category Theory domain with one university course, `cat`.

## Delivered

- 50 concepts in `data/concepts/category_theory.json`, split across five subdomains: basics 10, functors 10, Yoneda 10, limits 10 and adjunctions with monads 10.
- 150 numeric question families in `internal/generator/categorytheory`, three per concept, registered through `internal/generator/all`.
- 50 authored lessons in `data/lessons/authored/cat.*.md`, 50 KP shards in `data/lessons/kp/` and 50 unique rows in `data/lessons/lessons.json`.
- The `cat` course in `data/courses.json` with 16 measured targets whose prerequisite closure covers all 50 concepts.
- The `category_theory` domain label in `scripts/counts.py` and `web/next-app/lib/graphDomains.ts`, and its keyboard mode in `web/next-app/components/math/keyboards.ts`.
- Regenerated `data/mastery_units.json`, `web/next-app/data/concepts.json`, `web/next-app/data/flow.positions.json`, `web/next-app/data/graph.meta.json`, the graph artifacts, `docs/audit/academic-depth-baseline.json`, documentation counts and `data/curriculum-coverage.json`.
- Core category-theory glossary entries already exist in `web/next-app/data/glossary/advanced.json`, including category, morphism, functor, natural transformation, universal property, limit and colimit and adjoint functors, so this wave does not duplicate them.

## Measurements

| Gate | Result |
|---|---|
| Concepts | 50 |
| Families | 150 |
| Distinct questions per ordinal in 12 draws | at least 5 in every family |
| Distinct questions per ordinal in 200 draws | checked by the package test |
| Variety baseline | recorded for all 50 new concepts; range 21 to 48 |
| Smallest lesson | 2,816 bytes |
| Largest lesson | 3,556 bytes |
| Lesson headings | one H1 and three aligned H2 KP sections in every lesson |
| KP shards | 50 files, three entries and nine subgoals each |
| Depth verdicts | 3,130 `strong`, 0 proof-band gaps |
| Solution schemas | none, because category theory is a university domain |
| Mastery bandwidth | 3 |
| Additive baseline | 3,030-concept snapshot unchanged; no exemption added |
| `make validate` | passes |
| `go test ./...` | passes |
| `npm test` | passes |

## Independent recomputation

`TestCategoryAnswersRecomputeFromFacts` in `internal/generator/categorytheory/recompute_test.go` reads the published kind and parameters from `Facts`, derives the answer through an independent recomputation switch and compares it with the graded answer for every concept and ordinal. `TestCategoryOrdinalVariety` checks that each ordinal has at least five distinct questions in two hundred draws. The generic registry gates also check answer format, global quality guards, concept shipping contract and the variety floor.

## Defects found and fixed during the wave

- `scripts/scaffold-wave.py` required every subdomain to start with the full domain name, which rejected the roadmap's abbreviated `cat.*` subdomains for `category_theory`. The validator now also accepts subdomains declared for the wave and domain in `data/curriculum-coverage.json`, preserving the check while supporting the roadmap naming.
- The expanded graph fell below the 50 percent encompasses coverage floor after the new domain was added. Twenty-eight category-theory concepts now publish `encompasses` links in `data/concepts/enrichment.json`, raising the merged coverage above the floor without changing any existing concept.
- Lesson generation initially wrote literal escape sequences instead of newlines; the lesson files were corrected before validation, and every KP section resolves to a real H2 heading.
- `TestConceptShippingContract` did not enable deterministic global seeding, so under Go 1.24 its same-seed ordinal check sampled randomly and could fail on an existing topology generator. The test now calls `seedGlobalRandPerTest` at the start, restoring the deterministic comparison its comment describes.

## Boundaries kept

`cat.basics` starts after the existing module-homomorphism and chain-complex material and formalises categories, morphisms and universal properties rather than repeating group or module definitions. Functors and natural transformations introduce categorical morphisms between structures. The Yoneda subdomain treats representability, the Yoneda lemma and presheaves rather than repeating basic homological algebra. Limits cover universal constructions and their preservation, leaving homological calculations in abstract algebra and topology as concrete instances. Adjunctions and monads cover the general theory and additive functors, with no theorem-name answers; every graded item is a numeric count from a finite category-theoretic construction.
