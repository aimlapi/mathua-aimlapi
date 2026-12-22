'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import { ChevronDown, Close, Search } from './icons'
import { domainColor, domainLabel } from '../lib/graphDomains'
import type { GraphStatus } from '../lib/graphStatus'

export interface GraphDomainStat {
  id: string
  total: number
  learned: number
  due: number
  inProgress: number
  pct: number
}

export interface GraphSearchConcept {
  id: string
  label: string
  domain: string
}

interface GraphToolbarProps {
  domains: GraphDomainStat[]
  concepts: GraphSearchConcept[]
  conceptStatuses: Record<string, GraphStatus>
  activeDomain: string | null
  goalId: string | null
  goalLabel: string | null
  hasProgress: boolean
  theme: 'dark' | 'light'
  onSelectDomain: (domain: string | null) => void
  onSelectConcept: (concept: GraphSearchConcept) => void
  onOpenGoalPicker: () => void
}

const STATUS_DOT: Record<GraphStatus, string> = {
  mastered: '#10b981',
  decaying: '#b45309',
  practicing: '#60a5fa',
  learning: '#f59e0b',
  placed: '#38bdf8',
  unseen: '#71717a',
  locked: '#52525b',
}

type SearchHit =
  | { kind: 'domain'; domain: GraphDomainStat }
  | { kind: 'concept'; concept: GraphSearchConcept }

export default function GraphToolbar({
  domains,
  concepts,
  conceptStatuses,
  activeDomain,
  goalId,
  goalLabel,
  hasProgress,
  theme,
  onSelectDomain,
  onSelectConcept,
  onOpenGoalPicker,
}: GraphToolbarProps) {
  const [query, setQuery] = useState('')
  const [searchOpen, setSearchOpen] = useState(false)
  const [activeHit, setActiveHit] = useState(0)
  const [switcherOpen, setSwitcherOpen] = useState(false)
  const [domainFilterText, setDomainFilterText] = useState('')

  const searchRef = useRef<HTMLDivElement>(null)
  const searchInputRef = useRef<HTMLInputElement>(null)
  const switcherRef = useRef<HTMLDivElement>(null)
  const switcherInputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    function handleOutside(e: PointerEvent) {
      const target = e.target as globalThis.Node
      if (searchRef.current && !searchRef.current.contains(target)) setSearchOpen(false)
      if (switcherRef.current && !switcherRef.current.contains(target)) setSwitcherOpen(false)
    }
    document.addEventListener('pointerdown', handleOutside, true)
    return () => document.removeEventListener('pointerdown', handleOutside, true)
  }, [])

  useEffect(() => {
    if (switcherOpen) {
      setDomainFilterText('')
      requestAnimationFrame(() => switcherInputRef.current?.focus())
    }
  }, [switcherOpen])

  const searchHits = useMemo<SearchHit[]>(() => {
    const q = query.trim().toLowerCase()
    if (!q) return []

    const domainPrefix: GraphDomainStat[] = []
    const domainSub: GraphDomainStat[] = []
    for (const d of domains) {
      const lbl = domainLabel(d.id).toLowerCase()
      const raw = d.id.toLowerCase()
      if (lbl.startsWith(q) || raw.startsWith(q)) domainPrefix.push(d)
      else if (lbl.includes(q) || raw.includes(q)) domainSub.push(d)
    }
    const matchedDomains = [...domainPrefix, ...domainSub].slice(0, 5)

    const conceptPrefix: GraphSearchConcept[] = []
    const conceptSub: GraphSearchConcept[] = []
    for (const c of concepts) {
      const lbl = c.label.toLowerCase()
      if (lbl.startsWith(q)) {
        conceptPrefix.push(c)
        if (conceptPrefix.length >= 8) break
      } else if (
        conceptSub.length < 8 &&
        (lbl.includes(q) ||
          c.id.toLowerCase().includes(q) ||
          domainLabel(c.domain).toLowerCase().includes(q))
      ) {
        conceptSub.push(c)
      }
    }
    const matchedConcepts = [...conceptPrefix, ...conceptSub].slice(0, 8)

    return [
      ...matchedDomains.map(domain => ({ kind: 'domain' as const, domain })),
      ...matchedConcepts.map(concept => ({ kind: 'concept' as const, concept })),
    ]
  }, [query, domains, concepts])

  useEffect(() => {
    setActiveHit(0)
  }, [query])

  const filteredDomains = useMemo(() => {
    const q = domainFilterText.trim().toLowerCase()
    if (!q) return domains
    return domains.filter(
      d =>
        domainLabel(d.id).toLowerCase().includes(q) ||
        d.id.toLowerCase().includes(q),
    )
  }, [domainFilterText, domains])

  function chooseHit(hit: SearchHit) {
    if (hit.kind === 'domain') {
      onSelectDomain(hit.domain.id)
    } else {
      onSelectConcept(hit.concept)
    }
    setQuery('')
    setSearchOpen(false)
    searchInputRef.current?.blur()
  }

  function handleSearchKeyDown(e: React.KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Escape') {
      setSearchOpen(false)
      return
    }
    if (searchHits.length === 0) return
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setActiveHit(i => Math.min(searchHits.length - 1, i + 1))
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setActiveHit(i => Math.max(0, i - 1))
    } else if (e.key === 'Enter') {
      e.preventDefault()
      const hit = searchHits[activeHit] ?? searchHits[0]
      if (hit) chooseHit(hit)
    }
  }

  const domainHitCount = searchHits.filter(h => h.kind === 'domain').length

  return (
    <div className="mb-2.5 flex flex-col gap-2 sm:flex-row sm:items-center min-w-0 font-mono">
      {/* Unified search across concepts and domains */}
      <div ref={searchRef} className="relative flex-1 min-w-0">
        <div className="relative flex items-center">
          <span
            className="pointer-events-none absolute left-3 text-mathua-muted inline-flex items-center"
            aria-hidden="true"
          >
            <Search size={14} isAnimated={false} />
          </span>
          <input
            ref={searchInputRef}
            value={query}
            onChange={e => {
              setQuery(e.target.value)
              setSearchOpen(true)
            }}
            onFocus={() => setSearchOpen(true)}
            onKeyDown={handleSearchKeyDown}
            aria-label="Search concepts or domains"
            placeholder="Search concepts…"
            className="w-full min-h-[44px] sm:min-h-[40px] border border-mathua-border bg-mathua-surface pl-9 pr-10 text-base sm:text-xs text-mathua-primary placeholder:text-mathua-muted outline-none focus:border-mathua-blue transition-colors"
          />
          {query && (
            <button
              type="button"
              onClick={() => {
                setQuery('')
                setSearchOpen(false)
              }}
              aria-label="Clear search"
              className="absolute right-0.5 inline-flex h-10 w-10 items-center justify-center text-mathua-muted hover:text-mathua-primary cursor-pointer"
            >
              <Close size={14} isAnimated={false} />
            </button>
          )}
        </div>

        {searchOpen && query.trim().length > 0 && (
          <div
            role="listbox"
            aria-label="Concept and domain search results"
            className="absolute left-0 right-0 top-full mt-1 z-40 border border-mathua-border-strong bg-mathua-surface-elevated max-h-[min(50dvh,360px)] overflow-y-auto"
          >
            {searchHits.length === 0 ? (
              <div className="px-3 py-3 text-xs text-mathua-muted">
                No matching domains or concepts.
              </div>
            ) : (
              <>
                {domainHitCount > 0 && (
                  <div className="px-3 pt-2 pb-1 text-[9px] uppercase tracking-[0.1em] text-mathua-muted">
                    Domains
                  </div>
                )}
                {searchHits.map((hit, idx) => {
                  const isActive = idx === activeHit
                  const showConceptHeader = idx === domainHitCount && hit.kind === 'concept'
                  if (hit.kind === 'domain') {
                    const d = hit.domain
                    return (
                      <button
                        key={`d:${d.id}`}
                        type="button"
                        role="option"
                        aria-selected={isActive}
                        onMouseEnter={() => setActiveHit(idx)}
                        onClick={() => chooseHit(hit)}
                        className={`flex w-full items-center gap-2.5 px-3 py-2.5 min-h-[44px] sm:min-h-[36px] sm:py-2 text-left text-xs border-b-[0.5px] border-mathua-border cursor-pointer transition-colors ${
                          isActive
                            ? 'bg-mathua-surface text-mathua-primary'
                            : 'text-mathua-secondary hover:bg-mathua-code'
                        }`}
                      >
                        <span
                          className="w-[3px] h-4 shrink-0"
                          style={{ background: domainColor(d.id, theme) }}
                          aria-hidden="true"
                        />
                        <span className="flex-1 truncate text-mathua-primary">
                          {domainLabel(d.id)}
                        </span>
                        <span className="shrink-0 text-[10px] text-mathua-muted">
                          {hasProgress ? `${d.learned}/${d.total}` : `${d.total} concepts`}
                        </span>
                      </button>
                    )
                  }
                  const c = hit.concept
                  const st = conceptStatuses[c.id] ?? 'unseen'
                  return (
                    <div key={`c:${c.id}`}>
                      {showConceptHeader && (
                        <div className="px-3 pt-2 pb-1 text-[9px] uppercase tracking-[0.1em] text-mathua-muted">
                          Concepts
                        </div>
                      )}
                      <button
                        type="button"
                        role="option"
                        aria-selected={isActive}
                        onMouseEnter={() => setActiveHit(idx)}
                        onClick={() => chooseHit(hit)}
                        className={`flex w-full items-center gap-2 px-3 py-2.5 min-h-[44px] sm:min-h-[36px] sm:py-2 text-left text-xs border-b-[0.5px] border-mathua-border last:border-b-0 cursor-pointer transition-colors ${
                          isActive
                            ? 'bg-mathua-surface text-mathua-primary'
                            : 'text-mathua-secondary hover:bg-mathua-code'
                        }`}
                      >
                        <span
                          className="w-[3px] h-3.5 shrink-0"
                          style={{ background: domainColor(c.domain, theme) }}
                          aria-hidden="true"
                        />
                        <span
                          style={{
                            width: 7,
                            height: 7,
                            borderRadius: '50%',
                            flexShrink: 0,
                            background: STATUS_DOT[st],
                          }}
                          aria-hidden="true"
                        />
                        <span className="flex-1 truncate text-mathua-primary">{c.label}</span>
                        <span className="shrink-0 text-[9px] uppercase tracking-wider text-mathua-muted max-w-[110px] sm:max-w-[140px] truncate">
                          {domainLabel(c.domain)}
                        </span>
                      </button>
                    </div>
                  )
                })}
              </>
            )}
          </div>
        )}
      </div>

      {/* Mobile: Domain switcher + Goal button share one compact 44px row */}
      <div className="grid grid-cols-[1fr_auto] gap-2 sm:flex sm:items-center sm:shrink-0 min-w-0">
        {/* Domain Switcher */}
        <div ref={switcherRef} className="relative min-w-0 sm:shrink-0">
          <button
            type="button"
            onClick={() => setSwitcherOpen(o => !o)}
            aria-expanded={switcherOpen}
            aria-haspopup="dialog"
            className={`flex w-full sm:w-[220px] min-h-[44px] sm:min-h-[40px] items-center justify-between gap-2 border px-3 text-left text-[11px] uppercase tracking-wider transition-colors cursor-pointer ${
              activeDomain
                ? 'border-mathua-blue bg-mathua-surface text-mathua-primary'
                : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-secondary hover:text-mathua-primary'
            }`}
          >
            <span className="flex items-center gap-2 min-w-0">
              {activeDomain && (
                <span
                  className="w-2 h-2 shrink-0"
                  style={{ background: domainColor(activeDomain, theme) }}
                  aria-hidden="true"
                />
              )}
              <span className="truncate">
                {activeDomain ? domainLabel(activeDomain) : 'All'}
              </span>
            </span>
            <ChevronDown size={14} isAnimated={false} className="shrink-0 text-mathua-muted" />
          </button>

          {switcherOpen && (
            <>
              <div
                aria-hidden="true"
                onClick={() => setSwitcherOpen(false)}
                className="fixed inset-0 z-40 bg-black/35 sm:hidden"
              />
              <div
                role="dialog"
                aria-label="Choose a domain"
                className="fixed inset-x-3 bottom-[calc(76px+env(safe-area-inset-bottom))] max-h-[54dvh] z-50 sm:absolute sm:inset-auto sm:right-0 sm:top-full sm:mt-1 sm:z-30 sm:w-[300px] sm:max-h-[min(65dvh,440px)] border border-mathua-border-strong bg-mathua-surface-elevated flex flex-col"
              >
                <div className="flex items-center justify-between gap-2 px-3 pt-3 pb-1.5 sm:hidden border-b-[0.5px] border-mathua-border">
                  <span className="text-xs uppercase tracking-wider text-mathua-primary">
                    Choose a domain
                  </span>
                  <button
                    type="button"
                    onClick={() => setSwitcherOpen(false)}
                    aria-label="Close domain picker"
                    className="inline-flex min-h-[36px] items-center px-2 text-[10px] uppercase tracking-wider text-mathua-muted hover:text-mathua-primary cursor-pointer"
                  >
                    Close
                  </button>
                </div>
                <div className="p-2 border-b-[0.5px] border-mathua-border">
                  <input
                    ref={switcherInputRef}
                    value={domainFilterText}
                    onChange={e => setDomainFilterText(e.target.value)}
                    onKeyDown={e => {
                      if (e.key === 'Escape') setSwitcherOpen(false)
                    }}
                    placeholder="Filter domains…"
                    aria-label="Filter domains"
                    className="w-full min-h-[44px] sm:min-h-0 sm:h-9 border-[0.5px] border-mathua-border bg-mathua-surface px-2.5 text-base sm:text-[11px] text-mathua-primary outline-none focus:border-mathua-blue"
                  />
                </div>

                <div className="overflow-y-auto flex-1">
                  <button
                    type="button"
                    onClick={() => {
                      onSelectDomain(null)
                      setSwitcherOpen(false)
                    }}
                    className={`flex w-full items-center justify-between gap-2 px-3 py-2.5 min-h-[44px] sm:min-h-[36px] sm:py-2 text-left text-xs sm:text-[11px] border-b-[0.5px] border-mathua-border cursor-pointer transition-colors ${
                      activeDomain === null
                        ? 'bg-mathua-blue-faint text-mathua-blue'
                        : 'text-mathua-secondary hover:bg-mathua-code hover:text-mathua-primary'
                    }`}
                  >
                    <span>All</span>
                    <span className="text-[10px] text-mathua-muted">{concepts.length.toLocaleString()}</span>
                  </button>

                  {filteredDomains.length === 0 ? (
                    <div className="px-3 py-4 text-xs sm:text-[11px] text-mathua-muted">No matching domains.</div>
                  ) : (
                    filteredDomains.map(d => {
                      const isCurrent = activeDomain === d.id
                      return (
                        <button
                          key={d.id}
                          type="button"
                          onClick={() => {
                            onSelectDomain(d.id)
                            setSwitcherOpen(false)
                          }}
                          className={`flex w-full items-center gap-2 px-3 py-2.5 min-h-[44px] sm:min-h-[36px] sm:py-2 text-left text-xs sm:text-[11px] border-b-[0.5px] border-mathua-border last:border-b-0 cursor-pointer transition-colors ${
                            isCurrent
                              ? 'bg-mathua-blue-faint text-mathua-primary'
                              : 'text-mathua-secondary hover:bg-mathua-code hover:text-mathua-primary'
                          }`}
                        >
                          <span
                            className="w-[3px] h-3.5 shrink-0"
                            style={{ background: domainColor(d.id, theme) }}
                            aria-hidden="true"
                          />
                          <span className="flex-1 truncate">{domainLabel(d.id)}</span>
                          <span className="shrink-0 text-[10px] text-mathua-muted">
                            {hasProgress ? `${d.learned}/${d.total}` : d.total}
                          </span>
                        </button>
                      )
                    })
                  )}
                </div>
              </div>
            </>
          )}
        </div>

        {/* Goal button */}
        <button
          type="button"
          onClick={onOpenGoalPicker}
          title={goalLabel ? `Current goal: ${goalLabel}` : 'Pick any concept to trace its prerequisite path'}
          className="shrink-0 min-h-[44px] sm:min-h-[40px] border border-mathua-blue px-3.5 sm:px-4 text-[10px] uppercase tracking-wider text-mathua-blue hover:bg-mathua-blue hover:text-white transition-colors cursor-pointer whitespace-nowrap"
        >
          {goalId ? 'Change goal' : 'Set a goal'}
        </button>
      </div>
    </div>
  )
}
