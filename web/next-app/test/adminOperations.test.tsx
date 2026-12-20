import { describe, expect, it, vi, beforeEach } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import AdminOperations from '../components/admin/operations'
import { ChartContainer } from '../components/ui/chart'
import { ADMIN_ITEMS, adminActiveHref } from '../components/admin/nav'
import { AdminOperationsSchema, adminOperations, type AdminOperations as AdminOperationsData } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  adminOperations: vi.fn(),
}))

function historyPoint(overrides: Partial<AdminOperationsData['history']['one_hour'][number]> = {}) {
  return {
    t: '2026-12-19T09:59:00Z',
    replicas: 2,
    goroutines: 42,
    heap_alloc_bytes: 1048576,
    heap_inuse_bytes: 2097152,
    cache_hits: 10,
    cache_misses: 3,
    cache_errors: 0,
    cache_hit_permille: 769,
    rate_limit_rejected: 1,
    load_shed_rejected: 0,
    sympy_graded: 12,
    sympy_unavailable: 1,
    db_open: 2,
    db_in_use: 1,
    db_idle: 1,
    db_max_open: 8,
    db_wait_count: 0,
    outbox_pending: 2,
    outbox_retrying: 1,
    outbox_completed: 4,
    jobs_queued: 1,
    jobs_running: 0,
    jobs_succeeded: 5,
    jobs_dead: 1,
    ...overrides,
  }
}

function sample(overrides: Partial<AdminOperationsData> = {}): AdminOperationsData {
  return {
    generated_at: '2026-12-19T10:00:00Z',
    notes: {
      redis_command_counters:
        "Redis command counters are client-level operations by fixed command category from this process's Redis client. They exclude other replicas and are not provider-billed totals.",
    },
    runtime: {
      source: 'live_process',
      role: 'worker',
      loadtest_mode: false,
      jobs_enabled: true,
      friends_enabled: false,
      build: { version: '', commit: '22e46bdb', commit_time: '2026-12-19T09:00:00Z', modified: false, go_version: 'go1.24' },
      process: {
        uptime_seconds: 125,
        goroutines: 42,
        heap_alloc_bytes: 1048576,
        heap_inuse_bytes: 2097152,
        gc_cycles: 7,
        gc_pause_seconds_total: 0.25,
      },
    },
    cache: {
      source: 'live_process',
      mode: 'memory',
      redis_configured: false,
      hits: 10,
      misses: 3,
      errors: 0,
      scope: 'process_local',
      redis_commands: { source: 'redis_client', available: false, attempted: 0, succeeded: 0, errors: 0, by_command: [] },
    },
    rate_limit: {
      source: 'live_process',
      mode: 'local_memory',
      local_override: false,
      limiters: [{ name: 'auth', backend: 'memory', keys: 2, rejected: 1 }],
    },
    load_shedding: { source: 'live_process', inflight: 1, max: 1000, rejected_total: 0 },
    metering: { source: 'live_process', enabled: true, pending_keys: 5, dropped: 0, flush_errors: 0, last_flush_at: '2026-12-19T09:59:00Z' },
    sympy: {
      source: 'live_process',
      mode: 'remote',
      circuit_open: false,
      pool_size: 0,
      idle_workers: 0,
      graded_total: 12,
      unavailable_total: 1,
      queue_wait_seconds_total: 1.5,
      remote_failures: 0,
    },
    database: {
      source: 'database',
      driver: 'sqlite',
      pool: {
        primary: {
          open_connections: 2,
          in_use: 1,
          idle: 1,
          max_open_connections: 8,
          wait_count: 0,
          wait_duration_seconds_total: 0,
          max_idle_closed_total: 0,
          max_idle_time_closed_total: 0,
          max_lifetime_closed_total: 0,
        },
        read_replica: null,
      },
      outbox: { source: 'database', available: true, pending: 2, retrying: 1, completed: 4 },
      submissions: { source: 'database', available: true, compaction_cutoff: '2026-12-12T10:00:00Z', compaction_candidates: 3 },
      background_jobs: { source: 'database', available: true, counts: { queued: 1, running: 0, succeeded: 5, dead: 1 } },
      notifications: {
        source: 'database',
        available: true,
        by_channel_status: [{ channel: 'email', status: 'pending', count: 1 }],
      },
      billing_webhooks: {
        source: 'database',
        available: true,
        window_hours: 24,
        recent_outcomes: { applied: 2 },
        last_event_type: 'subscription.activated',
        last_outcome: 'applied',
        last_received_at: '2026-12-19T09:30:00Z',
        last_occurred_at: '2026-12-19T09:29:00Z',
      },
      provider_imports: {
        source: 'database',
        available: true,
        usage_samples: 2,
        last_imported_at: '2026-12-19T08:00:00Z',
        neon_usage_samples: 1,
        neon_last_imported_at: '2026-12-19T08:00:00Z',
        neon_last_period_end: '2026-12-18',
      },
    },
    budget: {
      source: 'configuration',
      configured: true,
      monthly_budget_usd: 425.5,
      note: 'Budget configured.',
    },
    history: {
      start_at: '2026-12-18T10:00:00Z',
      end_at: '2026-12-19T10:00:00Z',
      one_hour: [
        historyPoint({ t: '2026-12-19T09:58:00Z', heap_inuse_bytes: 2097152, goroutines: 40 }),
        historyPoint({ t: '2026-12-19T09:59:00Z', heap_inuse_bytes: 3145728, goroutines: 42 }),
      ],
      six_hours: [historyPoint()],
      day: [historyPoint()],
    },
    ...overrides,
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(adminOperations).mockResolvedValue(sample())
})

describe('admin operations navigation and schema', () => {
  it('registers Operations under Operations behind admin.access', () => {
    const item = ADMIN_ITEMS.find((entry) => entry.href === '/admin/operations')
    expect(item).toMatchObject({ label: 'Operations', perm: 'admin.access', group: 'Operations' })
    expect(adminActiveHref(ADMIN_ITEMS, '/admin/operations')).toBe('/admin/operations')
  })

  it('accepts a full snapshot and empty arrays', () => {
    expect(AdminOperationsSchema.safeParse(sample()).success).toBe(true)
    const empty = sample()
    empty.database.notifications.by_channel_status = []
    empty.database.billing_webhooks.recent_outcomes = {}
    expect(AdminOperationsSchema.safeParse(empty).success).toBe(true)
  })

  it('themes the Recharts hover cursor instead of using its default light fill', () => {
    render(
      <ChartContainer config={{ value: { label: 'Value', color: 'var(--chart-1)' } }} className="h-20 w-40">
        <div />
      </ChartContainer>,
    )
    const chart = document.querySelector('[data-chart]')
    expect(chart?.className).toContain('[&_.recharts-rectangle.recharts-tooltip-cursor]:fill-[var(--surface-elevated)]')
    expect(chart?.className).toContain('[&_.recharts-rectangle.recharts-tooltip-cursor]:opacity-60')
    expect(chart?.className).toContain('[&_.recharts-curve.recharts-tooltip-cursor]:stroke-[var(--border-strong)]')
  })
})

describe('admin operations page', () => {
  it('renders chart-first sections and sampled history across tabs', async () => {
    render(<AdminOperations />)
    await screen.findByRole('heading', { name: 'Process memory' })
    expect(screen.getByRole('heading', { name: 'Cache hit rate' })).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Outbox backlog' })).toBeTruthy()
    expect(screen.getByText(/role worker/)).toBeTruthy()
    expect(screen.getByText('1h')).toBeTruthy()

    fireEvent.click(screen.getByRole('tab', { name: 'Process runtime' }))
    expect(await screen.findByText('22e46bdb')).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Heap allocation over time' })).toBeTruthy()

    fireEvent.click(screen.getByRole('tab', { name: 'Cache, limits and grading' }))
    expect(screen.getByText(/No Redis client is attached to this process/)).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Rate limiters' })).toBeTruthy()

    fireEvent.click(screen.getByRole('tab', { name: 'Stored database aggregates' }))
    expect(screen.getByText('subscription.activated')).toBeTruthy()
    expect(screen.getByText('2026-12-18')).toBeTruthy()

    fireEvent.click(screen.getByRole('tab', { name: 'Configuration' }))
    expect(screen.getByText('$425.50')).toBeTruthy()
    expect(screen.getByText(/Redis command counters are client-level operations/)).toBeTruthy()
    expect(adminOperations).toHaveBeenCalledTimes(1)
  })

  it('renders Redis client operation counters when attached', async () => {
    const withRedis = sample()
    withRedis.cache.redis_configured = true
    withRedis.cache.mode = 'redis'
    withRedis.cache.redis_commands = {
      source: 'redis_client',
      available: true,
      attempted: 12,
      succeeded: 11,
      errors: 1,
      by_command: [
        { command: 'get', attempted: 9, succeeded: 8, errors: 1 },
        { command: 'set', attempted: 3, succeeded: 3, errors: 0 },
      ],
    }
    vi.mocked(adminOperations).mockResolvedValue(withRedis)
    render(<AdminOperations />)
    await screen.findByRole('heading', { name: 'Process memory' })
    fireEvent.click(screen.getByRole('tab', { name: 'Cache, limits and grading' }))
    expect(await screen.findByRole('heading', { name: 'Redis operations' })).toBeTruthy()
    expect(screen.getByText('get')).toBeTruthy()
    expect(screen.getByText('set')).toBeTruthy()
    expect(screen.queryByText(/No Redis client is attached/)).toBeNull()
  })

  it('shows clear empty states and unavailable sections without inventing data', async () => {
    const empty = sample()
    empty.database.notifications.by_channel_status = []
    empty.database.billing_webhooks.recent_outcomes = {}
    empty.database.outbox = { source: 'database', available: false, pending: 0, retrying: 0, completed: 0, error: 'could not read study outbox counts' }
    vi.mocked(adminOperations).mockResolvedValue(empty)
    render(<AdminOperations />)
    expect(await screen.findByText(/could not read study outbox counts/)).toBeTruthy()
    fireEvent.click(screen.getByRole('tab', { name: 'Stored database aggregates' }))
    expect(screen.getByText('No delivery records have been written yet.')).toBeTruthy()
    expect(screen.getByText(/No webhook events arrived in the last 24 hours/)).toBeTruthy()
  })

  it('shows the server error when the snapshot fails', async () => {
    vi.mocked(adminOperations).mockRejectedValue(new Error('Could not load operations snapshot'))
    render(<AdminOperations />)
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('Could not load operations snapshot')
  })
})
