import { test, expect } from './fixtures'

const EXERCISES = [
  {
    id: 'reason.proof.first',
    kind: 'proof_order',
    title: 'First exercise',
    concept_id: 'dsa.search.binary',
    concept_label: 'Binary search and ordered-search invariants',
    domain: 'data_structures_algorithms',
    kp_ordinal: 2,
    kp_label: 'The bound invariant',
    prompt: 'Order the first proof.',
    origin: { source_title: 'A source', note: 'Original wording.' },
    steps: [{ id: 'a', text: 'First statement' }, { id: 'b', text: 'Second statement' }],
  },
  {
    id: 'reason.proof.second',
    kind: 'proof_order',
    title: 'Second exercise',
    concept_id: 'dsa.sorting.merge',
    concept_label: 'Merge sort: merging, stability and recurrence',
    domain: 'data_structures_algorithms',
    kp_ordinal: 1,
    kp_label: 'The merge step',
    prompt: 'Order the second proof.',
    origin: { source_title: 'A source', note: 'Original wording.' },
    steps: [{ id: 'a', text: 'First statement' }, { id: 'b', text: 'Second statement' }],
  },
]

test.use({ viewport: { width: 390, height: 844 } })

test('reasoning lab puts the detail first on a phone and moves focus to it', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('mathua_token', 'test-token')
    localStorage.setItem('mathua_user', JSON.stringify({
      student_id: 's1',
      name: 'Ada',
      username: 'ada',
      concepts_mastered: 0,
      current_streak: 0,
      level: 'Novice',
      role: 'student',
    }))
  })
  await page.route('**/api/reasoning/exercises**', (route) => route.fulfill({ json: { exercises: EXERCISES, domain_counts: { data_structures_algorithms: 2 }, is_sampler: false } }))
  let submitted: { attempt_key?: string; submission?: { kind?: string; order?: string[] } } | null = null
  await page.route('**/api/reasoning/attempts**', (route) => {
    if (route.request().method() === 'POST') {
      submitted = route.request().postDataJSON()
      return route.fulfill({
        json: {
          attempt_id: 1,
          exercise_id: 'reason.proof.second',
          kind: 'proof_order',
          concept_id: 'dsa.sorting.merge',
          correct: true,
          score: 100,
          feedback: 'This is a valid proof.',
          created_at: '2026-11-27T00:00:00Z',
        },
      })
    }
    return route.fulfill({ json: { attempts: [], summary: [], by_exercise: {} } })
  })

  await page.goto('/reasoning')
  const article = page.locator('article')
  await expect(article).toBeVisible({ timeout: 20_000 })
  await expect(page.getByRole('heading', { name: 'First exercise' })).toBeVisible()

  await page.getByRole('button', { name: 'Open exercise list' }).click()
  await page.getByRole('dialog').getByText('Second exercise').click()
  await expect(page.getByRole('heading', { name: 'Second exercise' })).toBeVisible()
  await expect(page.getByText('KP 1: The merge step')).toBeVisible()

  const link = page.getByRole('link', { name: /Open .* in Learn/ })
  const linkBox = await link.boundingBox()
  expect(linkBox).not.toBeNull()
  expect(linkBox!.height).toBeGreaterThanOrEqual(44)

  await page.getByRole('button', { name: /Move step 2 up/ }).click()
  await page.getByRole('button', { name: 'Submit answer' }).click()
  await expect(
    page.getByRole('status').filter({ hasText: 'This is a valid proof.' }),
  ).toBeVisible()
  expect(submitted).not.toBeNull()
  expect(submitted!.attempt_key).toBeTruthy()
  expect(submitted!.submission?.kind).toBe('proof_order')
  expect(submitted!.submission?.order).toHaveLength(2)
})

test('reasoning lab shows the Free sampler and filters a concept deep link', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('mathua_token', 'test-token')
    localStorage.setItem('mathua_user', JSON.stringify({
      student_id: 's1',
      name: 'Ada',
      username: 'ada',
      concepts_mastered: 0,
      current_streak: 0,
      level: 'Novice',
      role: 'student',
    }))
  })
  await page.route('**/api/reasoning/exercises**', (route) =>
    route.fulfill({
      json: {
        exercises: [EXERCISES[1]],
        domain_counts: { data_structures_algorithms: 1 },
        is_sampler: true,
        locked_total: 147,
      },
    }),
  )
  await page.route('**/api/reasoning/attempts**', (route) =>
    route.fulfill({ json: { attempts: [], summary: [], by_exercise: {} } }),
  )

  await page.goto('/reasoning?concept=dsa.sorting.merge')
  await expect(page.getByText(/147 more across 8 domains/)).toBeVisible({ timeout: 20_000 })
  await expect(page.getByText('Showing exercises for Merge sort')).toBeVisible()
  await page.getByRole('button', { name: 'Show all' }).click()
  await expect(page.getByText('Showing exercises for Merge sort')).toHaveCount(0)
})

const FORMAL_EXERCISE = {
  id: 'reason.formal.modus_ponens',
  kind: 'formal_proof',
  title: 'Prove modus ponens in Lean 4',
  concept_id: 'discrete.logic.inference',
  concept_label: 'Valid argument forms and fallacies',
  domain: 'discrete_math',
  kp_ordinal: 1,
  kp_label: 'Valid forms',
  prompt: 'Given $P$ and $P \\to Q$, close the Lean 4 goal $Q$.',
  origin: { source_title: 'Propositional logic', note: 'Original wording.' },
  is_sampler: true,
  formal: {
    profile: 'init_std',
    header: 'theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by',
    theorem_name: 'modus_ponens',
    starter_body: '',
    allowed_tactics: ['exact', 'apply'],
    tactic_hints: ['Apply hpq to hp or reduce the goal with apply.'],
  },
}

test('reasoning lab formal proof checks live Infoview goals, verifies and honors ADR-006 outage', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('mathua_token', 'test-token')
    localStorage.setItem('mathua_user', JSON.stringify({
      student_id: 's1',
      name: 'Ada',
      username: 'ada',
      concepts_mastered: 0,
      current_streak: 0,
      level: 'Novice',
      role: 'student',
    }))
  })
  await page.route('**/api/reasoning/exercises**', (route) =>
    route.fulfill({
      json: {
        exercises: [FORMAL_EXERCISE],
        domain_counts: { discrete_math: 1 },
        is_sampler: false,
      },
    }),
  )
  await page.route('**/api/reasoning/formal/check**', (route) => {
    const body = route.request().postDataJSON() as { proof_body?: string }
    if ((body.proof_body ?? '').includes('exact hpq hp')) {
      return route.fulfill({
        json: {
          exercise_id: FORMAL_EXERCISE.id,
          verified: true,
          feedback: 'Lean 4 kernel verified the proof using standard axioms only.',
          axioms: [],
          elapsed_ms: 210,
        },
      })
    }
    return route.fulfill({
      json: {
        exercise_id: FORMAL_EXERCISE.id,
        verified: false,
        feedback: 'Line 1: unsolved goals',
        goals: [{ hypotheses: ['P Q : Prop', 'hp : P', 'hpq : P → Q'], target: 'P' }],
        diagnostics: [{ line: 1, column: 1, severity: 'error', message: 'unsolved goals' }],
        elapsed_ms: 235,
      },
    })
  })
  let attemptCount = 0
  let lastSubmitted: { submission?: { kind?: string; proof_body?: string } } | null = null
  await page.route('**/api/reasoning/attempts**', (route) => {
    if (route.request().method() === 'POST') {
      attemptCount++
      lastSubmitted = route.request().postDataJSON()
      if (attemptCount === 1) {
        return route.fulfill({
          json: {
            attempt_id: 0,
            exercise_id: FORMAL_EXERCISE.id,
            kind: 'formal_proof',
            concept_id: FORMAL_EXERCISE.concept_id,
            correct: false,
            unavailable: true,
            score: 0,
            feedback: 'Lean 4 verifier is temporarily unavailable.',
            created_at: '',
          },
        })
      }
      return route.fulfill({
        json: {
          attempt_id: 7,
          exercise_id: FORMAL_EXERCISE.id,
          kind: 'formal_proof',
          concept_id: FORMAL_EXERCISE.concept_id,
          correct: true,
          score: 100,
          feedback: 'Lean 4 kernel verified the proof using standard axioms only.',
          explanation: 'Applying hpq to hp directly produces Q.',
          reference_proof: 'exact hpq hp',
          axioms: [],
          elapsed_ms: 220,
          created_at: '2026-12-23T00:00:00Z',
        },
      })
    }
    return route.fulfill({ json: { attempts: [], summary: [], by_exercise: {} } })
  })

  await page.goto('/reasoning')
  await expect(page.getByRole('heading', { name: 'Prove modus ponens in Lean 4' })).toBeVisible({ timeout: 20_000 })
  await expect(page.getByText(/Server-owned theorem header/)).toBeVisible()

  // Verify backslash Unicode expansion inside the proof editor (\to + Space -> → ).
  const editor = page.getByRole('textbox', { name: 'Lean 4 proof body' })
  await editor.click()
  await editor.pressSequentially('-- P \\to ')
  await expect(editor).toHaveValue('-- P → ')

  // Insert tactic via palette, run live Lean check and inspect Infoview goal card + jump button.
  await editor.fill('apply hpq')
  await page.getByRole('button', { name: 'Check proof (Lean 4)' }).click()
  await expect(page.getByText('⊢ P')).toBeVisible()
  await page.getByRole('button', { name: 'Line 1, col 1' }).click()
  await expect(editor).toBeFocused()

  // First submit simulates ADR-006 verifier outage: must not penalize or show 0 / 100.
  await editor.fill('exact hpq hp')
  await page.getByRole('button', { name: 'Submit answer' }).click()
  await expect(page.getByText(/Verifier temporarily unavailable · No attempt recorded/)).toBeVisible()
  await expect(page.getByText(/Best 0 \/ 100/)).toHaveCount(0)

  // Second submit succeeds through the Lean 4 kernel and exposes earned reference proof disclosure.
  await page.getByRole('button', { name: 'Submit answer' }).click()
  await expect(page.getByText(/Correct · 100 \/ 100/)).toBeVisible()
  await expect(page.getByText(/Lean 4 kernel verified · Axioms:/)).toBeVisible()
  await page.getByRole('button', { name: 'Compare with reference Lean 4 proof' }).click()
  await expect(page.locator('pre').filter({ hasText: 'exact hpq hp' })).toBeVisible()
  expect(lastSubmitted?.submission?.kind).toBe('formal_proof')
  expect(lastSubmitted?.submission?.proof_body).toBe('exact hpq hp')
})
