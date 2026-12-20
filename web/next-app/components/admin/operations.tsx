'use client'

import { useCallback, useEffect, useState } from 'react'
import { Bar, BarChart, CartesianGrid, Cell, Pie, PieChart, XAxis, YAxis } from 'recharts'
import { adminOperations, getErrorMessage, type AdminOperations } from '../../lib/api'
import Loading from '../Loading'
import { Button } from '../ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../ui/card'
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from '../ui/chart'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../ui/table'

function count(value: number): string {
  return value.toLocaleString()
}

function bytes(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let size = value
  let unit = 0
  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024
    unit++
  }
  return `${size.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`
}

function seconds(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return '0 s'
  if (value < 60) return `${value.toFixed(1)} s`
  const minutes = Math.floor(value / 60)
  const rest = Math.floor(value % 60)
  if (minutes < 60) return `${minutes}m ${rest}s`
  const hours = Math.floor(minutes / 60)
  return `${hours}h ${minutes % 60}m`
}

function timestamp(value: string): string {
  return value || 'Not recorded'
}

function percent(value: number, total: number): number {
  if (!Number.isFinite(value) || !Number.isFinite(total) || total <= 0) return 0
  return Math.max(0, Math.min(100, Math.round((value / total) * 100)))
}

const CACHE_CONFIG = {
  hits: { label: 'Hits', color: 'var(--chart-1)' },
  misses: { label: 'Misses', color: 'var(--chart-2)' },
  errors: { label: 'Errors', color: 'var(--chart-4)' },
} satisfies ChartConfig

const LIMITER_CONFIG = {
  keys: { label: 'Tracked keys', color: 'var(--chart-1)' },
  rejected: { label: 'Rejected requests', color: 'var(--chart-4)' },
} satisfies ChartConfig

const GRADER_CONFIG = {
  graded: { label: 'Graded', color: 'var(--chart-3)' },
  unavailable: { label: 'Unavailable', color: 'var(--chart-2)' },
} satisfies ChartConfig

const JOBS_CONFIG = {
  queued: { label: 'Queued', color: 'var(--chart-2)' },
  running: { label: 'Running', color: 'var(--chart-1)' },
  succeeded: { label: 'Succeeded', color: 'var(--chart-3)' },
  dead: { label: 'Dead', color: 'var(--chart-4)' },
} satisfies ChartConfig

const OUTBOX_CONFIG = {
  completed: { label: 'Completed', color: 'var(--chart-3)' },
  pending: { label: 'Pending', color: 'var(--chart-2)' },
  retrying: { label: 'Retrying', color: 'var(--chart-4)' },
} satisfies ChartConfig

const WEBHOOK_CONFIG = {
  count: { label: 'Events', color: 'var(--chart-1)' },
} satisfies ChartConfig

const POOL_CONFIG = {
  inUse: { label: 'In use', color: 'var(--chart-1)' },
  idle: { label: 'Idle', color: 'var(--chart-3)' },
  available: { label: 'Headroom', color: 'var(--chart-5)' },
} satisfies ChartConfig

const MEMORY_CONFIG = {
  allocated: { label: 'Allocated heap', color: 'var(--chart-1)' },
  inUse: { label: 'Heap in use', color: 'var(--chart-3)' },
} satisfies ChartConfig

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-w-0">
      <dt className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</dt>
      <dd className="mt-0.5 break-words font-mono text-xs text-mathua-primary tabular-nums">{value}</dd>
    </div>
  )
}

function SourceNote({ children }: { children: React.ReactNode }) {
  return <p className="mt-1 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{children}</p>
}

function Unavailable({ error }: { error?: string }) {
  return (
    <p className="border border-dashed border-mathua-border p-3 font-mono text-[11px] leading-5 text-mathua-muted">
      Not available: {error || 'this data source is not configured.'}
    </p>
  )
}

function StatusPill({ tone = 'neutral', children }: { tone?: 'neutral' | 'good' | 'warn' | 'bad'; children: React.ReactNode }) {
  const styles = {
    neutral: 'border-mathua-border text-mathua-secondary',
    good: 'border-mathua-blue text-mathua-blue',
    warn: 'border-mathua-orange text-mathua-orange',
    bad: 'border-mathua-red text-mathua-red',
  }
  return (
    <span className={`inline-flex items-center border bg-mathua-surface px-2 py-1 font-mono text-[10px] uppercase tracking-wider ${styles[tone]}`}>
      {children}
    </span>
  )
}

function MetricCard({
  label,
  value,
  hint,
  tone = 'neutral',
}: {
  label: string
  value: string
  hint?: string
  tone?: 'neutral' | 'good' | 'bad'
}) {
  const valueTone = tone === 'good' ? 'text-mathua-blue' : tone === 'bad' ? 'text-mathua-red' : 'text-mathua-primary'
  return (
    <div className="border border-mathua-border bg-mathua-surface p-4">
      <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
      <p className={`mt-1 font-mono text-2xl tabular-nums ${valueTone}`}>{value}</p>
      {hint && <p className="mt-1 font-mono text-[10px] leading-4 text-mathua-muted">{hint}</p>}
    </div>
  )
}

function Meter({ label, value, max, detail }: { label: string; value: number; max: number; detail: string }) {
  const width = percent(value, max)
  return (
    <div>
      <div className="flex items-baseline justify-between gap-3">
        <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
        <p className="font-mono text-[11px] tabular-nums text-mathua-primary">{detail}</p>
      </div>
      <div className="mt-1 h-2 w-full border border-mathua-border bg-mathua-bg">
        <div className="h-full bg-mathua-blue transition-[width] duration-300" style={{ width: `${width}%` }} />
      </div>
    </div>
  )
}

function SectionIntro({ id, title, source }: { id: string; title: string; source: string }) {
  return (
    <div>
      <h2 id={id} className="font-serif text-xl text-mathua-primary">
        {title}
      </h2>
      <SourceNote>{source}</SourceNote>
    </div>
  )
}

export default function AdminOperations() {
  const [data, setData] = useState<AdminOperations | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [refreshKey, setRefreshKey] = useState(0)

  const load = useCallback(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    adminOperations()
      .then((snapshot) => {
        if (!cancelled) setData(snapshot)
      })
      .catch((e) => {
        if (!cancelled) setError(getErrorMessage(e))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => load(), [load, refreshKey])

  if (!data) {
    return (
      <div className="space-y-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="max-w-3xl font-mono text-[11px] leading-5 text-mathua-secondary">
            Read-only snapshot from this process and stored database aggregates. It does not call providers or change
            state.
          </p>
          <Button type="button" variant="outline" size="sm" onClick={() => setRefreshKey((key) => key + 1)} disabled={loading}>
            {loading ? 'Refreshing' : 'Refresh'}
          </Button>
        </div>
        {error && (
          <p role="alert" className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
            {error}
          </p>
        )}
        {!error && <Loading label="LOADING OPERATIONS SNAPSHOT" />}
      </div>
    )
  }

  const cacheTotal = data.cache.hits + data.cache.misses + data.cache.errors
  const cacheHitRate = data.cache.hits + data.cache.misses > 0 ? percent(data.cache.hits, data.cache.hits + data.cache.misses) : 0
  const primaryPool = data.database.pool.primary
  const readPool = data.database.pool.read_replica
  const poolRows = primaryPool
    ? [
        {
          name: 'Primary',
          inUse: primaryPool.in_use,
          idle: primaryPool.idle,
          available: Math.max(0, primaryPool.max_open_connections - primaryPool.open_connections),
        },
      ]
    : []
  const cacheRows = [
    { key: 'hits', name: 'Hits', value: data.cache.hits },
    { key: 'misses', name: 'Misses', value: data.cache.misses },
    { key: 'errors', name: 'Errors', value: data.cache.errors },
  ]
  const webhookRows = Object.entries(data.database.billing_webhooks.recent_outcomes)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([outcome, value]) => ({ outcome, count: value }))
  const jobRows = ['queued', 'running', 'succeeded', 'dead'].map((status) => ({
    name: status.charAt(0).toUpperCase() + status.slice(1),
    count: data.database.background_jobs.counts[status] ?? 0,
  }))
  const gradedTotal = data.sympy.graded_total + data.sympy.unavailable_total

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p className="max-w-3xl font-mono text-[11px] leading-5 text-mathua-secondary">
            Live process telemetry and stored database aggregates, arranged as one operational picture. Read-only; this
            snapshot does not call providers or change state.
          </p>
          <p className="mt-1 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
            Generated {timestamp(data.generated_at)} UTC
          </p>
        </div>
        <Button type="button" variant="outline" size="sm" onClick={() => setRefreshKey((key) => key + 1)} disabled={loading}>
          {loading ? 'Refreshing' : 'Refresh'}
        </Button>
      </div>

      <section aria-labelledby="operations-overview-heading" className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 id="operations-overview-heading" className="font-serif text-xl text-mathua-primary">
              Operational pulse
            </h2>
            <SourceNote>Combined live process and stored database snapshot</SourceNote>
          </div>
        </div>
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
          <MetricCard
            label="Process uptime"
            value={seconds(data.runtime.process.uptime_seconds)}
            hint={`${count(data.runtime.process.goroutines)} goroutines`}
          />
          <MetricCard
            label="Heap in use"
            value={bytes(data.runtime.process.heap_inuse_bytes)}
            hint={`${bytes(data.runtime.process.heap_alloc_bytes)} allocated`}
          />
          <MetricCard
            label="Cache hit rate"
            value={data.cache.hits + data.cache.misses > 0 ? `${cacheHitRate}%` : 'No data'}
            hint={`${count(data.cache.hits)} hits, ${count(data.cache.misses)} misses`}
            tone={data.cache.errors > 0 ? 'bad' : cacheHitRate >= 80 ? 'good' : 'neutral'}
          />
          <MetricCard
            label="DB connections"
            value={primaryPool ? `${count(primaryPool.open_connections)} / ${count(primaryPool.max_open_connections)}` : 'Not available'}
            hint={primaryPool ? `${count(primaryPool.in_use)} in use, ${count(primaryPool.idle)} idle` : 'Database pool not reported'}
          />
          <MetricCard
            label="Dead jobs"
            value={data.database.background_jobs.available ? count(data.database.background_jobs.counts.dead ?? 0) : 'Unknown'}
            hint={
              data.database.background_jobs.available
                ? `${count(data.database.background_jobs.counts.queued ?? 0)} queued, ${count(data.database.background_jobs.counts.running ?? 0)} running`
                : 'Background job source unavailable'
            }
            tone={data.database.background_jobs.available && (data.database.background_jobs.counts.dead ?? 0) > 0 ? 'bad' : 'neutral'}
          />
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <StatusPill tone={data.runtime.loadtest_mode ? 'warn' : 'neutral'}>
            {data.runtime.loadtest_mode ? 'Loadtest mode on' : 'Loadtest mode off'}
          </StatusPill>
          <StatusPill tone={data.runtime.jobs_enabled ? 'good' : 'bad'}>
            {data.runtime.jobs_enabled ? 'Background jobs enabled' : 'Background jobs disabled'}
          </StatusPill>
          <StatusPill tone={data.cache.redis_configured ? 'good' : 'neutral'}>
            {data.cache.redis_configured ? `Cache on ${data.cache.mode}` : 'Redis not configured'}
          </StatusPill>
          <StatusPill tone={data.sympy.circuit_open ? 'bad' : 'good'}>
            {data.sympy.circuit_open ? 'SymPy circuit open' : 'SymPy circuit closed'}
          </StatusPill>
          <StatusPill tone={data.budget.configured ? 'good' : 'warn'}>
            {data.budget.configured ? 'Budget alert configured' : 'Budget alert not configured'}
          </StatusPill>
        </div>
        <p className="border-l-2 border-mathua-blue bg-mathua-surface px-3 py-2 font-mono text-[11px] leading-5 text-mathua-secondary">
          {data.notes.redis_command_counters}
        </p>
      </section>

      <section aria-labelledby="operations-process-heading" className="space-y-4">
        <SectionIntro id="operations-process-heading" title="Process runtime" source="Live process-local data" />
        <div className="grid gap-4 lg:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Build and role</CardTitle>
              <CardDescription>Static process configuration and embedded build metadata.</CardDescription>
            </CardHeader>
            <CardContent>
              <dl className="grid gap-4 sm:grid-cols-2">
                <Fact label="Process role" value={data.runtime.role} />
                <Fact label="Build version" value={data.runtime.build.version || 'Not embedded'} />
                <Fact label="Commit" value={data.runtime.build.commit || 'Not embedded'} />
                <Fact label="Commit time" value={data.runtime.build.commit_time || 'Not embedded'} />
                <Fact label="Go version" value={data.runtime.build.go_version} />
                <Fact label="Build modified" value={data.runtime.build.modified ? 'Yes' : 'No'} />
                <Fact label="Loadtest mode" value={data.runtime.loadtest_mode ? 'On' : 'Off'} />
                <Fact label="Background jobs" value={data.runtime.jobs_enabled ? 'Enabled' : 'Disabled'} />
                <Fact label="Friends" value={data.runtime.friends_enabled ? 'Enabled' : 'Disabled'} />
              </dl>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Runtime counters</CardTitle>
              <CardDescription>Current Go process memory, goroutine and garbage collection state.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-5">
              <dl className="grid gap-4 sm:grid-cols-2">
                <Fact label="Uptime" value={seconds(data.runtime.process.uptime_seconds)} />
                <Fact label="Goroutines" value={count(data.runtime.process.goroutines)} />
                <Fact label="Heap allocated" value={bytes(data.runtime.process.heap_alloc_bytes)} />
                <Fact label="Heap in use" value={bytes(data.runtime.process.heap_inuse_bytes)} />
                <Fact label="GC cycles" value={count(data.runtime.process.gc_cycles)} />
                <Fact label="GC pause total" value={`${data.runtime.process.gc_pause_seconds_total.toFixed(2)} s`} />
              </dl>
              <div>
                <p className="mb-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Heap footprint</p>
                <ChartContainer config={MEMORY_CONFIG} className="h-[180px] w-full">
                  <BarChart
                    data={[
                      {
                        name: 'Heap',
                        allocated: data.runtime.process.heap_alloc_bytes,
                        inUse: data.runtime.process.heap_inuse_bytes,
                      },
                    ]}
                    layout="vertical"
                    margin={{ top: 4, right: 12, left: 0, bottom: 0 }}
                  >
                    <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                    <XAxis type="number" tickLine={false} axisLine={false} tickFormatter={(value: number) => bytes(value)} />
                    <YAxis type="category" dataKey="name" tickLine={false} axisLine={false} width={46} />
                    <ChartTooltip content={<ChartTooltipContent />} />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Bar dataKey="allocated" fill="var(--color-allocated)" radius={[0, 2, 2, 0]} />
                    <Bar dataKey="inUse" fill="var(--color-inUse)" radius={[0, 2, 2, 0]} />
                  </BarChart>
                </ChartContainer>
              </div>
            </CardContent>
          </Card>
        </div>
      </section>

      <section aria-labelledby="operations-limits-heading" className="space-y-4">
        <SectionIntro id="operations-limits-heading" title="Cache, limits and grading" source="Live process-local data" />
        <div className="grid gap-4 lg:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Cache</CardTitle>
              <CardDescription>
                Process-local cache hit and error counters. Redis command counters track this process&apos;s client-level
                operations, not provider-billed commands.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-5">
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                <MetricCard label="Hits" value={count(data.cache.hits)} />
                <MetricCard label="Misses" value={count(data.cache.misses)} />
                <MetricCard label="Errors" value={count(data.cache.errors)} tone={data.cache.errors > 0 ? 'bad' : 'neutral'} />
                <MetricCard label="Hit rate" value={data.cache.hits + data.cache.misses > 0 ? `${cacheHitRate}%` : '—'} />
              </div>
              <div className="grid gap-4 border-t border-mathua-border pt-4 sm:grid-cols-[minmax(0,1fr)_200px]">
                <dl className="grid content-start gap-4 sm:grid-cols-2">
                  <Fact label="Mode" value={data.cache.mode} />
                  <Fact label="Redis configured" value={data.cache.redis_configured ? 'Yes' : 'No'} />
                  <Fact label="Scope" value={data.cache.scope} />
                  <Fact label="Redis client attached" value={data.cache.redis_commands.available ? 'Yes' : 'No'} />
                  <Fact label="Redis operations attempted" value={count(data.cache.redis_commands.attempted)} />
                  <Fact label="Redis operations succeeded" value={count(data.cache.redis_commands.succeeded)} />
                  <Fact label="Redis operations errors" value={count(data.cache.redis_commands.errors)} />
                </dl>
                {cacheTotal > 0 ? (
                  <ChartContainer config={CACHE_CONFIG} className="h-[170px] w-full">
                    <PieChart>
                      <ChartTooltip content={<ChartTooltipContent />} />
                      <Pie data={cacheRows} dataKey="value" nameKey="key" innerRadius={42} outerRadius={68} strokeWidth={1}>
                        {cacheRows.map((row) => (
                          <Cell key={row.key} fill={`var(--color-${row.key})`} />
                        ))}
                      </Pie>
                    </PieChart>
                  </ChartContainer>
                ) : null}
              </div>
              {!data.cache.redis_commands.available ? (
                <p className="font-mono text-[11px] text-mathua-muted">
                  No Redis client is attached to this process; command counters stay empty.
                </p>
              ) : data.cache.redis_commands.by_command.length === 0 ? (
                <p className="font-mono text-[11px] text-mathua-muted">No Redis operations recorded yet.</p>
              ) : (
                <div>
                  <p className="mb-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                    Redis operations by command
                  </p>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Command</TableHead>
                        <TableHead className="text-right">Attempted</TableHead>
                        <TableHead className="text-right">Succeeded</TableHead>
                        <TableHead className="text-right">Errors</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {data.cache.redis_commands.by_command.map((row) => (
                        <TableRow key={row.command}>
                          <TableCell>{row.command}</TableCell>
                          <TableCell className="text-right tabular-nums">{count(row.attempted)}</TableCell>
                          <TableCell className="text-right tabular-nums">{count(row.succeeded)}</TableCell>
                          <TableCell className="text-right tabular-nums">{count(row.errors)}</TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              )}
            </CardContent>
          </Card>

          <div className="grid gap-4">
            <Card>
              <CardHeader>
                <CardTitle>Rate limiting</CardTitle>
                <CardDescription>
                  Mode: {data.rate_limit.mode}. Local override: {data.rate_limit.local_override ? 'on' : 'off'}. Key and
                  rejection counters cover this process only.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                {data.rate_limit.limiters.length === 0 ? (
                  <p className="font-mono text-[11px] text-mathua-muted">No rate limiters are attached.</p>
                ) : (
                  <>
                    <ChartContainer config={LIMITER_CONFIG} className="h-[190px] w-full">
                      <BarChart
                        data={data.rate_limit.limiters.map((limiter) => ({
                          name: limiter.name,
                          keys: limiter.keys,
                          rejected: limiter.rejected,
                        }))}
                        margin={{ top: 8, right: 8, left: -16, bottom: 0 }}
                      >
                        <CartesianGrid vertical={false} strokeDasharray="3 3" />
                        <XAxis dataKey="name" tickLine={false} axisLine={false} tickMargin={8} />
                        <YAxis allowDecimals={false} tickLine={false} axisLine={false} />
                        <ChartTooltip content={<ChartTooltipContent />} />
                        <ChartLegend content={<ChartLegendContent />} />
                        <Bar dataKey="keys" fill="var(--color-keys)" radius={[2, 2, 0, 0]} />
                        <Bar dataKey="rejected" fill="var(--color-rejected)" radius={[2, 2, 0, 0]} />
                      </BarChart>
                    </ChartContainer>
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>Limiter</TableHead>
                          <TableHead>Backend</TableHead>
                          <TableHead className="text-right">Tracked keys</TableHead>
                          <TableHead className="text-right">Rejected</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {data.rate_limit.limiters.map((limiter) => (
                          <TableRow key={limiter.name}>
                            <TableCell>{limiter.name}</TableCell>
                            <TableCell>{limiter.backend}</TableCell>
                            <TableCell className="text-right tabular-nums">{count(limiter.keys)}</TableCell>
                            <TableCell className="text-right tabular-nums">{count(limiter.rejected)}</TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  </>
                )}
              </CardContent>
            </Card>

            <div className="grid gap-4 sm:grid-cols-2">
              <Card>
                <CardHeader>
                  <CardTitle>SymPy grader</CardTitle>
                  <CardDescription>Symbolic grading mode, circuit state and cumulative wait time.</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="Mode" value={data.sympy.mode} />
                    <Fact label="Circuit" value={data.sympy.circuit_open ? 'Open' : 'Closed'} />
                    <Fact label="Pool size" value={count(data.sympy.pool_size)} />
                    <Fact label="Idle workers" value={count(data.sympy.idle_workers)} />
                    <Fact label="Graded total" value={count(data.sympy.graded_total)} />
                    <Fact label="Unavailable total" value={count(data.sympy.unavailable_total)} />
                    <Fact label="Queue wait" value={seconds(data.sympy.queue_wait_seconds_total)} />
                    <Fact label="Remote failures" value={count(data.sympy.remote_failures)} />
                  </dl>
                  {gradedTotal > 0 ? (
                    <ChartContainer config={GRADER_CONFIG} className="h-[160px] w-full">
                      <BarChart
                        data={[
                          {
                            name: 'Grading',
                            graded: data.sympy.graded_total,
                            unavailable: data.sympy.unavailable_total,
                          },
                        ]}
                        layout="vertical"
                        margin={{ top: 4, right: 8, left: 0, bottom: 0 }}
                      >
                        <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                        <XAxis type="number" allowDecimals={false} tickLine={false} axisLine={false} />
                        <YAxis type="category" dataKey="name" tickLine={false} axisLine={false} width={56} />
                        <ChartTooltip content={<ChartTooltipContent />} />
                        <Bar dataKey="graded" stackId="g" fill="var(--color-graded)" />
                        <Bar dataKey="unavailable" stackId="g" fill="var(--color-unavailable)" />
                      </BarChart>
                    </ChartContainer>
                  ) : null}
                </CardContent>
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle>Load shedding and metering</CardTitle>
                  <CardDescription>In-flight request guard and buffered usage meter state.</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  <Meter
                    label="In-flight requests"
                    value={data.load_shedding.inflight}
                    max={data.load_shedding.max}
                    detail={`${count(data.load_shedding.inflight)} / ${count(data.load_shedding.max)}`}
                  />
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="Rejected total" value={count(data.load_shedding.rejected_total)} />
                    <Fact label="Max in-flight" value={count(data.load_shedding.max)} />
                    <Fact label="Metering enabled" value={data.metering.enabled ? 'Yes' : 'No'} />
                    <Fact label="Pending keys" value={count(data.metering.pending_keys)} />
                    <Fact label="Dropped" value={count(data.metering.dropped)} />
                    <Fact label="Flush errors" value={count(data.metering.flush_errors)} />
                    <Fact label="Last flush" value={timestamp(data.metering.last_flush_at)} />
                  </dl>
                </CardContent>
              </Card>
            </div>
          </div>
        </div>
      </section>

      <section aria-labelledby="operations-data-heading" className="space-y-4">
        <SectionIntro id="operations-data-heading" title="Database and backlogs" source="Stored database aggregates" />

        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <MetricCard
            label="Outbox pending"
            value={data.database.outbox.available ? count(data.database.outbox.pending) : 'Unavailable'}
            hint={data.database.outbox.available ? `${count(data.database.outbox.retrying)} retrying, ${count(data.database.outbox.completed)} completed` : 'Outbox counts could not be read'}
            tone={data.database.outbox.available && data.database.outbox.retrying > 0 ? 'bad' : 'neutral'}
          />
          <MetricCard
            label="Compaction candidates"
            value={data.database.submissions.available ? count(data.database.submissions.compaction_candidates) : 'Unavailable'}
            hint={data.database.submissions.available ? `Cutoff ${timestamp(data.database.submissions.compaction_cutoff)}` : 'Submission stats unavailable'}
          />
          <MetricCard
            label="Webhook events"
            value={data.database.billing_webhooks.available ? count(webhookRows.reduce((sum, row) => sum + row.count, 0)) : 'Unavailable'}
            hint={
              data.database.billing_webhooks.available
                ? `Last ${data.database.billing_webhooks.window_hours} hours`
                : 'Webhook stats unavailable'
            }
          />
          <MetricCard
            label="Provider samples"
            value={data.database.provider_imports.available ? count(data.database.provider_imports.neon_usage_samples + data.database.provider_imports.usage_samples) : 'Unavailable'}
            hint={data.database.provider_imports.available ? 'Imported usage snapshots' : 'Import stats unavailable'}
          />
        </div>

        <div className="grid gap-4 lg:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Database pool</CardTitle>
              <CardDescription>Driver: {data.database.driver}.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-5">
              <dl className="grid gap-4 sm:grid-cols-2">
                <Fact label="Pool source" value={data.database.source} />
                <Fact label="Read replica" value={readPool ? 'Reported' : 'Not reported'} />
              </dl>
              {poolRows.length > 0 ? (
                <ChartContainer config={POOL_CONFIG} className="h-[150px] w-full">
                  <BarChart data={poolRows} layout="vertical" margin={{ top: 4, right: 8, left: 0, bottom: 0 }}>
                    <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                    <XAxis type="number" allowDecimals={false} tickLine={false} axisLine={false} />
                    <YAxis type="category" dataKey="name" tickLine={false} axisLine={false} width={56} />
                    <ChartTooltip content={<ChartTooltipContent />} />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Bar dataKey="inUse" stackId="p" fill="var(--color-inUse)" />
                    <Bar dataKey="idle" stackId="p" fill="var(--color-idle)" />
                    <Bar dataKey="available" stackId="p" fill="var(--color-available)" />
                  </BarChart>
                </ChartContainer>
              ) : null}
              {primaryPool ? <PoolTable label="Primary" pool={primaryPool} /> : <Unavailable error="No primary pool statistics reported." />}
              {readPool && <PoolTable label="Read replica" pool={readPool} />}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Study outbox and submissions</CardTitle>
              <CardDescription>Post-answer effects waiting to drain and responses eligible for compaction.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-5">
              {!data.database.outbox.available ? (
                <Unavailable error={data.database.outbox.error} />
              ) : (
                <>
                  <ChartContainer config={OUTBOX_CONFIG} className="h-[170px] w-full">
                    <BarChart
                      data={[
                        {
                          name: 'Outbox',
                          completed: data.database.outbox.completed,
                          pending: data.database.outbox.pending,
                          retrying: data.database.outbox.retrying,
                        },
                      ]}
                      layout="vertical"
                      margin={{ top: 4, right: 8, left: 0, bottom: 0 }}
                    >
                      <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                      <XAxis type="number" allowDecimals={false} tickLine={false} axisLine={false} />
                      <YAxis type="category" dataKey="name" tickLine={false} axisLine={false} width={56} />
                      <ChartTooltip content={<ChartTooltipContent />} />
                      <ChartLegend content={<ChartLegendContent />} />
                      <Bar dataKey="completed" stackId="o" fill="var(--color-completed)" />
                      <Bar dataKey="pending" stackId="o" fill="var(--color-pending)" />
                      <Bar dataKey="retrying" stackId="o" fill="var(--color-retrying)" />
                    </BarChart>
                  </ChartContainer>
                  <dl className="grid gap-4 sm:grid-cols-3">
                    <Fact label="Pending" value={count(data.database.outbox.pending)} />
                    <Fact label="Retrying" value={count(data.database.outbox.retrying)} />
                    <Fact label="Completed" value={count(data.database.outbox.completed)} />
                  </dl>
                </>
              )}
              {!data.database.submissions.available ? (
                <Unavailable error={data.database.submissions.error} />
              ) : (
                <dl className="grid gap-4 border-t border-mathua-border pt-4 sm:grid-cols-2">
                  <Fact label="Compaction candidates" value={count(data.database.submissions.compaction_candidates)} />
                  <Fact label="Compaction cutoff" value={timestamp(data.database.submissions.compaction_cutoff)} />
                </dl>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Background jobs</CardTitle>
              <CardDescription>Durable extraction and integration job queue by status.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {!data.database.background_jobs.available ? (
                <Unavailable error={data.database.background_jobs.error} />
              ) : (
                <>
                  <ChartContainer config={JOBS_CONFIG} className="h-[190px] w-full">
                    <BarChart data={jobRows} margin={{ top: 8, right: 8, left: -16, bottom: 0 }}>
                      <CartesianGrid vertical={false} strokeDasharray="3 3" />
                      <XAxis dataKey="name" tickLine={false} axisLine={false} tickMargin={8} />
                      <YAxis allowDecimals={false} tickLine={false} axisLine={false} />
                      <ChartTooltip content={<ChartTooltipContent />} />
                      <Bar dataKey="count" fill="var(--color-running)" radius={[2, 2, 0, 0]} />
                    </BarChart>
                  </ChartContainer>
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Status</TableHead>
                        <TableHead className="text-right">Count</TableHead>
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {['queued', 'running', 'succeeded', 'dead'].map((status) => (
                        <TableRow key={status}>
                          <TableCell>{status}</TableCell>
                          <TableCell className="text-right tabular-nums">
                            {count(data.database.background_jobs.counts[status] ?? 0)}
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Notification deliveries</CardTitle>
              <CardDescription>Delivery attempts grouped by channel and status.</CardDescription>
            </CardHeader>
            <CardContent>
              {!data.database.notifications.available ? (
                <Unavailable error={data.database.notifications.error} />
              ) : data.database.notifications.by_channel_status.length === 0 ? (
                <p className="font-mono text-[11px] text-mathua-muted">No delivery records have been written yet.</p>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Channel</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead className="text-right">Count</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.database.notifications.by_channel_status.map((row) => (
                      <TableRow key={`${row.channel}-${row.status}`}>
                        <TableCell>{row.channel}</TableCell>
                        <TableCell>{row.status}</TableCell>
                        <TableCell className="text-right tabular-nums">{count(row.count)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Billing webhooks</CardTitle>
              <CardDescription>
                Counts only, last {data.database.billing_webhooks.window_hours} hours. No learner identity or provider
                payload is included.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {!data.database.billing_webhooks.available ? (
                <Unavailable error={data.database.billing_webhooks.error} />
              ) : (
                <>
                  {webhookRows.length === 0 ? (
                    <p className="font-mono text-[11px] text-mathua-muted">
                      No webhook events arrived in the last {data.database.billing_webhooks.window_hours} hours.
                    </p>
                  ) : (
                    <>
                      <ChartContainer config={WEBHOOK_CONFIG} className="h-[170px] w-full">
                        <BarChart data={webhookRows} margin={{ top: 8, right: 8, left: -16, bottom: 0 }}>
                          <CartesianGrid vertical={false} strokeDasharray="3 3" />
                          <XAxis dataKey="outcome" tickLine={false} axisLine={false} tickMargin={8} />
                          <YAxis allowDecimals={false} tickLine={false} axisLine={false} />
                          <ChartTooltip content={<ChartTooltipContent />} />
                          <Bar dataKey="count" fill="var(--color-count)" radius={[2, 2, 0, 0]} />
                        </BarChart>
                      </ChartContainer>
                      <Table>
                        <TableHeader>
                          <TableRow>
                            <TableHead>Outcome</TableHead>
                            <TableHead className="text-right">Count</TableHead>
                          </TableRow>
                        </TableHeader>
                        <TableBody>
                          {webhookRows.map((row) => (
                            <TableRow key={row.outcome}>
                              <TableCell>{row.outcome}</TableCell>
                              <TableCell className="text-right tabular-nums">{count(row.count)}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    </>
                  )}
                  <dl className="grid gap-4 border-t border-mathua-border pt-3 sm:grid-cols-2">
                    <Fact label="Last event type" value={data.database.billing_webhooks.last_event_type || 'None'} />
                    <Fact label="Last outcome" value={data.database.billing_webhooks.last_outcome || 'None'} />
                    <Fact label="Last received" value={timestamp(data.database.billing_webhooks.last_received_at)} />
                    <Fact label="Last occurred" value={timestamp(data.database.billing_webhooks.last_occurred_at)} />
                  </dl>
                </>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>Provider usage imports</CardTitle>
              <CardDescription>Imported provider-reported samples, reported separately from app measurements.</CardDescription>
            </CardHeader>
            <CardContent>
              {!data.database.provider_imports.available ? (
                <Unavailable error={data.database.provider_imports.error} />
              ) : (
                <dl className="grid gap-4 sm:grid-cols-2">
                  <Fact label="Neon usage samples" value={count(data.database.provider_imports.neon_usage_samples)} />
                  <Fact label="Neon last imported" value={timestamp(data.database.provider_imports.neon_last_imported_at)} />
                  <Fact label="Neon last period end" value={timestamp(data.database.provider_imports.neon_last_period_end)} />
                  <Fact label="All usage samples" value={count(data.database.provider_imports.usage_samples)} />
                  <Fact label="All last imported" value={timestamp(data.database.provider_imports.last_imported_at)} />
                </dl>
              )}
            </CardContent>
          </Card>
        </div>
      </section>

      <section aria-labelledby="operations-config-heading" className="space-y-4">
        <SectionIntro id="operations-config-heading" title="Configuration" source="Non-secret environment state" />
        <Card>
          <CardHeader>
            <CardTitle>Monthly budget</CardTitle>
            <CardDescription>{data.budget.note}</CardDescription>
          </CardHeader>
          <CardContent>
            <dl className="grid gap-4 sm:grid-cols-2">
              <Fact label="Budget alert" value={data.budget.configured ? 'Configured' : 'Not configured'} />
              <Fact
                label="Monthly budget"
                value={data.budget.configured ? `$${data.budget.monthly_budget_usd.toFixed(2)}` : 'Not configured'}
              />
            </dl>
          </CardContent>
        </Card>
      </section>
    </div>
  )
}

function PoolTable({ label, pool }: { label: string; pool: NonNullable<AdminOperations['database']['pool']['primary']> }) {
  return (
    <div>
      <p className="mb-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Open</TableHead>
            <TableHead>In use</TableHead>
            <TableHead>Idle</TableHead>
            <TableHead>Max open</TableHead>
            <TableHead className="text-right">Wait count</TableHead>
            <TableHead className="text-right">Wait total</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow>
            <TableCell>{count(pool.open_connections)}</TableCell>
            <TableCell>{count(pool.in_use)}</TableCell>
            <TableCell>{count(pool.idle)}</TableCell>
            <TableCell>{count(pool.max_open_connections)}</TableCell>
            <TableCell className="text-right tabular-nums">{count(pool.wait_count)}</TableCell>
            <TableCell className="text-right tabular-nums">{seconds(pool.wait_duration_seconds_total)}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>
  )
}
