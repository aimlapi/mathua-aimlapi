'use client'

import { useCallback, useEffect, useState } from 'react'
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Line,
  LineChart,
  XAxis,
  YAxis,
} from 'recharts'
import { adminOperations, getErrorMessage, type AdminOperations } from '../../lib/api'
import Loading from '../Loading'
import { Button } from '../ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '../ui/card'
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from '../ui/chart'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../ui/table'
import {
  bytesToMB,
  CapacityMeter,
  ChartEmpty,
  ChartPanel,
  CompositionBar,
  Fact,
  formatBytes,
  formatClock,
  formatCount,
  formatSeconds,
  formatTimestamp,
  MetricTile,
  RangeToggle,
  StatusPill,
  TabBar,
  type MetricTone,
} from './observability-ui'

const HEAP_CONFIG = {
  heapMB: { label: 'Heap in use (MB)', color: 'var(--chart-1)' },
} satisfies ChartConfig

const HEAP_ALLOC_CONFIG = {
  heapMB: { label: 'Heap in use (MB)', color: 'var(--chart-1)' },
  heapAllocMB: { label: 'Heap allocated (MB)', color: 'var(--chart-2)' },
} satisfies ChartConfig

const GOROUTINE_CONFIG = {
  goroutines: { label: 'Goroutines', color: 'var(--chart-1)' },
} satisfies ChartConfig

const CACHE_RATE_CONFIG = {
  cacheRate: { label: 'Cache hit rate (%)', color: 'var(--chart-3)' },
} satisfies ChartConfig

const CACHE_OUTCOME_CONFIG = {
  cacheHits: { label: 'Hits', color: 'var(--chart-3)' },
  cacheMisses: { label: 'Misses', color: 'var(--chart-1)' },
  cacheErrors: { label: 'Errors', color: 'var(--chart-4)' },
} satisfies ChartConfig

const POOL_CONFIG = {
  poolPct: { label: 'Pool in use (%)', color: 'var(--chart-1)' },
} satisfies ChartConfig

const WAIT_CONFIG = {
  dbWaitCount: { label: 'Pool wait count', color: 'var(--chart-2)' },
} satisfies ChartConfig

const OUTBOX_CONFIG = {
  outboxPending: { label: 'Pending', color: 'var(--chart-2)' },
  outboxRetrying: { label: 'Retrying', color: 'var(--chart-4)' },
} satisfies ChartConfig

const JOBS_CONFIG = {
  jobsQueued: { label: 'Queued', color: 'var(--chart-2)' },
  jobsRunning: { label: 'Running', color: 'var(--chart-1)' },
  jobsSucceeded: { label: 'Succeeded', color: 'var(--chart-3)' },
  jobsDead: { label: 'Dead', color: 'var(--chart-4)' },
} satisfies ChartConfig

const SYMPY_CONFIG = {
  sympyGraded: { label: 'Graded', color: 'var(--chart-3)' },
  sympyUnavailable: { label: 'Unavailable', color: 'var(--chart-4)' },
} satisfies ChartConfig

const REJECT_CONFIG = {
  rateLimitRejected: { label: 'Rate-limited', color: 'var(--chart-2)' },
  loadShedRejected: { label: 'Load-shed', color: 'var(--chart-4)' },
} satisfies ChartConfig

const REDIS_CONFIG = {
  attempted: { label: 'Attempted', color: 'var(--chart-1)' },
  succeeded: { label: 'Succeeded', color: 'var(--chart-3)' },
  errors: { label: 'Errors', color: 'var(--chart-4)' },
} satisfies ChartConfig

const LIMITER_CONFIG = {
  keys: { label: 'Tracked keys', color: 'var(--chart-1)' },
  rejected: { label: 'Rejected', color: 'var(--chart-4)' },
} satisfies ChartConfig

const WEBHOOK_CONFIG = {
  count: { label: 'Events', color: 'var(--chart-1)' },
} satisfies ChartConfig

const NOTIFICATION_CONFIG = {
  count: { label: 'Delivery rows', color: 'var(--chart-3)' },
} satisfies ChartConfig

type HistoryPoint = AdminOperations['history']['one_hour'][number]

function historySeries(points: HistoryPoint[]) {
  return points.map((point) => ({
    ...point,
    label: formatClock(point.t),
    heapMB: bytesToMB(point.heap_inuse_bytes),
    heapAllocMB: bytesToMB(point.heap_alloc_bytes),
    cacheRate: Math.round((point.cache_hit_permille / 10) * 10) / 10,
    poolPct: point.db_max_open > 0 ? Math.round((point.db_in_use / point.db_max_open) * 1000) / 10 : 0,
    outboxPending: point.outbox_pending,
    outboxRetrying: point.outbox_retrying,
  }))
}

function ChartAxis({ xKey = 'label' }: { xKey?: string }) {
  return (
    <>
      <CartesianGrid vertical={false} strokeDasharray="3 3" />
      <XAxis dataKey={xKey} tickLine={false} axisLine={false} tickMargin={8} minTickGap={24} />
      <YAxis tickLine={false} axisLine={false} width={42} />
      <ChartTooltip content={<ChartTooltipContent />} />
    </>
  )
}

export default function AdminOperations() {
  const [data, setData] = useState<AdminOperations | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [refreshKey, setRefreshKey] = useState(0)
  const [tab, setTab] = useState('overview')
  const [range, setRange] = useState('1h')

  const load = useCallback(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    adminOperations()
      .then((snapshot) => {
        if (!cancelled) setData(snapshot)
      })
      .catch((cause) => {
        if (!cancelled) setError(getErrorMessage(cause))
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
      <div className="space-y-5">
        <div className="flex items-center justify-between gap-3">
          <p className="font-mono text-[11px] leading-5 text-mathua-secondary">
            Read-only live process telemetry and stored database aggregates.
          </p>
          <Button type="button" variant="outline" size="sm" onClick={() => setRefreshKey((key) => key + 1)} disabled={loading}>
            Refresh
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

  const selectedHistory = range === '6h' ? data.history.six_hours : range === '24h' ? data.history.day : data.history.one_hour
  const series = historySeries(selectedHistory)
  const hasHistory = series.length > 0
  const primaryPool = data.database.pool.primary
  const readPool = data.database.pool.read_replica
  const cacheOutcomeTotal = data.cache.hits + data.cache.misses + data.cache.errors
  const cacheHitRate = data.cache.hits + data.cache.misses > 0 ? Math.round((data.cache.hits / (data.cache.hits + data.cache.misses)) * 1000) / 10 : 0
  const outboxBacklog = data.database.outbox.pending + data.database.outbox.retrying
  const poolPct = primaryPool && primaryPool.max_open_connections > 0 ? percentValue(primaryPool.in_use, primaryPool.max_open_connections) : 0
  const webhookRows = Object.entries(data.database.billing_webhooks.recent_outcomes)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([outcome, count]) => ({ outcome, count }))
  const notificationRows = data.database.notifications.by_channel_status.map((row) => ({
    label: `${row.channel} · ${row.status}`,
    count: row.count,
  }))
  const redisRows = data.cache.redis_commands.by_command.map((row) => ({
    command: row.command,
    attempted: row.attempted,
    succeeded: row.succeeded,
    errors: row.errors,
  }))
  const sympyTotal = data.sympy.graded_total + data.sympy.unavailable_total
  const attention: Array<{ tone: MetricTone; title: string; detail: string }> = []
  if (data.sympy.circuit_open) attention.push({ tone: 'bad', title: 'SymPy circuit is open', detail: 'Symbolic grading is bypassing the remote grader.' })
  if (data.cache.errors > 0) attention.push({ tone: 'warn', title: 'Cache errors recorded', detail: `${formatCount(data.cache.errors)} process-local cache errors in the current snapshot.` })
  if (data.database.outbox.available && data.database.outbox.retrying > 0) attention.push({ tone: 'warn', title: 'Study outbox is retrying', detail: `${formatCount(data.database.outbox.retrying)} effects are retrying.` })
  if (data.database.background_jobs.available && (data.database.background_jobs.counts.dead ?? 0) > 0) attention.push({ tone: 'bad', title: 'Background jobs are dead', detail: `${formatCount(data.database.background_jobs.counts.dead ?? 0)} durable jobs need investigation.` })
  if (primaryPool && poolPct >= 80) attention.push({ tone: poolPct >= 95 ? 'bad' : 'warn', title: 'Database pool pressure', detail: `${poolPct}% of primary pool connections are in use.` })
  const overallTone: MetricTone = attention.some((item) => item.tone === 'bad') ? 'bad' : attention.length > 0 ? 'warn' : 'good'
  const overallLabel = overallTone === 'bad' ? 'Degradation detected' : overallTone === 'warn' ? 'Attention suggested' : 'Signals clear'

  const rangePicker = (
    <RangeToggle
      value={range}
      onChange={setRange}
      options={[
        { value: '1h', label: '1h' },
        { value: '6h', label: '6h' },
        { value: '24h', label: '24h' },
      ]}
    />
  )

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-mathua-border pb-4">
        <div className="space-y-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <StatusPill tone={overallTone}>{overallLabel}</StatusPill>
            <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Generated {formatTimestamp(data.generated_at)}</span>
          </div>
          <p className="max-w-3xl font-mono text-[11px] leading-5 text-mathua-secondary">
            Live process telemetry and stored database aggregates. Read-only snapshot with sampled history.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {rangePicker}
          <Button type="button" variant="outline" size="sm" onClick={() => setRefreshKey((key) => key + 1)} disabled={loading}>
            {loading ? 'Refreshing' : 'Refresh'}
          </Button>
        </div>
      </div>

      <TabBar
        value={tab}
        onChange={setTab}
        label="Operations sections"
        tabs={[
          { value: 'overview', label: 'Overview' },
          { value: 'runtime', label: 'Process runtime' },
          { value: 'limits', label: 'Cache, limits and grading' },
          { value: 'data', label: 'Stored database aggregates' },
          { value: 'config', label: 'Configuration' },
        ]}
      />

      {tab === 'overview' && (
        <div className="space-y-6">
          <section aria-label="Health summary" className="space-y-4">
            <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
              <MetricTile
                label="Process memory"
                value={formatBytes(data.runtime.process.heap_inuse_bytes)}
                hint={`${formatCount(data.runtime.process.goroutines)} goroutines · role ${data.runtime.role}`}
                sparkline={series.map((point) => point.heapMB)}
              />
              <MetricTile
                label="Cache hit rate"
                value={cacheOutcomeTotal > 0 ? `${cacheHitRate}%` : 'No traffic'}
                hint={`${formatCount(data.cache.hits)} hits · ${formatCount(data.cache.misses)} misses`}
                tone={cacheHitRate >= 80 ? 'good' : 'neutral'}
                sparkline={series.map((point) => point.cacheRate)}
              />
              <MetricTile
                label="Database pool"
                value={primaryPool ? `${formatCount(primaryPool.in_use)} / ${formatCount(primaryPool.max_open_connections)}` : 'Unavailable'}
                hint={primaryPool ? `${poolPct}% in use · ${formatCount(primaryPool.wait_count)} waits` : 'Pool statistics unavailable'}
                tone={poolPct >= 95 ? 'bad' : poolPct >= 80 ? 'warn' : 'neutral'}
                sparkline={series.map((point) => point.poolPct)}
              />
              <MetricTile
                label="Queue pressure"
                value={data.database.outbox.available ? formatCount(outboxBacklog) : 'Unavailable'}
                hint={data.database.background_jobs.available ? `${formatCount(data.database.outbox.pending)} pending · ${formatCount(data.database.background_jobs.counts.dead ?? 0)} dead jobs` : 'Queue aggregates unavailable'}
                tone={outboxBacklog > 0 || (data.database.background_jobs.counts.dead ?? 0) > 0 ? 'warn' : 'good'}
                sparkline={series.map((point) => point.outboxPending + point.outboxRetrying)}
              />
            </div>

            <Card>
              <CardHeader className="pb-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle>Attention now</CardTitle>
                  <StatusPill tone={overallTone}>{attention.length === 0 ? 'No active signals' : `${attention.length} signal${attention.length === 1 ? '' : 's'}`}</StatusPill>
                </div>
              </CardHeader>
              <CardContent>
                {attention.length === 0 ? (
                  <p className="font-mono text-[11px] leading-5 text-mathua-muted">
                    No active degradation signals in the current snapshot. Charts below show how the process has behaved over time.
                  </p>
                ) : (
                  <div className="grid gap-3 md:grid-cols-2">
                    {attention.map((item) => (
                      <div key={item.title} className="flex items-start gap-3 border border-mathua-border bg-mathua-surface-elevated/40 p-3">
                        <span className={`mt-1 h-2 w-2 shrink-0 ${item.tone === 'bad' ? 'bg-mathua-red' : item.tone === 'warn' ? 'bg-mathua-orange' : 'bg-mathua-blue'}`} aria-hidden="true" />
                        <div>
                          <p className="font-mono text-[11px] text-mathua-primary">{item.title}</p>
                          <p className="mt-0.5 font-mono text-[10px] leading-4 text-mathua-muted">{item.detail}</p>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>
          </section>

          <section aria-label="Operational trends" className="grid gap-4 lg:grid-cols-2">
            <ChartPanel title="Process memory" value={formatBytes(data.runtime.process.heap_inuse_bytes)} takeaway="Heap in use summed across reporting replicas.">
              {hasHistory ? (
                <ChartContainer config={HEAP_CONFIG} className="h-[210px] w-full">
                  <AreaChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <Area type="monotone" dataKey="heapMB" stroke="var(--color-heapMB)" fill="var(--color-heapMB)" fillOpacity={0.16} strokeWidth={2} isAnimationActive={false} />
                  </AreaChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
            </ChartPanel>

            <ChartPanel title="Cache hit rate" value={cacheOutcomeTotal > 0 ? `${cacheHitRate}%` : 'No traffic'} takeaway="Hit rate from interval deltas across reporting replicas.">
              {hasHistory ? (
                <ChartContainer config={CACHE_RATE_CONFIG} className="h-[210px] w-full">
                  <LineChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <Line type="monotone" dataKey="cacheRate" stroke="var(--color-cacheRate)" strokeWidth={2} dot={false} isAnimationActive={false} />
                  </LineChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
            </ChartPanel>

            <ChartPanel title="Goroutines" value={formatCount(data.runtime.process.goroutines)} takeaway="Summed live goroutine count across reporting replicas.">
              {hasHistory ? (
                <ChartContainer config={GOROUTINE_CONFIG} className="h-[210px] w-full">
                  <LineChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <Line type="monotone" dataKey="goroutines" stroke="var(--color-goroutines)" strokeWidth={2} dot={false} isAnimationActive={false} />
                  </LineChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
            </ChartPanel>

            <ChartPanel title="Database pool" value={primaryPool ? `${poolPct}%` : 'Unavailable'} takeaway="In-use percentage of the primary pool over time.">
              {hasHistory ? (
                <ChartContainer config={POOL_CONFIG} className="h-[210px] w-full">
                  <AreaChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <Area type="monotone" dataKey="poolPct" stroke="var(--color-poolPct)" fill="var(--color-poolPct)" fillOpacity={0.16} strokeWidth={2} isAnimationActive={false} />
                  </AreaChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
              {primaryPool && (
                <CapacityMeter
                  label="Primary pool"
                  value={primaryPool.in_use}
                  max={primaryPool.max_open_connections}
                  detail={`${formatCount(primaryPool.in_use)} in use · ${formatCount(primaryPool.idle)} idle · ${formatCount(primaryPool.open_connections)} open`}
                  tone={poolPct >= 95 ? 'bad' : poolPct >= 80 ? 'warn' : 'neutral'}
                />
              )}
            </ChartPanel>

            <ChartPanel title="Outbox backlog" value={data.database.outbox.available ? formatCount(outboxBacklog) : 'Unavailable'} takeaway="Pending and retrying study effects; completed work is excluded so backlog stays visible.">
              {!data.database.outbox.available ? (
                <ChartEmpty>Unavailable: {data.database.outbox.error || 'this data source is unavailable.'}</ChartEmpty>
              ) : hasHistory ? (
                <ChartContainer config={OUTBOX_CONFIG} className="h-[210px] w-full">
                  <AreaChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Area type="monotone" dataKey="outboxPending" stackId="outbox" stroke="var(--color-outboxPending)" fill="var(--color-outboxPending)" fillOpacity={0.18} strokeWidth={2} isAnimationActive={false} />
                    <Area type="monotone" dataKey="outboxRetrying" stackId="outbox" stroke="var(--color-outboxRetrying)" fill="var(--color-outboxRetrying)" fillOpacity={0.18} strokeWidth={2} isAnimationActive={false} />
                  </AreaChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
              {data.database.outbox.available && (
                <CompositionBar
                  segments={[
                    { label: 'Pending', value: data.database.outbox.pending, color: 'var(--chart-2)' },
                    { label: 'Retrying', value: data.database.outbox.retrying, color: 'var(--chart-4)' },
                    { label: 'Completed', value: data.database.outbox.completed, color: 'var(--chart-3)' },
                  ]}
                />
              )}
            </ChartPanel>

            <ChartPanel title="SymPy grading" value={formatCount(sympyTotal)} takeaway="Graded and unavailable symbolic grading calls per interval.">
              {hasHistory ? (
                <ChartContainer config={SYMPY_CONFIG} className="h-[210px] w-full">
                  <AreaChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Area type="monotone" dataKey="sympyGraded" stackId="sympy" stroke="var(--color-sympyGraded)" fill="var(--color-sympyGraded)" fillOpacity={0.18} strokeWidth={2} isAnimationActive={false} />
                    <Area type="monotone" dataKey="sympyUnavailable" stackId="sympy" stroke="var(--color-sympyUnavailable)" fill="var(--color-sympyUnavailable)" fillOpacity={0.18} strokeWidth={2} isAnimationActive={false} />
                  </AreaChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
              <CompositionBar
                segments={[
                  { label: 'Graded', value: data.sympy.graded_total, color: 'var(--chart-3)' },
                  { label: 'Unavailable', value: data.sympy.unavailable_total, color: 'var(--chart-4)' },
                ]}
              />
            </ChartPanel>
          </section>
        </div>
      )}

      {tab === 'runtime' && (
        <div className="space-y-4">
          <section className="grid gap-4 lg:grid-cols-2">
            <ChartPanel title="Heap allocation over time" value={formatBytes(data.runtime.process.heap_inuse_bytes)} takeaway="Heap in use and heap allocated across reporting replicas, in MB.">
              {hasHistory ? (
                <ChartContainer config={HEAP_ALLOC_CONFIG} className="h-[230px] w-full">
                  <AreaChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Area type="monotone" dataKey="heapMB" stroke="var(--color-heapMB)" fill="var(--color-heapMB)" fillOpacity={0.14} strokeWidth={2} isAnimationActive={false} />
                    <Area type="monotone" dataKey="heapAllocMB" stroke="var(--color-heapAllocMB)" fill="var(--color-heapAllocMB)" fillOpacity={0.06} strokeWidth={1.5} isAnimationActive={false} />
                  </AreaChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
            </ChartPanel>

            <ChartPanel title="Goroutines over time" value={formatCount(data.runtime.process.goroutines)} takeaway="Process goroutines summed across reporting replicas.">
              {hasHistory ? (
                <ChartContainer config={GOROUTINE_CONFIG} className="h-[230px] w-full">
                  <LineChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <Line type="monotone" dataKey="goroutines" stroke="var(--color-goroutines)" strokeWidth={2} dot={false} isAnimationActive={false} />
                  </LineChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
            </ChartPanel>
          </section>

          <section className="grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle>Build and role</CardTitle>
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
              </CardHeader>
              <CardContent>
                <dl className="grid gap-4 sm:grid-cols-2">
                  <Fact label="Uptime" value={formatSeconds(data.runtime.process.uptime_seconds)} />
                  <Fact label="Goroutines" value={formatCount(data.runtime.process.goroutines)} />
                  <Fact label="Heap allocated" value={formatBytes(data.runtime.process.heap_alloc_bytes)} />
                  <Fact label="Heap in use" value={formatBytes(data.runtime.process.heap_inuse_bytes)} />
                  <Fact label="GC cycles" value={formatCount(data.runtime.process.gc_cycles)} />
                  <Fact label="GC pause total" value={`${data.runtime.process.gc_pause_seconds_total.toFixed(2)} s`} />
                </dl>
              </CardContent>
            </Card>
          </section>
        </div>
      )}

      {tab === 'limits' && (
        <div className="space-y-4">
          <section className="grid gap-4 lg:grid-cols-2">
            <ChartPanel title="Cache outcomes per interval" value={cacheOutcomeTotal > 0 ? `${cacheHitRate}%` : 'No traffic'} takeaway="Hits, misses and errors from process-local cache deltas.">
              {hasHistory ? (
                <ChartContainer config={CACHE_OUTCOME_CONFIG} className="h-[220px] w-full">
                  <BarChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Bar dataKey="cacheHits" stackId="cache" fill="var(--color-cacheHits)" />
                    <Bar dataKey="cacheMisses" stackId="cache" fill="var(--color-cacheMisses)" />
                    <Bar dataKey="cacheErrors" stackId="cache" fill="var(--color-cacheErrors)" />
                  </BarChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
              <CompositionBar
                segments={[
                  { label: 'Hits', value: data.cache.hits, color: 'var(--chart-3)' },
                  { label: 'Misses', value: data.cache.misses, color: 'var(--chart-1)' },
                  { label: 'Errors', value: data.cache.errors, color: 'var(--chart-4)' },
                ]}
              />
            </ChartPanel>

            <ChartPanel title="Redis operations" description="Process-local Redis client operations, not provider-billed commands." value={formatCount(data.cache.redis_commands.attempted)}>
              {!data.cache.redis_commands.available ? (
                <ChartEmpty>No Redis client is attached to this process; command counters stay empty.</ChartEmpty>
              ) : redisRows.length === 0 ? (
                <ChartEmpty>No Redis operations recorded yet.</ChartEmpty>
              ) : (
                <ChartContainer config={REDIS_CONFIG} className="h-[220px] w-full">
                  <BarChart data={redisRows} layout="vertical" margin={{ top: 4, right: 10, left: 8, bottom: 0 }}>
                    <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                    <XAxis type="number" tickLine={false} axisLine={false} />
                    <YAxis type="category" dataKey="command" width={70} tickLine={false} axisLine={false} />
                    <ChartTooltip content={<ChartTooltipContent />} />
                    <Bar dataKey="attempted" fill="var(--color-attempted)" />
                    <Bar dataKey="succeeded" fill="var(--color-succeeded)" />
                    <Bar dataKey="errors" fill="var(--color-errors)" />
                  </BarChart>
                </ChartContainer>
              )}
              <dl className="grid gap-3 sm:grid-cols-3">
                <Fact label="Attempted" value={formatCount(data.cache.redis_commands.attempted)} />
                <Fact label="Succeeded" value={formatCount(data.cache.redis_commands.succeeded)} />
                <Fact label="Errors" value={formatCount(data.cache.redis_commands.errors)} />
              </dl>
              {data.cache.redis_commands.available && redisRows.length > 0 && (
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
                        <TableCell className="text-right tabular-nums">{formatCount(row.attempted)}</TableCell>
                        <TableCell className="text-right tabular-nums">{formatCount(row.succeeded)}</TableCell>
                        <TableCell className="text-right tabular-nums">{formatCount(row.errors)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </ChartPanel>
          </section>

          <section className="grid gap-4 lg:grid-cols-2">
            <ChartPanel title="Rejected requests per interval" value={formatCount(data.rate_limit.limiters.reduce((sum, row) => sum + row.rejected, 0))} takeaway="Rate-limit and load-shed rejection deltas.">
              {hasHistory ? (
                <ChartContainer config={REJECT_CONFIG} className="h-[210px] w-full">
                  <LineChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Line type="monotone" dataKey="rateLimitRejected" stroke="var(--color-rateLimitRejected)" strokeWidth={2} dot={false} isAnimationActive={false} />
                    <Line type="monotone" dataKey="loadShedRejected" stroke="var(--color-loadShedRejected)" strokeWidth={2} dot={false} isAnimationActive={false} />
                  </LineChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
            </ChartPanel>

            <ChartPanel title="Rate limiters" value={formatCount(data.rate_limit.limiters.reduce((sum, row) => sum + row.rejected, 0))} takeaway="Tracked keys and rejections by limiter.">
              {data.rate_limit.limiters.length === 0 ? (
                <ChartEmpty>No rate limiters are attached.</ChartEmpty>
              ) : (
                <ChartContainer config={LIMITER_CONFIG} className="h-[210px] w-full">
                  <BarChart data={data.rate_limit.limiters} layout="vertical" margin={{ top: 4, right: 10, left: 12, bottom: 0 }}>
                    <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                    <XAxis type="number" tickLine={false} axisLine={false} />
                    <YAxis type="category" dataKey="name" width={82} tickLine={false} axisLine={false} />
                    <ChartTooltip content={<ChartTooltipContent />} />
                    <Bar dataKey="keys" fill="var(--color-keys)" />
                    <Bar dataKey="rejected" fill="var(--color-rejected)" />
                  </BarChart>
                </ChartContainer>
              )}
            </ChartPanel>
          </section>

          <section className="grid gap-4 lg:grid-cols-2">
            <ChartPanel title="SymPy grading history" value={formatCount(sympyTotal)} takeaway="Graded and unavailable grading calls over time.">
              {hasHistory ? (
                <ChartContainer config={SYMPY_CONFIG} className="h-[210px] w-full">
                  <AreaChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Area type="monotone" dataKey="sympyGraded" stackId="sympy" stroke="var(--color-sympyGraded)" fill="var(--color-sympyGraded)" fillOpacity={0.18} strokeWidth={2} isAnimationActive={false} />
                    <Area type="monotone" dataKey="sympyUnavailable" stackId="sympy" stroke="var(--color-sympyUnavailable)" fill="var(--color-sympyUnavailable)" fillOpacity={0.18} strokeWidth={2} isAnimationActive={false} />
                  </AreaChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
              <dl className="grid gap-3 sm:grid-cols-3">
                <Fact label="Mode" value={data.sympy.mode} />
                <Fact label="Circuit" value={data.sympy.circuit_open ? 'Open' : 'Closed'} />
                <Fact label="Pool size" value={formatCount(data.sympy.pool_size)} />
                <Fact label="Idle workers" value={formatCount(data.sympy.idle_workers)} />
                <Fact label="Queue wait" value={formatSeconds(data.sympy.queue_wait_seconds_total)} />
                <Fact label="Remote failures" value={formatCount(data.sympy.remote_failures)} />
              </dl>
            </ChartPanel>

            <ChartPanel title="Load shedding and metering" takeaway="Current request guard and buffered usage meter state.">
              <div className="space-y-5">
                <CapacityMeter
                  label="In-flight requests"
                  value={data.load_shedding.inflight}
                  max={data.load_shedding.max}
                  detail={`${formatCount(data.load_shedding.inflight)} / ${formatCount(data.load_shedding.max)}`}
                  tone={data.load_shedding.max > 0 && data.load_shedding.inflight / data.load_shedding.max >= 0.8 ? 'warn' : 'neutral'}
                />
                <dl className="grid gap-4 sm:grid-cols-2">
                  <Fact label="Rejected total" value={formatCount(data.load_shedding.rejected_total)} />
                  <Fact label="Max in-flight" value={formatCount(data.load_shedding.max)} />
                  <Fact label="Metering enabled" value={data.metering.enabled ? 'Yes' : 'No'} />
                  <Fact label="Pending keys" value={formatCount(data.metering.pending_keys)} />
                  <Fact label="Dropped" value={formatCount(data.metering.dropped)} />
                  <Fact label="Flush errors" value={formatCount(data.metering.flush_errors)} />
                  <Fact label="Last flush" value={formatTimestamp(data.metering.last_flush_at)} />
                </dl>
              </div>
            </ChartPanel>
          </section>
        </div>
      )}

      {tab === 'data' && (
        <div className="space-y-4">
          <section className="grid gap-4 lg:grid-cols-2">
            <ChartPanel title="Database pool waiters" value={primaryPool ? formatCount(primaryPool.wait_count) : 'Unavailable'} takeaway="Pool wait count over time; usage percentage is on the overview chart.">
              {hasHistory ? (
                <ChartContainer config={WAIT_CONFIG} className="h-[210px] w-full">
                  <LineChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <Line type="monotone" dataKey="dbWaitCount" stroke="var(--color-dbWaitCount)" strokeWidth={2} dot={false} isAnimationActive={false} />
                  </LineChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
              {primaryPool && (
                <CompositionBar
                  segments={[
                    { label: 'In use', value: primaryPool.in_use, color: 'var(--chart-1)' },
                    { label: 'Idle', value: primaryPool.idle, color: 'var(--chart-3)' },
                    { label: 'Headroom', value: Math.max(0, primaryPool.max_open_connections - primaryPool.open_connections), color: 'var(--chart-2)' },
                  ]}
                />
              )}
              {readPool && (
                <dl className="grid gap-3 border-t border-mathua-border pt-3 sm:grid-cols-3">
                  <Fact label="Read replica open" value={formatCount(readPool.open_connections)} />
                  <Fact label="Read replica in use" value={formatCount(readPool.in_use)} />
                  <Fact label="Read replica max" value={formatCount(readPool.max_open_connections)} />
                </dl>
              )}
            </ChartPanel>

            <ChartPanel title="Background jobs" value={data.database.background_jobs.available ? formatCount(Object.values(data.database.background_jobs.counts).reduce((sum, value) => sum + value, 0)) : 'Unavailable'} takeaway="Job status counts over time for durable extraction and integration work.">
              {hasHistory ? (
                <ChartContainer config={JOBS_CONFIG} className="h-[210px] w-full">
                  <BarChart data={series} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis />
                    <ChartLegend content={<ChartLegendContent />} />
                    <Bar dataKey="jobsQueued" stackId="jobs" fill="var(--color-jobsQueued)" />
                    <Bar dataKey="jobsRunning" stackId="jobs" fill="var(--color-jobsRunning)" />
                    <Bar dataKey="jobsSucceeded" stackId="jobs" fill="var(--color-jobsSucceeded)" />
                    <Bar dataKey="jobsDead" stackId="jobs" fill="var(--color-jobsDead)" />
                  </BarChart>
                </ChartContainer>
              ) : (
                <ChartEmpty>History starts after the first minute of background sampling.</ChartEmpty>
              )}
              {!data.database.background_jobs.available ? (
                <p className="font-mono text-[11px] text-mathua-muted">Not available: {data.database.background_jobs.error || 'this data source is unavailable.'}</p>
              ) : (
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
                        <TableCell className="text-right tabular-nums">{formatCount(data.database.background_jobs.counts[status] ?? 0)}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </ChartPanel>
          </section>

          <section className="grid gap-4 lg:grid-cols-2">
            <ChartPanel title="Notification deliveries" value={formatCount(data.database.notifications.by_channel_status.reduce((sum, row) => sum + row.count, 0))} takeaway="Delivery rows grouped by channel and status.">
              {!data.database.notifications.available ? (
                <ChartEmpty>Unavailable: {data.database.notifications.error || 'this data source is unavailable.'}</ChartEmpty>
              ) : notificationRows.length === 0 ? (
                <ChartEmpty>No delivery records have been written yet.</ChartEmpty>
              ) : (
                <ChartContainer config={NOTIFICATION_CONFIG} className="h-[220px] w-full">
                  <BarChart data={notificationRows} layout="vertical" margin={{ top: 4, right: 10, left: 20, bottom: 0 }}>
                    <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                    <XAxis type="number" tickLine={false} axisLine={false} />
                    <YAxis type="category" dataKey="label" width={110} tickLine={false} axisLine={false} />
                    <ChartTooltip content={<ChartTooltipContent />} />
                    <Bar dataKey="count" fill="var(--color-count)" />
                  </BarChart>
                </ChartContainer>
              )}
            </ChartPanel>

            <ChartPanel title="Billing webhook outcomes" description={`Counts only, last ${data.database.billing_webhooks.window_hours} hours. No learner identity or provider payload is included.`} value={formatCount(webhookRows.reduce((sum, row) => sum + row.count, 0))}>
              {!data.database.billing_webhooks.available ? (
                <ChartEmpty>Unavailable: {data.database.billing_webhooks.error || 'this data source is unavailable.'}</ChartEmpty>
              ) : webhookRows.length === 0 ? (
                <ChartEmpty>No webhook events arrived in the last {data.database.billing_webhooks.window_hours} hours.</ChartEmpty>
              ) : (
                <ChartContainer config={WEBHOOK_CONFIG} className="h-[200px] w-full">
                  <BarChart data={webhookRows} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                    <ChartAxis xKey="outcome" />
                    <Bar dataKey="count" fill="var(--color-count)" />
                  </BarChart>
                </ChartContainer>
              )}
              <dl className="grid gap-3 border-t border-mathua-border pt-3 sm:grid-cols-2">
                <Fact label="Last event type" value={data.database.billing_webhooks.last_event_type || 'None'} />
                <Fact label="Last outcome" value={data.database.billing_webhooks.last_outcome || 'None'} />
                <Fact label="Last received" value={formatTimestamp(data.database.billing_webhooks.last_received_at)} />
                <Fact label="Last occurred" value={formatTimestamp(data.database.billing_webhooks.last_occurred_at)} />
                <Fact label="Compaction candidates" value={data.database.submissions.available ? formatCount(data.database.submissions.compaction_candidates) : 'Unavailable'} />
                <Fact label="Compaction cutoff" value={data.database.submissions.available ? formatTimestamp(data.database.submissions.compaction_cutoff) : 'Unavailable'} />
              </dl>
            </ChartPanel>
          </section>

          <section className="grid gap-4 lg:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle>Database pool detail</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                {primaryPool ? (
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="Primary open" value={formatCount(primaryPool.open_connections)} />
                    <Fact label="Primary in use" value={formatCount(primaryPool.in_use)} />
                    <Fact label="Primary idle" value={formatCount(primaryPool.idle)} />
                    <Fact label="Primary max open" value={formatCount(primaryPool.max_open_connections)} />
                    <Fact label="Primary wait count" value={formatCount(primaryPool.wait_count)} />
                    <Fact label="Primary wait total" value={formatSeconds(primaryPool.wait_duration_seconds_total)} />
                    <Fact label="Max idle closed" value={formatCount(primaryPool.max_idle_closed_total)} />
                    <Fact label="Max lifetime closed" value={formatCount(primaryPool.max_lifetime_closed_total)} />
                  </dl>
                ) : (
                  <p className="font-mono text-[11px] text-mathua-muted">Unavailable: No primary pool statistics reported.</p>
                )}
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle>Provider usage imports</CardTitle>
              </CardHeader>
              <CardContent>
                {!data.database.provider_imports.available ? (
                  <p className="font-mono text-[11px] text-mathua-muted">Unavailable: {data.database.provider_imports.error || 'this data source is unavailable.'}</p>
                ) : (
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="Neon usage samples" value={formatCount(data.database.provider_imports.neon_usage_samples)} />
                    <Fact label="Neon last imported" value={formatTimestamp(data.database.provider_imports.neon_last_imported_at)} />
                    <Fact label="Neon last period end" value={data.database.provider_imports.neon_last_period_end || 'Not recorded'} />
                    <Fact label="All usage samples" value={formatCount(data.database.provider_imports.usage_samples)} />
                    <Fact label="All last imported" value={formatTimestamp(data.database.provider_imports.last_imported_at)} />
                  </dl>
                )}
              </CardContent>
            </Card>
          </section>
        </div>
      )}

      {tab === 'config' && (
        <div className="grid gap-4 lg:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle>Monthly budget</CardTitle>
            </CardHeader>
            <CardContent>
              <p className="mb-4 font-mono text-[11px] leading-5 text-mathua-secondary">{data.budget.note}</p>
              <dl className="grid gap-4 sm:grid-cols-2">
                <Fact label="Budget alert" value={data.budget.configured ? 'Configured' : 'Not configured'} />
                <Fact label="Monthly budget" value={data.budget.configured ? `$${data.budget.monthly_budget_usd.toFixed(2)}` : 'Not configured'} />
              </dl>
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Snapshot notes</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <p className="font-mono text-[11px] leading-5 text-mathua-secondary">{data.notes.redis_command_counters}</p>
              <div className="flex flex-wrap gap-2">
                <StatusPill tone={data.runtime.loadtest_mode ? 'warn' : 'neutral'}>{data.runtime.loadtest_mode ? 'Loadtest mode on' : 'Loadtest mode off'}</StatusPill>
                <StatusPill tone={data.runtime.jobs_enabled ? 'good' : 'bad'}>{data.runtime.jobs_enabled ? 'Jobs enabled' : 'Jobs disabled'}</StatusPill>
                <StatusPill tone={data.cache.redis_configured ? 'good' : 'neutral'}>{data.cache.redis_configured ? `Cache ${data.cache.mode}` : 'Redis not configured'}</StatusPill>
                <StatusPill tone={data.budget.configured ? 'good' : 'warn'}>{data.budget.configured ? 'Budget alert configured' : 'Budget alert not configured'}</StatusPill>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  )
}

function percentValue(value: number, total: number): number {
  if (!Number.isFinite(value) || !Number.isFinite(total) || total <= 0) return 0
  return Math.round((value / total) * 1000) / 10
}
