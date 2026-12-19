'use client'

import { useCallback, useEffect, useMemo, useState } from 'react'
import {
	Area,
	AreaChart,
	Bar,
	CartesianGrid,
	ComposedChart,
	Line,
	XAxis,
	YAxis,
} from 'recharts'
import { AdminInfrastructure, adminInfrastructure, getErrorMessage } from '../../lib/api'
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
import {
	BillingHeader,
	EmptyState,
	Kpi,
	LoadingKpis,
	compact,
	money,
	number,
	usd,
} from './billing-shared'

const ACTIVE_CONFIG = {
	registered: { label: 'Registered learners', color: 'var(--chart-1)' },
	anonymous: { label: 'Anonymous guests', color: 'var(--chart-3)' },
} satisfies ChartConfig

const AI_CONFIG = {
	ai_requests: { label: 'AI requests', color: 'var(--chart-1)' },
	ai_tokens: { label: 'AI tokens', color: 'var(--chart-2)' },
} satisfies ChartConfig

const TRAFFIC_CONFIG = {
	api_requests: { label: 'API requests', color: 'var(--chart-1)' },
	quota_denials: { label: 'Quota denials', color: 'var(--chart-4)' },
} satisfies ChartConfig

const COST_LABELS: Record<string, string> = {
	fly_web: 'Fly web machines',
	fly_worker: 'Fly worker',
	fly_sympy: 'SymPy grading',
	neon_compute: 'Neon Postgres compute',
	storage: 'Storage',
	ai_input: 'AI input tokens',
	ai_output: 'AI output tokens',
}

const USAGE_METRIC_LABELS: Record<string, string> = {
	daily_net_commands: 'Commands today',
	daily_read_requests: 'Read requests today',
	daily_write_requests: 'Write requests today',
	daily_bandwidth_bytes: 'Bandwidth today',
	month_to_date_requests: 'Month-to-date requests',
	month_to_date_read_requests: 'Month-to-date read requests',
	month_to_date_write_requests: 'Month-to-date write requests',
	month_to_date_bandwidth_bytes: 'Month-to-date bandwidth',
	month_to_date_storage_bytes: 'Month-to-date storage',
	month_to_date_billing_usd: 'Reported month-to-date billing',
	current_storage_bytes: 'Current storage',
	commands: 'Commands',
	requests: 'Requests',
}

function formatUsageValue(value: number, unit: string): string {
	switch (unit.toLowerCase()) {
		case 'usd':
			return usd(value)
		case 'bytes':
			return `${compact(value)} bytes`
		default:
			return `${compact(value)} ${unit}`
	}
}

function usageMetricLabel(metric: string): string {
	return USAGE_METRIC_LABELS[metric] ?? metric.replace(/_/g, ' ')
}

function recordValue(row: unknown, keys: string[]): unknown {
	if (!row || typeof row !== 'object') return undefined
	const record = row as Record<string, unknown>
	for (const key of keys) {
		if (key in record) return record[key]
	}
	return undefined
}

function textValue(row: unknown, keys: string[]): string {
	const v = recordValue(row, keys)
	return typeof v === 'string' ? v : ''
}

function numberValue(row: unknown, keys: string[]): number {
	const v = recordValue(row, keys)
	return typeof v === 'number' ? v : Number(v) || 0
}

type UsagePoint = AdminInfrastructure['usage']['daily'][number]

function usageMetric(point: UsagePoint): { day: string; metric: string; value: number } {
	return {
		day: point.day ?? point.Day ?? '',
		metric: point.metric ?? point.Metric ?? '',
		value: point.value ?? point.Value ?? 0,
	}
}

export default function AdminBillingInfrastructure() {
	const [days, setDays] = useState(30)
	const [refreshKey, setRefreshKey] = useState(0)
	const [infra, setInfra] = useState<AdminInfrastructure | null>(null)
	const [error, setError] = useState('')
	const [loading, setLoading] = useState(true)

	const load = useCallback((windowDays: number) => {
		let cancelled = false
		setLoading(true)
		setError('')
		adminInfrastructure(windowDays)
			.then((i) => {
				if (!cancelled) setInfra(i)
			})
			.catch((e) => {
				if (!cancelled) setError(getErrorMessage(e))
			})
			.finally(() => {
				if (!cancelled) setLoading(false)
			})
		return () => { cancelled = true }
	}, [])

	useEffect(() => load(days), [days, refreshKey, load])

	const usageSeries = useMemo(() => {
		if (!infra) return []
		const byDay = new Map<string, Record<string, number>>()
		for (const raw of infra.usage.daily) {
			const point = usageMetric(raw)
			if (!point.day || !point.metric) continue
			const row = byDay.get(point.day) ?? {}
			row[point.metric] = (row[point.metric] ?? 0) + point.value
			byDay.set(point.day, row)
		}
		return infra.usage.active_daily.map((active) => {
			const metrics = byDay.get(active.day) ?? {}
			return {
				day: active.day.slice(5),
				registered: active.registered,
				anonymous: active.anonymous,
				api_requests: metrics.api_requests ?? 0,
				ai_requests: metrics.ai_requests ?? 0,
				ai_tokens: metrics.ai_tokens ?? 0,
				quota_denials: metrics.quota_denials ?? 0,
				db_queries: metrics.db_queries ?? 0,
			}
		})
	}, [infra])

	const usageHasActivity = usageSeries.some((row) => row.api_requests > 0 || row.ai_requests > 0 || row.registered > 0 || row.anonymous > 0)

	const costRows = useMemo(() => {
		const breakdown = infra?.cost.estimated_monthly.breakdown ?? {}
		return Object.entries(breakdown)
			.map(([key, value]) => ({ key, label: COST_LABELS[key] ?? key.replace(/_/g, ' '), value }))
			.sort((a, b) => b.value - a.value)
	}, [infra])

	const maxCost = Math.max(0, ...costRows.map((row) => row.value))
	const billRecords = infra?.cost.actual_provider_reported.records ?? []
	const importedUsageSamples = infra?.imported_usage_samples ?? []
	const importedUsageProviders = infra?.imported_usage?.providers ?? []
	const hasNeonUsageSample = importedUsageSamples.some((sample) => {
		const provider = textValue(sample, ['Provider', 'provider']).toLowerCase()
		const resource = textValue(sample, ['Resource', 'resource']).toLowerCase()
		const metric = textValue(sample, ['Metric', 'metric']).toLowerCase()
		return provider === 'neon' && resource === 'postgres' && (metric === 'compute_cu_hours' || metric === 'compute_cu_seconds')
	})
	const hasUpstashUsageSample = importedUsageSamples.some((sample) => {
		const provider = textValue(sample, ['Provider', 'provider']).toLowerCase()
		const resource = textValue(sample, ['Resource', 'resource']).toLowerCase()
		return provider === 'upstash' && resource === 'redis'
	})
	const budget = infra?.cost.budget_tracking
	const budgetAheadOfPace = Boolean(
		budget?.configured && budget.used_percent > budget.calendar_progress_percent,
	)

	return (
		<div className="space-y-8">
			<BillingHeader
				rangeLabel={infra ? `${infra.range.from} to ${infra.range.to} UTC` : 'Loading reporting window'}
				generatedAt={infra?.generated_at}
				days={days}
				onDays={setDays}
				loading={loading}
				onRefresh={() => setRefreshKey((k) => k + 1)}
			/>

			{error && (
				<p role="alert" className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
					{error}
				</p>
			)}

			{loading && !infra && <LoadingKpis />}

			{infra && (
				<>
					<Card>
						<CardContent className="flex flex-wrap items-center gap-3 p-3">
							<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Reporting notes</p>
							<p className="font-mono text-[11px] leading-5 text-mathua-secondary">{infra.labels.estimated}</p>
							<p className="font-mono text-[11px] leading-5 text-mathua-secondary">{infra.labels.actual_provider_reported}</p>
							<p className="font-mono text-[11px] leading-5 text-mathua-secondary">{infra.labels.imported_provider_usage}</p>
							{infra.labels.budget_tracking && (
								<p className="font-mono text-[11px] leading-5 text-mathua-secondary">{infra.labels.budget_tracking}</p>
							)}
							<p className="font-mono text-[11px] leading-5 text-mathua-muted">{infra.labels.allocated_per_user}</p>
							{importedUsageSamples.length === 0 && (
								<div className="w-full border-t border-mathua-border pt-2">
									<p className="font-mono text-[11px] leading-5 text-mathua-secondary">
										No provider usage samples are imported for this window. Neon compute, Upstash Redis commands, object-storage bytes and edge egress are missing from the cost estimate until imported.
									</p>
								</div>
							)}
							{importedUsageSamples.length > 0 && !hasNeonUsageSample && (
								<div className="w-full border-t border-mathua-border pt-2">
									<p className="font-mono text-[11px] leading-5 text-mathua-secondary">
										Neon compute is still missing from the cost estimate until a Neon Postgres usage sample is imported for this window.
									</p>
								</div>
							)}
							{importedUsageSamples.length > 0 && !hasUpstashUsageSample && (
								<div className="w-full border-t border-mathua-border pt-2">
									<p className="font-mono text-[11px] leading-5 text-mathua-secondary">
										Upstash Redis usage is not imported for this window. Provider command and billing snapshots appear here only after an operator runs the Upstash importer.
									</p>
								</div>
							)}
							{importedUsageSamples.length > 0 && hasNeonUsageSample && (
								<div className="w-full border-t border-mathua-border pt-2">
									<p className="font-mono text-[11px] leading-5 text-mathua-muted">
										{number(importedUsageSamples.length)} provider usage sample{importedUsageSamples.length === 1 ? '' : 's'} imported for this window. Object-storage bytes and edge egress still require their own provider usage samples.
									</p>
								</div>
							)}
						</CardContent>
					</Card>
					<section aria-labelledby="infra-heading" className="space-y-4">
						<div>
							<h2 id="infra-heading" className="font-serif text-2xl text-mathua-primary">Costs and usage</h2>
							<p className="mt-1 font-mono text-[11px] text-mathua-secondary">Estimated provider costs, imported provider bills and measured resource use. Estimates and allocations are labelled separately from actual provider-reported amounts.</p>
						</div>

						<div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
							<Kpi
								label="Estimated monthly cost"
								value={usd(infra.cost.estimated_monthly.total_usd)}
								hint={`Fixed ${usd(infra.cost.estimated_monthly.fixed_usd)} · Variable ${usd(infra.cost.estimated_monthly.variable_usd)}`}
							/>
							<Kpi
								label="Actual provider bills"
								value={money(infra.cost.actual_provider_reported.amount_minor, infra.cost.currency)}
								hint={`${number(billRecords.length)} imported record${billRecords.length === 1 ? '' : 's'}`}
							/>
							<Kpi
								label="Cost per active user"
								value={usd(infra.cost.allocated_per_user.cost_per_active_user_usd)}
								hint="Estimated allocation, not a provider charge"
							/>
							<Kpi
								label="Cost per paying user"
								value={usd(infra.cost.allocated_per_user.cost_per_paying_user_usd)}
								hint="Estimated allocation, not a provider charge"
							/>
						</div>

						<Card>
							<CardHeader>
								<CardTitle>Monthly budget</CardTitle>
								<CardDescription>
									{infra.labels.budget_tracking ?? infra.labels.estimated}
								</CardDescription>
							</CardHeader>
							<CardContent>
								{budget?.configured ? (
									<>
										<div className="flex flex-wrap items-baseline justify-between gap-2">
											<p className="font-mono text-sm text-mathua-primary tabular-nums">
												{usd(budget.estimated_monthly_usd)} estimated monthly run rate <span className="text-mathua-muted">of {usd(budget.monthly_budget_usd)} budget</span>
											</p>
											<p className={`font-mono text-[11px] ${budget.status === 'over_budget' ? 'text-mathua-red' : 'text-mathua-secondary'}`}>
												{budget.used_percent.toFixed(1)}% of budget (projected) · {budget.status === 'over_budget' ? 'Over budget' : 'Within budget'}
											</p>
										</div>
										<div className="mt-3 h-2 w-full overflow-hidden bg-mathua-surface-elevated">
											<div
												className={`h-full ${budget.status === 'over_budget' ? 'bg-mathua-red' : 'bg-mathua-blue'}`}
												style={{ width: `${Math.min(100, Math.max(0, budget.used_percent))}%` }}
											/>
										</div>
										<p className={`mt-3 font-mono text-[11px] ${budget.status === 'over_budget' ? 'text-mathua-red' : 'text-mathua-secondary'}`}>
											{budget.status === 'over_budget'
												? `Projected estimate exceeds the configured budget by ${usd(budget.over_budget_usd)}. This is an estimate, not actual provider spend.`
												: `Projected estimate is within the configured budget, with ${usd(budget.remaining_usd)} remaining. This is an estimate, not actual provider spend.`}
										</p>
										<div className="mt-3 space-y-1 border-t border-mathua-border pt-3 font-mono text-[11px] leading-5 text-mathua-secondary">
											<p>
												Calendar month {budget.calendar_month} ({budget.month_start} to {budget.month_end} UTC): day {number(budget.days_elapsed)} of {number(budget.days_in_month)}, {budget.calendar_progress_percent.toFixed(1)}% elapsed, {number(budget.days_remaining)} day{budget.days_remaining === 1 ? '' : 's'} remaining.
											</p>
											{budgetAheadOfPace && (
												<p className="text-mathua-red">
													Projected run rate is ahead of calendar pace: {budget.used_percent.toFixed(1)}% of budget versus {budget.calendar_progress_percent.toFixed(1)}% of the month elapsed. This compares an estimate with calendar time, not actual invoices.
												</p>
											)}
											{budget.imported_records_current_month && (
												<p className="text-mathua-muted">
													Imported provider billing records in the current month: {money(budget.imported_records_current_month.amount_minor, infra.cost.currency)} across {number(budget.imported_records_current_month.record_count)} record{budget.imported_records_current_month.record_count === 1 ? '' : 's'}. {budget.imported_records_current_month.note}
												</p>
											)}
										</div>
									</>
								) : (
									<div className="space-y-2 border border-dashed border-mathua-border p-4 font-mono text-[11px] leading-5 text-mathua-muted">
										<p className="text-mathua-secondary">Not configured.</p>
										<p>No monthly budget configured. Set MATHUA_MONTHLY_BUDGET_USD to track budget usage here.</p>
										{budget && (
											<p>
												Estimated monthly run rate: {usd(budget.estimated_monthly_usd)}. This is a projection, not a provider invoice or actual bill.
											</p>
										)}
										{budget && (
											<p>
												Calendar month {budget.calendar_month} ({budget.month_start} to {budget.month_end} UTC): day {number(budget.days_elapsed)} of {number(budget.days_in_month)}, {budget.calendar_progress_percent.toFixed(1)}% elapsed, {number(budget.days_remaining)} day{budget.days_remaining === 1 ? '' : 's'} remaining.
											</p>
										)}
										{budget?.imported_records_current_month && (
											<p className="text-mathua-muted">
												Imported provider billing records in the current month: {money(budget.imported_records_current_month.amount_minor, infra.cost.currency)} across {number(budget.imported_records_current_month.record_count)} record{budget.imported_records_current_month.record_count === 1 ? '' : 's'}. {budget.imported_records_current_month.note}
											</p>
										)}
									</div>
								)}
							</CardContent>
						</Card>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Estimated cost breakdown</CardTitle>
									<CardDescription>Configured rate card multiplied by measured or configured usage. Not a provider invoice.</CardDescription>
								</CardHeader>
								<CardContent>
									{costRows.length === 0 ? (
										<EmptyState>No cost components are available.</EmptyState>
									) : (
										<div className="space-y-3">
											{costRows.map((row) => (
												<div key={row.key}>
													<div className="flex items-center justify-between gap-3 font-mono text-[11px]">
														<span className="text-mathua-secondary">{row.label}</span>
														<span className="text-mathua-primary tabular-nums">{usd(row.value)}</span>
													</div>
													<div className="mt-1 h-1.5 w-full overflow-hidden bg-mathua-surface-elevated">
														<div
															className="h-full bg-mathua-blue"
															style={{ width: `${maxCost > 0 ? Math.max(1, (row.value / maxCost) * 100) : 0}%` }}
														/>
													</div>
												</div>
											))}
										</div>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>Active account mix</CardTitle>
									<CardDescription>Distinct subjects with API activity in the selected window.</CardDescription>
								</CardHeader>
								<CardContent>
									{(() => {
										const free = infra.usage.active_users.free_registered
										const plus = infra.usage.active_users.plus_registered
										const anon = infra.usage.active_users.anonymous
										const total = free + plus + anon
										const segments = [
											{ label: 'Free registered', value: free, color: 'bg-mathua-blue' },
											{ label: 'Plus registered', value: plus, color: 'bg-mathua-primary' },
											{ label: 'Anonymous', value: anon, color: 'bg-mathua-muted' },
										]
										return (
											<>
												<div className="flex h-3 w-full overflow-hidden bg-mathua-surface-elevated">
													{total > 0 && segments.map((segment) => (
														<div
															key={segment.label}
															className={segment.color}
															style={{ width: `${(segment.value / total) * 100}%` }}
															title={`${segment.label}: ${number(segment.value)}`}
														/>
													))}
												</div>
												<div className="mt-4 grid gap-2 sm:grid-cols-3">
													{segments.map((segment) => (
														<div key={segment.label}>
															<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{segment.label}</p>
															<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{number(segment.value)}</p>
														</div>
													))}
												</div>
											</>
										)
									})()}
									<div className="mt-5 grid grid-cols-2 gap-3 border-t border-mathua-border pt-4 font-mono text-[11px] sm:grid-cols-4">
										<div>
											<p className="text-mathua-muted">API requests</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{compact(infra.usage.summary.api_requests ?? 0)}</p>
										</div>
										<div>
											<p className="text-mathua-muted">AI requests</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{compact(infra.usage.summary.ai_requests ?? 0)}</p>
										</div>
										<div>
											<p className="text-mathua-muted">AI tokens</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{compact(infra.usage.summary.ai_tokens ?? 0)}</p>
										</div>
										<div>
											<p className="text-mathua-muted">Quota denials</p>
											<p className="mt-1 text-mathua-primary tabular-nums">{number(infra.usage.summary.quota_denials ?? 0)}</p>
										</div>
									</div>
								</CardContent>
							</Card>
						</div>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Active learners</CardTitle>
									<CardDescription>Distinct registered and anonymous subjects with recorded API activity per UTC day.</CardDescription>
								</CardHeader>
								<CardContent>
									{usageHasActivity ? (
										<ChartContainer config={ACTIVE_CONFIG} className="h-[250px] w-full">
											<AreaChart data={usageSeries} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis allowDecimals={false} tickLine={false} axisLine={false} width={40} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Area type="monotone" dataKey="registered" stackId="a" stroke="var(--color-registered)" fill="var(--color-registered)" fillOpacity={0.22} />
												<Area type="monotone" dataKey="anonymous" stackId="a" stroke="var(--color-anonymous)" fill="var(--color-anonymous)" fillOpacity={0.22} />
											</AreaChart>
										</ChartContainer>
									) : (
										<EmptyState>No active learner activity has been recorded for this window.</EmptyState>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>AI activity</CardTitle>
									<CardDescription>AI requests and total tokens per UTC day.</CardDescription>
								</CardHeader>
								<CardContent>
									{usageHasActivity ? (
										<ChartContainer config={AI_CONFIG} className="h-[250px] w-full">
											<ComposedChart data={usageSeries} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis yAxisId="left" allowDecimals={false} tickLine={false} axisLine={false} width={40} />
												<YAxis yAxisId="right" orientation="right" tickLine={false} axisLine={false} width={48} tickFormatter={(v: number) => compact(v)} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Bar yAxisId="left" dataKey="ai_requests" fill="var(--color-ai_requests)" radius={[2, 2, 0, 0]} />
												<Line yAxisId="right" type="monotone" dataKey="ai_tokens" stroke="var(--color-ai_tokens)" strokeWidth={2} dot={false} />
											</ComposedChart>
										</ChartContainer>
									) : (
										<EmptyState>No AI usage has been recorded for this window.</EmptyState>
									)}
								</CardContent>
							</Card>

							<Card className="lg:col-span-2">
								<CardHeader>
									<CardTitle>Traffic and quota denials</CardTitle>
									<CardDescription>API request volume and quota enforcement per UTC day.</CardDescription>
								</CardHeader>
								<CardContent>
									{usageHasActivity ? (
										<ChartContainer config={TRAFFIC_CONFIG} className="h-[240px] w-full">
											<ComposedChart data={usageSeries} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis yAxisId="left" allowDecimals={false} tickLine={false} axisLine={false} width={48} tickFormatter={(v: number) => compact(v)} />
												<YAxis yAxisId="right" orientation="right" allowDecimals={false} tickLine={false} axisLine={false} width={40} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Area yAxisId="left" type="monotone" dataKey="api_requests" stroke="var(--color-api_requests)" fill="var(--color-api_requests)" fillOpacity={0.2} />
												<Bar yAxisId="right" dataKey="quota_denials" fill="var(--color-quota_denials)" radius={[2, 2, 0, 0]} />
											</ComposedChart>
										</ChartContainer>
									) : (
										<EmptyState>No API traffic has been recorded for this window.</EmptyState>
									)}
								</CardContent>
							</Card>
						</div>

						<Card>
							<CardHeader>
								<CardTitle>Imported provider usage</CardTitle>
								<CardDescription>
									Provider-reported usage samples stay separate from app measurements, estimates and actual bills. Month-to-date values are cumulative snapshots, not additional invoices.
								</CardDescription>
							</CardHeader>
							<CardContent>
								{importedUsageProviders.length === 0 ? (
									<EmptyState>No imported provider usage metrics are available for this window.</EmptyState>
								) : (
									<div className="space-y-5">
										{importedUsageProviders.map((provider) => (
											<div key={provider.provider} className="space-y-2">
												<div className="flex flex-wrap items-baseline justify-between gap-2">
													<h3 className="font-mono text-[11px] uppercase tracking-wider text-mathua-primary">{provider.provider}</h3>
													<p className="font-mono text-[10px] text-mathua-muted">
														{number(provider.sample_count)} sample{provider.sample_count === 1 ? '' : 's'} imported · latest per metric shown
													</p>
												</div>
												<Table>
													<TableHeader>
														<TableRow>
															<TableHead>Metric</TableHead>
															<TableHead>Period</TableHead>
															<TableHead className="text-right">Latest value</TableHead>
															<TableHead>Source</TableHead>
														</TableRow>
													</TableHeader>
													<TableBody>
														{provider.latest.map((point) => (
															<TableRow key={point.metric}>
																<TableCell className="text-mathua-primary">{usageMetricLabel(point.metric)}</TableCell>
																<TableCell className="whitespace-nowrap text-mathua-secondary">
																	{point.period_start === point.period_end ? point.period_end : `${point.period_start} to ${point.period_end}`}
																</TableCell>
																<TableCell className="text-right tabular-nums">{formatUsageValue(point.value, point.unit)}</TableCell>
																<TableCell className="text-mathua-secondary">{point.source || '-'}</TableCell>
															</TableRow>
														))}
													</TableBody>
												</Table>
											</div>
										))}
									</div>
								)}
							</CardContent>
						</Card>

						<Card>
							<CardHeader>
								<CardTitle>Imported provider bills</CardTitle>
								<CardDescription>Provider billing records stay separate from estimates and per-user allocations.</CardDescription>
							</CardHeader>
							<CardContent>
								{billRecords.length === 0 ? (
									<EmptyState>No provider billing records were imported for this window. Actual billed cost remains empty until an operator imports a provider invoice or billing record.</EmptyState>
								) : (
									<Table>
										<TableHeader>
											<TableRow>
												<TableHead>Provider</TableHead>
												<TableHead>Period</TableHead>
												<TableHead>Category</TableHead>
												<TableHead>Source</TableHead>
												<TableHead className="text-right">Amount</TableHead>
											</TableRow>
										</TableHeader>
										<TableBody>
											{billRecords.map((record, index) => (
												<TableRow key={`${textValue(record, ['ID', 'id']) || index}`}>
													<TableCell className="capitalize text-mathua-primary">{textValue(record, ['Provider', 'provider']) || '-'}</TableCell>
													<TableCell className="whitespace-nowrap text-mathua-secondary">
														{textValue(record, ['PeriodStart', 'period_start'])} to {textValue(record, ['PeriodEnd', 'period_end'])}
													</TableCell>
													<TableCell className="text-mathua-secondary">{textValue(record, ['Category', 'category']) || '-'}</TableCell>
													<TableCell className="text-mathua-secondary">{textValue(record, ['Source', 'source']) || '-'}</TableCell>
													<TableCell className="text-right tabular-nums">
														{money(numberValue(record, ['AmountMinor', 'amount_minor']), textValue(record, ['Currency', 'currency']) || infra.cost.currency)}
													</TableCell>
												</TableRow>
											))}
										</TableBody>
									</Table>
								)}
							</CardContent>
						</Card>
					</section>
				</>
			)}
		</div>
	)
}
