'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import { getReasoningIndex } from '../lib/api'

interface CachedReasoningIndex {
  byConcept: Record<string, number>
  formalByConcept: Record<string, string>
}

// One shared index fetch for the whole page: the counts never change during a
// session, and every concept link on a page would otherwise ask again.
let indexPromise: Promise<CachedReasoningIndex> | null = null

function loadIndex(): Promise<CachedReasoningIndex> {
  if (!indexPromise) {
    indexPromise = getReasoningIndex()
      .then((res) => ({
        byConcept: res.by_concept ?? {},
        formalByConcept: res.formal_by_concept ?? {},
      }))
      .catch(() => {
        // A transient failure must not disable every link for the session.
        indexPromise = null
        return { byConcept: {}, formalByConcept: {} }
      })
  }
  return indexPromise
}

// ReasoningLink appears only when the concept has drills, so a subject without
// exercises never shows a link to an empty page. When the concept also has an
// interactive Lean 4 formal-proof drill, it surfaces a direct handoff link.
export default function ReasoningLink({
  conceptId,
  className = '',
}: {
  conceptId: string
  className?: string
}) {
  const [count, setCount] = useState(0)
  const [formalExerciseId, setFormalExerciseId] = useState('')

  useEffect(() => {
    let live = true
    loadIndex().then((idx) => {
      if (!live) return
      setCount(idx.byConcept[conceptId] ?? 0)
      setFormalExerciseId(idx.formalByConcept[conceptId] ?? '')
    })
    return () => {
      live = false
    }
  }, [conceptId])

  if (count === 0) return null

  return (
    <span className={`inline-flex flex-wrap items-center gap-x-3 gap-y-1 ${className}`}>
      <Link
        href={`/reasoning?concept=${encodeURIComponent(conceptId)}`}
        className="inline-flex min-h-[44px] items-center font-mono text-[11px] text-mathua-blue underline"
      >
        Practice reasoning ({count})
      </Link>
      {formalExerciseId && (
        <Link
          href={`/reasoning?exercise=${encodeURIComponent(formalExerciseId)}`}
          className="inline-flex min-h-[44px] items-center border border-mathua-blue bg-mathua-blue-faint px-2.5 font-mono text-[11px] text-mathua-blue no-underline hover:bg-mathua-surface"
        >
          Prove in Lean 4 →
        </Link>
      )}
    </span>
  )
}
