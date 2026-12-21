'use client'

import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Line,
  LineChart,
  Pie,
  PieChart,
  XAxis,
  YAxis,
} from 'recharts'
import { adminLiveInfrastructure, getErrorMessage, type AdminLiveInfrastructure } from '../../lib/api'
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
  ChartEmpty,
  ChartPanel,
  Fact,
  formatClock,
  formatCount,
  RangeToggle,
  Sparkline,
  StatusPill,
  TabBar,
  type MetricTone,
} from './observability-ui'

const ERROR_LABELS: Record<string, string> = {
  timeout: 'Provider request timed out.',
  canceled: 'Provider request was canceled.',
  network_error: 'Provider could not be reached.',
  unauthorized: 'Provider rejected the server credentials.',
  not_found: 'Provider resource was not found.',
  rate_limited: 'Provider rate limit was reached.',
  upstream_error: 'Provider returned a server error.',
  http_error: 'Provider returned an unexpected HTTP status.',
  invalid_response: 'Provider response was invalid.',
  response_too_large: 'Provider response exceeded the size limit.',
  invalid_configuration: 'Provider configuration is invalid on the server.',
  partial_failure: 'Some provider requests failed; partial data is shown.',
}

function errorLabel(code: string): string {
  if (!code) return 'Provider request failed.'
  const label = ERROR_LABELS[code]
  return label ? `${label} (${code})` : code
}

function numericOrReported(value: number | null): string {
  return value === null ? 'Not reported' : value.toLocaleString()
}

function boolOrReported(value: boolean | null): string {
  return value === null ? 'Not reported' : value ? 'Yes' : 'No'
}

function listOrNone(values: string[]): string {
  return values.length === 0 ? 'None reported' : values.join(' · ')
}

function cuRange(min: number, max: number): string {
  return `${min} to ${max} CU`
}

function guestLabel(machine: AdminLiveInfrastructure['providers']['fly']['apps'][number]['machines'][number]): string {
  const parts: string[] = []
  if (machine.guest_cpu_kind) parts.push(machine.guest_cpu_kind)
  if (machine.guest_cpus > 0) parts.push(`${formatCount(machine.guest_cpus)} CPU`)
  if (machine.guest_memory_mb > 0) parts.push(`${formatCount(machine.guest_memory_mb)} MB`)
  return parts.length === 0 ? 'Not reported' : parts.join(' · ')
}

const FLEET_STATE_CONFIG = {
  started: { label: 'Started', color: 'var(--chart-3)' },
  stopped: { label: 'Stopped', color: 'var(--chart-5)' },
  other: { label: 'Other', color: 'var(--chart-2)' },
} satisfies ChartConfig

const FLEET_APP_CONFIG = {
  started: { label: 'Started', color: 'var(--chart-3)' },
  stopped: { label: 'Stopped', color: 'var(--chart-5)' },
  other: { label: 'Other', color: 'var(--chart-2)' },
} satisfies ChartConfig

const FLEET_ROLE_CONFIG = {
  started: { label: 'Started', color: 'var(--chart-3)' },
  stopped: { label: 'Stopped', color: 'var(--chart-5)' },
} satisfies ChartConfig

const FLEET_HISTORY_CONFIG = {
  flyStarted: { label: 'Started machines', color: 'var(--chart-3)' },
  flyStopped: { label: 'Stopped machines', color: 'var(--chart-5)' },
} satisfies ChartConfig

const NEON_STATE_CONFIG = {
  active: { label: 'Active', color: 'var(--chart-3)' },
  suspended: { label: 'Suspended', color: 'var(--chart-2)' },
  other: { label: 'Other', color: 'var(--chart-4)' },
} satisfies ChartConfig

const NEON_HISTORY_CONFIG = {
  neonActive: { label: 'Active endpoints', color: 'var(--chart-3)' },
  neonSuspended: { label: 'Suspended endpoints', color: 'var(--chart-2)' },
} satisfies ChartConfig

const UPSTASH_HISTORY_CONFIG = {
  upstashActive: { label: 'Database active', color: 'var(--chart-3)' },
} satisfies ChartConfig

const UPSTASH_STATE_CONFIG = {
  active: { label: 'Active', color: 'var(--chart-3)' },
  attention: { label: 'Attention', color: 'var(--chart-2)' },
} satisfies ChartConfig

function ProviderFailure({ error }: { error: string }) {
  return (
    <p role="alert" className="border border-mathua-red bg-mathua-surface p-3 font-mono text-xs text-mathua-red">
      Unavailable: {errorLabel(error)}
    </p>
  )
}

function ProviderCard({
  provider,
  configured,
  available,
  detail,
  active,
  onClick,
  sparkline,
}: {
  provider: string
  configured: boolean
  available: boolean
  detail: string
  active: boolean
  onClick: () => void
  sparkline: number[]
}) {
  const tone: MetricTone = !configured ? 'neutral' : available ? 'good' : 'bad'
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={active}
      className={`border p-4 text-left transition-colors ${
        active ? 'border-mathua-blue bg-mathua-blue-faint' : 'border-mathua-border bg-mathua-surface hover:border-mathua-blue'
      }`}
    >
      <div className="flex items-center justify-between gap-2">
        <p className="font-mono text-[11px] uppercase tracking-wider text-mathua-primary">{provider}</p>
        <StatusPill tone={tone}>{!configured ? 'Not configured' : available ? 'Available' : 'Unavailable'}</StatusPill>
      </div>
      <p className="mt-2 font-mono text-[11px] leading-5 text-mathua-secondary">{detail}</p>
      <Sparkline values={sparkline} tone={tone} />
    </button>
  )
}

function EndpointRangeBar({ min, max, ceiling }: { min: number; max: number; ceiling: number }) {
  const minPct = Math.max(0, Math.min(100, (min / ceiling) * 100))
  const maxPct = Math.max(minPct, Math.min(100, (max / ceiling) * 100))
  return (
    <div>
      <div className="flex items-baseline justify-between gap-2 font-mono text-[10px] text-mathua-muted">
        <span>CU range</span>
        <span className="text-mathua-primary tabular-nums">{cuRange(min, max)}</span>
      </div>
      <div className="relative mt-1.5 h-2 w-full overflow-hidden border border-mathua-border bg-mathua-bg">
        <div className="absolute top-0 h-full bg-mathua-blue-faint" style={{ left: `${minPct}%`, width: `${Math.max(2, maxPct - minPct)}%` }} />
        <div className="absolute top-0 h-full w-0.5 bg-mathua-blue" style={{ left: `${minPct}%` }} />
        <div className="absolute top-0 h-full w-0.5 bg-mathua-blue" style={{ left: `${Math.max(0, maxPct - 0.5)}%` }} />
      </div>
      <div className="mt-1 flex justify-between font-mono text-[9px] text-mathua-muted">
        <span>0 CU</span>
        <span>{ceiling} CU reference</span>
      </div>
    </div>
  )
}

export default function AdminLiveInfrastructure() {
  const [data, setData] = useState<AdminLiveInfrastructure | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [refreshKey, setRefreshKey] = useState(0)
  const [providerTab, setProviderTab] = useState('fly')
  const [range, setRange] = useState('24h')
  const [query, setQuery] = useState('')
  const [stateFilter, setStateFilter] = useState('all')
  const [roleFilter, setRoleFilter] = useState('all')

  const load = useCallback(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    adminLiveInfrastructure()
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

  const historySeries = useMemo(() => {
    const points = range === '7d' ? data?.history.week : data?.history.day
    return (points ?? []).map((point) => ({
      ...point,
      label: range === '7d'
        ? new Date(point.t).toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
        : formatClock(point.t),
      flyStarted: point.fly_started,
      flyStopped: point.fly_stopped,
      neonActive: point.neon_active,
      neonSuspended: point.neon_suspended,
      upstashActive: point.upstash_active ? 1 : 0,
    }))
  }, [data, range])

  if (!data) {
    return (
      <div className="space-y-5">
        <div className="flex items-center justify-between gap-3">
          <p className="font-mono text-[11px] leading-5 text-mathua-secondary">
            Read-only provider inventory and status fetched server-side.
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
        {!error && <Loading label="LOADING LIVE INFRASTRUCTURE" />}
      </div>
    )
  }

  const providers = data.providers
  const configuredProviders = [providers.fly, providers.neon, providers.upstash].filter((provider) => provider.configured).length
  const availableProviders = [providers.fly, providers.neon, providers.upstash].filter((provider) => provider.available).length
  const flyApps = providers.fly.apps.filter((app) => app.available)
  const flyRoles = providers.fly.apps_summary.by_role.map((row) => ({
    role: row.role,
    started: row.started,
    stopped: row.stopped,
    total: row.total,
  }))
  const fleetStateRows = [
    { name: 'Started', value: providers.fly.apps_summary.started, key: 'started' },
    { name: 'Stopped', value: providers.fly.apps_summary.stopped, key: 'stopped' },
    { name: 'Other', value: providers.fly.apps_summary.other, key: 'other' },
  ].filter((row) => row.value > 0)
  const fleetAppRows = providers.fly.apps.map((app) => ({
    name: app.app,
    started: app.summary.started,
    stopped: app.summary.stopped,
    other: app.summary.other,
  }))
  const neonRows = [
    { name: 'Active', value: providers.neon.summary.active, key: 'active' },
    { name: 'Suspended', value: providers.neon.summary.suspended, key: 'suspended' },
    { name: 'Other', value: providers.neon.summary.other, key: 'other' },
  ].filter((row) => row.value > 0)
  const upstashActive = providers.upstash.database?.state?.toLowerCase() === 'active'
  const upstashRows = [
    { name: 'Active', value: upstashActive ? 1 : 0, key: 'active' },
    { name: 'Attention', value: upstashActive ? 0 : 1, key: 'attention' },
  ].filter((row) => row.value > 0)

  const machineRows = providers.fly.apps.flatMap((app) =>
    app.machines.map((machine) => ({
      ...machine,
      app: app.app,
    })),
  )
  const filteredMachines = machineRows.filter((machine) => {
    const normalizedQuery = query.trim().toLowerCase()
    const matchesQuery =
      normalizedQuery === '' ||
      [machine.id, machine.region, machine.role, machine.process_group, machine.release_version, machine.image_tag, machine.app, machine.state]
        .join(' ')
        .toLowerCase()
        .includes(normalizedQuery)
    const matchesState =
      stateFilter === 'all' ||
      (stateFilter === 'started' && machine.state === 'started') ||
      (stateFilter === 'stopped' && machine.state === 'stopped') ||
      (stateFilter === 'other' && machine.state !== 'started' && machine.state !== 'stopped')
    const matchesRole = roleFilter === 'all' || machine.role === roleFilter
    return matchesQuery && matchesState && matchesRole
  })
  const rolesAvailable = Array.from(new Set(machineRows.map((machine) => machine.role))).filter(Boolean)

  const flySparkline = historySeries.map((point) => point.flyStarted)
  const neonSparkline = historySeries.map((point) => point.neonActive)
  const upstashSparkline = historySeries.map((point) => point.upstashActive)
  const rangePicker = (
    <RangeToggle
      value={range}
      onChange={setRange}
      options={[
        { value: '24h', label: '24h' },
        { value: '7d', label: '7d' },
      ]}
    />
  )

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-mathua-border pb-4">
        <div className="space-y-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <StatusPill tone={availableProviders === 3 ? 'good' : configuredProviders === 0 ? 'neutral' : 'warn'}>
              {availableProviders} / 3 providers available
            </StatusPill>
            <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Generated {new Date(data.generated_at).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })}
            </span>
          </div>
          <p className="max-w-3xl font-mono text-[11px] leading-5 text-mathua-secondary">
            Provider inventory and health fetched server-side. Read-only; this page does not change resources or plans.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {rangePicker}
          <Button type="button" variant="outline" size="sm" onClick={() => setRefreshKey((key) => key + 1)} disabled={loading}>
            {loading ? 'Refreshing' : 'Refresh'}
          </Button>
        </div>
      </div>

      {error && (
        <p role="alert" className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
          {error}
        </p>
      )}

      <section aria-label="Provider summary" className="grid gap-3 md:grid-cols-3">
        <ProviderCard
          provider="Fly machines"
          configured={providers.fly.configured}
          available={providers.fly.available}
          detail={
            providers.fly.configured
              ? `${formatCount(providers.fly.apps_summary.started)} started of ${formatCount(providers.fly.apps_summary.total)} machines across ${listOrNone(providers.fly.apps_summary.regions)}`
              : 'Not configured. Set MATHUA_LIVE_FLY_TOKEN on the server.'
          }
          active={providerTab === 'fly'}
          onClick={() => setProviderTab('fly')}
          sparkline={flySparkline}
        />
        <ProviderCard
          provider="Neon Postgres"
          configured={providers.neon.configured}
          available={providers.neon.available}
          detail={
            providers.neon.configured
              ? `${formatCount(providers.neon.summary.active)} active of ${formatCount(providers.neon.summary.total)} endpoints · ${cuRange(providers.neon.summary.min_cu, providers.neon.summary.max_cu)}`
              : 'Not configured. Set MATHUA_LIVE_NEON_API_KEY and MATHUA_LIVE_NEON_PROJECT_ID on the server.'
          }
          active={providerTab === 'neon'}
          onClick={() => setProviderTab('neon')}
          sparkline={neonSparkline}
        />
        <ProviderCard
          provider="Upstash Redis"
          configured={providers.upstash.configured}
          available={providers.upstash.available}
          detail={
            providers.upstash.configured
              ? providers.upstash.database
                ? `${providers.upstash.database.name || 'Database'} · ${providers.upstash.database.state || 'state not reported'} · plan ${providers.upstash.database.plan || 'not reported'}`
                : 'No database metadata returned.'
              : 'Not configured. Set UPSTASH_EMAIL, UPSTASH_API_KEY and UPSTASH_DATABASE_ID on the server.'
          }
          active={providerTab === 'upstash'}
          onClick={() => setProviderTab('upstash')}
          sparkline={upstashSparkline}
        />
      </section>

      <details className="border border-mathua-border bg-mathua-surface px-3 py-2">
        <summary className="cursor-pointer font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
          Provider inventory scope and data notes
        </summary>
        <div className="mt-2 space-y-1 border-t border-mathua-border pt-2">
          <p className="font-mono text-[11px] leading-5 text-mathua-secondary">{data.notes.scope}</p>
          <p className="font-mono text-[11px] leading-5 text-mathua-secondary">{data.notes.not_billing}</p>
          <p className="font-mono text-[11px] leading-5 text-mathua-secondary">{data.notes.credentials}</p>
        </div>
      </details>

      <div className="space-y-4">
        <div>
          <h2 className="font-serif text-xl text-mathua-primary">Provider inventory</h2>
          <p className="mt-1 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Live provider APIs, not imported billing</p>
        </div>
        <TabBar
          value={providerTab}
          onChange={setProviderTab}
          label="Infrastructure providers"
          tabs={[
            { value: 'fly', label: 'Fly machines' },
            { value: 'neon', label: 'Neon Postgres' },
            { value: 'upstash', label: 'Upstash Redis' },
          ]}
        />
      </div>

      {providerTab === 'fly' && (
        <div className="space-y-4">
          {!providers.fly.configured ? (
            <ChartEmpty>Not configured. Set MATHUA_LIVE_FLY_TOKEN on the server to read Fly machine inventory.</ChartEmpty>
          ) : !providers.fly.available ? (
            <ProviderFailure error={providers.fly.error} />
          ) : (
            <>
              {providers.fly.error && <ProviderFailure error={providers.fly.error} />}
              <section className="grid gap-4 lg:grid-cols-2">
                <ChartPanel title="Fleet state" value={formatCount(providers.fly.apps_summary.total)} takeaway="Current machine state across configured Fly apps.">
                  {fleetStateRows.length === 0 ? (
                    <ChartEmpty>No machines reported.</ChartEmpty>
                  ) : (
                    <ChartContainer config={FLEET_STATE_CONFIG} className="mx-auto h-[220px] w-full">
                      <PieChart>
                        <ChartTooltip content={<ChartTooltipContent nameKey="name" />} />
                        <Pie data={fleetStateRows} dataKey="value" nameKey="name" innerRadius={52} outerRadius={78} paddingAngle={2} strokeWidth={1}>
                          {fleetStateRows.map((row) => (
                            <Cell key={row.key} fill={`var(--color-${row.key})`} />
                          ))}
                        </Pie>
                        <ChartLegend content={<ChartLegendContent nameKey="name" />} />
                      </PieChart>
                    </ChartContainer>
                  )}
                </ChartPanel>

                <ChartPanel title="Fleet state by app" value={formatCount(providers.fly.apps.length)} takeaway="Started, stopped and other machines for each Fly app.">
                  {fleetAppRows.length === 0 ? (
                    <ChartEmpty>No Fly apps returned.</ChartEmpty>
                  ) : (
                    <ChartContainer config={FLEET_APP_CONFIG} className="h-[220px] w-full">
                      <BarChart data={fleetAppRows} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                        <CartesianGrid vertical={false} strokeDasharray="3 3" />
                        <XAxis dataKey="name" tickLine={false} axisLine={false} tickMargin={8} />
                        <YAxis allowDecimals={false} tickLine={false} axisLine={false} />
                        <ChartTooltip content={<ChartTooltipContent />} />
                        <ChartLegend content={<ChartLegendContent />} />
                        <Bar dataKey="started" stackId="fleet" fill="var(--color-started)" />
                        <Bar dataKey="stopped" stackId="fleet" fill="var(--color-stopped)" />
                        <Bar dataKey="other" stackId="fleet" fill="var(--color-other)" />
                      </BarChart>
                    </ChartContainer>
                  )}
                </ChartPanel>

                <ChartPanel title="Machines over time" value={`${formatCount(providers.fly.apps_summary.started)} started`} takeaway="Started and stopped machine counts from 15-minute inventory samples.">
                  {historySeries.length === 0 ? (
                    <ChartEmpty>History starts after the first 15-minute provider sample.</ChartEmpty>
                  ) : (
                    <ChartContainer config={FLEET_HISTORY_CONFIG} className="h-[220px] w-full">
                      <AreaChart data={historySeries} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                        <CartesianGrid vertical={false} strokeDasharray="3 3" />
                        <XAxis dataKey="label" tickLine={false} axisLine={false} tickMargin={8} minTickGap={24} />
                        <YAxis allowDecimals={false} tickLine={false} axisLine={false} width={38} />
                        <ChartTooltip content={<ChartTooltipContent />} />
                        <ChartLegend content={<ChartLegendContent />} />
                        <Area type="stepAfter" dataKey="flyStarted" stroke="var(--color-flyStarted)" fill="var(--color-flyStarted)" fillOpacity={0.14} strokeWidth={2} isAnimationActive={false} />
                        <Area type="stepAfter" dataKey="flyStopped" stroke="var(--color-flyStopped)" fill="var(--color-flyStopped)" fillOpacity={0.08} strokeWidth={2} isAnimationActive={false} />
                      </AreaChart>
                    </ChartContainer>
                  )}
                </ChartPanel>

                <ChartPanel title="Fleet by role" value={formatCount(flyRoles.length)} takeaway="Started and stopped machines by process role.">
                  {flyRoles.length === 0 ? (
                    <ChartEmpty>No role counts reported.</ChartEmpty>
                  ) : (
                    <ChartContainer config={FLEET_ROLE_CONFIG} className="h-[220px] w-full">
                      <BarChart data={flyRoles} layout="vertical" margin={{ top: 4, right: 10, left: 12, bottom: 0 }}>
                        <CartesianGrid horizontal={false} strokeDasharray="3 3" />
                        <XAxis type="number" allowDecimals={false} tickLine={false} axisLine={false} />
                        <YAxis type="category" dataKey="role" width={62} tickLine={false} axisLine={false} />
                        <ChartTooltip content={<ChartTooltipContent />} />
                        <Bar dataKey="started" stackId="role" fill="var(--color-started)" />
                        <Bar dataKey="stopped" stackId="role" fill="var(--color-stopped)" />
                      </BarChart>
                    </ChartContainer>
                  )}
                </ChartPanel>
              </section>

              <Card>
                <CardHeader className="pb-3">
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div>
                      <CardTitle>Machine inventory</CardTitle>
                      <p className="mt-1 font-mono text-[11px] text-mathua-secondary">
                        {formatCount(filteredMachines.length)} of {formatCount(machineRows.length)} machines shown.
                      </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      <input
                        type="search"
                        value={query}
                        onChange={(event) => setQuery(event.target.value)}
                        placeholder="Search machine, role or release"
                        aria-label="Search Fly machines"
                        className="h-8 w-56 border border-mathua-border bg-mathua-surface px-2 font-mono text-[11px] text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
                      />
                      <select
                        aria-label="Filter machine state"
                        value={stateFilter}
                        onChange={(event) => setStateFilter(event.target.value)}
                        className="h-8 border border-mathua-border bg-mathua-surface px-2 font-mono text-[11px] text-mathua-primary"
                      >
                        <option value="all">All states</option>
                        <option value="started">Started</option>
                        <option value="stopped">Stopped</option>
                        <option value="other">Other</option>
                      </select>
                      <select
                        aria-label="Filter machine role"
                        value={roleFilter}
                        onChange={(event) => setRoleFilter(event.target.value)}
                        className="h-8 border border-mathua-border bg-mathua-surface px-2 font-mono text-[11px] text-mathua-primary"
                      >
                        <option value="all">All roles</option>
                        {rolesAvailable.map((role) => (
                          <option key={role} value={role}>{role}</option>
                        ))}
                      </select>
                    </div>
                  </div>
                </CardHeader>
                <CardContent>
                  {providers.fly.apps.map((app) => (
                    <div key={app.app} className="mb-4 last:mb-0">
                      <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                        <p className="font-mono text-[11px] uppercase tracking-wider text-mathua-primary">{app.app}</p>
                        <div className="flex flex-wrap gap-2">
                          <StatusPill tone={app.available ? 'good' : 'bad'}>{app.available ? 'Reported' : 'Request failed'}</StatusPill>
                          <span className="font-mono text-[10px] text-mathua-muted">Releases {listOrNone(app.summary.release_versions)}</span>
                        </div>
                      </div>
                      {!app.available && <ProviderFailure error={app.error} />}
                      {app.available && app.machines.length === 0 && <p className="font-mono text-[11px] text-mathua-muted">No machines reported for this app.</p>}
                    </div>
                  ))}
                  {filteredMachines.length === 0 ? (
                    <ChartEmpty>No machines match the current search and filters.</ChartEmpty>
                  ) : (
                    <div className="overflow-x-auto border border-mathua-border">
                      <Table>
                        <TableHeader>
                          <TableRow>
                            <TableHead>Machine</TableHead>
                            <TableHead>State</TableHead>
                            <TableHead>Region</TableHead>
                            <TableHead>App</TableHead>
                            <TableHead>Role</TableHead>
                            <TableHead>Release</TableHead>
                            <TableHead>Image</TableHead>
                            <TableHead>Guest</TableHead>
                          </TableRow>
                        </TableHeader>
                        <TableBody>
                          {filteredMachines.map((machine) => (
                            <TableRow key={`${machine.app}-${machine.id}`}>
                              <TableCell className="font-mono text-[10px]">
                                <span className="block max-w-[140px] truncate" title={machine.id}>{machine.id || 'Not reported'}</span>
                              </TableCell>
                              <TableCell>
                                <StatusPill tone={machine.state === 'started' ? 'good' : machine.state === 'stopped' ? 'neutral' : 'warn'}>
                                  {machine.state || 'unknown'}
                                </StatusPill>
                              </TableCell>
                              <TableCell>{machine.region || 'Not reported'}</TableCell>
                              <TableCell>{machine.app}</TableCell>
                              <TableCell>{machine.role}{machine.process_group && machine.process_group !== machine.role ? ` · ${machine.process_group}` : ''}</TableCell>
                              <TableCell>{machine.release_version || 'Not reported'}</TableCell>
                              <TableCell><span className="block max-w-[180px] truncate" title={machine.image_tag}>{machine.image_tag || 'Not reported'}</span></TableCell>
                              <TableCell>{guestLabel(machine)}</TableCell>
                            </TableRow>
                          ))}
                        </TableBody>
                      </Table>
                    </div>
                  )}
                </CardContent>
              </Card>
            </>
          )}
        </div>
      )}

      {providerTab === 'neon' && (
        <div className="space-y-4">
          {!providers.neon.configured ? (
            <ChartEmpty>Not configured. Set MATHUA_LIVE_NEON_API_KEY and MATHUA_LIVE_NEON_PROJECT_ID on the server to read Neon endpoints.</ChartEmpty>
          ) : !providers.neon.available ? (
            <ProviderFailure error={providers.neon.error} />
          ) : (
            <>
              {providers.neon.error && <ProviderFailure error={providers.neon.error} />}
              <section className="grid gap-4 lg:grid-cols-2">
                <ChartPanel title="Endpoint state" value={formatCount(providers.neon.summary.total)} takeaway="Current Neon endpoint state across the configured project.">
                  {neonRows.length === 0 ? (
                    <ChartEmpty>No Neon endpoints reported for this filter.</ChartEmpty>
                  ) : (
                    <ChartContainer config={NEON_STATE_CONFIG} className="mx-auto h-[220px] w-full">
                      <PieChart>
                        <ChartTooltip content={<ChartTooltipContent nameKey="name" />} />
                        <Pie data={neonRows} dataKey="value" nameKey="name" innerRadius={52} outerRadius={78} paddingAngle={2} strokeWidth={1}>
                          {neonRows.map((row) => (
                            <Cell key={row.key} fill={`var(--color-${row.key})`} />
                          ))}
                        </Pie>
                        <ChartLegend content={<ChartLegendContent nameKey="name" />} />
                      </PieChart>
                    </ChartContainer>
                  )}
                </ChartPanel>

                <ChartPanel title="Active endpoints over time" value={formatCount(providers.neon.summary.active)} takeaway="Active and suspended endpoints from 15-minute inventory samples.">
                  {historySeries.length === 0 ? (
                    <ChartEmpty>History starts after the first 15-minute provider sample.</ChartEmpty>
                  ) : (
                    <ChartContainer config={NEON_HISTORY_CONFIG} className="h-[220px] w-full">
                      <LineChart data={historySeries} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                        <CartesianGrid vertical={false} strokeDasharray="3 3" />
                        <XAxis dataKey="label" tickLine={false} axisLine={false} tickMargin={8} minTickGap={24} />
                        <YAxis allowDecimals={false} tickLine={false} axisLine={false} width={38} />
                        <ChartTooltip content={<ChartTooltipContent />} />
                        <ChartLegend content={<ChartLegendContent />} />
                        <Line type="stepAfter" dataKey="neonActive" stroke="var(--color-neonActive)" strokeWidth={2} dot={false} isAnimationActive={false} />
                        <Line type="stepAfter" dataKey="neonSuspended" stroke="var(--color-neonSuspended)" strokeWidth={2} dot={false} isAnimationActive={false} />
                      </LineChart>
                    </ChartContainer>
                  )}
                </ChartPanel>
              </section>

              {providers.neon.consumption ? (
                <Card>
                  <CardHeader className="pb-3">
                    <div className="flex flex-wrap items-start justify-between gap-2">
                      <div>
                        <CardTitle>Compute utilization</CardTitle>
                        <p className="mt-1 text-xs text-mathua-muted">Provider-reported hourly compute usage for the selected branches.</p>
                      </div>
                      <StatusPill tone={providers.neon.consumption.available ? 'good' : 'warn'}>
                        {providers.neon.consumption.available ? 'available' : 'unavailable'}
                      </StatusPill>
                    </div>
                  </CardHeader>
                  <CardContent className="space-y-4">
                    {!providers.neon.consumption.configured ? (
                      <ChartEmpty>Neon compute utilization is not configured. Set MATHUA_LIVE_NEON_ORG_ID on the server to read hourly compute consumption.</ChartEmpty>
                    ) : !providers.neon.consumption.available ? (
                      <ProviderFailure error={providers.neon.consumption.error} />
                    ) : (
                      <>
                        <dl className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                          <Fact label="Average compute" value={`${providers.neon.consumption.average_cu} CU`} />
                          <Fact label="Configured maximum" value={`${providers.neon.consumption.max_cu} CU`} />
                          <Fact label="Utilization of max" value={`${(providers.neon.consumption.utilization_permille / 10).toFixed(1)}%`} />
                          <Fact label="Compute used" value={`${formatCount(providers.neon.consumption.compute_unit_seconds)} CU-seconds`} />
                          <Fact label="Timeframe" value={`${formatClock(providers.neon.consumption.timeframe_start)} to ${formatClock(providers.neon.consumption.timeframe_end)}`} />
                          <Fact label="Data lag" value={`${formatCount(providers.neon.consumption.data_lag_seconds)} s`} />
                          <Fact label="Metric" value={`${providers.neon.consumption.metric} (${providers.neon.consumption.granularity})`} />
                        </dl>
                        <p className="text-xs text-mathua-muted">Hourly provider-reported compute data is delayed. It is not real-time CPU utilization.</p>
                      </>
                    )}
                  </CardContent>
                </Card>
              ) : (
                <ChartEmpty>Neon compute utilization is not configured. Set MATHUA_LIVE_NEON_ORG_ID on the server to read hourly compute consumption.</ChartEmpty>
              )}

              {providers.neon.endpoints.length === 0 ? (
                <ChartEmpty>No Neon endpoints reported for this filter.</ChartEmpty>
              ) : (
                <section className="grid gap-4 md:grid-cols-2">
                  {providers.neon.endpoints.map((endpoint) => (
                    <Card key={endpoint.id}>
                      <CardHeader className="pb-3">
                        <div className="flex flex-wrap items-start justify-between gap-2">
                          <div className="min-w-0">
                            <CardTitle>{endpoint.id || 'Not reported'}</CardTitle>
                            <p className="mt-1 truncate font-mono text-[10px] text-mathua-muted" title={endpoint.branch_id}>Branch {endpoint.branch_id || 'Not reported'}</p>
                          </div>
                          <StatusPill tone={endpoint.current_state === 'active' ? 'good' : endpoint.current_state === 'suspended' ? 'warn' : 'neutral'}>
                            {endpoint.current_state || 'unknown'}
                          </StatusPill>
                        </div>
                      </CardHeader>
                      <CardContent className="space-y-4">
                        <EndpointRangeBar
                          min={endpoint.autoscaling_limit_min_cu}
                          max={endpoint.autoscaling_limit_max_cu}
                          ceiling={Math.max(16, Math.ceil(endpoint.autoscaling_limit_max_cu))}
                        />
                        <dl className="grid gap-3 sm:grid-cols-2">
                          <Fact label="Type" value={endpoint.type || 'Not reported'} />
                          <Fact label="Region" value={endpoint.region_id || 'Not reported'} />
                          <Fact label="Suspend timeout" value={`${formatCount(endpoint.suspend_timeout_seconds)} s`} />
                          <Fact label="Pooler" value={endpoint.pooler_enabled ? 'Enabled' : 'Disabled'} />
                          <Fact label="Disabled" value={endpoint.disabled ? 'Yes' : 'No'} />
                        </dl>
                      </CardContent>
                    </Card>
                  ))}
                </section>
              )}
            </>
          )}
        </div>
      )}

      {providerTab === 'upstash' && (
        <div className="space-y-4">
          {!providers.upstash.configured ? (
            <ChartEmpty>Not configured. Set UPSTASH_EMAIL, UPSTASH_API_KEY and UPSTASH_DATABASE_ID on the server to read Upstash database metadata.</ChartEmpty>
          ) : !providers.upstash.available ? (
            <ProviderFailure error={providers.upstash.error} />
          ) : providers.upstash.database === null ? (
            <ChartEmpty>No Upstash database metadata returned.</ChartEmpty>
          ) : (
            <>
              {providers.upstash.error && <ProviderFailure error={providers.upstash.error} />}
              <section className="grid gap-4 lg:grid-cols-2">
                <ChartPanel title="Database state" value={providers.upstash.database.state || 'unknown'} takeaway="Current Upstash Redis database health.">
                  {upstashRows.length === 0 ? (
                    <ChartEmpty>No Upstash state reported.</ChartEmpty>
                  ) : (
                    <ChartContainer config={UPSTASH_STATE_CONFIG} className="mx-auto h-[210px] w-full">
                      <PieChart>
                        <ChartTooltip content={<ChartTooltipContent nameKey="name" />} />
                        <Pie data={upstashRows} dataKey="value" nameKey="name" innerRadius={52} outerRadius={78} paddingAngle={2} strokeWidth={1}>
                          {upstashRows.map((row) => (
                            <Cell key={row.key} fill={`var(--color-${row.key})`} />
                          ))}
                        </Pie>
                        <ChartLegend content={<ChartLegendContent nameKey="name" />} />
                      </PieChart>
                    </ChartContainer>
                  )}
                </ChartPanel>

                <ChartPanel title="Database availability" value={upstashActive ? 'Active' : 'Attention'} takeaway="Active state from 15-minute inventory samples.">
                  {historySeries.length === 0 ? (
                    <ChartEmpty>History starts after the first 15-minute provider sample.</ChartEmpty>
                  ) : (
                    <ChartContainer config={UPSTASH_HISTORY_CONFIG} className="h-[210px] w-full">
                      <AreaChart data={historySeries} margin={{ top: 8, right: 8, left: -10, bottom: 0 }}>
                        <CartesianGrid vertical={false} strokeDasharray="3 3" />
                        <XAxis dataKey="label" tickLine={false} axisLine={false} tickMargin={8} minTickGap={24} />
                        <YAxis domain={[0, 1]} ticks={[0, 1]} tickFormatter={(value: number) => (value === 1 ? 'Active' : 'Off')} tickLine={false} axisLine={false} width={42} />
                        <ChartTooltip content={<ChartTooltipContent />} />
                        <Area type="stepAfter" dataKey="upstashActive" stroke="var(--color-upstashActive)" fill="var(--color-upstashActive)" fillOpacity={0.16} strokeWidth={2} isAnimationActive={false} />
                      </AreaChart>
                    </ChartContainer>
                  )}
                </ChartPanel>
              </section>

              <section className="grid gap-4 lg:grid-cols-3">
                <Card>
                  <CardHeader>
                    <CardTitle>Plan and limits</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <dl className="grid gap-4">
                      <Fact label="Database name" value={providers.upstash.database.name || 'Not reported'} />
                      <Fact label="Database type" value={providers.upstash.database.database_type || 'Not reported'} />
                      <Fact label="Plan" value={providers.upstash.database.plan || 'Not reported'} />
                      <Fact label="Type" value={providers.upstash.database.type || 'Not reported'} />
                      <Fact label="Max requests limit" value={numericOrReported(providers.upstash.database.max_requests_limit)} />
                      <Fact label="Max bandwidth" value={numericOrReported(providers.upstash.database.max_bandwidth)} />
                      <Fact label="Max clients" value={numericOrReported(providers.upstash.database.max_clients)} />
                      <Fact label="Max entry size" value={numericOrReported(providers.upstash.database.max_entry_size)} />
                    </dl>
                  </CardContent>
                </Card>
                <Card>
                  <CardHeader>
                    <CardTitle>Networking and security</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <dl className="grid gap-4">
                      <Fact label="State" value={providers.upstash.database.state || 'Not reported'} />
                      <Fact label="Region" value={providers.upstash.database.region || 'Not reported'} />
                      <Fact label="TLS" value={boolOrReported(providers.upstash.database.tls)} />
                      <Fact label="Production pack" value={boolOrReported(providers.upstash.database.prod_pack_enabled)} />
                    </dl>
                  </CardContent>
                </Card>
                <Card>
                  <CardHeader>
                    <CardTitle>Durability</CardTitle>
                  </CardHeader>
                  <CardContent>
                    <dl className="grid gap-4">
                      <Fact label="Eviction" value={boolOrReported(providers.upstash.database.eviction)} />
                      <Fact label="Budget" value={numericOrReported(providers.upstash.database.budget)} />
                    </dl>
                  </CardContent>
                </Card>
              </section>
            </>
          )}
        </div>
      )}

      <section className="grid gap-3 sm:grid-cols-2">
        <Card>
          <CardContent className="pt-4">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Provider coverage</p>
            <p className="mt-1 font-mono text-lg text-mathua-primary tabular-nums">{availableProviders} / 3</p>
            <p className="mt-1 font-mono text-[10px] text-mathua-muted">{configuredProviders} configured with server-side credentials</p>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="pt-4">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Billing separation</p>
            <p className="mt-1 font-mono text-[11px] leading-5 text-mathua-secondary">
              Provider bills, imported usage and cost estimates remain on Finance pages and are not mixed into this inventory.
            </p>
          </CardContent>
        </Card>
      </section>
    </div>
  )
}
