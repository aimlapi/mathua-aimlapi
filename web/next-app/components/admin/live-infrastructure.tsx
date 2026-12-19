'use client'

import { useCallback, useEffect, useState } from 'react'
import { adminLiveInfrastructure, getErrorMessage, type AdminLiveInfrastructure } from '../../lib/api'
import Loading from '../Loading'
import { Button } from '../ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../ui/card'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../ui/table'
import { EmptyState } from './billing-shared'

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

function count(value: number): string {
  return value.toLocaleString()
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
  if (machine.guest_cpus > 0) parts.push(`${count(machine.guest_cpus)} CPU`)
  if (machine.guest_memory_mb > 0) parts.push(`${count(machine.guest_memory_mb)} MB`)
  return parts.length === 0 ? 'Not reported' : parts.join(' · ')
}

function StateTag({ configured, available }: { configured: boolean; available: boolean }) {
  if (!configured) {
    return (
      <span className="border border-mathua-border px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
        Not configured
      </span>
    )
  }
  return (
    <span
      className={`border px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider ${
        available
          ? 'border-mathua-blue text-mathua-blue'
          : 'border-mathua-red text-mathua-red'
      }`}
    >
      {available ? 'Available' : 'Unavailable'}
    </span>
  )
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-w-0">
      <dt className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</dt>
      <dd className="mt-0.5 break-words font-mono text-xs text-mathua-primary tabular-nums">{value}</dd>
    </div>
  )
}

function ProviderFailure({ error }: { error: string }) {
  return (
    <p role="alert" className="border border-mathua-red bg-mathua-surface p-3 font-mono text-xs text-mathua-red">
      Unavailable: {errorLabel(error)}
    </p>
  )
}

function FlySummaryFacts({ summary }: { summary: AdminLiveInfrastructure['providers']['fly']['apps_summary'] }) {
  return (
    <dl className="grid gap-4 sm:grid-cols-3 lg:grid-cols-4">
      <Fact label="Total machines" value={count(summary.total)} />
      <Fact label="Started" value={count(summary.started)} />
      <Fact label="Stopped" value={count(summary.stopped)} />
      <Fact label="Other states" value={count(summary.other)} />
      <Fact label="Regions" value={listOrNone(summary.regions)} />
      <Fact label="Release versions" value={listOrNone(summary.release_versions)} />
      <Fact label="Images" value={listOrNone(summary.images)} />
    </dl>
  )
}

function FlyCard({ fly }: { fly: AdminLiveInfrastructure['providers']['fly'] }) {
  return (
    <Card>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <CardTitle>Fly machines</CardTitle>
          <StateTag configured={fly.configured} available={fly.available} />
        </div>
        <CardDescription>
          Read-only machine inventory per Fly app. Roles come from the process group metadata; mathua-sympy is
          classified as sympy.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-5">
        {!fly.configured ? (
          <EmptyState>
            Not configured. Set MATHUA_LIVE_FLY_TOKEN on the server to read Fly machine inventory.
          </EmptyState>
        ) : !fly.available ? (
          <ProviderFailure error={fly.error} />
        ) : (
          <>
            {fly.error && (
              <p role="alert" className="font-mono text-[11px] text-mathua-red">
                {errorLabel(fly.error)}
              </p>
            )}
            <div>
              <p className="mb-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">All Fly apps</p>
              <FlySummaryFacts summary={fly.apps_summary} />
            </div>
            {fly.apps.map((app) => (
              <div key={app.app} className="space-y-4 border-t border-mathua-border pt-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <h3 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">{app.app}</h3>
                  <span
                    className={`font-mono text-[10px] uppercase tracking-wider ${
                      app.available ? 'text-mathua-blue' : 'text-mathua-red'
                    }`}
                  >
                    {app.available ? 'Reported' : 'Request failed'}
                  </span>
                </div>
                {!app.available ? (
                  <ProviderFailure error={app.error} />
                ) : (
                  <>
                    <FlySummaryFacts summary={app.summary} />
                    <div>
                      <p className="mb-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                        Counts by role
                      </p>
                      {app.summary.by_role.length === 0 ? (
                        <p className="font-mono text-[11px] text-mathua-muted">No machines reported for this app.</p>
                      ) : (
                        <Table>
                          <TableHeader>
                            <TableRow>
                              <TableHead>Role</TableHead>
                              <TableHead className="text-right">Total</TableHead>
                              <TableHead className="text-right">Started</TableHead>
                              <TableHead className="text-right">Stopped</TableHead>
                              <TableHead className="text-right">Other</TableHead>
                            </TableRow>
                          </TableHeader>
                          <TableBody>
                            {app.summary.by_role.map((row) => (
                              <TableRow key={row.role}>
                                <TableCell>{row.role}</TableCell>
                                <TableCell className="text-right tabular-nums">{count(row.total)}</TableCell>
                                <TableCell className="text-right tabular-nums">{count(row.started)}</TableCell>
                                <TableCell className="text-right tabular-nums">{count(row.stopped)}</TableCell>
                                <TableCell className="text-right tabular-nums">{count(row.other)}</TableCell>
                              </TableRow>
                            ))}
                          </TableBody>
                        </Table>
                      )}
                    </div>
                    <div>
                      <p className="mb-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Machines</p>
                      {app.machines.length === 0 ? (
                        <p className="font-mono text-[11px] text-mathua-muted">No machines reported for this app.</p>
                      ) : (
                        <Table>
                          <TableHeader>
                            <TableRow>
                              <TableHead>Machine</TableHead>
                              <TableHead>State</TableHead>
                              <TableHead>Region</TableHead>
                              <TableHead>Role</TableHead>
                              <TableHead>Process group</TableHead>
                              <TableHead>Release</TableHead>
                              <TableHead>Image tag</TableHead>
                              <TableHead>Guest</TableHead>
                            </TableRow>
                          </TableHeader>
                          <TableBody>
                            {app.machines.map((machine) => (
                              <TableRow key={`${app.app}-${machine.id}`}>
                                <TableCell>{machine.id || 'Not reported'}</TableCell>
                                <TableCell>{machine.state || 'Not reported'}</TableCell>
                                <TableCell>{machine.region || 'Not reported'}</TableCell>
                                <TableCell>{machine.role}</TableCell>
                                <TableCell>{machine.process_group || 'Not reported'}</TableCell>
                                <TableCell>{machine.release_version || 'Not reported'}</TableCell>
                                <TableCell>{machine.image_tag || 'Not reported'}</TableCell>
                                <TableCell>{guestLabel(machine)}</TableCell>
                              </TableRow>
                            ))}
                          </TableBody>
                        </Table>
                      )}
                    </div>
                  </>
                )}
              </div>
            ))}
          </>
        )}
      </CardContent>
    </Card>
  )
}

function NeonCard({ neon }: { neon: AdminLiveInfrastructure['providers']['neon'] }) {
  return (
    <Card>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <CardTitle>Neon Postgres</CardTitle>
          <StateTag configured={neon.configured} available={neon.available} />
        </div>
        <CardDescription>
          Read-only endpoint inventory for the configured Neon project, including autoscaling range and pooler flags.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {!neon.configured ? (
          <EmptyState>
            Not configured. Set MATHUA_LIVE_NEON_API_KEY and MATHUA_LIVE_NEON_PROJECT_ID on the server to read Neon
            endpoints.
          </EmptyState>
        ) : !neon.available ? (
          <ProviderFailure error={neon.error} />
        ) : (
          <>
            <dl className="grid gap-4 sm:grid-cols-3 lg:grid-cols-5">
              <Fact label="Endpoints" value={count(neon.summary.total)} />
              <Fact label="Active" value={count(neon.summary.active)} />
              <Fact label="Suspended" value={count(neon.summary.suspended)} />
              <Fact label="Other states" value={count(neon.summary.other)} />
              <Fact label="Configured CU range" value={cuRange(neon.summary.min_cu, neon.summary.max_cu)} />
            </dl>
            {neon.endpoints.length === 0 ? (
              <p className="font-mono text-[11px] text-mathua-muted">No Neon endpoints reported for this filter.</p>
            ) : (
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Endpoint</TableHead>
                    <TableHead>Branch</TableHead>
                    <TableHead>Type</TableHead>
                    <TableHead>State</TableHead>
                    <TableHead>Region</TableHead>
                    <TableHead>CU range</TableHead>
                    <TableHead className="text-right">Suspend timeout</TableHead>
                    <TableHead>Pooler</TableHead>
                    <TableHead>Disabled</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {neon.endpoints.map((endpoint) => (
                    <TableRow key={endpoint.id}>
                      <TableCell>{endpoint.id || 'Not reported'}</TableCell>
                      <TableCell>{endpoint.branch_id || 'Not reported'}</TableCell>
                      <TableCell>{endpoint.type || 'Not reported'}</TableCell>
                      <TableCell>{endpoint.current_state || 'Not reported'}</TableCell>
                      <TableCell>{endpoint.region_id || 'Not reported'}</TableCell>
                      <TableCell>
                        {cuRange(endpoint.autoscaling_limit_min_cu, endpoint.autoscaling_limit_max_cu)}
                      </TableCell>
                      <TableCell className="text-right tabular-nums">{count(endpoint.suspend_timeout_seconds)} s</TableCell>
                      <TableCell>{endpoint.pooler_enabled ? 'Yes' : 'No'}</TableCell>
                      <TableCell>{endpoint.disabled ? 'Yes' : 'No'}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
          </>
        )}
      </CardContent>
    </Card>
  )
}

function UpstashCard({ upstash }: { upstash: AdminLiveInfrastructure['providers']['upstash'] }) {
  const database = upstash.database
  return (
    <Card>
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <CardTitle>Upstash Redis</CardTitle>
          <StateTag configured={upstash.configured} available={upstash.available} />
        </div>
        <CardDescription>
          Read-only database metadata from the Upstash Developer API with credentials hidden from the provider
          response.
        </CardDescription>
      </CardHeader>
      <CardContent>
        {!upstash.configured ? (
          <EmptyState>
            Not configured. Set UPSTASH_EMAIL, UPSTASH_API_KEY and UPSTASH_DATABASE_ID on the server to read Upstash
            database metadata.
          </EmptyState>
        ) : !upstash.available ? (
          <ProviderFailure error={upstash.error} />
        ) : database === null ? (
          <p className="font-mono text-[11px] text-mathua-muted">No Upstash database metadata returned.</p>
        ) : (
          <dl className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <Fact label="Database name" value={database.name || 'Not reported'} />
            <Fact label="Database type" value={database.database_type || 'Not reported'} />
            <Fact label="Type" value={database.type || 'Not reported'} />
            <Fact label="Plan" value={database.plan || 'Not reported'} />
            <Fact label="State" value={database.state || 'Not reported'} />
            <Fact label="Region" value={database.region || 'Not reported'} />
            <Fact label="TLS" value={boolOrReported(database.tls)} />
            <Fact label="Max requests limit" value={numericOrReported(database.max_requests_limit)} />
            <Fact label="Max bandwidth" value={numericOrReported(database.max_bandwidth)} />
            <Fact label="Max clients" value={numericOrReported(database.max_clients)} />
            <Fact label="Max entry size" value={numericOrReported(database.max_entry_size)} />
            <Fact label="Budget" value={numericOrReported(database.budget)} />
            <Fact label="Eviction" value={boolOrReported(database.eviction)} />
            <Fact label="Production pack" value={boolOrReported(database.prod_pack_enabled)} />
          </dl>
        )}
      </CardContent>
    </Card>
  )
}

export default function AdminLiveInfrastructure() {
  const [data, setData] = useState<AdminLiveInfrastructure | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [refreshKey, setRefreshKey] = useState(0)

  const load = useCallback(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    adminLiveInfrastructure()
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

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="font-mono text-[11px] text-mathua-secondary">
          Live provider metadata only. Read-only requests run server-side; credentials stay on the server.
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

      {!data && !error && <Loading label="LOADING LIVE INFRASTRUCTURE" />}

      {data && (
        <>
          <div className="space-y-1 border border-mathua-border bg-mathua-surface p-3">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Generated {data.generated_at} UTC
            </p>
            <p className="font-mono text-[11px] leading-5 text-mathua-secondary">{data.notes.scope}</p>
            <p className="font-mono text-[11px] leading-5 text-mathua-secondary">{data.notes.not_billing}</p>
            <p className="font-mono text-[11px] leading-5 text-mathua-secondary">{data.notes.credentials}</p>
          </div>

          <section aria-labelledby="live-infrastructure-heading" className="space-y-4">
            <div>
              <h2 id="live-infrastructure-heading" className="font-serif text-xl text-mathua-primary">
                Provider inventory
              </h2>
              <p className="mt-1 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                Live provider APIs, not imported billing
              </p>
            </div>
            <div className="space-y-4">
              <FlyCard fly={data.providers.fly} />
              <NeonCard neon={data.providers.neon} />
              <UpstashCard upstash={data.providers.upstash} />
            </div>
          </section>
        </>
      )}
    </div>
  )
}
