'use client'

import { useRef, useState } from 'react'
import { Check, Lightbulb, Play } from '../icons'
import type { FormalCheckRes, ReasoningFormalSpec } from '../../lib/api'

const TACTIC_HELP: Record<string, { snippet: string; note: string }> = {
  exact: { snippet: 'exact ', note: 'Close the goal with a proof term of the exact target type.' },
  apply: { snippet: 'apply ', note: 'Match the goal against the conclusion of an implication or lemma.' },
  intro: { snippet: 'intro ', note: 'Move a universal variable or implication hypothesis into the context.' },
  cases: { snippet: 'cases h with\n| inl h1 => \n| inr h2 => ', note: 'Split a hypothesis into its inductive constructors.' },
  rcases: { snippet: 'rcases h with ⟨k, rfl⟩', note: 'Unpack existential or conjunction witnesses recursively.' },
  constructor: { snippet: 'constructor\n· \n· ', note: 'Split a conjunction or biconditional goal into subgoals.' },
  refine: { snippet: 'refine ⟨_, ?_⟩', note: 'Supply a partial proof term leaving placeholders as subgoals.' },
  induction: { snippet: 'induction n with\n| zero => rfl\n| succ k ih =>\n  ', note: 'Prove a statement for all natural numbers by base case and step.' },
  rw: { snippet: 'rw []', note: 'Rewrite the goal using equalities or lemmas.' },
  simp: { snippet: 'simp only []', note: 'Simplify definitions and equations.' },
  rfl: { snippet: 'rfl', note: 'Close a goal whose left and right sides are definitionally equal.' },
  omega: { snippet: 'omega', note: 'Decide linear arithmetic over Nat and Int.' },
  grind: { snippet: 'grind', note: 'Close equality and algebraic goals via automated congruence and ring reasoning.' },
  exfalso: { snippet: 'exfalso', note: 'Change any goal into proving False.' },
  contradiction: { snippet: 'contradiction', note: 'Close the goal when hypotheses directly contradict each other.' },
}

const LEAN_SYMBOLS = ['→', '↔', '∧', '∨', '¬', '∀', '∃', '≤', '≥', '≠', '⟨', '⟩', '←'] as const

interface FormalProofInputProps {
  formal: ReasoningFormalSpec
  value: string
  onChange: (next: string) => void
  disabled?: boolean
  onCheck?: (body: string) => void
  checkBusy?: boolean
  checkResult?: FormalCheckRes | null
}

export default function FormalProofInput({
  formal,
  value,
  onChange,
  disabled = false,
  onCheck,
  checkBusy = false,
  checkResult = null,
}: FormalProofInputProps) {
  const textareaRef = useRef<HTMLTextAreaElement | null>(null)
  const [hintOpen, setHintOpen] = useState(false)
  const [activeTactic, setActiveTactic] = useState('')

  const lines = value.split('\n')
  const lineCount = Math.max(lines.length, 4)

  function insertAtCursor(snippet: string) {
    const el = textareaRef.current
    if (!el || disabled) return
    const start = el.selectionStart ?? value.length
    const end = el.selectionEnd ?? value.length
    const next = value.slice(0, start) + snippet + value.slice(end)
    onChange(next)
    requestAnimationFrame(() => {
      el.focus()
      const pos = start + snippet.length
      el.setSelectionRange(pos, pos)
    })
  }

  function handleKeyDown(event: React.KeyboardEvent<HTMLTextAreaElement>) {
    if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
      event.preventDefault()
      if (onCheck && !disabled && !checkBusy && value.trim().length > 0) {
        onCheck(value)
      }
      return
    }
    if (event.key === 'Tab') {
      event.preventDefault()
      insertAtCursor('  ')
    }
  }

  const tactics = formal.allowed_tactics ?? []
  const hints = formal.tactic_hints ?? []

  return (
    <div className="space-y-3">
      {/* Immutable server-owned Lean 4 header */}
      <div className="border border-mathua-border bg-mathua-surface">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border bg-mathua-bg px-3 py-1.5 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
          <span>Lean 4 · Init/Std · Server-owned theorem header</span>
          <span>Read-only</span>
        </div>
        <pre className="overflow-x-auto px-3.5 py-2.5 font-mono text-xs leading-relaxed text-mathua-primary">
          {formal.preamble ? `${formal.preamble}\n\n` : ''}
          {formal.header}
        </pre>
      </div>

      {/* Progressive tactic palette + Lean Unicode symbol bar */}
      <div className="border border-mathua-border bg-mathua-surface p-3 space-y-2.5">
        {tactics.length > 0 && (
          <div className="space-y-1.5">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                Unlocked tactics
              </span>
              {activeTactic && TACTIC_HELP[activeTactic] && (
                <span className="font-mono text-[11px] text-mathua-secondary">
                  {activeTactic}: {TACTIC_HELP[activeTactic].note}
                </span>
              )}
            </div>
            <div className="flex flex-wrap gap-1.5">
              {tactics.map((tactic) => {
                const info = TACTIC_HELP[tactic]
                return (
                  <button
                    key={tactic}
                    type="button"
                    disabled={disabled}
                    title={info?.note ?? `Insert ${tactic}`}
                    onMouseEnter={() => setActiveTactic(tactic)}
                    onFocus={() => setActiveTactic(tactic)}
                    onClick={() => insertAtCursor(info?.snippet ?? `${tactic} `)}
                    className="min-h-[32px] border border-mathua-border bg-mathua-bg px-2.5 font-mono text-xs text-mathua-blue transition-colors hover:border-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-40"
                  >
                    {tactic}
                  </button>
                )
              })}
            </div>
          </div>
        )}

        <div className="flex flex-wrap items-center gap-1 border-t border-mathua-border pt-2">
          <span className="mr-1 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
            Symbols
          </span>
          {LEAN_SYMBOLS.map((sym) => (
            <button
              key={sym}
              type="button"
              disabled={disabled}
              aria-label={`Insert ${sym}`}
              onClick={() => insertAtCursor(sym)}
              className="flex h-7 min-w-[28px] items-center justify-center border border-mathua-border bg-mathua-bg px-1.5 font-mono text-xs text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-40"
            >
              {sym}
            </button>
          ))}
        </div>
      </div>

      {/* Editable proof body with line numbers */}
      <div className="border border-mathua-border bg-mathua-surface">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border bg-mathua-bg px-3 py-1.5">
          <label
            htmlFor="lean4-proof-body"
            className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted"
          >
            Proof body (Ctrl+Enter to check)
          </label>
          <div className="flex items-center gap-2">
            {hints.length > 0 && (
              <button
                type="button"
                onClick={() => setHintOpen((open) => !open)}
                aria-expanded={hintOpen}
                className="inline-flex min-h-[30px] items-center gap-1 border border-mathua-border bg-mathua-surface px-2 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
              >
                <Lightbulb size={12} isAnimated={false} />
                <span>{hintOpen ? 'Hide tactic hint' : 'Tactic hint'}</span>
              </button>
            )}
            {onCheck && (
              <button
                type="button"
                disabled={disabled || checkBusy || value.trim().length === 0}
                onClick={() => onCheck(value)}
                className="inline-flex min-h-[30px] items-center gap-1.5 border border-mathua-blue bg-mathua-blue-faint px-2.5 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue hover:text-mathua-surface disabled:opacity-40"
              >
                <Play size={11} isAnimated={false} />
                <span>{checkBusy ? 'Checking Lean 4...' : 'Check proof (Lean 4)'}</span>
              </button>
            )}
          </div>
        </div>

        <div className="flex min-w-0 bg-mathua-bg">
          <div
            aria-hidden="true"
            className="select-none border-r border-mathua-border bg-mathua-surface px-2.5 py-3 text-right font-mono text-xs leading-6 text-mathua-muted"
          >
            {Array.from({ length: lineCount }, (_, idx) => (
              <div key={idx}>{idx + 1}</div>
            ))}
          </div>
          <textarea
            id="lean4-proof-body"
            ref={textareaRef}
            value={value}
            onChange={(event) => onChange(event.target.value)}
            onKeyDown={handleKeyDown}
            disabled={disabled}
            spellCheck={false}
            autoCapitalize="off"
            autoCorrect="off"
            rows={Math.max(5, Math.min(14, lineCount + 1))}
            aria-label="Lean 4 proof body"
            placeholder="Write Lean 4 tactics here..."
            className="w-full min-w-0 resize-y bg-mathua-bg px-3 py-3 font-mono text-xs leading-6 text-mathua-primary placeholder:text-mathua-muted focus:outline-none"
          />
        </div>
      </div>

      {hintOpen && hints.length > 0 && (
        <div className="border border-mathua-blue bg-mathua-blue-faint p-3 space-y-1">
          <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">
            Tactic hint
          </p>
          {hints.map((hint, idx) => (
            <p key={idx} className="font-mono text-xs leading-relaxed text-mathua-primary">
              {hint}
            </p>
          ))}
        </div>
      )}

      {/* Live Lean 4 Infoview panel (goals + diagnostics + kernel verification badge) */}
      {checkResult && (
        <div
          role="status"
          aria-live="polite"
          className={`border bg-mathua-surface p-3.5 space-y-3 ${
            checkResult.unavailable
              ? 'border-mathua-border'
              : checkResult.verified
                ? 'border-mathua-green'
                : 'border-mathua-border'
          }`}
        >
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span
              className={`inline-flex items-center gap-1.5 font-mono text-[11px] uppercase tracking-wider ${
                checkResult.unavailable
                  ? 'text-mathua-secondary'
                  : checkResult.verified
                    ? 'text-mathua-green'
                    : 'text-mathua-primary'
              }`}
            >
              {checkResult.verified && <Check size={12} isAnimated={false} />}
              <span>
                {checkResult.unavailable
                  ? 'Lean 4 verifier temporarily unavailable'
                  : checkResult.verified
                    ? 'Lean 4 Infoview · Goals accomplished'
                    : 'Lean 4 Infoview · Remaining goals and diagnostics'}
              </span>
            </span>
            {typeof checkResult.elapsed_ms === 'number' && checkResult.elapsed_ms > 0 && (
              <span className="font-mono text-[10px] text-mathua-muted">
                {checkResult.elapsed_ms} ms
              </span>
            )}
          </div>

          {checkResult.unavailable ? (
            <p className="font-mono text-xs leading-relaxed text-mathua-secondary">
              {checkResult.feedback ||
                'Lean 4 verifier is temporarily unavailable. Your proof is preserved and no attempt was recorded.'}
            </p>
          ) : checkResult.verified ? (
            <div className="space-y-1">
              <p className="font-mono text-xs text-mathua-primary">
                {checkResult.feedback}
              </p>
              <p className="font-mono text-[11px] text-mathua-muted">
                Axioms:{' '}
                {checkResult.axioms && checkResult.axioms.length > 0
                  ? checkResult.axioms.join(', ')
                  : 'none (pure constructive term)'}
              </p>
            </div>
          ) : (
            <div className="space-y-3">
              {/* Structured tactic goal cards */}
              {checkResult.goals && checkResult.goals.length > 0 && (
                <div className="space-y-2">
                  <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                    Tactic state ({checkResult.goals.length}{' '}
                    {checkResult.goals.length === 1 ? 'goal' : 'goals'})
                  </p>
                  {checkResult.goals.map((goal, idx) => (
                    <div
                      key={idx}
                      className="border border-mathua-border bg-mathua-bg p-2.5 font-mono text-xs space-y-1.5"
                    >
                      {goal.hypotheses && goal.hypotheses.length > 0 && (
                        <div className="space-y-0.5 border-b border-mathua-border pb-1.5 text-mathua-secondary">
                          {goal.hypotheses.map((hyp, hIdx) => (
                            <div key={hIdx}>{hyp}</div>
                          ))}
                        </div>
                      )}
                      <div className="text-mathua-blue">⊢ {goal.target}</div>
                    </div>
                  ))}
                </div>
              )}

              {/* Structured Lean compiler diagnostics */}
              {checkResult.diagnostics && checkResult.diagnostics.length > 0 ? (
                <div className="space-y-1.5">
                  <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                    Diagnostics
                  </p>
                  {checkResult.diagnostics.map((diag, idx) => (
                    <div
                      key={idx}
                      className="border border-mathua-border bg-mathua-bg p-2.5 font-mono text-xs space-y-1"
                    >
                      <div className="flex items-center gap-2 text-[10px] uppercase tracking-wider">
                        <span
                          className={
                            diag.severity === 'error'
                              ? 'text-mathua-red'
                              : 'text-mathua-secondary'
                          }
                        >
                          {diag.severity}
                        </span>
                        <span className="text-mathua-muted">
                          Line {diag.line}, col {diag.column}
                        </span>
                      </div>
                      <pre className="whitespace-pre-wrap break-words text-xs text-mathua-primary">
                        {diag.message}
                      </pre>
                    </div>
                  ))}
                </div>
              ) : (
                <p className="font-mono text-xs text-mathua-primary">{checkResult.feedback}</p>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
