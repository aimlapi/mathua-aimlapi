# Mathua Domains Wave 1 reviewer packet

Status: prepared 2026-12-19 and updated 2026-12-21 from the live GitHub issue
tracker. No task in this packet has human mathematical peer review or approval.
Human mathematical peer review remains required and cannot be supplied by an AI
sign-off.

## Scope snapshot

Wave 1 covers `probability_theory`, `linear_algebra`, `calc1` and
`real_analysis`: 480 concepts with paired `track:lesson` and `track:problems`
tasks. The Wave 1 board reopened on 2026-12-21. It has 939 open Wave 1 issues:
four domain hubs and 935 task issues. The 25 `real_analysis` problem tasks
#1451 through #1475 remain closed as completed.

| Domain | Hub issue | Open lesson tasks | Open problem tasks | Open tasks | Starter tasks | Notes |
|---|---:|---:|---:|---:|---:|---|
| `calc1` | [#494](https://github.com/mathua-com/mathua/issues/494) | 120 | 120 | 240 | 2 | Reopened on 2026-12-21 |
| `linear_algebra` | [#504](https://github.com/mathua-com/mathua/issues/504) | 120 | 120 | 240 | 8 | Reopened on 2026-12-21 |
| `probability_theory` | [#511](https://github.com/mathua-com/mathua/issues/511) | 120 | 120 | 240 | 2 | Reopened on 2026-12-21 |
| `real_analysis` | [#512](https://github.com/mathua-com/mathua/issues/512) | 120 | 95 | 215 | 0 | 25 problem tasks completed as #1451 through #1475 on 2026-12-19; 215 tasks and the hub reopened on 2026-12-21 |

Current issue state totals: 939 open Wave 1 issues (four domain hubs and 935
task issues) and 25 closed task issues. Across the wider Project, all 25 domain
hub issues are open and 960 of 985 items have status Todo. Closing an issue is
not evidence of mathematical peer review; the Project `Review state` field
tracks that separately.

Repository changes on 2026-12-21 added explicit error-propagation lesson
sections and distinct 3-KP sections for `calc.deriv.error_prop`, KP-aligned
optimization generators and tests for `calc.deriv.optimization`, and automated
review records at `docs/audit/reviews/calc.deriv.error_prop.json` and
`docs/audit/reviews/calc.deriv.optimization.json`. Those records carry
`human_verdict: not reviewed`. Human peer review is still required for both
concepts.

## First review batch

The 12 `good first issue` tasks cover six paired concepts. All 12 are open on
the relaunched board. Review both tracks for a concept together so notation and
difficulty stay aligned.

| Concept | Lesson task | Problems task | Domain |
|---|---:|---:|---|
| `prob.comb.birthday` | [#524](https://github.com/mathua-com/mathua/issues/524) | [#525](https://github.com/mathua-com/mathua/issues/525) | `probability_theory` |
| `calc.limit.numeric` | [#528](https://github.com/mathua-com/mathua/issues/528) | [#529](https://github.com/mathua-com/mathua/issues/529) | `calc1` |
| `linalg.det.2x2` | [#657](https://github.com/mathua-com/mathua/issues/657) | [#1130](https://github.com/mathua-com/mathua/issues/1130) | `linear_algebra` |
| `linalg.matrix.add` | [#692](https://github.com/mathua-com/mathua/issues/692) | [#1165](https://github.com/mathua-com/mathua/issues/1165) | `linear_algebra` |
| `linalg.matrix.concept` | [#696](https://github.com/mathua-com/mathua/issues/696) | [#1169](https://github.com/mathua-com/mathua/issues/1169) | `linear_algebra` |
| `linalg.vector.add` | [#761](https://github.com/mathua-com/mathua/issues/761) | [#1234](https://github.com/mathua-com/mathua/issues/1234) | `linear_algebra` |

After the starter batch, take one lesson and one problem task per domain before
opening the wider list. Reserve `real_analysis` proof-heavy work for two
independent reviewers.

## Who can sign off

The reviewer must be a qualified human in the relevant mathematical domain and
independent of the change author. An AI can help locate a failure, run a
command or draft a comment, but it cannot provide the human sign-off.

Standard lesson or generator PR: one peer reviewer signs the relevant rubric
and one maintainer merges. Proof-heavy PRs, including `real_analysis`, require
two independent peer reviewers plus a maintainer merge. During Wave 1
bootstrap, a domain-competent maintainer may serve as both reviewer and merger
under the recorded exception in `docs/mathua-domains.md`.

## Reviewer workflow

1. Read the linked hub and paired task issue. Confirm the PR is scoped to the
   intended concept and track.
2. Read the full diff and the required Verification Note. A PR without
   line-by-line verification or with generated prose accepted without checking
   is rejected.
3. Apply the rubric in `docs/mathua-domains.md`:
   - Rubric A for `track:lesson`: exact definitions, theorem hypotheses,
     proofs, worked examples, counterexamples, notation, prerequisites,
     misconceptions, 3-KP alignment and provenance.
   - Rubric B for `track:problems`: independent answer-key derivation,
     boundary and degenerate cases, explanation matching the generated
     instance, parameterization, difficulty calibration, MathLive
     enterability and SymPy round-trip equivalence.
   - Rubric C for proof-heavy and `real_analysis` work: quantifier order,
     variable dependencies, edge-case hypotheses and two-reviewer sign-off.
4. Run or verify the automated gates listed below. Do not merge a PR that
   weakens fuzz tests, pool ratchets or grader assertions to make CI pass.
5. Record the review on the PR with the sign-off block below. Update the
   Project `Review state` field and the PR labels (`needs-math-review`,
   `needs-code-review` and `peer-reviewed`) only after the checks are done.
6. If you find a mathematical error, leave the exact counterexample or failed
   step in the PR and request changes. If the fix is trivial, state why the
   fast-track rule applies.

## Automated commands

Run these from the repository root with the PR checked out:

```bash
go run scripts/validate_graph.go
go run ./cmd/validate-mastery-units
python3 scripts/audit_lessons.py
python3 scripts/audit_solutions.py
python3 scripts/audit_depth.py --check
make validate
GODEBUG=randseednop=0 go test ./internal/generator/... -run TestFuzz -count 100
GODEBUG=randseednop=0 go test ./internal/generator/ -run 'TestEasyPoolsDiscriminate|TestDeepPoolsAreDeepEnough' -count=1
pytest grading/tests/
go test ./...
```

For a generator PR that fixes a production wrong-answer report, require the
PR to state whether `GradeAnswer` replay is needed and list every affected
concept ID.

## Review notes to capture

- Which mathematical claims were checked independently and how.
- Every boundary case tested, including the sign, zero, singular, empty or
  non-convergent cases that apply.
- Provenance source and citation for lesson text: original, OpenStax or
  Algebrica.
- Any SymPy or MathLive failure with the exact input and output.
- The commands run and their results.
- Whether the paired lesson or problem task also needs a coordinated change.

## PR sign-off template

```markdown
### Reviewer sign-off

- Reviewer:
- Independent of author: yes/no
- Track and concept:
- Rubric checked: A / B / C
- Math verified by:
- Edge cases checked:
- Verification Note checked: yes/no
- Automated commands run:
- MathLive/SymPy seam checked: yes/no/not applicable
- Provenance checked: yes/no/not applicable
- Remaining findings:
- Decision: approve / request changes
```

## Open coordination items

- The Wave 1 board reopened on 2026-12-21 with 939 open Wave 1 issues and 25
  completed `real_analysis` problem tasks still closed.
- Assign a named domain-qualified reviewer pool before advertising any queue as
  actively reviewed.
- Decide the response expectation for PR reviews and how reviewer disagreements
  are escalated.
- Confirm the disposition of the 25 closed `real_analysis` problem tasks,
  #1451 through #1475, before treating their linked lessons as ready for review.
- Complete human peer review for the two automated review records added on
  2026-12-21: `calc.deriv.error_prop` and `calc.deriv.optimization`.
- Keep the Project `Review state` synchronized with PR labels; issue closure
  alone must not be recorded as peer review.
- Mark any task reviewed by a single maintainer under the Wave 1 bootstrap
  exception explicitly in the PR checklist.

## References

- `docs/mathua-domains.md` for the full rubrics, labels, project fields and
  Definition of Done.
- `docs/mathua-plus-provenance.md` for the content boundary and pending
  licensing clearance.
- `.github/pull_request_template.md` for the current PR checklist.
- `.github/workflows/domain-review.yml` for the automated gate on domain PRs.
