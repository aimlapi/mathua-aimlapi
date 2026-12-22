'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import { domainColor, domainLabel } from '../lib/graphDomains'

export interface GoalOption {
  id: string
  label: string
  domain: string
}

interface GoalPickerProps {
  concepts: GoalOption[]
  currentGoalId?: string | null
  theme?: 'dark' | 'light'
  onSelect: (id: string) => void
  onClose: () => void
}

const PAGE_SIZE = 80

/**
 * A searchable concept picker for the graph's goal control.
 *
 * It exists because "select a node, then look below the graph" was the only way
 * to set a goal, and nobody found it. Results are rendered in bounded pages so
 * opening the dialog over 4,000+ concepts stays instantaneous.
 */
export default function GoalPicker({
  concepts,
  currentGoalId,
  theme = 'dark',
  onSelect,
  onClose,
}: GoalPickerProps) {
  const [query, setQuery] = useState('')
  const [visibleCount, setVisibleCount] = useState(PAGE_SIZE)
  const [activeIndex, setActiveIndex] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)
  const listRef = useRef<HTMLUListElement>(null)

  useEffect(() => {
    inputRef.current?.focus()
  }, [])

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  const results = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return concepts
    return concepts.filter(
      concept =>
        concept.label.toLowerCase().includes(q) ||
        concept.id.toLowerCase().includes(q) ||
        concept.domain.toLowerCase().includes(q) ||
        domainLabel(concept.domain).toLowerCase().includes(q),
    )
  }, [concepts, query])

  const visibleResults = useMemo(
    () => results.slice(0, visibleCount),
    [results, visibleCount],
  )

  useEffect(() => {
    setVisibleCount(PAGE_SIZE)
    setActiveIndex(0)
  }, [query])

  useEffect(() => {
    if (activeIndex >= visibleResults.length) {
      setActiveIndex(Math.max(0, visibleResults.length - 1))
    }
  }, [activeIndex, visibleResults.length])

  function scrollActiveIntoView(index: number) {
    const item = listRef.current?.children[index] as HTMLElement | undefined
    if (item && typeof item.scrollIntoView === 'function') {
      item.scrollIntoView({ block: 'nearest' })
    }
  }

  function handleInputKeyDown(event: React.KeyboardEvent<HTMLInputElement>) {
    if (visibleResults.length === 0) return
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      const next = Math.min(visibleResults.length - 1, activeIndex + 1)
      setActiveIndex(next)
      scrollActiveIntoView(next)
    } else if (event.key === 'ArrowUp') {
      event.preventDefault()
      const next = Math.max(0, activeIndex - 1)
      setActiveIndex(next)
      scrollActiveIntoView(next)
    } else if (event.key === 'Enter') {
      const target = visibleResults[activeIndex]
      if (target) {
        event.preventDefault()
        onSelect(target.id)
      }
    }
  }

  const remaining = results.length - visibleResults.length

  return (
    <div
      role="presentation"
      onClick={onClose}
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/60 p-3 pt-3 sm:px-4 sm:pt-[12vh]"
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Choose a goal"
        onClick={event => event.stopPropagation()}
        className="flex max-h-[calc(100dvh-24px)] w-full max-w-lg flex-col border border-mathua-border bg-mathua-surface p-3.5 sm:p-4 font-mono"
      >
        <div className="flex items-start justify-between gap-4">
          <div className="min-w-0">
            <h2 className="text-sm text-mathua-primary">Choose a goal</h2>
            <p className="mt-1 text-[11px] text-mathua-secondary">
              Choose a goal to highlight its path. The map trims to its prerequisite path.
            </p>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="shrink-0 min-h-[36px] px-2 text-[10px] uppercase tracking-wider text-mathua-muted hover:text-mathua-primary cursor-pointer"
          >
            Close
          </button>
        </div>

        <input
          ref={inputRef}
          value={query}
          onChange={event => setQuery(event.target.value)}
          onKeyDown={handleInputKeyDown}
          placeholder="Search concepts…"
          aria-label="Search concepts for a goal"
          className="mt-3 sm:mt-4 w-full min-h-[44px] border-[0.5px] border-mathua-border-strong bg-mathua-surface-elevated px-3 text-base sm:text-[12px] text-mathua-primary outline-none focus:border-mathua-blue"
        />

        <div className="mt-2 flex items-center justify-between gap-2 text-[10px] uppercase tracking-wider text-mathua-muted">
          <span>
            {results.length === concepts.length
              ? `${concepts.length.toLocaleString()} concepts`
              : `${results.length.toLocaleString()} matching`}
          </span>
          <span className="hidden sm:inline">↑ ↓ navigate · Enter select · Esc close</span>
        </div>

        <div className="mt-2 flex-1 min-h-0 max-h-[min(60dvh,380px)] overflow-y-auto border-t-[0.5px] border-mathua-border">
          {visibleResults.length === 0 ? (
            <p className="px-1 py-4 text-xs sm:text-[11px] text-mathua-secondary">No matching concepts.</p>
          ) : (
            <>
              <ul ref={listRef} className="m-0 list-none p-0">
                {visibleResults.map((concept, idx) => {
                  const isActive = idx === activeIndex
                  const isCurrent = currentGoalId === concept.id
                  return (
                    <li key={concept.id} className="border-b-[0.5px] border-mathua-border last:border-b-0">
                      <button
                        type="button"
                        onClick={() => onSelect(concept.id)}
                        onMouseEnter={() => setActiveIndex(idx)}
                        className={`flex w-full items-center gap-2 px-2 py-2.5 min-h-[44px] sm:min-h-[38px] text-left text-xs sm:text-[11px] transition-colors cursor-pointer ${
                          isActive
                            ? 'bg-mathua-surface-elevated text-mathua-primary'
                            : 'text-mathua-secondary hover:bg-mathua-code'
                        }`}
                      >
                        <span
                          className="w-[3px] h-3.5 shrink-0"
                          style={{ background: domainColor(concept.domain, theme) }}
                          aria-hidden="true"
                        />
                        <span className="min-w-0 flex-1 truncate">{concept.label}</span>
                        <span
                          className={`shrink-0 text-[9px] uppercase tracking-wider max-w-[110px] sm:max-w-none truncate ${
                            isCurrent ? 'text-mathua-blue' : 'text-mathua-muted'
                          }`}
                        >
                          {isCurrent ? 'Current goal' : domainLabel(concept.domain)}
                        </span>
                      </button>
                    </li>
                  )
                })}
              </ul>
              {remaining > 0 && (
                <div className="flex flex-wrap items-center justify-between gap-2 border-t-[0.5px] border-mathua-border px-2 py-2.5 text-[10px] text-mathua-muted">
                  <span>
                    Showing {visibleResults.length.toLocaleString()} of {results.length.toLocaleString()} — type to narrow
                  </span>
                  <button
                    type="button"
                    onClick={() => setVisibleCount(c => c + PAGE_SIZE)}
                    className="shrink-0 min-h-[36px] border-[0.5px] border-mathua-border px-2.5 py-1 uppercase tracking-wider text-mathua-blue hover:border-mathua-blue cursor-pointer"
                  >
                    Show {Math.min(PAGE_SIZE, remaining)} more
                  </button>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  )
}
