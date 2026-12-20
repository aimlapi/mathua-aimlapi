import { describe, expect, it, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import AdminBillingInfrastructure from '../components/admin/billing-infrastructure'
import AdminBillingRevenue from '../components/admin/billing-revenue'
import { ADMIN_GROUPS, ADMIN_ITEMS, adminActiveHref } from '../components/admin/nav'
import { AdminInfrastructureSchema, AdminRevenueSchema, adminInfrastructure, adminRevenue } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  adminRevenue: vi.fn(),
  adminInfrastructure: vi.fn(),
}))

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(adminRevenue).mockResolvedValue({
    generated_at: '2026-12-18T12:00:00Z',
    range: { from: '2026-11-19T12:00:00Z', to: '2026-12-18T12:00:00Z', days: 30 },
    previous_range: { from: '2026-10-20T00:00:00Z', to: '2026-11-18T23:59:59Z', days: 30 },
    labels: {
      actual_provider_reported: 'Verified provider webhooks or operator imports.',
      estimated_mrr: 'Active subscriptions times the configured price list.',
      daily_series: 'One point per UTC day and currency.',
      previous_period: 'The immediately preceding window of the same length.',
      reconciliation: 'Recorded provider webhook outcomes and transaction counts for the selected window. Unpaid Paddle ready and draft checkouts remain in the Paddle dashboard.',
    },
    totals: [{
      currency: 'USD', gross_minor: 2000, refund_minor: 1000, chargeback_minor: 0,
      fee_minor: 100, net_minor: 900, payments: 2, refunds: 1, chargebacks: 0,
    }],
    previous_totals: [{
      currency: 'USD', gross_minor: 1000, refund_minor: 0, chargeback_minor: 0,
      fee_minor: 50, net_minor: 950, payments: 1, refunds: 0, chargebacks: 0,
    }],
    daily: [
      {
        day: '2026-11-19', currency: 'USD', gross_minor: 0, refund_minor: 0, chargeback_minor: 0,
        fee_minor: 0, net_minor: 0, payments: 0, refunds: 0, chargebacks: 0,
      },
      {
        day: '2026-12-18', currency: 'USD', gross_minor: 2000, refund_minor: 1000, chargeback_minor: 0,
        fee_minor: 100, net_minor: 900, payments: 2, refunds: 1, chargebacks: 0,
      },
    ],
    subscriptions: [{ price_id: 'pri_monthly', status: 'active', count: 2 }],
    mrr_estimate: {
      currency: 'USD', estimated_monthly_minor: 2000, active_subscriptions: 2,
      price_matched_subscriptions: 2, prices_configured: true, note: 'Estimate only.',
    },
    recent: [{
      id: 1, provider: 'paddle', provider_transaction_id: 'txn_1', kind: 'payment', status: 'completed',
      currency: 'USD', gross_minor: 1000, fee_minor: 50, net_minor: 950,
      occurred_at: '2026-12-18T10:00:00Z', student_id: 'stu_1', student_username: 'ada', student_name: 'Ada',
    }],
    reconciliation: {
      window: { from: '2026-11-19T12:00:00Z', to: '2026-12-18T12:00:00Z' },
      events_by_outcome: [{ outcome: 'applied', count: 2 }],
      last_webhook_received_at: '2026-12-18T11:55:00Z',
      last_webhook_occurred_at: '2026-12-18T11:54:00Z',
      transactions_by_source: [{ source: 'paddle_webhook', count: 2 }],
      transactions_by_kind_status: [{ kind: 'payment', status: 'completed', count: 2 }],
      last_transaction_occurred_at: '2026-12-18T10:00:00Z',
      subscriptions_without_recorded_payment: [{
        provider: 'paddle', provider_subscription_id: 'sub_missing',
        status: 'active', price_id: 'pri_monthly', current_period_end: '2027-01-18T00:00:00Z',
      }],
      warnings: [{
        code: 'subscriptions_without_recorded_payment', severity: 'warning',
        message: 'Active, trialing or past-due subscriptions have no recorded non-failed payment transaction for the same provider subscription id.',
        count: 1,
      }],
      notes: {
        scope: 'Recorded provider webhook outcomes and billing transaction counts for the selected UTC window.',
        unpaid_checkouts: 'Unpaid Paddle ready and draft checkouts are not stored in the Mathua database and remain in the Paddle dashboard. Captured payments, approved refunds and chargebacks recorded through verified webhooks or operator imports are the database totals.',
        subscriptions_without_recorded_payment: 'Active, trialing and past-due provider subscriptions with no recorded non-failed payment transaction for the same provider subscription id.',
      },
    },
  })
  vi.mocked(adminInfrastructure).mockResolvedValue({
    generated_at: '2026-12-18T12:00:00Z',
    range: { from: '2026-11-19T12:00:00Z', to: '2026-12-18T12:00:00Z', days: 30 },
    labels: {
      actual_provider_reported: 'Imported provider billing records.',
      estimated: 'Configured rate card times measured usage.',
      allocated_per_user: 'Estimated total divided by active users.',
      budget_tracking: 'Estimated monthly run rate compared with MATHUA_MONTHLY_BUDGET_USD. A projection, not a provider invoice. Calendar pacing shows elapsed days in the current UTC month.',
    },
    usage: {
      active_users: { free_registered: 10, plus_registered: 2, anonymous: 3, registered_total: 12 },
      totals: [],
      daily: [
        { day: '2026-12-18', metric: 'api_requests', value: 500 },
        { day: '2026-12-18', metric: 'ai_requests', value: 4 },
        { day: '2026-12-18', metric: 'ai_tokens', value: 1200 },
        { day: '2026-12-18', metric: 'quota_denials', value: 2 },
      ],
      active_daily: [
        { day: '2026-11-19', registered: 0, anonymous: 0, active: 0 },
        { day: '2026-12-18', registered: 12, anonymous: 3, active: 15 },
      ],
      gauges: [],
      summary: { api_requests: 500, ai_requests: 4, ai_tokens: 1200, db_queries: 800, quota_denials: 2 },
    },
    cost: {
      currency: 'USD',
      actual_provider_reported: { amount_minor: 12345, records: [] },
      estimated_monthly: {
        total_usd: 250.5, fixed_usd: 200.5, variable_usd: 50,
        breakdown: { fly_web: 132 }, inputs: { web_machines: 2 },
        rate_card: { FlyWebHourlyUSD: 0.0904 },
      },
      allocated_per_user: { cost_per_active_user_usd: 20.88, cost_per_paying_user_usd: 125.25 },
      monthly_budget_usd: 400,
      budget_exceeded: false,
      budget_tracking: {
        configured: true, status: 'within_budget', monthly_budget_usd: 400,
        estimated_monthly_usd: 250.5, remaining_usd: 149.5, over_budget_usd: 0,
        used_percent: 62.6, calendar_month: '2026-12', month_start: '2026-12-01',
        month_end: '2026-12-31', days_in_month: 31, days_elapsed: 19,
        days_remaining: 12, calendar_progress_percent: 61.3,
        imported_records_current_month: {
          amount_minor: 0, record_count: 0,
          note: 'Imported provider billing records fully contained in the current UTC calendar month. This is not complete provider spend.',
        },
      },
    },
    imported_usage: { sample_count: 0, providers: [] },
  })
})

describe('admin finance navigation and report contracts', () => {
  it('groups billing and infrastructure costs under Finance', () => {
    expect(ADMIN_GROUPS).toEqual(['Overview', 'Operations', 'Community', 'Finance', 'Publishing', 'Access & governance'])
    expect(ADMIN_ITEMS.filter(item => item.group === 'Finance')).toMatchObject([
      { label: 'Billing & revenue', href: '/admin/billing' },
      { label: 'Infrastructure costs', href: '/admin/billing/costs' },
    ])
    expect(ADMIN_ITEMS.filter(item => item.href.startsWith('/admin/billing')).every(item => item.group === 'Finance')).toBe(true)
    expect(ADMIN_ITEMS.filter(item => item.group === 'Access & governance').some(item => item.href.startsWith('/admin/billing'))).toBe(false)
  })

  it('marks only the most specific finance route active', () => {
    expect(adminActiveHref(ADMIN_ITEMS, '/admin/billing')).toBe('/admin/billing')
    expect(adminActiveHref(ADMIN_ITEMS, '/admin/billing/costs')).toBe('/admin/billing/costs')
  })

  it('accepts empty report arrays from the server', () => {
    const revenue = AdminRevenueSchema.safeParse({
      generated_at: '2026-12-18T12:00:00Z',
      range: { from: '2026-11-19T00:00:00Z', to: '2026-12-18T12:00:00Z', days: 30 },
      previous_range: { from: '2026-10-20T00:00:00Z', to: '2026-11-18T23:59:59Z', days: 30 },
      labels: {},
      totals: [],
      previous_totals: [],
      daily: [],
      subscriptions: [],
      mrr_estimate: {
        currency: 'USD', estimated_monthly_minor: 0, active_subscriptions: 0,
        price_matched_subscriptions: 0, prices_configured: false, note: '',
      },
      recent: [],
      reconciliation: {
        window: { from: '2026-11-19T00:00:00Z', to: '2026-12-18T12:00:00Z' },
        events_by_outcome: [],
        last_webhook_received_at: '',
        last_webhook_occurred_at: '',
        transactions_by_source: [],
        transactions_by_kind_status: [],
        last_transaction_occurred_at: '',
        subscriptions_without_recorded_payment: [],
        warnings: [],
        notes: {
          scope: 'Recorded provider webhook outcomes and billing transaction counts for the selected UTC window.',
          unpaid_checkouts: 'Unpaid Paddle ready and draft checkouts are not stored in the Mathua database and remain in the Paddle dashboard.',
          subscriptions_without_recorded_payment: 'Active, trialing and past-due provider subscriptions with no recorded non-failed payment transaction for the same provider subscription id.',
        },
      },
    })
    expect(revenue.success).toBe(true)

    const infrastructure = AdminInfrastructureSchema.safeParse({
      generated_at: '2026-12-18T12:00:00Z',
      range: { from: '2026-11-19', to: '2026-12-18', days: 30 },
      labels: {},
      usage: {
        active_users: { free_registered: 0, plus_registered: 0, anonymous: 0, registered_total: 0 },
        totals: [], daily: [], active_daily: [], gauges: [], summary: {},
      },
      cost: {
        currency: 'USD',
        actual_provider_reported: { amount_minor: 0, records: [] },
        estimated_monthly: {
          total_usd: 0, fixed_usd: 0, variable_usd: 0,
          breakdown: {}, inputs: {}, rate_card: {},
        },
        allocated_per_user: { cost_per_active_user_usd: 0, cost_per_paying_user_usd: 0 },
        monthly_budget_usd: 0,
        budget_exceeded: false,
        budget_tracking: {
          configured: false, status: 'not_configured', monthly_budget_usd: 0,
          estimated_monthly_usd: 0, remaining_usd: 0, over_budget_usd: 0, used_percent: 0,
          calendar_month: '2026-12', month_start: '2026-12-01', month_end: '2026-12-31',
          days_in_month: 31, days_elapsed: 19, days_remaining: 12, calendar_progress_percent: 61.3,
          imported_records_current_month: {
            amount_minor: 0, record_count: 0,
            note: 'Imported provider billing records fully contained in the current UTC calendar month. This is not complete provider spend.',
          },
        },
      },
    })
    expect(infrastructure.success).toBe(true)
  })
})

describe('admin finance pages', () => {
  it('shows the revenue dashboard without loading infrastructure data', async () => {
    render(<AdminBillingRevenue />)
    await screen.findByRole('heading', { name: 'Payments and revenue' })
    expect(screen.getByText('Gross payments (USD)')).toBeTruthy()
    expect(screen.getAllByText('$20.00').length).toBeGreaterThan(0)
    expect(screen.getByText('@ada')).toBeTruthy()
    expect(screen.getByText('Daily cash flow')).toBeTruthy()
    expect(screen.getByText('Cumulative net revenue')).toBeTruthy()
    expect(screen.getByText('Revenue reconciliation and webhook health')).toBeTruthy()
    expect(screen.getByText('sub_missing')).toBeTruthy()
    expect(screen.getByText('paddle_webhook')).toBeTruthy()
    expect(screen.getAllByText(/remain in the Paddle dashboard/).length).toBeGreaterThan(0)
    expect(screen.getAllByText(/no recorded non-failed payment transaction/).length).toBeGreaterThan(0)
    expect(adminRevenue).toHaveBeenCalledWith(30)
    expect(adminInfrastructure).not.toHaveBeenCalled()
  })

  it('shows a clean reconciliation state when no warnings are recorded', async () => {
    const base = await vi.mocked(adminRevenue)()
    vi.mocked(adminRevenue).mockResolvedValueOnce({
      ...base,
      reconciliation: {
        ...base.reconciliation,
        subscriptions_without_recorded_payment: [],
        warnings: [],
      },
    })
    render(<AdminBillingRevenue />)
    await screen.findByRole('heading', { name: 'Payments and revenue' })
    expect(screen.getByText(/No stale webhook events or subscriptions without recorded payment were found/)).toBeTruthy()
    expect(screen.getByText(/No active, trialing or past-due stored subscription lacks/)).toBeTruthy()
  })

  it('shows the infrastructure dashboard without loading revenue data', async () => {
    render(<AdminBillingInfrastructure />)
    await screen.findByRole('heading', { name: 'Costs and usage' })
    expect(screen.getByText('Estimated cost breakdown')).toBeTruthy()
    expect(screen.getByText('Active learners')).toBeTruthy()
    expect(screen.getAllByText('$250.50').length).toBeGreaterThan(0)
    expect(screen.getAllByText('$123.45').length).toBeGreaterThan(0)
    expect(screen.getByText(/within the configured budget/)).toBeTruthy()
    expect(screen.getByText(/No provider usage samples are imported/)).toBeTruthy()
    expect(screen.getByText(/Neon compute, Upstash Redis commands, object-storage bytes and edge egress are missing/)).toBeTruthy()
    expect(adminInfrastructure).toHaveBeenCalledWith(30)
    expect(adminRevenue).not.toHaveBeenCalled()
  })

  it('clears the Neon usage warning when a Neon provider sample is imported', async () => {
    const base = await vi.mocked(adminInfrastructure)()
    vi.mocked(adminInfrastructure).mockResolvedValueOnce({
      ...base,
      imported_usage_samples: [{
        Provider: 'neon', Resource: 'postgres', Metric: 'compute_cu_hours', Value: 2,
      }],
    })
    render(<AdminBillingInfrastructure />)
    await screen.findByRole('heading', { name: 'Costs and usage' })
    expect(screen.queryByText(/Neon compute is still missing/)).toBeNull()
    expect(screen.getByText(/1 provider usage sample imported/)).toBeTruthy()
  })

  it('shows imported Upstash usage snapshots separately from actual bills', async () => {
    const base = await vi.mocked(adminInfrastructure)()
    vi.mocked(adminInfrastructure).mockResolvedValueOnce({
      ...base,
      imported_usage_samples: [
        { Provider: 'upstash', Resource: 'redis', Metric: 'month_to_date_billing_usd' },
        { Provider: 'upstash', Resource: 'redis', Metric: 'daily_net_commands' },
      ],
      imported_usage: {
        sample_count: 2,
        providers: [{
          provider: 'upstash',
          sample_count: 2,
          latest: [
            {
              metric: 'daily_net_commands', value: 4200, unit: 'commands',
              period_start: '2026-12-19', period_end: '2026-12-19', source: 'upstash_developer_api',
            },
            {
              metric: 'month_to_date_billing_usd', value: 13.75, unit: 'USD',
              period_start: '2026-12-01', period_end: '2026-12-19', source: 'upstash_developer_api',
            },
          ],
        }],
      },
    })
    render(<AdminBillingInfrastructure />)
    await screen.findByRole('heading', { name: 'Costs and usage' })
    expect(screen.getByText('Imported provider usage')).toBeTruthy()
    expect(screen.getByText('Reported month-to-date billing')).toBeTruthy()
    expect(screen.getAllByText('$13.75').length).toBeGreaterThan(0)
    expect(screen.getByText('4.2K commands')).toBeTruthy()
    expect(screen.getAllByText('$123.45').length).toBeGreaterThan(0)
    expect(screen.getByText(/Month-to-date values are cumulative snapshots/)).toBeTruthy()
  })

  it('shows budget not configured state with calendar pacing', async () => {
    const base = await vi.mocked(adminInfrastructure)()
    vi.mocked(adminInfrastructure).mockResolvedValueOnce({
      ...base,
      cost: {
        ...base.cost,
        monthly_budget_usd: 0,
        budget_exceeded: false,
        budget_tracking: {
          ...base.cost.budget_tracking,
          configured: false,
          status: 'not_configured',
          monthly_budget_usd: 0,
          remaining_usd: 0,
          over_budget_usd: 0,
          used_percent: 0,
        },
      },
    })
    render(<AdminBillingInfrastructure />)
    await screen.findByRole('heading', { name: 'Costs and usage' })
    expect(screen.getByText('Not configured.')).toBeTruthy()
    expect(screen.getByText(/No monthly budget configured/)).toBeTruthy()
    expect(screen.getByText(/Estimated monthly run rate: \$250\.50/)).toBeTruthy()
    expect(screen.getByText(/Calendar month 2026-12/)).toBeTruthy()
    expect(screen.getByText(/day 19 of 31, 61\.3% elapsed, 12 days remaining/)).toBeTruthy()
  })

  it('shows over-budget projection, calendar facts and imported current-month records', async () => {
    const base = await vi.mocked(adminInfrastructure)()
    vi.mocked(adminInfrastructure).mockResolvedValueOnce({
      ...base,
      cost: {
        ...base.cost,
        monthly_budget_usd: 200,
        budget_exceeded: true,
        budget_tracking: {
          ...base.cost.budget_tracking,
          configured: true,
          status: 'over_budget',
          monthly_budget_usd: 200,
          estimated_monthly_usd: 250.5,
          remaining_usd: 0,
          over_budget_usd: 50.5,
          used_percent: 125.3,
          imported_records_current_month: {
            amount_minor: 1500, record_count: 2,
            note: 'Imported provider billing records fully contained in the current UTC calendar month. This is not complete provider spend.',
          },
        },
      },
    })
    render(<AdminBillingInfrastructure />)
    await screen.findByRole('heading', { name: 'Costs and usage' })
    expect(screen.getByText(/Over budget/)).toBeTruthy()
    expect(screen.getByText(/Projected estimate exceeds the configured budget by \$50\.50/)).toBeTruthy()
    expect(screen.getByText(/Budget usage compares the projected full-month run rate with the full monthly budget, not month-to-date spend\./)).toBeTruthy()
    expect(screen.getByText(/Imported provider billing records in the current month: \$15\.00 across 2 records/)).toBeTruthy()
  })
})
