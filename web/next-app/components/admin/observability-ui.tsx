'use client'

import type { ReactNode } from 'react'
import { Area, AreaChart } from 'recharts'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../ui/card'
import { ChartContainer, type ChartConfig } from '../ui/chart'

export type MetricTone = 'neutral' | 'good' | 'warn' | 'bad'

export function formatCount(value: number): string {
  return new Intl.NumberFormat('en-US').format(value)
}

export function formatBytes(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let size = value
  let unit = 0
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024
    unit += 1
  }
  return `${size.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`
}

export function formatSeconds(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0 s'
  if (value < 60) return `${value.toFixed(1)} s`
  const minutes = Math.floor(value / 60)
  const rest = Math.floor(value % 60)
  if (minutes < 60) return `${minutes}m ${rest}s`
  const hours = Math.floor(minutes / 60)
  return `${hours}h ${minutes % 60}m`
}

export function formatTimestamp(value: string): string {
  if (!value) return 'Not recorded'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })
}

export function formatClock(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' })
}

export function bytesToMB(value: number): number {
  return Math.round((value / (1024 * 1024)) * 100) / 100
}

export function percentOf(value: number, total: number): number {
  if (!Number.isFinite(value) || !Number.isFinite(total) || total <= 0) return 0
  return Math.max(0, Math.min(100, Math.round((value / total) * 100)))
}

const TONE_CLASS: Record<MetricTone, string> = {
  neutral: 'border-mathua-border text-mathua-secondary',
  good: 'border-mathua-blue text-mathua-blue',
  warn: 'border-mathua-orange text-mathua-orange',
  bad: 'border-mathua-red text-mathua-red',
}

export function StatusPill({ tone = 'neutral', children }: { tone?: MetricTone; children: ReactNode }) {
  return (
    <span className={`inline-flex items-center border bg-mathua-surface px-2 py-1 font-mono text-[10px] uppercase tracking-wider ${TONE_CLASS[tone]}`}>
      {children}
    </span>
  )
}

export function Fact({ label, value }: { label: string; value: ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</dt>
      <dd className="mt-0.5 break-words font-mono text-xs text-mathua-primary tabular-nums">{value}</dd>
    </div>
  )
}

export function MetricTile({
  label,
  value,
  hint,
  tone = 'neutral',
  sparkline,
}: {
  label: string
  value: string
  hint?: string
  tone?: MetricTone
  sparkline?: number[]
}) {
  const valueTone = tone === 'bad' ? 'text-mathua-red' : tone === 'warn' ? 'text-mathua-orange' : 'text-mathua-primary'
  return (
    <div className="flex min-h-[128px] flex-col justify-between border border-mathua-border bg-mathua-surface p-4">
      <div>
        <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
        <p className={`mt-1 font-mono text-[22px] leading-tight tabular-nums ${valueTone}`}>{value}</p>
        {hint && <p className="mt-1 font-mono text-[10px] leading-4 text-mathua-muted">{hint}</p>}
      </div>
      {sparkline && sparkline.length > 0 && <Sparkline values={sparkline} tone={tone} />}
    </div>
  )
}

export function Sparkline({ values, tone = 'neutral' }: { values: number[]; tone?: MetricTone }) {
  const data = values.map((value, index) => ({ index, value }))
  const color =
    tone === 'bad' ? 'var(--chart-4)' : tone === 'warn' ? 'var(--chart-2)' : tone === 'good' ? 'var(--chart-3)' : 'var(--chart-1)'
  const config = { value: { label: 'Current', color } } satisfies ChartConfig
  return (
    <ChartContainer config={config} className="mt-3 h-10 w-full">
      <AreaChart data={data} margin={{ top: 2, right: 0, left: 0, bottom: 0 }}>
        <Area type="monotone" dataKey="value" stroke={color} fill={color} fillOpacity={0.14} strokeWidth={1.5} isAnimationActive={false} dot={false} />
      </AreaChart>
    </ChartContainer>
  )
}

export function CompositionBar({
  segments,
}: {
  segments: Array<{ label: string; value: number; color: string }>
}) {
  const total = segments.reduce((sum, segment) => sum + Math.max(0, segment.value), 0)
  return (
    <div className="space-y-2">
      <div className="flex h-2.5 w-full overflow-hidden bg-mathua-surface-elevated" aria-label="Composition">
        {total > 0 &&
          segments.map((segment) => {
            const width = (Math.max(0, segment.value) / total) * 100
            if (width <= 0) return null
            return <div key={segment.label} style={{ width: `${width}%`, backgroundColor: segment.color }} title={`${segment.label}: ${formatCount(segment.value)}`} />
          })}
      </div>
      <div className="flex flex-wrap gap-x-4 gap-y-1">
        {segments.map((segment) => (
          <span key={segment.label} className="inline-flex items-center gap-1.5 font-mono text-[10px] text-mathua-secondary">
            <span className="h-1.5 w-1.5 shrink-0" style={{ backgroundColor: segment.color }} aria-hidden="true" />
            {segment.label} <span className="text-mathua-primary tabular-nums">{formatCount(segment.value)}</span>
          </span>
        ))}
      </div>
    </div>
  )
}

export function CapacityMeter({
  label,
  value,
  max,
  detail,
  tone = 'neutral',
}: {
  label: string
  value: number
  max: number
  detail?: string
  tone?: MetricTone
}) {
  const width = percentOf(value, max)
  const bar = tone === 'bad' ? 'bg-mathua-red' : tone === 'warn' ? 'bg-mathua-orange' : 'bg-mathua-blue'
  return (
    <div>
      <div className="flex items-baseline justify-between gap-3">
        <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
        <p className="font-mono text-[11px] tabular-nums text-mathua-primary">{detail ?? `${formatCount(value)} / ${formatCount(max)}`}</p>
      </div>
      <div className="mt-1.5 h-2 w-full overflow-hidden border border-mathua-border bg-mathua-bg">
        <div className={`h-full ${bar} transition-[width] duration-300`} style={{ width: `${width}%` }} />
      </div>
    </div>
  )
}

export function ChartPanel({
  title,
  description,
  value,
  takeaway,
  children,
  footer,
  className = '',
}: {
  title: string
  description?: string
  value?: string
  takeaway?: string
  children: ReactNode
  footer?: ReactNode
  className?: string
}) {
  return (
    <Card className={className}>
      <CardHeader className="pb-3">
        <div className="flex flex-wrap items-start justify-between gap-2">
          <div className="min-w-0">
            <h3 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">{title}</h3>
            {description && <CardDescription>{description}</CardDescription>}
          </div>
          {value && <p className="shrink-0 font-mono text-xl tabular-nums text-mathua-primary">{value}</p>}
        </div>
        {takeaway && <p className="mt-1 font-mono text-[10px] leading-4 text-mathua-muted">{takeaway}</p>}
      </CardHeader>
      <CardContent className="space-y-4">
        {children}
        {footer}
      </CardContent>
    </Card>
  )
}

export function ChartEmpty({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-[190px] items-center justify-center border border-dashed border-mathua-border bg-mathua-surface-elevated/30 p-5 text-center">
      <p className="max-w-sm font-mono text-[11px] leading-5 text-mathua-muted">{children}</p>
    </div>
  )
}

export function RangeToggle({
  value,
  options,
  onChange,
}: {
  value: string
  options: Array<{ value: string; label: string }>
  onChange: (value: string) => void
}) {
  return (
    <div className="inline-flex border border-mathua-border bg-mathua-surface p-0.5" role="group" aria-label="History range">
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          aria-pressed={value === option.value}
          onClick={() => onChange(option.value)}
          className={`px-2.5 py-1 font-mono text-[10px] uppercase tracking-wider transition-colors ${
            value === option.value ? 'bg-mathua-blue text-white' : 'text-mathua-secondary hover:text-mathua-primary'
          }`}
        >
          {option.label}
        </button>
      ))}
    </div>
  )
}

export function TabBar({
  value,
  tabs,
  onChange,
  label = 'Sections',
}: {
  value: string
  tabs: Array<{ value: string; label: string }>
  onChange: (value: string) => void
  label?: string
}) {
  return (
    <div className="flex flex-wrap gap-1 border-b border-mathua-border pb-2" role="tablist" aria-label={label}>
      {tabs.map((tab) => (
        <button
          key={tab.value}
          type="button"
          role="tab"
          aria-selected={value === tab.value}
          onClick={() => onChange(tab.value)}
          className={`border px-3 py-1.5 font-mono text-[11px] transition-colors ${
            value === tab.value
              ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
              : 'border-transparent text-mathua-secondary hover:border-mathua-border hover:text-mathua-primary'
          }`}
        >
          {tab.label}
        </button>
      ))}
    </div>
  )
}
