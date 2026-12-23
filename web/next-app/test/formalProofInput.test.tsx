import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, render, screen } from '@testing-library/react'
import FormalProofInput, { expandLeanBackslash, hasLeanCode } from '../components/proof/FormalProofInput'
import type { ReasoningFormalSpec } from '../lib/api'

const sampleFormal: ReasoningFormalSpec = {
  profile: 'init_std',
  track: '1. Propositional Logic',
  track_order: 1,
  header: 'theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by',
  theorem_name: 'modus_ponens',
  starter_body: '',
  allowed_tactics: ['exact', 'apply', 'omega'],
  tactic_hints: ['Try applying hpq to reduce the goal from Q to P.'],
  manual_disallowed: ['omega'],
}

describe('FormalProofInput workbench', () => {
  it('renders the immutable server header, tactic palette and inserts tactics', () => {
    const onChange = vi.fn()
    render(
      <FormalProofInput
        formal={sampleFormal}
        value=""
        onChange={onChange}
      />,
    )

    expect(screen.getByText(/Server-owned theorem header/)).toBeTruthy()
    expect(screen.getByText(/theorem modus_ponens/)).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'exact' }))
    expect(onChange).toHaveBeenCalledWith('exact ')

    fireEvent.click(screen.getByRole('button', { name: 'Tactic hint' }))
    expect(screen.getByText(/Try applying hpq/)).toBeTruthy()
  })

  it('displays Infoview remaining goals and line-mapped diagnostics', () => {
    const onCheck = vi.fn()
    render(
      <FormalProofInput
        formal={sampleFormal}
        value="apply hpq"
        onChange={() => {}}
        onCheck={onCheck}
        checkResult={{
          exercise_id: 'reason.formal.modus_ponens',
          verified: false,
          feedback: 'Line 1: unsolved goals',
          goals: [{ hypotheses: ['P Q : Prop', 'hp : P'], target: 'P' }],
          diagnostics: [{ line: 1, column: 1, severity: 'error', message: 'unsolved goals' }],
          elapsed_ms: 240,
        }}
      />,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Check proof (Lean 4)' }))
    expect(onCheck).toHaveBeenCalledWith('apply hpq', 1, 1)
    expect(screen.getByText('⊢ P')).toBeTruthy()
    expect(screen.getByText('Line 1, col 1')).toBeTruthy()
    expect(screen.getByText('240 ms')).toBeTruthy()
  })

  it('shows the ADR-006 unavailable status without blaming the learner', () => {
    render(
      <FormalProofInput
        formal={sampleFormal}
        value="exact hpq hp"
        onChange={() => {}}
        checkResult={{
          exercise_id: 'reason.formal.modus_ponens',
          verified: false,
          unavailable: true,
          feedback: 'Lean 4 verifier service is temporarily unavailable.',
        }}
      />,
    )

    expect(screen.getByText('Lean 4 verifier temporarily unavailable')).toBeTruthy()
    expect(screen.getByText('Lean 4 verifier service is temporarily unavailable.')).toBeTruthy()
  })

  it('renders verified kernel status and axiom summary on success', () => {
    render(
      <FormalProofInput
        formal={sampleFormal}
        value="exact hpq hp"
        onChange={() => {}}
        checkResult={{
          exercise_id: 'reason.formal.modus_ponens',
          verified: true,
          feedback: 'Lean 4 kernel verified the proof using standard axioms only.',
          axioms: [],
          elapsed_ms: 215,
        }}
      />,
    )

    expect(screen.getByText(/Goals accomplished/)).toBeTruthy()
    expect(screen.getByText(/none \(pure constructive term\)/)).toBeTruthy()
  })

  it('expands Lean backslash Unicode abbreviations on Space and renders multi-goal branch cards', () => {
    expect(expandLeanBackslash('P \\to', 5, ' ')).toEqual({ nextText: 'P → ', nextCursor: 4 })
    expect(expandLeanBackslash('\\<h.2, h.1\\>', 2, '')).toEqual({ nextText: '⟨h.2, h.1\\>', nextCursor: 1 })
    expect(expandLeanBackslash('plain text', 10, ' ')).toBeNull()

    const onChange = vi.fn()
    const onToggleManual = vi.fn()
    const { container } = render(
      <FormalProofInput
        formal={sampleFormal}
        value={'P \\to'}
        onChange={onChange}
        manualChallenge={true}
        onToggleManualChallenge={onToggleManual}
        draftSaved={true}
        checkResult={{
          exercise_id: 'reason.formal.modus_ponens',
          verified: false,
          feedback: 'Line 1: unsolved goals',
          goals: [
            { hypotheses: ['h : P ∧ Q'], target: 'Q' },
            { hypotheses: ['h : P ∧ Q'], target: 'P' },
          ],
          diagnostics: [{ line: 1, column: 2, severity: 'error', message: 'unsolved goals' }],
        }}
      />,
    )

    const editor = screen.getByRole('textbox', { name: 'Lean 4 proof body' }) as HTMLTextAreaElement
    editor.setSelectionRange(5, 5)
    fireEvent.keyDown(editor, { key: ' ' })
    expect(onChange).toHaveBeenCalledWith('P → ')

    expect(screen.getByText('Goal 1 of 2')).toBeTruthy()
    expect(screen.getByText('Goal 2 of 2')).toBeTruthy()
    expect(screen.getByText(/Draft saved locally/)).toBeTruthy()
    expect(container.querySelector('[data-line-severity="error"]')).not.toBeNull()

    // Manual mode disables blocked tactic chip and allows toggling.
    const omegaBtn = screen.getByRole('button', { name: 'omega' }) as HTMLButtonElement
    expect(omegaBtn.disabled).toBe(true)
    fireEvent.click(screen.getByRole('button', { name: /Manual mode/ }))
    expect(onToggleManual).toHaveBeenCalledTimes(1)

    // Clicking diagnostic line badge focuses editor at line 1 col 2.
    fireEvent.click(screen.getByRole('button', { name: 'Line 1, col 2' }))
    expect(document.activeElement).toBe(editor)
    expect(editor.selectionStart).toBe(1)
  })

  it('surfaces environment unavailable-tactic notes distinctly from math errors and supports quick-start dismiss', () => {
    const onDismiss = vi.fn()
    render(
      <FormalProofInput
        formal={sampleFormal}
        value="by ring"
        onChange={() => {}}
        showQuickStart={true}
        onDismissQuickStart={onDismiss}
        checkResult={{
          exercise_id: 'reason.formal.divides_trans',
          verified: false,
          status_category: 'missing_tactic',
          environment_hint: '`ring` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind`.',
          feedback: '`ring` belongs to Mathlib and is not loaded in this Init/Std drill. Try `grind`.',
          diagnostics: [
            {
              line: 1,
              column: 4,
              severity: 'error',
              category: 'missing_tactic',
              message: 'unknown tactic',
              suggestion: 'Try `grind` or `Int.mul_assoc`.',
            },
          ],
        }}
      />,
    )

    expect(screen.getByText('Environment · Unavailable tactic')).toBeTruthy()
    expect(screen.getByText('Environment note (not a math error)')).toBeTruthy()
    expect(screen.getByText('Unavailable tactic')).toBeTruthy()
    expect(screen.getByText('Try `grind` or `Int.mul_assoc`.')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Dismiss Lean 4 quick start' }))
    expect(onDismiss).toHaveBeenCalledTimes(1)
  })

  it('displays Mathlib 4 profile label and selective server-owned imports', () => {
    render(
      <FormalProofInput
        formal={{
          profile: 'mathlib',
          imports: ['Mathlib.Data.Real.Basic', 'Mathlib.Tactic.Linarith'],
          track: '5. Mathlib Real Analysis and Algebra',
          track_order: 34,
          header: 'theorem two_mul_le_sq_add_sq (x y : ℝ) : 2 * x * y ≤ x ^ 2 + y ^ 2 := by',
          theorem_name: 'two_mul_le_sq_add_sq',
          allowed_tactics: ['nlinarith', 'linarith'],
        }}
        value=""
        onChange={() => {}}
      />,
    )

    expect(screen.getByText(/Lean 4 · Mathlib 4 · 5\. Mathlib Real Analysis and Algebra/)).toBeTruthy()
    expect(screen.getByText(/import Mathlib\.Data\.Real\.Basic/)).toBeTruthy()
    expect(screen.getByText(/import Mathlib\.Tactic\.Linarith/)).toBeTruthy()
    expect(screen.getByRole('button', { name: 'nlinarith' })).toBeTruthy()
  })

  it('tracks the textarea cursor and requests cursor-line inspection', () => {
    const onCheck = vi.fn()
    render(
      <FormalProofInput
        formal={sampleFormal}
        value={'intro h\nexact h'}
        onChange={() => {}}
        onCheck={onCheck}
        checkResult={{
          exercise_id: 'reason.formal.modus_ponens',
          verified: false,
          cursor_line: 2,
          cursor_goals: [{ hypotheses: ['h : P'], target: 'P' }],
          goals: [{ target: 'stale goal' }],
          feedback: 'Line 2: unsolved goals',
          diagnostics: [{ line: 2, column: 1, severity: 'error', message: 'unsolved goals' }],
        }}
      />,
    )

    const editor = screen.getByRole('textbox', { name: 'Lean 4 proof body' }) as HTMLTextAreaElement
    editor.setSelectionRange(13, 13)
    fireEvent.click(editor)
    fireEvent.click(screen.getByRole('button', { name: 'Check proof (Lean 4)' }))
    expect(onCheck).toHaveBeenCalledWith('intro h\nexact h', 2, 6)
    expect(screen.getByText(/Tactic state at line 2/)).toBeTruthy()
    expect(screen.getByText('⊢ P')).toBeTruthy()
    expect(screen.queryByText('⊢ stale goal')).toBeNull()
  })
})

describe('FormalProofInput Live Infoview', () => {
  beforeEach(() => {
    window.localStorage.clear()
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
    window.localStorage.clear()
  })

  it('defaults Live Infoview Off, persists the toggle and restores it from localStorage', () => {
    const first = render(<FormalProofInput formal={sampleFormal} value="" onChange={() => {}} onCheck={() => {}} />)
    const toggle = screen.getByRole('button', { name: 'Live Infoview (Off)' })
    expect(toggle.getAttribute('aria-pressed')).toBe('false')
    fireEvent.click(toggle)
    expect(screen.getByRole('button', { name: 'Live Infoview (On)' }).getAttribute('aria-pressed')).toBe('true')
    expect(window.localStorage.getItem('mathua_formal_live_infoview')).toBe('1')
    first.unmount()

    render(<FormalProofInput formal={sampleFormal} value="" onChange={() => {}} onCheck={() => {}} />)
    expect(screen.getByRole('button', { name: 'Live Infoview (On)' })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Live Infoview (On)' }))
    expect(window.localStorage.getItem('mathua_formal_live_infoview')).toBe('0')
  })

  it('debounces cursor changes, deduplicates identical requests and skips comment-only bodies', () => {
    window.localStorage.setItem('mathua_formal_live_infoview', '1')
    const onCheck = vi.fn()
    const { rerender } = render(
      <FormalProofInput
        formal={sampleFormal}
        value={'intro h\nexact h'}
        onChange={() => {}}
        onCheck={onCheck}
      />,
    )
    const editor = screen.getByRole('textbox', { name: 'Lean 4 proof body' }) as HTMLTextAreaElement
    editor.setSelectionRange(14, 14)
    fireEvent.click(editor)
    act(() => vi.advanceTimersByTime(200))
    expect(onCheck).not.toHaveBeenCalled()
    act(() => vi.advanceTimersByTime(300))
    expect(onCheck).toHaveBeenCalledTimes(1)
    expect(onCheck).toHaveBeenCalledWith('intro h\nexact h', 2, 7, { live: true })

    // Same body and cursor position must not issue a duplicate request.
    fireEvent.click(editor)
    act(() => vi.advanceTimersByTime(600))
    expect(onCheck).toHaveBeenCalledTimes(1)

    // A new cursor line schedules a fresh inspection.
    editor.setSelectionRange(3, 3)
    fireEvent.click(editor)
    act(() => vi.advanceTimersByTime(450))
    expect(onCheck).toHaveBeenCalledTimes(2)
    expect(onCheck).toHaveBeenLastCalledWith('intro h\nexact h', 1, 4, { live: true })

    // Comment-only bodies are skipped.
    onCheck.mockClear()
    rerender(
      <FormalProofInput
        formal={sampleFormal}
        value={'-- only a comment\n/- block /- nested -/ comment -/'}
        onChange={() => {}}
        onCheck={onCheck}
      />,
    )
    const editor2 = screen.getByRole('textbox', { name: 'Lean 4 proof body' }) as HTMLTextAreaElement
    fireEvent.click(editor2)
    act(() => vi.advanceTimersByTime(600))
    expect(onCheck).not.toHaveBeenCalled()
  })

  it('cancels an earlier pending cursor check when the cursor moves again during the debounce', () => {
    window.localStorage.setItem('mathua_formal_live_infoview', '1')
    const onCheck = vi.fn()
    render(
      <FormalProofInput
        formal={sampleFormal}
        value={'intro h\nexact h'}
        onChange={() => {}}
        onCheck={onCheck}
      />,
    )
    const editor = screen.getByRole('textbox', { name: 'Lean 4 proof body' }) as HTMLTextAreaElement
    editor.setSelectionRange(14, 14)
    fireEvent.click(editor)
    act(() => vi.advanceTimersByTime(200))
    editor.setSelectionRange(3, 3)
    fireEvent.click(editor)
    act(() => vi.advanceTimersByTime(450))
    expect(onCheck).toHaveBeenCalledTimes(1)
    expect(onCheck).toHaveBeenCalledWith('intro h\nexact h', 1, 4, { live: true })
  })

  it('recognises Lean code outside comments', () => {
    expect(hasLeanCode('   \n -- note\n')).toBe(false)
    expect(hasLeanCode('/- outer /- inner -/ still outer -/')).toBe(false)
    expect(hasLeanCode('-- note\nexact h')).toBe(true)
  })
})
