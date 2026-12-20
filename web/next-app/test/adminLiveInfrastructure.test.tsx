import { describe, expect, it, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import AdminLiveInfrastructure from '../components/admin/live-infrastructure'
import { ADMIN_ITEMS, adminActiveHref } from '../components/admin/nav'
import {
  AdminLiveInfrastructureSchema,
  adminLiveInfrastructure,
  type AdminLiveInfrastructure as AdminLiveInfrastructureData,
} from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  adminLiveInfrastructure: vi.fn(),
}))

const EMPTY_FLY_SUMMARY = {
  total: 0,
  started: 0,
  stopped: 0,
  other: 0,
  regions: [],
  release_versions: [],
  images: [],
  by_role: [],
}

function unconfiguredSample(): AdminLiveInfrastructureData {
  return {
    generated_at: '2026-12-19T10:00:00Z',
    notes: {
      scope: 'Live provider inventory and status fetched server-side from read-only provider APIs. No provider resource or plan is changed.',
      not_billing: 'Live provider metadata only. It is not provider billing, imported usage, cost estimates or per-user allocations; those remain on Finance pages.',
      credentials: 'Provider credentials are server-side only. Responses include allowlisted metadata fields, not credentials or raw provider payloads.',
    },
    providers: {
      fly: {
        configured: false,
        available: false,
        error: '',
        apps: [],
        apps_summary: EMPTY_FLY_SUMMARY,
      },
      neon: {
        configured: false,
        available: false,
        error: '',
        endpoints: [],
        summary: { total: 0, active: 0, suspended: 0, other: 0, min_cu: 0, max_cu: 0 },
      },
      upstash: {
        configured: false,
        available: false,
        error: '',
        database: null,
      },
    },
  }
}

function configuredSample(): AdminLiveInfrastructureData {
  const mathuaSummary = {
    total: 2,
    started: 1,
    stopped: 1,
    other: 0,
    regions: ['ams'],
    release_versions: ['v1200'],
    images: ['mathua:deployment-1200'],
    by_role: [
      { role: 'web', total: 2, started: 1, stopped: 1, other: 0 },
    ],
  }
  const sympySummary = {
    total: 1,
    started: 1,
    stopped: 0,
    other: 0,
    regions: ['ams'],
    release_versions: ['v1201'],
    images: ['mathua-sympy:deployment-1201'],
    by_role: [
      { role: 'sympy', total: 1, started: 1, stopped: 0, other: 0 },
    ],
  }
  return {
    generated_at: '2026-12-19T10:00:00Z',
    notes: unconfiguredSample().notes,
    providers: {
      fly: {
        configured: true,
        available: true,
        error: '',
        apps: [
          {
            app: 'mathua',
            available: true,
            error: '',
            summary: mathuaSummary,
            machines: [
              {
                id: 'm-web-1',
                state: 'started',
                region: 'ams',
                role: 'web',
                process_group: 'web',
                release_version: 'v1200',
                image_tag: 'mathua:deployment-1200',
                guest_cpu_kind: 'performance',
                guest_cpus: 2,
                guest_memory_mb: 4096,
              },
              {
                id: 'm-web-2',
                state: 'stopped',
                region: 'ams',
                role: 'web',
                process_group: 'web',
                release_version: 'v1200',
                image_tag: 'mathua:deployment-1200',
                guest_cpu_kind: 'performance',
                guest_cpus: 2,
                guest_memory_mb: 4096,
              },
            ],
          },
          {
            app: 'mathua-sympy',
            available: true,
            error: '',
            summary: sympySummary,
            machines: [
              {
                id: 'm-sympy-1',
                state: 'started',
                region: 'ams',
                role: 'sympy',
                process_group: 'sympy-worker',
                release_version: 'v1201',
                image_tag: 'mathua-sympy:deployment-1201',
                guest_cpu_kind: 'performance',
                guest_cpus: 2,
                guest_memory_mb: 4096,
              },
            ],
          },
        ],
        apps_summary: {
          total: 3,
          started: 2,
          stopped: 1,
          other: 0,
          regions: ['ams'],
          release_versions: ['v1200', 'v1201'],
          images: ['mathua-sympy:deployment-1201', 'mathua:deployment-1200'],
          by_role: [
            { role: 'sympy', total: 1, started: 1, stopped: 0, other: 0 },
            { role: 'web', total: 2, started: 1, stopped: 1, other: 0 },
          ],
        },
      },
      neon: {
        configured: true,
        available: true,
        error: '',
        endpoints: [
          {
            id: 'ep-prod',
            branch_id: 'br-prod',
            type: 'read_write',
            current_state: 'active',
            region_id: 'aws-eu-central-1',
            autoscaling_limit_min_cu: 0.25,
            autoscaling_limit_max_cu: 8,
            suspend_timeout_seconds: 0,
            pooler_enabled: false,
            disabled: false,
          },
          {
            id: 'ep-stage',
            branch_id: 'br-stage',
            type: 'read_write',
            current_state: 'suspended',
            region_id: 'aws-eu-central-1',
            autoscaling_limit_min_cu: 0.25,
            autoscaling_limit_max_cu: 4,
            suspend_timeout_seconds: 300,
            pooler_enabled: true,
            disabled: false,
          },
        ],
        summary: { total: 2, active: 1, suspended: 1, other: 0, min_cu: 0.25, max_cu: 8 },
      },
      upstash: {
        configured: true,
        available: true,
        error: '',
        database: {
          name: 'mathua-prod',
          database_type: 'Pay as You Go',
          type: 'Redis',
          plan: 'pay-as-you-go',
          state: 'active',
          region: 'eu-west-1',
          tls: true,
          max_requests_limit: 500000,
          max_bandwidth: 104857600,
          max_clients: 1000,
          max_entry_size: 1048576,
          budget: 12.5,
          eviction: false,
          prod_pack_enabled: true,
        },
      },
    },
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(adminLiveInfrastructure).mockResolvedValue(configuredSample())
})

describe('admin live infrastructure navigation and schema', () => {
  it('registers Live infrastructure under Operations behind admin.access', () => {
    const item = ADMIN_ITEMS.find((entry) => entry.href === '/admin/infrastructure')
    expect(item).toMatchObject({
      label: 'Live infrastructure',
      perm: 'admin.access',
      group: 'Operations',
    })
    expect(adminActiveHref(ADMIN_ITEMS, '/admin/infrastructure')).toBe('/admin/infrastructure')
  })

  it('accepts configured and unconfigured snapshots with non-null arrays', () => {
    expect(AdminLiveInfrastructureSchema.safeParse(configuredSample()).success).toBe(true)
    expect(AdminLiveInfrastructureSchema.safeParse(unconfiguredSample()).success).toBe(true)
  })
})

describe('admin live infrastructure page', () => {
  it('renders Fly, Neon and Upstash metadata with the billing separation notes', async () => {
    render(<AdminLiveInfrastructure />)
    await screen.findByRole('heading', { name: 'Provider inventory' })

    expect(screen.getByText(/Live provider inventory and status fetched server-side/)).toBeTruthy()
    expect(screen.getByText(/not provider billing, imported usage, cost estimates/)).toBeTruthy()
    expect(screen.getByText(/Provider credentials are server-side only/)).toBeTruthy()

    expect(screen.getAllByText('mathua-sympy').length).toBeGreaterThan(0)
    expect(screen.getByText('m-web-1')).toBeTruthy()
    expect(screen.getByText('m-sympy-1')).toBeTruthy()
    expect(screen.getAllByText('mathua:deployment-1200').length).toBeGreaterThan(0)
    expect(screen.getAllByText('sympy').length).toBeGreaterThan(0)

    expect(screen.getByText('ep-prod')).toBeTruthy()
    expect(screen.getByText('ep-stage')).toBeTruthy()
    expect(screen.getAllByText('0.25 to 8 CU').length).toBeGreaterThan(0)
    expect(screen.getByText('300 s')).toBeTruthy()

    expect(screen.getByText('mathua-prod')).toBeTruthy()
    expect(screen.getByText('Pay as You Go')).toBeTruthy()
    expect(screen.getByText('pay-as-you-go')).toBeTruthy()
    expect(screen.getByText('500,000')).toBeTruthy()
    expect(screen.getByText('1,048,576')).toBeTruthy()
    expect(screen.getByText('12.5')).toBeTruthy()
    expect(adminLiveInfrastructure).toHaveBeenCalledTimes(1)
  })

  it('renders clear not-configured states without inventing provider data', async () => {
    vi.mocked(adminLiveInfrastructure).mockResolvedValue(unconfiguredSample())
    render(<AdminLiveInfrastructure />)
    await screen.findByRole('heading', { name: 'Provider inventory' })

    expect(screen.getByText(/Not configured\. Set MATHUA_LIVE_FLY_TOKEN/)).toBeTruthy()
    expect(screen.getByText(/Not configured\. Set MATHUA_LIVE_NEON_API_KEY/)).toBeTruthy()
    expect(screen.getByText(/Not configured\. Set UPSTASH_EMAIL/)).toBeTruthy()
    expect(screen.queryByText('mathua-prod')).toBeNull()
    expect(screen.queryByText('m-web-1')).toBeNull()
  })

  it('renders safe provider error classifications', async () => {
    const failed = configuredSample()
    failed.providers.fly = {
      configured: true,
      available: false,
      error: 'unauthorized',
      apps: [],
      apps_summary: EMPTY_FLY_SUMMARY,
    }
    failed.providers.neon = {
      configured: true,
      available: false,
      error: 'timeout',
      endpoints: [],
      summary: { total: 0, active: 0, suspended: 0, other: 0, min_cu: 0, max_cu: 0 },
    }
    failed.providers.upstash = {
      configured: true,
      available: false,
      error: 'rate_limited',
      database: null,
    }
    vi.mocked(adminLiveInfrastructure).mockResolvedValue(failed)
    render(<AdminLiveInfrastructure />)
    await screen.findByRole('heading', { name: 'Provider inventory' })

    const alerts = screen.getAllByRole('alert')
    expect(alerts.some((node) => /Provider rejected the server credentials\. \(unauthorized\)/.test(node.textContent ?? ''))).toBe(true)
    expect(alerts.some((node) => /Provider request timed out\. \(timeout\)/.test(node.textContent ?? ''))).toBe(true)
    expect(alerts.some((node) => /Provider rate limit was reached\. \(rate_limited\)/.test(node.textContent ?? ''))).toBe(true)
    expect(screen.queryByText('mathua-prod')).toBeNull()
  })

  it('shows partial Fly failures beside the available app data', async () => {
    const partial = configuredSample()
    partial.providers.fly.error = 'partial_failure'
    partial.providers.fly.apps[1] = {
      app: 'mathua-sympy',
      available: false,
      error: 'not_found',
      machines: [],
      summary: EMPTY_FLY_SUMMARY,
    }
    vi.mocked(adminLiveInfrastructure).mockResolvedValue(partial)
    render(<AdminLiveInfrastructure />)
    await screen.findByRole('heading', { name: 'Provider inventory' })

    expect(screen.getByText(/Some provider requests failed; partial data is shown\. \(partial_failure\)/)).toBeTruthy()
    expect(screen.getByText(/Provider resource was not found\. \(not_found\)/)).toBeTruthy()
    expect(screen.getByText('m-web-1')).toBeTruthy()
    expect(screen.queryByText('m-sympy-1')).toBeNull()
  })

  it('shows the server error when the snapshot fails', async () => {
    vi.mocked(adminLiveInfrastructure).mockRejectedValue(new Error('Could not load live infrastructure status'))
    render(<AdminLiveInfrastructure />)
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('Could not load live infrastructure status')
  })
})
