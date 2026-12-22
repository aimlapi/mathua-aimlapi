import type { Scores } from '../lib/api'
import { domainColor, domainLabel } from '../lib/graphDomains'

interface ProgressSummaryProps {
  scores: Scores
  weakByDomain?: Record<string, { id: string; label: string }[]>
  onSelectDomain?: (domain: string) => void
  theme?: 'dark' | 'light'
  compact?: boolean
}

export default function ProgressSummary({
  scores,
  weakByDomain,
  onSelectDomain,
  theme = 'dark',
  compact = false,
}: ProgressSummaryProps) {
  const stats = [
    { label: 'Concepts mastered', value: scores.concepts_mastered, color: 'var(--accent-blue)' },
    { label: 'Day streak', value: scores.current_streak, color: 'var(--accent-teal)' },
    { label: 'Level', value: scores.level, color: 'var(--accent-blue)' },
    { label: 'Weekly score', value: scores.weekly_score, color: 'var(--accent-blue)' },
  ]

  const weakDomains = weakByDomain
    ? Object.entries(weakByDomain)
        .filter(([, concepts]) => concepts.length > 0)
        .sort((a, b) => b[1].length - a[1].length)
        .slice(0, 5)
    : []

  return (
    <>
      <div
        className={
          compact
            ? 'mb-3 grid grid-cols-2 gap-2 sm:grid-cols-4'
            : 'mb-4 grid grid-cols-2 gap-2 justify-center sm:mb-6 sm:flex sm:flex-wrap sm:gap-4'
        }
      >
        {stats.map((s) => (
          <div
            key={s.label}
            className={
              compact
                ? 'bg-mathua-surface border border-mathua-border px-3 py-2.5 min-w-0 text-left flex items-baseline justify-between gap-2'
                : 'bg-mathua-surface border border-mathua-border p-3 flex-1 min-w-0 max-w-none text-center sm:p-5 sm:min-w-[140px] sm:max-w-[200px]'
            }
          >
            {compact && (
              <div className="font-mono text-[10px] uppercase tracking-[0.08em] text-mathua-muted truncate">
                {s.label}
              </div>
            )}
            <div
              className={
                compact
                  ? 'font-mono text-base font-medium shrink-0'
                  : 'font-mono text-xl font-light mt-1 sm:text-2xl'
              }
              style={{ color: s.color }}
            >
              {s.value}
            </div>
            {!compact && (
              <div className="font-mono text-[10px] uppercase tracking-[0.1em] text-mathua-muted mt-1">
                {s.label}
              </div>
            )}
          </div>
        ))}
      </div>
      {weakDomains.length > 0 && (
        <div
          className={
            compact
              ? 'mb-4 flex flex-wrap items-center gap-2'
              : 'mb-4 grid grid-cols-2 gap-2 justify-center sm:mb-6 sm:flex sm:flex-wrap sm:gap-3'
          }
        >
          {compact && (
            <span className="font-mono text-[10px] uppercase tracking-[0.08em] text-mathua-muted mr-1">
              Needs review:
            </span>
          )}
          {weakDomains.map(([domain, concepts]) => {
            const label = domainLabel(domain)
            const accent = domainColor(domain, theme)
            if (onSelectDomain) {
              return (
                <button
                  key={domain}
                  type="button"
                  onClick={() => onSelectDomain(domain)}
                  aria-label={`Open ${label} concept map, ${concepts.length} need review`}
                  className={
                    compact
                      ? 'group inline-flex items-center gap-2 bg-mathua-surface border border-mathua-border px-2.5 py-1.5 text-left min-w-0 hover:border-mathua-blue transition-colors cursor-pointer'
                      : 'group bg-mathua-surface border border-mathua-border px-3 py-2 text-center min-w-0 sm:min-w-[120px] sm:px-4 hover:border-mathua-blue transition-colors cursor-pointer'
                  }
                >
                  <span
                    className="w-1.5 h-3.5 shrink-0"
                    style={{ background: accent }}
                    aria-hidden="true"
                  />
                  <span className="font-mono text-[10px] uppercase tracking-[0.08em] text-mathua-primary group-hover:text-mathua-blue transition-colors truncate">
                    {label}
                  </span>
                  <span className="font-mono text-[11px] text-mathua-red shrink-0">
                    {concepts.length} need review
                  </span>
                </button>
              )
            }
            return (
              <div
                key={domain}
                className="bg-mathua-surface border border-mathua-border px-3 py-2 text-center min-w-0 sm:min-w-[120px] sm:px-4"
              >
                <div className="font-mono text-[10px] uppercase tracking-[0.1em] text-mathua-muted">
                  {label}
                </div>
                <div className="font-mono text-[11px] text-mathua-red mt-0.5 sm:text-sm">
                  {concepts.length} need review
                </div>
              </div>
            )
          })}
        </div>
      )}
    </>
  )
}
