'use client'

import { useCallback, useEffect, useState } from 'react'
import { adminOperations, getErrorMessage, type AdminOperations } from '../../lib/api'
import Loading from '../Loading'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../ui/card'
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
    <p className="font-mono text-[11px] text-mathua-muted">
      Not available: {error || 'this data source is not configured.'}
    </p>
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

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="font-mono text-[11px] text-mathua-secondary">
          Read-only snapshot from this process and stored database aggregates. It does not call providers or change state.
        </p>
        <button
          type="button"
          onClick={() => setRefreshKey((key) => key + 1)}
          disabled={loading}
          className="h-8 border border-mathua-border bg-mathua-surface px-3 font-mono text-[10px] uppercase tracking-wider text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
        >
          {loading ? 'Refreshing' : 'Refresh'}
        </button>
      </div>

      {error && (
        <p role="alert" className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
          {error}
        </p>
      )}

      {!data && !error && <Loading label="LOADING OPERATIONS SNAPSHOT" />}

      {data && (
        <>
          <div className="border border-mathua-border bg-mathua-surface p-3">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Generated {timestamp(data.generated_at)} UTC
            </p>
            <p className="mt-1 font-mono text-[11px] text-mathua-secondary">{data.notes.redis_command_counters}</p>
          </div>

          <section aria-labelledby="operations-process-heading" className="space-y-3">
            <div>
              <h2 id="operations-process-heading" className="font-serif text-xl text-mathua-primary">Process runtime</h2>
              <SourceNote>Live process-local data</SourceNote>
            </div>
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
                  <CardDescription>Current Go process memory and goroutine state.</CardDescription>
                </CardHeader>
                <CardContent>
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="Uptime" value={seconds(data.runtime.process.uptime_seconds)} />
                    <Fact label="Goroutines" value={count(data.runtime.process.goroutines)} />
                    <Fact label="Heap allocated" value={bytes(data.runtime.process.heap_alloc_bytes)} />
                    <Fact label="Heap in use" value={bytes(data.runtime.process.heap_inuse_bytes)} />
                    <Fact label="GC cycles" value={count(data.runtime.process.gc_cycles)} />
                    <Fact label="GC pause total" value={`${data.runtime.process.gc_pause_seconds_total.toFixed(2)} s`} />
                  </dl>
                </CardContent>
              </Card>
            </div>
          </section>

          <section aria-labelledby="operations-limits-heading" className="space-y-3">
            <div>
              <h2 id="operations-limits-heading" className="font-serif text-xl text-mathua-primary">Cache, limits and grading</h2>
              <SourceNote>Live process-local data</SourceNote>
            </div>
            <div className="grid gap-4 lg:grid-cols-2">
              <Card>
                <CardHeader>
                  <CardTitle>Cache</CardTitle>
                  <CardDescription>
                    Process-local cache hit and error counters. Redis command counters track this process&apos;s client-level
                    operations, not provider-billed commands.
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="Mode" value={data.cache.mode} />
                    <Fact label="Redis configured" value={data.cache.redis_configured ? 'Yes' : 'No'} />
                    <Fact label="Hits" value={count(data.cache.hits)} />
                    <Fact label="Misses" value={count(data.cache.misses)} />
                    <Fact label="Errors" value={count(data.cache.errors)} />
                    <Fact label="Scope" value={data.cache.scope} />
                    <Fact label="Redis client attached" value={data.cache.redis_commands.available ? 'Yes' : 'No'} />
                    <Fact label="Redis operations attempted" value={count(data.cache.redis_commands.attempted)} />
                    <Fact label="Redis operations succeeded" value={count(data.cache.redis_commands.succeeded)} />
                    <Fact label="Redis operations errors" value={count(data.cache.redis_commands.errors)} />
                  </dl>
                  {!data.cache.redis_commands.available ? (
                    <p className="mt-4 font-mono text-[11px] text-mathua-muted">
                      No Redis client is attached to this process; command counters stay empty.
                    </p>
                  ) : data.cache.redis_commands.by_command.length === 0 ? (
                    <p className="mt-4 font-mono text-[11px] text-mathua-muted">No Redis operations recorded yet.</p>
                  ) : (
                    <div className="mt-4">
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

              <Card>
                <CardHeader>
                  <CardTitle>Rate limiting</CardTitle>
                  <CardDescription>
                    Mode: {data.rate_limit.mode}. Local override: {data.rate_limit.local_override ? 'on' : 'off'}. Key and
                    rejection counters cover this process only.
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {data.rate_limit.limiters.length === 0 ? (
                    <p className="font-mono text-[11px] text-mathua-muted">No rate limiters are attached.</p>
                  ) : (
                    <Table>
                      <TableHeader>
                        <TableRow>
                          <TableHead>Limiter</TableHead>
                          <TableHead>Backend</TableHead>
                          <TableHead className="text-right">Keys</TableHead>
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
                  )}
                </CardContent>
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle>SymPy grader</CardTitle>
                  <CardDescription>Symbolic grading mode, circuit state and cumulative wait time.</CardDescription>
                </CardHeader>
                <CardContent>
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="Mode" value={data.sympy.mode} />
                    <Fact label="Circuit" value={data.sympy.circuit_open ? 'Open' : 'Closed'} />
                    <Fact label="Pool size" value={count(data.sympy.pool_size)} />
                    <Fact label="Idle workers" value={count(data.sympy.idle_workers)} />
                    <Fact label="Graded total" value={count(data.sympy.graded_total)} />
                    <Fact label="Unavailable total" value={count(data.sympy.unavailable_total)} />
                    <Fact label="Queue wait total" value={`${data.sympy.queue_wait_seconds_total.toFixed(3)} s`} />
                    <Fact label="Remote failures" value={count(data.sympy.remote_failures)} />
                  </dl>
                </CardContent>
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle>Load shedding and metering</CardTitle>
                  <CardDescription>In-flight request guard and buffered usage meter state.</CardDescription>
                </CardHeader>
                <CardContent>
                  <dl className="grid gap-4 sm:grid-cols-2">
                    <Fact label="In-flight requests" value={count(data.load_shedding.inflight)} />
                    <Fact label="In-flight cap" value={count(data.load_shedding.max)} />
                    <Fact label="Requests shed" value={count(data.load_shedding.rejected_total)} />
                    <Fact label="Metering" value={data.metering.enabled ? 'Enabled' : 'Disabled'} />
                    <Fact label="Pending usage keys" value={count(data.metering.pending_keys)} />
                    <Fact label="Dropped increments" value={count(data.metering.dropped)} />
                    <Fact label="Flush errors" value={count(data.metering.flush_errors)} />
                    <Fact label="Last flush" value={timestamp(data.metering.last_flush_at)} />
                  </dl>
                </CardContent>
              </Card>
            </div>
          </section>

          <section aria-labelledby="operations-database-heading" className="space-y-3">
            <div>
              <h2 id="operations-database-heading" className="font-serif text-xl text-mathua-primary">Database and backlogs</h2>
              <SourceNote>Stored database aggregates</SourceNote>
            </div>
            <div className="grid gap-4 lg:grid-cols-2">
              <Card>
                <CardHeader>
                  <CardTitle>Database pool</CardTitle>
                  <CardDescription>Driver: {data.database.driver}.</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  {data.database.pool.primary ? (
                    <PoolTable label="Primary" pool={data.database.pool.primary} />
                  ) : (
                    <p className="font-mono text-[11px] text-mathua-muted">Pool statistics are not available from this store.</p>
                  )}
                  {data.database.pool.read_replica ? (
                    <PoolTable label="Read replica" pool={data.database.pool.read_replica} />
                  ) : (
                    <p className="font-mono text-[11px] text-mathua-muted">No read replica pool is configured.</p>
                  )}
                </CardContent>
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle>Study outbox and submissions</CardTitle>
                  <CardDescription>Post-answer effects waiting to drain and responses eligible for compaction.</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  {!data.database.outbox.available ? (
                    <Unavailable error={data.database.outbox.error} />
                  ) : (
                    <dl className="grid gap-4 sm:grid-cols-3">
                      <Fact label="Outbox pending" value={count(data.database.outbox.pending)} />
                      <Fact label="Pending retries" value={count(data.database.outbox.retrying)} />
                      <Fact label="Outbox completed" value={count(data.database.outbox.completed)} />
                    </dl>
                  )}
                  <div className="border-t border-mathua-border pt-3">
                    {!data.database.submissions.available ? (
                      <Unavailable error={data.database.submissions.error} />
                    ) : (
                      <dl className="grid gap-4 sm:grid-cols-2">
                        <Fact label="Compaction candidates" value={count(data.database.submissions.compaction_candidates)} />
                        <Fact label="Candidates older than" value={timestamp(data.database.submissions.compaction_cutoff)} />
                      </dl>
                    )}
                  </div>
                </CardContent>
              </Card>

              <Card>
                <CardHeader>
                  <CardTitle>Background jobs</CardTitle>
                  <CardDescription>Durable extraction and integration job queue by status.</CardDescription>
                </CardHeader>
                <CardContent>
                  {!data.database.background_jobs.available ? (
                    <Unavailable error={data.database.background_jobs.error} />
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
                            <TableCell className="text-right tabular-nums">
                              {count(data.database.background_jobs.counts[status] ?? 0)}
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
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
                  <CardDescription>Counts only, last {data.database.billing_webhooks.window_hours} hours. No learner identity or provider payload is included.</CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                  {!data.database.billing_webhooks.available ? (
                    <Unavailable error={data.database.billing_webhooks.error} />
                  ) : (
                    <>
                      {Object.keys(data.database.billing_webhooks.recent_outcomes).length === 0 ? (
                        <p className="font-mono text-[11px] text-mathua-muted">
                          No webhook events arrived in the last {data.database.billing_webhooks.window_hours} hours.
                        </p>
                      ) : (
                        <Table>
                          <TableHeader>
                            <TableRow>
                              <TableHead>Outcome</TableHead>
                              <TableHead className="text-right">Count</TableHead>
                            </TableRow>
                          </TableHeader>
                          <TableBody>
                            {Object.entries(data.database.billing_webhooks.recent_outcomes)
                              .sort(([a], [b]) => a.localeCompare(b))
                              .map(([outcome, value]) => (
                                <TableRow key={outcome}>
                                  <TableCell>{outcome}</TableCell>
                                  <TableCell className="text-right tabular-nums">{count(value)}</TableCell>
                                </TableRow>
                              ))}
                          </TableBody>
                        </Table>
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

          <section aria-labelledby="operations-config-heading" className="space-y-3">
            <div>
              <h2 id="operations-config-heading" className="font-serif text-xl text-mathua-primary">Configuration</h2>
              <SourceNote>Non-secret environment state</SourceNote>
            </div>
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
        </>
      )}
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
