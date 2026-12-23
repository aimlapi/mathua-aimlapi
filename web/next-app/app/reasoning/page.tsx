'use client'

import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import Loading from '../../components/Loading'
import { proofInitialOrder, proofAnswerForOrder } from '../../components/proof/ProofInput'
import SocraticCoach from '../../components/socratic/SocraticCoach'
import SocraticStudio, { type SocraticConceptSuggestion } from '../../components/socratic/SocraticStudio'
import ReasoningShell from '../../components/reasoning/ReasoningShell'
import ExerciseBrowser from '../../components/reasoning/ExerciseBrowser'
import ExerciseStage from '../../components/reasoning/ExerciseStage'
import ReasoningProgressView from '../../components/reasoning/ReasoningProgressView'
import type {
  ExerciseProgressStatus,
  ReasoningStatusFilter,
  ReasoningWorkspaceTab,
} from '../../components/reasoning/types'
import {
  checkFormalProof,
  getErrorMessage,
  listReasoningAttempts,
  listReasoningExercises,
  submitReasoningAttempt,
  type CreateSocraticSessionRequest,
  type FormalCheckRes,
  type ProofSubmission,
  type ReasoningAttemptRes,
  type ReasoningExercise,
  type ReasoningKind,
  type ReasoningRollup,
  type ReasoningSummaryRes,
} from '../../lib/api'
import { useAuthState } from '../../hooks/useAuthState'
import { reasoningProofItem } from '../../lib/reasoning'
import { DOMAIN_LABELS } from '../../lib/graphDomains'

// The Reasoning Lab.
//
// This surface is deliberately not a study session. An answer writes only a
// reasoning_attempts row: no XP, no mastery, no streak, no review schedule.
// The server never sends the answer key or the explanation of an unattempted
// exercise, so the browser cannot render or store them.

const FORMAL_DRAFT_PREFIX = 'mathua_formal_draft:'

function readFormalDraft(exerciseID: string): string | null {
  try {
    return localStorage.getItem(FORMAL_DRAFT_PREFIX + exerciseID)
  } catch {
    return null
  }
}

function writeFormalDraft(exerciseID: string, value: string): void {
  try {
    localStorage.setItem(FORMAL_DRAFT_PREFIX + exerciseID, value)
  } catch {
    /* ignore */
  }
}

function clearFormalDraft(exerciseID: string): void {
  try {
    localStorage.removeItem(FORMAL_DRAFT_PREFIX + exerciseID)
  } catch {
    /* ignore */
  }
}

function readParams(): URLSearchParams {
  if (typeof window === 'undefined') return new URLSearchParams()
  return new URLSearchParams(window.location.search)
}

function sortFormalByTrack(list: ReasoningExercise[]): ReasoningExercise[] {
  return list.slice().sort((a, b) => {
    const oa = a.formal?.track_order ?? 999
    const ob = b.formal?.track_order ?? 999
    if (oa !== ob) return oa - ob
    return a.id.localeCompare(b.id)
  })
}

export default function ReasoningPage() {
  const { loggedIn } = useAuthState()
  const [hydrated, setHydrated] = useState(false)
  const effectiveLoggedIn = hydrated && loggedIn
  const [exercises, setExercises] = useState<ReasoningExercise[]>([])
  const [recommendedIDs, setRecommendedIDs] = useState<string[]>([])
  const [domainCounts, setDomainCounts] = useState<Record<string, number>>({})
  const [lockedTotal, setLockedTotal] = useState(0)
  const [isSampler, setIsSampler] = useState(false)
  const [history, setHistory] = useState<ReasoningAttemptRes[]>([])
  const [summary, setSummary] = useState<ReasoningSummaryRes[]>([])
  const [rollup, setRollup] = useState<Record<string, ReasoningRollup>>({})
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [historyError, setHistoryError] = useState('')

  const [workspaceTab, setWorkspaceTab] = useState<ReasoningWorkspaceTab>('practice')
  const [tutorLaunch, setTutorLaunch] = useState<CreateSocraticSessionRequest | null>(null)
  const [browserCollapsed, setBrowserCollapsed] = useState(false)
  const [mobileBrowserOpen, setMobileBrowserOpen] = useState(false)

  const [searchQuery, setSearchQuery] = useState('')
  const [status, setStatus] = useState<ReasoningStatusFilter>('recommended')
  const [domain, setDomain] = useState('all')
  const [filter, setFilter] = useState<'all' | ReasoningKind>('all')
  const [conceptFilter, setConceptFilter] = useState('')
  const [conceptLabel, setConceptLabel] = useState('')

  const [selectedID, setSelectedID] = useState('')
  const [order, setOrder] = useState<string[]>([])
  const [result, setResult] = useState<ReasoningAttemptRes | null>(null)
  const [lastSubmission, setLastSubmission] = useState<ProofSubmission | undefined>(undefined)
  const [socraticMode, setSocraticMode] = useState(true)
  const [socraticOpen, setSocraticOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [submitError, setSubmitError] = useState('')
  const [formalCheckBusy, setFormalCheckBusy] = useState(false)
  const [formalCheckResult, setFormalCheckResult] = useState<FormalCheckRes | null>(null)
  const [manualChallenge, setManualChallenge] = useState(false)
  const [draftSaved, setDraftSaved] = useState(false)
  const [quickStartDismissed, setQuickStartDismissed] = useState(false)
  const [focusDetail, setFocusDetail] = useState(false)

  const headingRef = useRef<HTMLHeadingElement | null>(null)
  const detailRef = useRef<HTMLElement | null>(null)
  const resultRef = useRef<HTMLDivElement | null>(null)
  const pendingAttemptKey = useRef('')
  const deepLinkApplied = useRef(false)
  const formalRequestSeq = useRef(0)
  const formalAbortRef = useRef<AbortController | null>(null)
  const formalManualBusyRef = useRef(false)

  useEffect(() => {
    setHydrated(true)
    try {
      if (localStorage.getItem('mathua_reasoning_socratic_mode') === '0') {
        setSocraticMode(false)
      }
      if (localStorage.getItem('mathua_reasoning_browser') === 'collapsed') {
        setBrowserCollapsed(true)
      }
      if (localStorage.getItem('mathua_formal_quickstart_dismissed') === '1') {
        setQuickStartDismissed(true)
      }
    } catch {
      /* ignore */
    }
  }, [])

  useEffect(() => {
    if (!hydrated) return
    if (!loggedIn) {
      setLoading(false)
      return
    }
    let live = true
    setLoading(true)
    setLoadError('')
    setHistoryError('')
    listReasoningExercises({ mode: 'recommended' })
      .then((res) => {
        if (!live) return
        setExercises(res.exercises)
        setSelectedID((current) => current || res.exercises[0]?.id || '')
        setDomainCounts(res.domain_counts)
        setIsSampler(Boolean(res.is_sampler))
        setLockedTotal(res.locked_total ?? 0)
        setRecommendedIDs(res.recommended_ids ?? res.exercises.map((e) => e.id))
      })
      .catch((err) => {
        if (!live) return
        setLoadError(getErrorMessage(err))
      })
      .finally(() => {
        if (live) setLoading(false)
      })
    listReasoningAttempts()
      .then((next) => {
        if (!live) return
        setHistory(next.attempts)
        setSummary(next.summary)
        setRollup(next.by_exercise)
      })
      .catch((err) => {
        if (live) setHistoryError(getErrorMessage(err))
      })
    return () => {
      live = false
    }
  }, [hydrated, loggedIn])

  // Deep links: ?exercise= preselects, ?concept= filters, ?domain= filters and
  // ?mode=recommended opens the queue tab. They are read on the first load with
  // exercises available, because the concept label lives on the exercise.
  useEffect(() => {
    if (deepLinkApplied.current || exercises.length === 0) return
    deepLinkApplied.current = true
    const params = readParams()
    const exerciseID = params.get('exercise') ?? ''
    const conceptID = params.get('concept') ?? ''
    const domainParam = params.get('domain') ?? ''
    const kindParam = params.get('kind') ?? ''
    const tabParam = params.get('tab') ?? ''
    const mapParam = params.get('map') ?? ''
    const topicParam = params.get('topic') ?? ''
    const openFormal = tabParam === 'formal' || kindParam === 'formal_proof'
    if (tabParam === 'tutor') {
      setWorkspaceTab('tutor')
      if (mapParam) {
        setTutorLaunch({
          surface: 'course_topic',
          map_id: mapParam,
          topic_id: topicParam || undefined,
          concept_id: conceptID || undefined,
        })
      } else if (exerciseID) {
        setTutorLaunch({ surface: 'reasoning', exercise_id: exerciseID })
      } else if (conceptID) {
        setTutorLaunch({ surface: 'concept', concept_id: conceptID })
      }
    } else if (tabParam === 'progress') {
      setWorkspaceTab('progress')
    } else if (openFormal) {
      setWorkspaceTab('formal')
      setFilter('formal_proof')
    }
    if (params.get('mode') === 'recommended') setStatus('recommended')
    if (domainParam) setDomain(domainParam)
    if (conceptID) {
      const match = exercises.find((e) => e.concept_id === conceptID)
      setConceptFilter(conceptID)
      setConceptLabel(match?.concept_label ?? conceptID)
    }
    if (exerciseID && exercises.some((e) => e.id === exerciseID)) {
      setSelectedID(exerciseID)
      const picked = exercises.find((e) => e.id === exerciseID)
      if (picked?.kind === 'formal_proof' && !tabParam) {
        setWorkspaceTab('formal')
        setFilter('formal_proof')
      } else if (picked && !domainParam) {
        setDomain(picked.domain)
      }
      setConceptFilter('')
      setConceptLabel('')
    } else if (!exerciseID) {
      if (openFormal) {
        const formalOrdered = sortFormalByTrack(
          exercises.filter(
            (e) =>
              e.kind === 'formal_proof' &&
              (!domainParam || e.domain === domainParam) &&
              (!conceptID || e.concept_id === conceptID),
          ),
        )
        setSelectedID(formalOrdered[0]?.id ?? exercises[0]?.id ?? '')
      } else {
        const first = conceptID ? exercises.find((e) => e.concept_id === conceptID) : exercises[0]
        setSelectedID(first?.id ?? '')
      }
    }
  }, [exercises])

  const selected = useMemo(
    () => exercises.find((e) => e.id === selectedID) ?? null,
    [exercises, selectedID],
  )
  const pairedExercise = useMemo(() => {
    if (!selected?.paired_exercise_id) return null
    return exercises.find((e) => e.id === selected.paired_exercise_id) ?? null
  }, [exercises, selected])
  const proof = useMemo(() => (selected ? reasoningProofItem(selected) : null), [selected])

  useEffect(() => {
    formalRequestSeq.current += 1
    formalAbortRef.current?.abort()
    formalAbortRef.current = null
    setResult(null)
    setSubmitError('')
    setFormalCheckResult(null)
    setManualChallenge(false)
    const initial = proofInitialOrder(selected ? reasoningProofItem(selected) : null)
    if (selected?.kind === 'formal_proof') {
      const saved = readFormalDraft(selected.id)
      if (saved !== null && saved !== (selected.formal?.starter_body ?? '')) {
        setOrder([saved])
        setDraftSaved(true)
      } else {
        setOrder(initial)
        setDraftSaved(false)
      }
    } else {
      setOrder(initial)
      setDraftSaved(false)
    }
    pendingAttemptKey.current = ''
  }, [selectedID, selected])

  useEffect(() => {
    if (!focusDetail) return
    headingRef.current?.focus()
    detailRef.current?.scrollIntoView?.({ block: 'start', behavior: 'smooth' })
    setFocusDetail(false)
  }, [selectedID, focusDetail])

  useEffect(() => {
    if (!result) return
    resultRef.current?.focus()
  }, [result])

  useEffect(() => {
    return () => {
      formalAbortRef.current?.abort()
    }
  }, [])

  const recommendedRank = useMemo(() => {
    const rank = new Map<string, number>()
    recommendedIDs.forEach((id, index) => rank.set(id, index))
    return rank
  }, [recommendedIDs])

  const statusOf = useCallback(
    (exerciseID: string): ExerciseProgressStatus => {
      const row = rollup[exerciseID]
      if (!row || row.attempts === 0) return 'new'
      if (row.last_score < 100) return 'retry'
      if (row.needs_review) return 'due'
      return 'solved'
    },
    [rollup],
  )

  const visible = useMemo(() => {
    let list = exercises.slice()
    if (domain !== 'all') list = list.filter((e) => e.domain === domain)
    if (filter !== 'all') list = list.filter((e) => e.kind === filter)
    if (conceptFilter) list = list.filter((e) => e.concept_id === conceptFilter)
    if (status === 'review') list = list.filter((e) => rollup[e.id]?.needs_review)
    if (status === 'unsolved') list = list.filter((e) => statusOf(e.id) !== 'solved')
    if (status === 'solved') list = list.filter((e) => statusOf(e.id) === 'solved')
    const query = searchQuery.trim().toLowerCase()
    if (query) {
      list = list.filter((e) => {
        const domainText = (DOMAIN_LABELS[e.domain] ?? e.domain).toLowerCase()
        return (
          e.title.toLowerCase().includes(query) ||
          e.concept_label.toLowerCase().includes(query) ||
          (e.kp_label ?? '').toLowerCase().includes(query) ||
          domainText.includes(query)
        )
      })
    }
    if (filter === 'formal_proof') {
      list = sortFormalByTrack(list)
    } else if (status === 'recommended' && recommendedRank.size > 0) {
      list.sort((a, b) => {
        const ra = recommendedRank.get(a.id) ?? Number.MAX_SAFE_INTEGER
        const rb = recommendedRank.get(b.id) ?? Number.MAX_SAFE_INTEGER
        return ra - rb
      })
    }
    return list
  }, [exercises, domain, filter, conceptFilter, status, searchQuery, rollup, recommendedRank, statusOf])

  const formalExercises = useMemo(
    () => sortFormalByTrack(exercises.filter((e) => e.kind === 'formal_proof')),
    [exercises],
  )

  const formalSolvedCount = useMemo(
    () => formalExercises.filter((e) => rollup[e.id]?.solved).length,
    [formalExercises, rollup],
  )

  const formalAttemptCount = useMemo(
    () => formalExercises.reduce((sum, e) => sum + (rollup[e.id]?.attempts ?? 0), 0),
    [formalExercises, rollup],
  )

  function dismissQuickStart() {
    setQuickStartDismissed(true)
    try {
      localStorage.setItem('mathua_formal_quickstart_dismissed', '1')
    } catch {
      /* ignore */
    }
  }

  const reviewCount = useMemo(
    () => Object.values(rollup).filter((row) => row.needs_review).length,
    [rollup],
  )

  const solvedCount = useMemo(
    () => exercises.filter((e) => rollup[e.id]?.solved).length,
    [exercises, rollup],
  )

  const tutorConcepts = useMemo<SocraticConceptSuggestion[]>(() => {
    const seen = new Set<string>()
    const out: SocraticConceptSuggestion[] = []
    for (const ex of exercises) {
      if (!ex.concept_id || seen.has(ex.concept_id)) continue
      seen.add(ex.concept_id)
      out.push({
        id: ex.concept_id,
        label: ex.concept_label || ex.concept_id,
        domain: DOMAIN_LABELS[ex.domain] ?? ex.domain,
      })
    }
    return out
  }, [exercises])

  function launchTutorForExercise(exercise: ReasoningExercise) {
    setTutorLaunch({
      surface: 'reasoning',
      exercise_id: exercise.id,
      concept_id: exercise.concept_id,
    })
    setWorkspaceTab('tutor')
  }

  function toggleBrowserCollapsed() {
    setBrowserCollapsed((current) => {
      const next = !current
      try {
        localStorage.setItem('mathua_reasoning_browser', next ? 'collapsed' : 'expanded')
      } catch {
        /* ignore */
      }
      return next
    })
  }

  function toggleSocraticMode() {
    setSocraticMode((current) => {
      const next = !current
      try {
        localStorage.setItem('mathua_reasoning_socratic_mode', next ? '1' : '0')
      } catch {
        /* ignore */
      }
      return next
    })
  }

  function handleSelectTab(tab: ReasoningWorkspaceTab) {
    setWorkspaceTab(tab)
    if (tab === 'formal') {
      setFilter('formal_proof')
      setDomain('all')
      setConceptFilter('')
      setConceptLabel('')
      setSearchQuery('')
      setStatus('recommended')
      if (selected?.kind !== 'formal_proof' && formalExercises.length > 0) {
        const firstUnsolved =
          formalExercises.find((e) => statusOf(e.id) !== 'solved') ?? formalExercises[0]
        if (firstUnsolved) {
          setSelectedID(firstUnsolved.id)
          setSocraticOpen(false)
          setLastSubmission(undefined)
        }
      }
    } else if (tab === 'practice') {
      if (filter === 'formal_proof') {
        setFilter('all')
      }
    }
  }

  function handleKindChange(nextKind: 'all' | ReasoningKind) {
    setFilter(nextKind)
    if (nextKind === 'formal_proof') {
      setWorkspaceTab('formal')
    } else if (workspaceTab === 'formal') {
      setWorkspaceTab('practice')
    }
    const candidates = exercises.filter(
      (e) =>
        (nextKind === 'all' || e.kind === nextKind) &&
        (domain === 'all' || e.domain === domain) &&
        (!conceptFilter || e.concept_id === conceptFilter),
    )
    if (candidates.length > 0 && !candidates.some((e) => e.id === selectedID)) {
      const ordered = nextKind === 'formal_proof' ? sortFormalByTrack(candidates) : candidates
      const pick = ordered.find((e) => statusOf(e.id) !== 'solved') ?? ordered[0]
      if (pick) {
        setSelectedID(pick.id)
        setSocraticOpen(false)
        setLastSubmission(undefined)
      }
    }
  }

  function handleDomainChange(nextDomain: string) {
    setDomain(nextDomain)
    const candidates = exercises.filter(
      (e) =>
        (nextDomain === 'all' || e.domain === nextDomain) &&
        (filter === 'all' || e.kind === filter) &&
        (!conceptFilter || e.concept_id === conceptFilter),
    )
    if (candidates.length > 0 && !candidates.some((e) => e.id === selectedID)) {
      const ordered = filter === 'formal_proof' ? sortFormalByTrack(candidates) : candidates
      if (ordered[0]) {
        setSelectedID(ordered[0].id)
        setSocraticOpen(false)
        setLastSubmission(undefined)
      }
    }
  }

  function selectExercise(id: string) {
    setMobileBrowserOpen(false)
    const target = exercises.find((e) => e.id === id)
    if (target?.kind === 'formal_proof' && (workspaceTab === 'formal' || filter === 'formal_proof')) {
      setWorkspaceTab('formal')
    } else {
      setWorkspaceTab('practice')
    }
    if (id === selectedID) return
    setSelectedID(id)
    setSocraticOpen(false)
    setLastSubmission(undefined)
    setFocusDetail(true)
  }

  function changeOrder(next: string[]) {
    pendingAttemptKey.current = ''
    setResult(null)
    setSubmitError('')
    setOrder(next)
    if (selected?.kind === 'formal_proof') {
      const body = next[0] ?? ''
      const starter = selected.formal?.starter_body ?? ''
      if (body.trim().length > 0 && body !== starter) {
        writeFormalDraft(selected.id, body)
        setDraftSaved(true)
      } else {
        clearFormalDraft(selected.id)
        setDraftSaved(false)
      }
    }
  }

  async function handleCheckFormal(
    body: string,
    cursorLine?: number,
    cursorColumn?: number,
    options?: { live?: boolean },
  ) {
    const live = options?.live === true
    if (!selected || selected.kind !== 'formal_proof') return
    if (!live && formalManualBusyRef.current) return
    const targetID = selected.id
    const seq = formalRequestSeq.current + 1
    formalRequestSeq.current = seq
    formalAbortRef.current?.abort()
    const controller = new AbortController()
    formalAbortRef.current = controller
    if (!live) {
      formalManualBusyRef.current = true
      setFormalCheckBusy(true)
      setSubmitError('')
    }
    try {
      const res = await checkFormalProof(
        targetID,
        body,
        manualChallenge,
        cursorLine,
        cursorColumn,
        controller.signal,
      )
      if (seq !== formalRequestSeq.current || controller.signal.aborted) return
      setFormalCheckResult(res)
    } catch (err) {
      if (seq !== formalRequestSeq.current || controller.signal.aborted) return
      if (err instanceof DOMException && err.name === 'AbortError') return
      setFormalCheckResult({
        exercise_id: targetID,
        verified: false,
        unavailable: true,
        feedback: getErrorMessage(err),
      })
    } finally {
      if (!live) {
        formalManualBusyRef.current = false
        setFormalCheckBusy(false)
      }
      if (formalAbortRef.current === controller) {
        formalAbortRef.current = null
      }
    }
  }

  function attemptKey(): string {
    if (pendingAttemptKey.current) return pendingAttemptKey.current
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
      pendingAttemptKey.current = crypto.randomUUID()
    } else {
      pendingAttemptKey.current = `${Date.now()}-${Math.random().toString(36).slice(2)}`
    }
    return pendingAttemptKey.current
  }

  const rawAnswer = proofAnswerForOrder(proof, order, manualChallenge)

  async function submit() {
    if (!selected || !rawAnswer || busy) return
    let submission: ProofSubmission
    try {
      submission = JSON.parse(rawAnswer) as ProofSubmission
    } catch {
      setSubmitError('This answer could not be read. Change the arrangement and try again.')
      return
    }
    setBusy(true)
    setSubmitError('')
    try {
      setLastSubmission(submission)
      const res = await submitReasoningAttempt(selected.id, submission, attemptKey(), socraticMode)
      pendingAttemptKey.current = ''
      setResult(res)
      if (selected.kind === 'formal_proof') {
        setFormalCheckResult({
          exercise_id: res.exercise_id,
          verified: res.correct,
          unavailable: res.unavailable,
          status_category: res.status_category,
          environment_hint: res.environment_hint,
          feedback: res.feedback,
          socratic_hint: res.socratic_hint,
          diagnostics: res.diagnostics,
          goals: res.goals,
          axioms: res.axioms,
          elapsed_ms: res.elapsed_ms,
        })
      }
      if (res.unavailable) {
        return
      }
      const duplicate = history.some((row) => row.attempt_id === res.attempt_id)
      setHistory((prev) =>
        duplicate || prev.some((row) => row.attempt_id === res.attempt_id)
          ? prev
          : [res, ...prev].slice(0, 20),
      )
      if (!duplicate) {
        setSummary((prev) => {
          const next = prev.filter((row) => row.concept_id !== res.concept_id)
          const old = prev.find((row) => row.concept_id === res.concept_id)
          next.push({
            concept_id: res.concept_id,
            attempts: (old?.attempts ?? 0) + 1,
            best_score: Math.max(old?.best_score ?? 0, res.score),
            last_attempt: res.created_at,
          })
          return next.sort((a, b) => b.last_attempt.localeCompare(a.last_attempt))
        })
        setRollup((prev) => {
          const old = prev[res.exercise_id]
          const attempts = (old?.attempts ?? 0) + 1
          return {
            ...prev,
            [res.exercise_id]: {
              attempts,
              best_score: Math.max(old?.best_score ?? 0, res.score),
              last_score: res.score,
              solved: res.score === 100,
              last_attempted_at: res.created_at,
              needs_review: res.score < 100,
            },
          }
        })
      }
    } catch (err) {
      setSubmitError(getErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  function reset() {
    pendingAttemptKey.current = ''
    setResult(null)
    setSubmitError('')
    setFormalCheckResult(null)
    setDraftSaved(false)
    if (selected?.kind === 'formal_proof') {
      clearFormalDraft(selected.id)
    }
    setOrder(proofInitialOrder(proof))
  }

  function openPairedExercise(id: string) {
    const target = exercises.find((e) => e.id === id)
    if (!target) return
    if (target.kind === 'formal_proof') {
      setWorkspaceTab('formal')
      setFilter('formal_proof')
    } else {
      setWorkspaceTab('practice')
      if (filter !== 'all' && filter !== target.kind) {
        setFilter(target.kind)
      }
    }
    if (domain !== 'all' && domain !== target.domain) {
      setDomain(target.domain)
    }
    setMobileBrowserOpen(false)
    setSelectedID(id)
    setSocraticOpen(false)
    setLastSubmission(undefined)
    setFocusDetail(true)
  }

  const coachSubmission = useMemo<ProofSubmission | undefined>(() => {
    if (selected?.kind === 'formal_proof') {
      const body = order[0] ?? ''
      if (body.trim().length > 0) {
        return {
          v: 1,
          kind: 'formal_proof',
          proof_body: body,
          ...(manualChallenge ? { manual_challenge: true } : {}),
        }
      }
    }
    return lastSubmission
  }, [selected, order, manualChallenge, lastSubmission])

  function prevExercise() {
    if (!selected || visible.length <= 1) return
    const index = visible.findIndex((e) => e.id === selected.id)
    const prevIndex = index <= 0 ? visible.length - 1 : index - 1
    const target = visible[prevIndex]
    if (target) selectExercise(target.id)
  }

  function nextExercise() {
    if (!selected || visible.length === 0) return
    const index = visible.findIndex((e) => e.id === selected.id)
    const rotated = [...visible.slice(index + 1), ...visible.slice(0, index)]
    const next = rotated.find((e) => statusOf(e.id) !== 'solved') ?? rotated[0]
    if (next) selectExercise(next.id)
  }

  function resetToPreview() {
    setDomain('all')
    setFilter('all')
    setWorkspaceTab('practice')
    setConceptFilter('')
    setConceptLabel('')
    setSearchQuery('')
    setStatus('recommended')
  }

  const visibleIndex = selected ? visible.findIndex((e) => e.id === selected.id) : -1
  const positionLabel =
    visibleIndex >= 0 && visible.length > 0 ? `${visibleIndex + 1} of ${visible.length}` : undefined

  const banner =
    effectiveLoggedIn && !loading && !loadError && (isSampler || conceptFilter) ? (
      <div className="shrink-0 border-b border-mathua-border bg-mathua-blue-faint px-4 py-2 sm:px-5">
        <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-[11px] text-mathua-primary">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            {isSampler && (
              <span>
                {exercises.length} free preview exercises · {lockedTotal} more across {Object.keys(domainCounts).length}{' '}
                {Object.keys(domainCounts).length === 1 ? 'domain' : 'domains'} with Mathua Plus
              </span>
            )}
            {conceptFilter && (
              <span>Showing exercises for {conceptLabel || conceptFilter}</span>
            )}
          </div>
          <div className="flex items-center gap-3">
            {conceptFilter && (
              <button
                type="button"
                onClick={() => {
                  setConceptFilter('')
                  setConceptLabel('')
                }}
                className="font-mono text-[11px] text-mathua-blue underline underline-offset-2"
              >
                Show all
              </button>
            )}
            {isSampler && (
              <Link
                href="/settings?tab=billing"
                className="font-mono text-[11px] text-mathua-blue underline underline-offset-2"
              >
                Upgrade to Plus →
              </Link>
            )}
          </div>
        </div>
      </div>
    ) : null

  const browserProps = {
    exercises,
    visible,
    selectedID,
    onSelect: selectExercise,
    searchQuery,
    onSearchChange: setSearchQuery,
    status,
    onStatusChange: setStatus,
    domain,
    onDomainChange: handleDomainChange,
    kind: filter,
    onKindChange: handleKindChange,
    domainCounts,
    rollup,
    reviewCount,
    isSampler,
    statusOf,
    onResetToPreview: resetToPreview,
  }

  return (
    <ReasoningShell
      activeTab={workspaceTab}
      onSelectTab={handleSelectTab}
      solvedCount={solvedCount}
      totalCount={exercises.length}
      formalSolvedCount={formalSolvedCount}
      formalTotalCount={formalExercises.length}
      isSampler={isSampler}
      lockedTotal={lockedTotal}
      visibleCount={visible.length}
      loggedIn={effectiveLoggedIn}
      loading={!hydrated || loading}
      browserCollapsed={browserCollapsed}
      onToggleBrowserCollapsed={toggleBrowserCollapsed}
      mobileBrowserOpen={mobileBrowserOpen}
      onMobileBrowserOpenChange={setMobileBrowserOpen}
      mobileBrowserContent={<ExerciseBrowser {...browserProps} isDrawer />}
      banner={banner}
    >
      {!hydrated || (effectiveLoggedIn && loading) ? (
        <div className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-3xl px-4 py-16">
            <Loading label="LOADING REASONING EXERCISES" />
          </div>
        </div>
      ) : !effectiveLoggedIn ? (
        <div className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-xl px-4 py-16">
            <div className="border border-mathua-border bg-mathua-surface p-6 space-y-3">
              <p className="font-mono text-sm text-mathua-primary">
                Sign in to open the Reasoning Lab.
              </p>
              <p className="font-mono text-xs leading-relaxed text-mathua-secondary">
                Original exercises in four forms: identify the assumptions, choose the counterexample,
                order the steps of a proof or write a Lean 4 formal proof. Reading the catalogue and
                recording an attempt both require an account, so your verdict appears in your history
                without affecting XP or mastery.
              </p>
              <div className="pt-1">
                <Link
                  href="/login"
                  className="inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint no-underline"
                >
                  Sign in
                </Link>
              </div>
            </div>
          </div>
        </div>
      ) : loadError ? (
        <div className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-3xl px-4 py-12">
            <div
              role="alert"
              className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red"
            >
              {loadError}
            </div>
          </div>
        </div>
      ) : workspaceTab === 'tutor' ? (
        <SocraticStudio
          launchRequest={tutorLaunch}
          onLaunchConsumed={() => setTutorLaunch(null)}
          suggestedConcepts={tutorConcepts}
        />
      ) : workspaceTab === 'progress' ? (
        <ReasoningProgressView
          exercises={exercises}
          domainCounts={domainCounts}
          rollup={rollup}
          summary={summary}
          history={history}
          historyError={historyError}
          onOpenExercise={(exerciseID) => {
            selectExercise(exerciseID)
          }}
          onOpenFormal={(exerciseID) => {
            setWorkspaceTab('formal')
            setFilter('formal_proof')
            setDomain('all')
            setConceptFilter('')
            setConceptLabel('')
            setSearchQuery('')
            if (exerciseID) {
              setSelectedID(exerciseID)
            } else if (formalExercises[0]) {
              const pick = formalExercises.find((e) => statusOf(e.id) !== 'solved') ?? formalExercises[0]
              setSelectedID(pick.id)
            }
          }}
          onFilterDomain={(domainKey) => {
            setDomain(domainKey)
            setConceptFilter('')
            setConceptLabel('')
            setWorkspaceTab('practice')
          }}
          onFilterConcept={(conceptID, label) => {
            setConceptFilter(conceptID)
            setConceptLabel(label)
            setDomain('all')
            setWorkspaceTab('practice')
          }}
        />
      ) : (
        <div className="flex-1 flex flex-col lg:flex-row lg:items-start min-w-0">
          {/* Primary exercise stage + optional Socratic reasoning side panel (DOM-first, visual right on desktop) */}
          <div className="min-w-0 flex-1 flex flex-col xl:flex-row xl:items-start lg:order-2">
            <div className="min-w-0 flex-1 flex flex-col">
              <ExerciseStage
                exercise={selected}
                proof={proof}
                rollup={selected ? rollup[selected.id] : undefined}
                order={order}
                onChangeOrder={changeOrder}
                canSubmit={Boolean(rawAnswer)}
                busy={busy}
                submitError={submitError}
                result={result}
                socraticMode={socraticMode}
                onToggleSocraticMode={toggleSocraticMode}
                socraticOpen={socraticOpen}
                onToggleSocraticOpen={() => setSocraticOpen((open) => !open)}
                onLaunchTutor={launchTutorForExercise}
                onSubmit={submit}
                onReset={reset}
                onPrev={prevExercise}
                onNext={nextExercise}
                canStep={visible.length > 1}
                positionLabel={positionLabel}
                detailRef={detailRef}
                headingRef={headingRef}
                resultRef={resultRef}
                onCheckFormal={selected?.kind === 'formal_proof' ? handleCheckFormal : undefined}
                formalCheckBusy={formalCheckBusy}
                formalCheckResult={formalCheckResult}
                manualChallenge={manualChallenge}
                onToggleManualChallenge={() => setManualChallenge((on) => !on)}
                draftSaved={draftSaved}
                showFormalQuickStart={!quickStartDismissed && formalAttemptCount === 0}
                onDismissFormalQuickStart={dismissQuickStart}
                pairedExercise={pairedExercise}
                onOpenPairedExercise={openPairedExercise}
              />
            </div>

            {socraticOpen && selected && (
              <aside
                aria-label="Socratic reasoning"
                className="shrink-0 border-t border-mathua-border bg-mathua-surface xl:sticky xl:top-14 xl:h-[calc(100dvh-3.5rem)] xl:w-[24rem] xl:self-start xl:border-t-0 xl:border-l xl:overflow-hidden"
              >
                <SocraticCoach
                  surface="reasoning"
                  contextKey={`reasoning:${selected.id}:${result?.attempt_id ?? 0}`}
                  exerciseId={selected.id}
                  lastSubmission={coachSubmission}
                  variant="panel"
                  onClose={() => setSocraticOpen(false)}
                />
              </aside>
            )}
          </div>

          {/* Independently scrolling sticky left Exercise Browser rail on desktop (DOM-second, visual left on desktop) */}
          {!browserCollapsed && (
            <div className="hidden lg:flex lg:order-1 lg:sticky lg:top-14 lg:h-[calc(100dvh-3.5rem)] lg:w-80 lg:shrink-0 lg:self-start lg:overflow-hidden lg:flex-col lg:border-r lg:border-mathua-border">
              <ExerciseBrowser {...browserProps} />
            </div>
          )}
        </div>
      )}
    </ReasoningShell>
  )
}
