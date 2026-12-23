'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import { Check, Close, Lightbulb, Play } from '../icons'
import type { FormalCheckRes, ReasoningFormalSpec } from '../../lib/api'

const STATUS_CATEGORY_META: Record<string, { label: string; tone: string }> = {
  verified: {
    label: 'Verified',
    tone: 'border-mathua-green text-mathua-green bg-mathua-bg',
  },
  unsolved_goal: {
    label: 'Incomplete · Unsolved goal',
    tone: 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint',
  },
  missing_tactic: {
    label: 'Environment · Unavailable tactic',
    tone: 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint',
  },
  syntax_error: {
    label: 'Syntax error',
    tone: 'border-mathua-red text-mathua-red bg-mathua-bg',
  },
  proof_error: {
    label: 'Proof error',
    tone: 'border-mathua-red text-mathua-red bg-mathua-bg',
  },
}

const DIAG_CATEGORY_LABEL: Record<string, string> = {
  unsolved_goal: 'Unsolved goal',
  missing_tactic: 'Unavailable tactic',
  syntax_error: 'Syntax',
  proof_error: 'Proof error',
}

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
  ring: { snippet: 'ring', note: 'Prove commutative-ring polynomial equalities in Mathlib drills.' },
  linarith: { snippet: 'linarith', note: 'Decide linear inequalities over ℝ, ℚ, ℤ and ℕ in Mathlib drills.' },
  nlinarith: { snippet: 'nlinarith [sq_nonneg ()]', note: 'Prove polynomial inequalities over ℝ using supplied non-negative terms.' },
  positivity: { snippet: 'positivity', note: 'Prove strict or nonnegative sign goals over ordered rings in Mathlib drills.' },
  norm_num: { snippet: 'norm_num', note: 'Close concrete arithmetic and numeric equality goals in Mathlib drills.' },
  abs_le: { snippet: 'abs_le', note: 'Rewrite an absolute-value inequality into a pair of linear bounds.' },
}

const LEAN_SYMBOLS = ['→', '↔', '∧', '∨', '¬', '∀', '∃', '≤', '≥', '≠', '⟨', '⟩', '←'] as const

export const LEAN_BACKSLASH_ABBREVS: Record<string, string> = {
  '\\to': '→',
  '\\r': '→',
  '\\l': '←',
  '\\<-': '←',
  '\\iff': '↔',
  '\\lr': '↔',
  '\\and': '∧',
  '\\or': '∨',
  '\\not': '¬',
  '\\neg': '¬',
  '\\forall': '∀',
  '\\exists': '∃',
  '\\le': '≤',
  '\\ge': '≥',
  '\\ne': '≠',
  '\\<': '⟨',
  '\\langle': '⟨',
  '\\>': '⟩',
  '\\rangle': '⟩',
}

/**
 * Expands a Lean backslash abbreviation immediately before `cursor` (e.g. `\to` -> `→`).
 * Returns null if the text before the cursor does not end with a known shortcut.
 */
export function expandLeanBackslash(
  text: string,
  cursor: number,
  appendChar: string,
): { nextText: string; nextCursor: number } | null {
  const before = text.slice(0, cursor)
  const slashIdx = before.lastIndexOf('\\')
  if (slashIdx < 0) return null
  const token = before.slice(slashIdx)
  const replacement = LEAN_BACKSLASH_ABBREVS[token]
  if (!replacement) return null
  const inserted = replacement + appendChar
  const nextText = text.slice(0, slashIdx) + inserted + text.slice(cursor)
  return { nextText, nextCursor: slashIdx + inserted.length }
}

function offsetForLineCol(text: string, line: number, col: number): number {
  const lines = text.split('\n')
  const clampedLine = Math.max(1, Math.min(lines.length, line))
  let offset = 0
  for (let i = 0; i < clampedLine - 1; i++) {
    offset += (lines[i]?.length ?? 0) + 1
  }
  const lineLen = lines[clampedLine - 1]?.length ?? 0
  const clampedCol = Math.max(1, Math.min(lineLen + 1, col))
  return offset + (clampedCol - 1)
}

const LIVE_INFOVIEW_STORAGE_KEY = 'mathua_formal_live_infoview'
const LIVE_INFOVIEW_DEBOUNCE_MS = 450

/**
 * Returns true when a Lean proof body contains at least one token beyond
 * whitespace and comments (`--` line comments and nested `/- ... -/` blocks).
 */
export function hasLeanCode(body: string): boolean {
  let i = 0
  let blockDepth = 0
  while (i < body.length) {
    if (blockDepth > 0) {
      if (body.startsWith('/-', i)) {
        blockDepth += 1
        i += 2
      } else if (body.startsWith('-/', i)) {
        blockDepth -= 1
        i += 2
      } else {
        i += 1
      }
      continue
    }
    if (body.startsWith('/-', i)) {
      blockDepth = 1
      i += 2
      continue
    }
    if (body.startsWith('--', i)) {
      const nl = body.indexOf('\n', i + 2)
      i = nl === -1 ? body.length : nl + 1
      continue
    }
    if (!/\s/.test(body[i])) return true
    i += 1
  }
  return false
}

interface FormalProofInputProps {
  formal: ReasoningFormalSpec
  value: string
  onChange: (next: string) => void
  disabled?: boolean
  onCheck?: (
    body: string,
    cursorLine?: number,
    cursorColumn?: number,
    options?: { live?: boolean },
  ) => void
  checkBusy?: boolean
  checkResult?: FormalCheckRes | null
  manualChallenge?: boolean
  onToggleManualChallenge?: () => void
  draftSaved?: boolean
  showQuickStart?: boolean
  onDismissQuickStart?: () => void
}

export default function FormalProofInput({
  formal,
  value,
  onChange,
  disabled = false,
  onCheck,
  checkBusy = false,
  checkResult = null,
  manualChallenge = false,
  onToggleManualChallenge,
  draftSaved = false,
  showQuickStart = false,
  onDismissQuickStart,
}: FormalProofInputProps) {
  const textareaRef = useRef<HTMLTextAreaElement | null>(null)
  const [hintOpen, setHintOpen] = useState(false)
  const [activeTactic, setActiveTactic] = useState('')
  const [cursor, setCursor] = useState({ line: 1, column: 1 })
  const [checkedCursorLine, setCheckedCursorLine] = useState<number | null>(null)
  const [liveInfoview, setLiveInfoview] = useState(false)
  const liveEnabledRef = useRef(false)
  const liveTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const lastLiveKeyRef = useRef('')

  useEffect(() => {
    try {
      const stored = window.localStorage.getItem(LIVE_INFOVIEW_STORAGE_KEY)
      if (stored === '1' || stored === 'true') {
        setLiveInfoview(true)
        liveEnabledRef.current = true
      }
    } catch {
      // Storage may be unavailable in private or embedded contexts.
    }
  }, [])

  useEffect(() => {
    lastLiveKeyRef.current = ''
    if (liveTimerRef.current) {
      clearTimeout(liveTimerRef.current)
      liveTimerRef.current = null
    }
  }, [formal.theorem_name, formal.header])

  useEffect(() => {
    return () => {
      if (liveTimerRef.current) {
        clearTimeout(liveTimerRef.current)
        liveTimerRef.current = null
      }
    }
  }, [])

  function clearLiveTimer() {
    if (liveTimerRef.current) {
      clearTimeout(liveTimerRef.current)
      liveTimerRef.current = null
    }
  }

  function scheduleLiveCheck(body: string, line: number, column: number, force = false) {
    if (!liveEnabledRef.current || !onCheck || disabled) return
    if (!hasLeanCode(body)) return
    const key = `${body}\u0000${line}\u0000${column}`
    if (!force && key === lastLiveKeyRef.current) return
    clearLiveTimer()
    liveTimerRef.current = setTimeout(() => {
      liveTimerRef.current = null
      const currentKey = `${body}\u0000${line}\u0000${column}`
      if (!liveEnabledRef.current || currentKey === lastLiveKeyRef.current) return
      lastLiveKeyRef.current = currentKey
      onCheck(body, line, column, { live: true })
    }, LIVE_INFOVIEW_DEBOUNCE_MS)
  }

  function toggleLiveInfoview() {
    const next = !liveInfoview
    setLiveInfoview(next)
    liveEnabledRef.current = next
    try {
      window.localStorage.setItem(LIVE_INFOVIEW_STORAGE_KEY, next ? '1' : '0')
    } catch {
      // Storage may be unavailable in private or embedded contexts.
    }
    if (next) {
      lastLiveKeyRef.current = ''
      scheduleLiveCheck(value, cursor.line, cursor.column, true)
    } else {
      clearLiveTimer()
    }
  }

  const lines = value.split('\n')
  const lineCount = Math.max(lines.length, 4)

  const lineSeverity = useMemo(() => {
    const map = new Map<number, 'error' | 'warning'>()
    for (const d of checkResult?.diagnostics ?? []) {
      if (d.severity === 'error') {
        map.set(d.line, 'error')
      } else if (d.severity === 'warning' && !map.has(d.line)) {
        map.set(d.line, 'warning')
      }
    }
    return map
  }, [checkResult?.diagnostics])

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

  function jumpToLineCol(line: number, col: number) {
    const el = textareaRef.current
    if (!el) return
    const pos = offsetForLineCol(value, line, col)
    el.focus()
    el.setSelectionRange(pos, pos)
  }

  function trackCursor(event: React.SyntheticEvent<HTMLTextAreaElement>) {
    const el = event.currentTarget
    const pos = el.selectionStart ?? 0
    const before = el.value.slice(0, pos)
    const parts = before.split('\n')
    const line = parts.length
    const column = (parts[parts.length - 1]?.length ?? 0) + 1
    setCursor((prev) => (prev.line === line && prev.column === column ? prev : { line, column }))
    scheduleLiveCheck(el.value, line, column)
  }

  function triggerCheck() {
    if (!onCheck || disabled || checkBusy || value.trim().length === 0) return
    clearLiveTimer()
    setCheckedCursorLine(cursor.line)
    onCheck(value, cursor.line, cursor.column)
  }

  function handleKeyDown(event: React.KeyboardEvent<HTMLTextAreaElement>) {
    if ((event.ctrlKey || event.metaKey) && event.key === 'Enter') {
      event.preventDefault()
      triggerCheck()
      return
    }
    const el = textareaRef.current
    if ((event.key === ' ' || event.key === 'Tab') && el && el.selectionStart === el.selectionEnd) {
      const expanded = expandLeanBackslash(
        value,
        el.selectionStart ?? value.length,
        event.key === ' ' ? ' ' : '',
      )
      if (expanded) {
        event.preventDefault()
        onChange(expanded.nextText)
        requestAnimationFrame(() => {
          el.focus()
          el.setSelectionRange(expanded.nextCursor, expanded.nextCursor)
        })
        return
      }
    }
    if (event.key === 'Tab') {
      event.preventDefault()
      insertAtCursor('  ')
    }
  }

  const tactics = formal.allowed_tactics ?? []
  const hints = formal.tactic_hints ?? []
  const manualDisallowed = formal.manual_disallowed ?? []
  const imports = formal.imports ?? []
  const isMathlib = formal.profile === 'mathlib'
  const profileLabel = isMathlib ? 'Mathlib 4' : 'Init/Std'
  const statusMeta = checkResult?.status_category
    ? STATUS_CATEGORY_META[checkResult.status_category]
    : undefined
  const cursorGoals = checkResult?.cursor_goals ?? []
  const hasCursorGoals = cursorGoals.length > 0
  const displayedGoals = hasCursorGoals ? cursorGoals : (checkResult?.goals ?? [])
  const cursorLineLabel = checkResult?.cursor_line ?? checkedCursorLine ?? cursor.line

  return (
    <div className="space-y-3">
      {/* First-visit dismissible Lean 4 quick-start strip */}
      {showQuickStart && (
        <div className="flex items-start justify-between gap-3 border border-mathua-blue bg-mathua-blue-faint px-3.5 py-2.5">
          <p className="font-mono text-[11px] leading-relaxed text-mathua-primary">
            Quick start: press <span className="text-mathua-blue">Ctrl+Enter</span> anytime to inspect live Lean 4 goals and type shortcuts like <span className="text-mathua-blue">\to</span> or <span className="text-mathua-blue">\&lt;</span> + Space for symbols.{' '}
            {isMathlib
              ? 'This drill runs Lean 4 with selective Mathlib 4 imports (ring, linarith, nlinarith).'
              : 'Core tracks run Lean 4 Init/Std (use grind or omega here; Track 5 unlocks Mathlib ring and linarith).'}
          </p>
          {onDismissQuickStart && (
            <button
              type="button"
              onClick={onDismissQuickStart}
              aria-label="Dismiss Lean 4 quick start"
              className="flex h-6 w-6 shrink-0 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
            >
              <Close size={12} isAnimated={false} />
            </button>
          )}
        </div>
      )}

      {/* Immutable server-owned Lean 4 header */}
      <div className="border border-mathua-border bg-mathua-surface">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border bg-mathua-bg px-3 py-1.5 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
          <span>
            Lean 4 · {profileLabel}{formal.track ? ` · ${formal.track}` : ''} · Server-owned theorem header
          </span>
          <span>Read-only</span>
        </div>
        <pre className="overflow-x-auto px-3.5 py-2.5 font-mono text-xs leading-relaxed text-mathua-primary">
          {imports.length > 0 ? `${imports.map((m) => `import ${m}`).join('\n')}\n\n` : ''}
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
                const blockedByManual = manualChallenge && manualDisallowed.includes(tactic)
                return (
                  <button
                    key={tactic}
                    type="button"
                    disabled={disabled || blockedByManual}
                    title={
                      blockedByManual
                        ? `Disabled in manual challenge mode`
                        : (info?.note ?? `Insert ${tactic}`)
                    }
                    onMouseEnter={() => setActiveTactic(tactic)}
                    onFocus={() => setActiveTactic(tactic)}
                    onClick={() => insertAtCursor(info?.snippet ?? `${tactic} `)}
                    className={`min-h-[32px] border px-2.5 font-mono text-xs transition-colors disabled:opacity-40 ${
                      blockedByManual
                        ? 'border-mathua-border bg-mathua-surface text-mathua-muted line-through'
                        : 'border-mathua-border bg-mathua-bg text-mathua-blue hover:border-mathua-blue hover:bg-mathua-blue-faint'
                    }`}
                  >
                    {tactic}
                  </button>
                )
              })}
            </div>
          </div>
        )}

        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border pt-2">
          <div className="flex flex-wrap items-center gap-1">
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
          <span className="font-mono text-[10px] text-mathua-muted">
            Shortcuts: \to →, \and ∧, \&lt; ⟨ (Space/Tab)
          </span>
        </div>
      </div>

      {/* Editable proof body with inline error-highlighted line gutter */}
      <div className="border border-mathua-border bg-mathua-surface">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border bg-mathua-bg px-3 py-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <label
              htmlFor="lean4-proof-body"
              className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted"
            >
              Proof body (Ctrl+Enter to check)
            </label>
            {draftSaved && (
              <span className="font-mono text-[10px] text-mathua-muted">
                · Draft saved locally
              </span>
            )}
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={toggleLiveInfoview}
              disabled={disabled || !onCheck}
              aria-pressed={liveInfoview}
              title="Automatically inspect Lean 4 goals after a short pause in typing or cursor movement"
              className={`min-h-[30px] border px-2 font-mono text-[11px] transition-colors disabled:opacity-40 ${
                liveInfoview
                  ? 'border-mathua-green bg-mathua-bg text-mathua-green'
                  : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
              }`}
            >
              Live Infoview ({liveInfoview ? 'On' : 'Off'})
            </button>
            {manualDisallowed.length > 0 && onToggleManualChallenge && (
              <button
                type="button"
                onClick={onToggleManualChallenge}
                aria-pressed={manualChallenge}
                title={`Forbid ${manualDisallowed.join(', ')} to practice manual proof steps`}
                className={`min-h-[30px] border px-2 font-mono text-[11px] transition-colors ${
                  manualChallenge
                    ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                    : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                }`}
              >
                Manual mode ({manualChallenge ? 'On' : 'Off'})
              </button>
            )}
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
                onClick={triggerCheck}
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
            {Array.from({ length: lineCount }, (_, idx) => {
              const lineNo = idx + 1
              const sev = lineSeverity.get(lineNo)
              return (
                <div
                  key={idx}
                  data-line-severity={sev ?? undefined}
                  className={
                    sev === 'error'
                      ? 'font-semibold text-mathua-red'
                      : sev === 'warning'
                        ? 'font-semibold text-mathua-blue'
                        : undefined
                  }
                >
                  {lineNo}
                </div>
              )
            })}
          </div>
          <textarea
            id="lean4-proof-body"
            ref={textareaRef}
            value={value}
            onChange={(event) => {
              onChange(event.target.value)
              trackCursor(event)
            }}
            onClick={trackCursor}
            onKeyUp={trackCursor}
            onSelect={trackCursor}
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

      {/* Live Lean 4 Infoview panel (branching goal cards + clickable diagnostics + kernel badge) */}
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
            <div className="flex flex-wrap items-center gap-2">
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
              {!checkResult.unavailable && statusMeta && (
                <span
                  className={`border px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${statusMeta.tone}`}
                >
                  {statusMeta.label}
                </span>
              )}
            </div>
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
              {/* Explicit environment note when a Mathlib tactic or unavailable theorem was used */}
              {checkResult.environment_hint && (
                <div className="border border-mathua-blue bg-mathua-blue-faint p-3 space-y-1">
                  <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">
                    Environment note (not a math error)
                  </p>
                  <p className="font-mono text-xs leading-relaxed text-mathua-primary">
                    {checkResult.environment_hint}
                  </p>
                </div>
              )}

              {/* Structured branching tactic goal cards */}
              {displayedGoals.length > 0 && (
                <div className="space-y-2">
                  <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                    {hasCursorGoals
                      ? `Tactic state at line ${cursorLineLabel} (${displayedGoals.length} ${displayedGoals.length === 1 ? 'goal' : 'goals'})`
                      : `Remaining goals (${displayedGoals.length} ${displayedGoals.length === 1 ? 'goal' : 'goals'})`}
                  </p>
                  <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                    {displayedGoals.map((goal, idx) => (
                      <div
                        key={idx}
                        className="border border-mathua-border bg-mathua-bg p-2.5 font-mono text-xs space-y-1.5"
                      >
                        {displayedGoals.length > 1 && (
                          <div className="text-[10px] uppercase tracking-wider text-mathua-muted">
                            Goal {idx + 1} of {displayedGoals.length}
                          </div>
                        )}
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
                </div>
              )}

              {/* Clickable Lean compiler diagnostics */}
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
                      <div className="flex items-center justify-between gap-2 text-[10px] uppercase tracking-wider">
                        <div className="flex items-center gap-2">
                          <span
                            className={
                              diag.category === 'missing_tactic' || diag.category === 'unsolved_goal'
                                ? 'text-mathua-blue'
                                : diag.severity === 'error'
                                  ? 'text-mathua-red'
                                  : 'text-mathua-secondary'
                            }
                          >
                            {(diag.category && DIAG_CATEGORY_LABEL[diag.category]) || diag.severity}
                          </span>
                        </div>
                        <button
                          type="button"
                          onClick={() => jumpToLineCol(diag.line, diag.column)}
                          className="text-mathua-blue hover:underline"
                        >
                          Line {diag.line}, col {diag.column}
                        </button>
                      </div>
                      <pre className="whitespace-pre-wrap break-words text-xs text-mathua-primary">
                        {diag.message}
                      </pre>
                      {diag.suggestion && (
                        <p className="border-t border-mathua-border pt-1.5 font-mono text-[11px] leading-relaxed text-mathua-secondary">
                          {diag.suggestion}
                        </p>
                      )}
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
