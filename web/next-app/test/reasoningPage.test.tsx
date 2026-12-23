import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import ReasoningPage from '../app/reasoning/page'

const listExercises = vi.fn()
const listAttempts = vi.fn()
const submitAttempt = vi.fn()
const checkFormal = vi.fn()
const requestSocraticTurn = vi.fn()

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ loggedIn: true }),
}))

vi.mock('../hooks/useTheme', () => ({
  useTheme: () => ({ mounted: true, theme: 'light', toggleTheme: vi.fn() }),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('../lib/api', () => ({
  getErrorMessage: (err: unknown) => String(err),
  listReasoningExercises: (query?: unknown) => listExercises(query),
  listReasoningAttempts: () => listAttempts(),
  submitReasoningAttempt: (...args: unknown[]) => submitAttempt(...args),
  checkFormalProof: (...args: unknown[]) => checkFormal(...args),
  requestSocraticTurn: (...args: unknown[]) => requestSocraticTurn(...args),
}))

vi.mock('next/link', () => ({
  default: ({ href, children, ...props }: { href: string; children: ReactNode }) => (
    <a href={href} {...props}>{children}</a>
  ),
}))

vi.mock('../components/proof/ProofInput', () => ({
  default: ({
    onChange,
    onCheckFormal,
    formalCheckResult,
  }: {
    onChange: (order: string[]) => void
    onCheckFormal?: (body: string, line?: number, col?: number, options?: { live?: boolean }) => void
    formalCheckResult?: { feedback?: string } | null
  }) => (
    <div>
      <button type="button" onClick={() => onChange(['a', 'b'])}>Set order</button>
      {onCheckFormal && (
        <button type="button" onClick={() => onCheckFormal('exact h', 1, 1, { live: true })}>
          Live check
        </button>
      )}
      {formalCheckResult?.feedback && <div data-testid="formal-result">{formalCheckResult.feedback}</div>}
    </div>
  ),
  proofInitialOrder: () => ['a', 'b'],
  proofAnswerForOrder: () => '{"v":1,"kind":"proof_order","order":["a","b"]}',
}))

const exercises = [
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
    steps: [{ id: 'a', text: 'A' }, { id: 'b', text: 'B' }],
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
    steps: [{ id: 'a', text: 'A' }, { id: 'b', text: 'B' }],
  },
]

const fullPayload = {
  exercises,
  domain_counts: { data_structures_algorithms: 2 },
  is_sampler: false,
}

beforeEach(() => {
  listExercises.mockReset().mockResolvedValue(fullPayload)
  listAttempts.mockReset().mockResolvedValue({ attempts: [], summary: [], by_exercise: {} })
  window.history.replaceState({}, '', '/reasoning')
  submitAttempt.mockReset().mockResolvedValue({
    attempt_id: 1,
    exercise_id: 'reason.proof.first',
    kind: 'proof_order',
    concept_id: 'dsa.search.binary',
    correct: true,
    score: 100,
    feedback: 'This is a valid proof.',
    created_at: '2026-11-27T00:00:00Z',
  })
  requestSocraticTurn.mockReset().mockResolvedValue({
    reply: 'What invariant must hold after shrinking the interval?',
    turn: 1,
    max_turns: 6,
    used_ai: true,
    using_user_model: true,
    provider: 'gemini',
  })
})

describe('the Reasoning Lab page', () => {
  it('renders inline math in the prompt through KaTeX', async () => {
    listExercises.mockResolvedValue({
      exercises: [{ ...exercises[0], prompt: 'Order the steps that prove $x^2 \\ge 0$.' }],
      domain_counts: { data_structures_algorithms: 1 },
      is_sampler: false,
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    await waitFor(() => expect(document.querySelector('.katex')).not.toBeNull())
  })

  it('shows the Free sampler banner instead of a denial', async () => {
    listExercises.mockResolvedValue({
      exercises: [exercises[0]],
      domain_counts: { data_structures_algorithms: 1 },
      is_sampler: true,
      locked_total: 158,
    })
    render(<ReasoningPage />)
    expect(await screen.findByText(/1 free preview exercises/)).toBeTruthy()
    expect(screen.getByText(/158 more across 1 domain with Mathua Plus/)).toBeTruthy()
  })

  it('renders the live plural domain count in the Free sampler banner', async () => {
    const domainCounts = Object.fromEntries(
      [
        'data_structures_algorithms',
        'calculus_1',
        'calculus_2',
        'linear_algebra',
        'discrete_math',
        'probability',
        'real_analysis',
        'algebra',
        'number_theory',
        'abstract_algebra',
        'logic',
        'category_theory',
        'functional_analysis',
        'differential_geometry',
        'algebraic_geometry',
        'classical_mechanics',
        'electromagnetism',
        'thermodynamics_statmech',
        'quantum_mechanics',
        'mathematical_physics',
        'arithmetic',
        'fractions',
        'prealgebra',
        'geometry',
        'trigonometry',
        'precalculus',
        'statistics',
        'graph_theory',
        'game_theory',
        'operations_research',
        'machine_learning',
        'financial_math',
        'actuarial_math',
        'continuum_fluid_mechanics',
        'differential_equations',
        'math_biology',
        'topology',
        'numerical_analysis',
        'optimization',
        'signal_control',
        'information_theory',
        'complex_numbers',
        'calc3',
      ].map((domain) => [domain, 1]),
    )
    listExercises.mockResolvedValue({
      exercises: [exercises[0]],
      domain_counts: domainCounts,
      is_sampler: true,
      locked_total: 462,
    })
    render(<ReasoningPage />)
    expect(await screen.findByText(/462 more across 43 domains with Mathua Plus/)).toBeTruthy()
  })

  it('ignores an older Live Infoview response after a newer request is aborted and superseded', async () => {
    const formalEx = {
      id: 'reason.formal.modus_ponens',
      kind: 'formal_proof',
      title: 'Prove modus ponens in Lean 4',
      concept_id: 'discrete.logic.inference',
      concept_label: 'Valid argument forms and fallacies',
      domain: 'discrete_math',
      kp_ordinal: 1,
      kp_label: 'Valid forms',
      prompt: 'Prove it.',
      origin: { source_title: 'Source', note: 'Original.' },
      formal: {
        profile: 'init_std',
        track: '1. Propositional Logic',
        track_order: 7,
        header: 'theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by',
        theorem_name: 'modus_ponens',
        allowed_tactics: ['exact'],
      },
    }
    listExercises.mockResolvedValue({
      exercises: [formalEx],
      domain_counts: { discrete_math: 1 },
      is_sampler: false,
    })
    const resolvers: Array<(value: unknown) => void> = []
    const signals: AbortSignal[] = []
    checkFormal.mockImplementation((...args: unknown[]) => {
      signals.push(args[5] as AbortSignal)
      return new Promise((resolve) => resolvers.push(resolve))
    })
    render(<ReasoningPage />)
    const live = await screen.findByRole('button', { name: 'Live check' })
    fireEvent.click(live)
    fireEvent.click(live)
    await waitFor(() => expect(checkFormal).toHaveBeenCalledTimes(2))
    expect(signals[0].aborted).toBe(true)
    expect(signals[1].aborted).toBe(false)
    resolvers[1]({
      exercise_id: 'reason.formal.modus_ponens',
      verified: false,
      feedback: 'newer cursor position',
      cursor_goals: [{ target: 'Q' }],
    })
    await waitFor(() => expect(screen.getByTestId('formal-result').textContent).toBe('newer cursor position'))
    resolvers[0]({
      exercise_id: 'reason.formal.modus_ponens',
      verified: false,
      feedback: 'stale cursor position',
      cursor_goals: [{ target: 'P' }],
    })
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(screen.getByTestId('formal-result').textContent).toBe('newer cursor position')
  })

  it('filters by domain from the compact domain picker without hiding the list', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: /Domain filter/ }))
    fireEvent.click(screen.getByRole('button', { name: /Data Structures/ }))
    expect(screen.getAllByText('First exercise').length).toBeGreaterThan(0)
  })

  it('filters exercises live using the search input', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.change(screen.getByRole('searchbox', { name: 'Search exercises' }), {
      target: { value: 'merge' },
    })
    expect(screen.getByText('Showing 1 of 2')).toBeTruthy()
    expect(screen.getByText('Second exercise')).toBeTruthy()
  })

  it('filters to a concept from the deep link and offers a reset', async () => {
    window.history.replaceState({}, '', '/reasoning?concept=dsa.sorting.merge')
    render(<ReasoningPage />)
    expect(await screen.findByText('Showing exercises for Merge sort: merging, stability and recurrence')).toBeTruthy()
    expect(screen.queryAllByText('First exercise').length).toBe(0)
    fireEvent.click(screen.getByRole('button', { name: 'Show all' }))
    await waitFor(() => expect(screen.getAllByText('First exercise').length).toBeGreaterThan(0))
  })

  it('advances to the next exercise and focuses its heading', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next exercise' }))
    const heading = await screen.findByRole('heading', { name: 'Second exercise' })
    await waitFor(() => expect(document.activeElement).toBe(heading))
  })

  it('puts the selected exercise before the list in the document', async () => {
    render(<ReasoningPage />)
    const list = await screen.findByRole('region', { name: 'Exercises' })
    const article = screen.getByRole('article')
    const nodes = Array.from(document.querySelectorAll('article, section[aria-label="Exercises"]'))
    expect(nodes.indexOf(article)).toBeLessThan(nodes.indexOf(list))
  })

  it('moves focus to the selected exercise heading', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByText('Second exercise'))
    const heading = await screen.findByRole('heading', { name: 'Second exercise' })
    await waitFor(() => expect(document.activeElement).toBe(heading))
    expect(screen.getByText('KP 1: The merge step')).toBeTruthy()
  })

  it('announces the verdict and gives the Learn link a touch target', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    const status = await screen.findByRole('status')
    expect(status.textContent).toContain('This is a valid proof.')
    await waitFor(() => expect(document.activeElement).toBe(status))
    expect(screen.getByText('Best 100 / 100')).toBeTruthy()
    const link = screen.getByRole('link', { name: /Open .* in Learn/ })
    expect(link.className).toContain('min-h-[44px]')
  })

  it('clears a stale verdict when the arrangement changes', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    await screen.findByRole('status')
    fireEvent.click(screen.getByRole('button', { name: 'Set order' }))
    await waitFor(() => expect(screen.queryByRole('status')).toBeNull())
  })

  it('does not count a retried attempt twice', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    await screen.findByText('1 attempt')
    fireEvent.click(screen.getByRole('button', { name: 'Submit answer' }))
    await waitFor(() => expect(screen.getByText('1 attempt')).toBeTruthy())
    expect(screen.queryByText('2 attempts')).toBeNull()
  })

  it('loads the recommended order with the catalogue, in one request', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    expect(listExercises).toHaveBeenCalledTimes(1)
    expect(listExercises).toHaveBeenCalledWith({ mode: 'recommended' })
  })

  it('explains a locked domain instead of showing an empty list', async () => {
    listExercises.mockResolvedValue({
      exercises: [exercises[0]],
      domain_counts: { data_structures_algorithms: 1, calc1: 18 },
      is_sampler: true,
      locked_total: 147,
      recommended_ids: [exercises[0].id],
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: /Domain filter/ }))
    fireEvent.click(screen.getByRole('button', { name: /Calculus I/ }))
    expect(await screen.findByText(/Calculus I has 18 drills in Mathua Plus/)).toBeTruthy()
    expect(screen.queryByText('No exercise matches these filters.')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'View the free preview exercises' }))
    await waitFor(() => expect(screen.getAllByText('First exercise').length).toBeGreaterThan(0))
  })

  it('shows ADR-006 unavailable notice without penalizing rollup on formal_proof outage', async () => {
    const formalEx = {
      id: 'reason.formal.modus_ponens',
      kind: 'formal_proof',
      title: 'Prove modus ponens in Lean 4',
      concept_id: 'discrete.logic.inference',
      concept_label: 'Valid argument forms and fallacies',
      domain: 'discrete_math',
      kp_ordinal: 1,
      kp_label: 'Valid forms',
      prompt: 'Prove $Q$.',
      origin: { source_title: 'Logic', note: 'Original wording.' },
      formal: {
        profile: 'init_std',
        header: 'theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by',
        theorem_name: 'modus_ponens',
        starter_body: 'exact hpq hp',
        allowed_tactics: ['exact', 'apply'],
      },
    }
    listExercises.mockResolvedValue({
      exercises: [formalEx],
      domain_counts: { discrete_math: 1 },
      is_sampler: false,
    })
    submitAttempt.mockResolvedValue({
      attempt_id: 0,
      exercise_id: formalEx.id,
      kind: 'formal_proof',
      concept_id: formalEx.concept_id,
      correct: false,
      unavailable: true,
      score: 0,
      feedback: 'Lean 4 verifier is temporarily unavailable.',
      created_at: '',
    })
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    expect(await screen.findByText(/Verifier temporarily unavailable · No attempt recorded/)).toBeTruthy()
    expect(screen.queryByText(/Best 0 \/ 100/)).toBeNull()
  })

  it('shows how many of a domain are solved for a Plus account', async () => {
    listAttempts.mockResolvedValue({
      attempts: [],
      summary: [],
      by_exercise: {
        'reason.proof.first': {
          attempts: 2,
          best_score: 100,
          last_score: 100,
          solved: true,
          last_attempted_at: '2026-11-27T00:00:00Z',
          needs_review: false,
        },
      },
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: /Domain filter/ }))
    const option = screen.getByRole('button', { name: /Data Structures/ })
    expect(option.textContent).toContain('1/2')
  })

  it('switches to the Progress tab and lets the learner jump back to an exercise', async () => {
    listAttempts.mockResolvedValue({
      attempts: [
        {
          attempt_id: 9,
          exercise_id: 'reason.proof.second',
          kind: 'proof_order',
          concept_id: 'dsa.sorting.merge',
          correct: true,
          score: 100,
          feedback: 'Valid proof.',
          created_at: '2026-12-01T00:00:00Z',
        },
      ],
      summary: [
        {
          concept_id: 'dsa.sorting.merge',
          attempts: 1,
          best_score: 100,
          last_attempt: '2026-12-01T00:00:00Z',
        },
      ],
      by_exercise: {},
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('tab', { name: /Progress/ }))
    expect(await screen.findByText('By concept')).toBeTruthy()
    expect(screen.getByText('Recent attempts')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /Second exercise/ }))
    expect(await screen.findByRole('heading', { name: 'Second exercise' })).toBeTruthy()
  })

  it('opens the Socratic reasoning side panel when Talk it through is clicked', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: 'Talk it through' }))
    expect(await screen.findByText('What invariant must hold after shrinking the interval?')).toBeTruthy()
    expect(screen.getByText('Using your model')).toBeTruthy()
  })

  it('navigates paired informal-to-formal drills, groups formal tracks and reveals earned reference proof', async () => {
    const pairedOrder = {
      ...exercises[0],
      id: 'reason.proof.sum_formula',
      title: 'The sum of the first n integers',
      paired_exercise_id: 'reason.formal.induction_sum',
    }
    const pairedFormal = {
      id: 'reason.formal.induction_sum',
      kind: 'formal_proof',
      title: 'Prove the triangular sum formula by induction',
      concept_id: 'discrete.proof.induction',
      concept_label: 'Mathematical induction',
      domain: 'discrete_math',
      kp_ordinal: 2,
      kp_label: 'Mathematical induction',
      prompt: 'Prove $2 \\sum k = n(n+1)$.',
      origin: { source_title: 'Induction', note: 'Original wording.' },
      paired_exercise_id: 'reason.proof.sum_formula',
      formal: {
        profile: 'init_std',
        track: '3. Induction and Invariants',
        track_order: 11,
        header: 'theorem twice_triSum (n : Nat) : 2 * triSum n = n * (n + 1) := by',
        theorem_name: 'twice_triSum',
        starter_body: 'induction n',
        allowed_tactics: ['induction', 'rfl', 'grind'],
      },
    }
    listExercises.mockResolvedValue({
      exercises: [pairedOrder, pairedFormal],
      domain_counts: { data_structures_algorithms: 1, discrete_math: 1 },
      is_sampler: false,
    })
    submitAttempt.mockResolvedValue({
      attempt_id: 9,
      exercise_id: pairedFormal.id,
      kind: 'formal_proof',
      concept_id: pairedFormal.concept_id,
      correct: true,
      score: 100,
      feedback: 'Lean 4 kernel verified the proof using standard axioms only.',
      explanation: 'Base case and inductive step both close cleanly.',
      reference_proof: 'induction n with\n| zero => rfl',
      axioms: [],
      created_at: '2026-12-23T00:00:00Z',
    })

    render(<ReasoningPage />)
    await screen.findAllByText('The sum of the first n integers')
    fireEvent.click(screen.getByRole('button', { name: 'Formalize in Lean 4 →' }))
    await screen.findByRole('heading', { name: 'Prove the triangular sum formula by induction' })

    // Filtering by Formal proof renders both the stage track badge and sidebar group header.
    fireEvent.change(screen.getByRole('combobox', { name: 'Filter by exercise type' }), {
      target: { value: 'formal_proof' },
    })
    expect(screen.getAllByText('3. Induction and Invariants').length).toBeGreaterThanOrEqual(2)

    // Submitting a verified proof reveals the collapsible earned reference proof disclosure.
    fireEvent.click(screen.getByRole('button', { name: 'Submit answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Compare with reference Lean 4 proof' }))
    expect(screen.getByText(/induction n with/)).toBeTruthy()
  })

  it('opens the first Lean 4 drill immediately from the top-level Lean 4 Proofs tab', async () => {
    const formalEx = {
      id: 'reason.formal.modus_ponens',
      kind: 'formal_proof',
      title: 'Prove modus ponens in Lean 4',
      concept_id: 'discrete.logic.inference',
      concept_label: 'Valid argument forms and fallacies',
      domain: 'discrete_math',
      kp_ordinal: 1,
      kp_label: 'Valid forms',
      prompt: 'Prove $Q$.',
      origin: { source_title: 'Logic', note: 'Original wording.' },
      formal: {
        profile: 'init_std',
        track: '1. Propositional Logic',
        track_order: 1,
        header: 'theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by',
        theorem_name: 'modus_ponens',
        starter_body: '',
        allowed_tactics: ['exact', 'apply'],
      },
    }
    listExercises.mockResolvedValue({
      exercises: [exercises[0], formalEx],
      domain_counts: { data_structures_algorithms: 1, discrete_math: 1 },
      is_sampler: false,
    })

    render(<ReasoningPage />)
    await screen.findByRole('heading', { name: 'First exercise' })

    fireEvent.click(screen.getByRole('tab', { name: /Lean 4 Proofs/ }))
    expect(await screen.findByRole('heading', { name: 'Prove modus ponens in Lean 4' })).toBeTruthy()
    expect(screen.getAllByText('1. Propositional Logic').length).toBeGreaterThan(0)
  })
})
