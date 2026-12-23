import { describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import FormalProofInput from '../components/proof/FormalProofInput'
import type { ReasoningFormalSpec } from '../lib/api'

const sampleFormal: ReasoningFormalSpec = {
  profile: 'init_std',
  header: 'theorem modus_ponens (P Q : Prop) (hp : P) (hpq : P → Q) : Q := by',
  theorem_name: 'modus_ponens',
  starter_body: '',
  allowed_tactics: ['exact', 'apply'],
  tactic_hints: ['Try applying hpq to reduce the goal from Q to P.'],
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
    expect(onCheck).toHaveBeenCalledWith('apply hpq')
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
})
