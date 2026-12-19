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
import { AdminRevenue, adminRevenue, getErrorMessage } from '../../lib/api'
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
import { Tabs, TabsList, TabsTrigger } from '../ui/tabs'
import {
	BillingHeader,
	EmptyState,
	Kpi,
	LoadingKpis,
	money,
	number,
	percentChange,
	usd,
} from './billing-shared'

const REVENUE_CONFIG = {
	gross: { label: 'Gross payments', color: 'var(--chart-1)' },
	refunds: { label: 'Refunds and chargebacks', color: 'var(--chart-4)' },
	net: { label: 'Net revenue', color: 'var(--chart-2)' },
} satisfies ChartConfig

const CUMULATIVE_CONFIG = {
	cumulative: { label: 'Cumulative net', color: 'var(--chart-2)' },
} satisfies ChartConfig

function utcTimestamp(value: string): string {
	if (!value) return '-'
	const parsed = new Date(value)
	if (Number.isNaN(parsed.getTime())) return value
	return `${parsed.toISOString().slice(0, 16).replace('T', ' ')} UTC`
}

function utcDate(value: string): string {
	if (!value || value.startsWith('0001-01-01')) return '-'
	return value.slice(0, 10)
}

export default function AdminBillingRevenue() {
	const [days, setDays] = useState(30)
	const [refreshKey, setRefreshKey] = useState(0)
	const [revenue, setRevenue] = useState<AdminRevenue | null>(null)
	const [error, setError] = useState('')
	const [loading, setLoading] = useState(true)
	const [currency, setCurrency] = useState('')
	const [kindFilter, setKindFilter] = useState('all')

	const load = useCallback((windowDays: number) => {
		let cancelled = false
		setLoading(true)
		setError('')
		adminRevenue(windowDays)
			.then((r) => {
				if (!cancelled) setRevenue(r)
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

	const totals = revenue?.totals ?? []
	const activeCurrency = currency && totals.some((t) => t.currency === currency)
		? currency
		: totals[0]?.currency ?? currency ?? 'USD'
	const current = totals.find((t) => t.currency === activeCurrency)
	const previous = revenue?.previous_totals.find((t) => t.currency === activeCurrency)

	const dailyRows = useMemo(() => {
		let cumulative = 0
		return (revenue?.daily ?? [])
			.filter((row) => row.currency === activeCurrency)
			.map((row) => {
				const gross = row.gross_minor / 100
				const refunds = (row.refund_minor + row.chargeback_minor) / 100
				const net = row.net_minor / 100
				cumulative += net
				return {
					day: row.day.slice(5),
					fullDay: row.day,
					gross,
					refunds,
					net,
					cumulative,
				}
			})
	}, [revenue, activeCurrency])

	const hasDailyActivity = dailyRows.some((row) => row.gross !== 0 || row.refunds !== 0 || row.net !== 0)

	const recent = useMemo(() => {
		const rows = revenue?.recent ?? []
		return kindFilter === 'all' ? rows : rows.filter((tx) => tx.kind === kindFilter)
	}, [revenue, kindFilter])

	return (
		<div className="space-y-8">
			<BillingHeader
				rangeLabel={revenue ? `${revenue.range.from.slice(0, 10)} to ${revenue.range.to.slice(0, 10)} UTC` : 'Loading reporting window'}
				generatedAt={revenue?.generated_at}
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

			{loading && !revenue && <LoadingKpis />}

			{revenue && (
				<>
					<Card>
						<CardContent className="flex flex-wrap items-center gap-3 p-3">
							<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Reporting notes</p>
							<p className="font-mono text-[11px] leading-5 text-mathua-secondary">{revenue.labels.actual_provider_reported}</p>
							<p className="font-mono text-[11px] leading-5 text-mathua-muted">{revenue.labels.estimated_mrr}</p>
							{revenue.labels.reconciliation && (
								<p className="font-mono text-[11px] leading-5 text-mathua-muted">{revenue.labels.reconciliation}</p>
							)}
						</CardContent>
					</Card>
					<section aria-labelledby="revenue-heading" className="space-y-4">
						<div className="flex flex-wrap items-end justify-between gap-3">
							<div>
								<h2 id="revenue-heading" className="font-serif text-2xl text-mathua-primary">Payments and revenue</h2>
								<p className="mt-1 font-mono text-[11px] text-mathua-secondary">User payments to Mathua, recorded from provider events or operator imports.</p>
							</div>
							{totals.length > 1 && (
								<Tabs value={activeCurrency} onValueChange={setCurrency}>
									<TabsList>
										{totals.map((t) => <TabsTrigger key={t.currency} value={t.currency}>{t.currency}</TabsTrigger>)}
									</TabsList>
								</Tabs>
							)}
						</div>

						<div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
							<Kpi
								label={`Gross payments (${activeCurrency})`}
								value={money(current?.gross_minor ?? 0, activeCurrency)}
								change={percentChange(current?.gross_minor ?? 0, previous?.gross_minor ?? 0)}
								hint={`${number(current?.payments ?? 0)} payment${current?.payments === 1 ? '' : 's'} in this window`}
							/>
							<Kpi
								label={`Net revenue (${activeCurrency})`}
								value={money(current?.net_minor ?? 0, activeCurrency)}
								change={percentChange(current?.net_minor ?? 0, previous?.net_minor ?? 0)}
								hint={`Refunds ${money(current?.refund_minor ?? 0, activeCurrency)}, chargebacks ${money(current?.chargeback_minor ?? 0, activeCurrency)}`}
							/>
							<Kpi
								label="Estimated MRR"
								value={money(revenue.mrr_estimate.estimated_monthly_minor, revenue.mrr_estimate.currency)}
								hint={`${number(revenue.mrr_estimate.active_subscriptions)} active or trialing subscriptions${revenue.mrr_estimate.prices_configured ? '' : ' (price IDs not configured)'}`}
							/>
							<Kpi
								label="Subscription mix"
								value={number(revenue.subscriptions.reduce((sum, sub) => sum + sub.count, 0))}
								hint={revenue.subscriptions.length === 0 ? 'No subscription records yet' : `${revenue.subscriptions.length} plan and status bucket${revenue.subscriptions.length === 1 ? '' : 's'}`}
							/>
						</div>

						<Card>
							<CardHeader>
								<CardTitle>Revenue reconciliation and webhook health</CardTitle>
								<CardDescription>{revenue.reconciliation.notes.scope}</CardDescription>
							</CardHeader>
							<CardContent className="space-y-5">
								{revenue.reconciliation.warnings.length === 0 ? (
									<p className="border border-mathua-border bg-mathua-surface p-3 font-mono text-[11px] leading-5 text-mathua-secondary">
										No stale webhook events or subscriptions without recorded payment were found in the stored rows for this window.
									</p>
								) : (
									<ul className="space-y-2">
										{revenue.reconciliation.warnings.map((warning) => (
											<li
												key={warning.code}
												role={warning.severity === 'warning' ? 'alert' : undefined}
												className={`border p-3 font-mono text-[11px] leading-5 ${
													warning.severity === 'warning'
														? 'border-mathua-red text-mathua-red'
														: 'border-mathua-border text-mathua-secondary'
												}`}
											>
												<span className="uppercase tracking-wider">{warning.severity}</span> · {warning.message} ({number(warning.count)})
											</li>
										))}
									</ul>
								)}

								<div className="grid gap-4 lg:grid-cols-2">
									<div className="space-y-3">
										<h3 className="font-mono text-[11px] uppercase tracking-wider text-mathua-primary">Recorded webhook events</h3>
										<p className="font-mono text-[10px] text-mathua-muted">
											Last received {utcTimestamp(revenue.reconciliation.last_webhook_received_at)} · Last provider occurrence {utcTimestamp(revenue.reconciliation.last_webhook_occurred_at)}
										</p>
										{revenue.reconciliation.events_by_outcome.length === 0 ? (
											<p className="font-mono text-[11px] text-mathua-muted">No webhook events were received in the selected window.</p>
										) : (
											<div className="space-y-1">
												{revenue.reconciliation.events_by_outcome.map((row) => (
													<div key={row.outcome} className="flex items-center justify-between gap-3 border-b border-mathua-border pb-1 font-mono text-[11px] last:border-0 last:pb-0">
														<span className="text-mathua-secondary">{row.outcome || 'unknown outcome'}</span>
														<span className="text-mathua-primary tabular-nums">{number(row.count)}</span>
													</div>
												))}
											</div>
										)}
									</div>

									<div className="space-y-3">
										<h3 className="font-mono text-[11px] uppercase tracking-wider text-mathua-primary">Recorded transactions</h3>
										<p className="font-mono text-[10px] text-mathua-muted">
											Last transaction {utcTimestamp(revenue.reconciliation.last_transaction_occurred_at)}
										</p>
										{revenue.reconciliation.transactions_by_source.length === 0 && revenue.reconciliation.transactions_by_kind_status.length === 0 ? (
											<p className="font-mono text-[11px] text-mathua-muted">No billing transactions were recorded in the selected window.</p>
										) : (
											<div className="grid gap-3 sm:grid-cols-2">
												<div className="space-y-1">
													<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">By source</p>
													{revenue.reconciliation.transactions_by_source.length === 0 ? (
														<p className="font-mono text-[11px] text-mathua-muted">No source counts.</p>
													) : revenue.reconciliation.transactions_by_source.map((row) => (
														<div key={row.source} className="flex items-center justify-between gap-2 font-mono text-[11px]">
															<span className="text-mathua-secondary">{row.source}</span>
															<span className="text-mathua-primary tabular-nums">{number(row.count)}</span>
														</div>
													))}
												</div>
												<div className="space-y-1">
													<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">By kind and status</p>
													{revenue.reconciliation.transactions_by_kind_status.length === 0 ? (
														<p className="font-mono text-[11px] text-mathua-muted">No kind or status counts.</p>
													) : revenue.reconciliation.transactions_by_kind_status.map((row) => (
														<div key={`${row.kind}-${row.status}`} className="flex items-center justify-between gap-2 font-mono text-[11px]">
															<span className="text-mathua-secondary">{row.kind} / {row.status || 'unspecified'}</span>
															<span className="text-mathua-primary tabular-nums">{number(row.count)}</span>
														</div>
													))}
												</div>
											</div>
										)}
									</div>
								</div>

								<div className="space-y-3">
									<h3 className="font-mono text-[11px] uppercase tracking-wider text-mathua-primary">Subscriptions without recorded payment</h3>
									<p className="font-mono text-[11px] leading-5 text-mathua-secondary">{revenue.reconciliation.notes.subscriptions_without_recorded_payment}</p>
									{revenue.reconciliation.subscriptions_without_recorded_payment.length === 0 ? (
										<p className="font-mono text-[11px] text-mathua-muted">No active, trialing or past-due stored subscription lacks a recorded non-failed payment transaction in this database.</p>
									) : (
										<Table>
											<TableHeader>
												<TableRow>
													<TableHead>Provider</TableHead>
													<TableHead>Provider subscription</TableHead>
													<TableHead>Status</TableHead>
													<TableHead>Price</TableHead>
													<TableHead>Current period end</TableHead>
												</TableRow>
											</TableHeader>
											<TableBody>
												{revenue.reconciliation.subscriptions_without_recorded_payment.map((sub) => (
													<TableRow key={`${sub.provider}-${sub.provider_subscription_id}`}>
														<TableCell className="capitalize text-mathua-primary">{sub.provider || '-'}</TableCell>
														<TableCell className="font-mono text-[11px] text-mathua-secondary">{sub.provider_subscription_id || '-'}</TableCell>
														<TableCell className="text-mathua-secondary">{sub.status || '-'}</TableCell>
														<TableCell className="font-mono text-[11px] text-mathua-secondary">{sub.price_id || '-'}</TableCell>
														<TableCell className="whitespace-nowrap text-mathua-secondary">{utcDate(sub.current_period_end)}</TableCell>
													</TableRow>
												))}
											</TableBody>
										</Table>
									)}
								</div>

								<p className="border-t border-mathua-border pt-3 font-mono text-[11px] leading-5 text-mathua-muted">
									{revenue.reconciliation.notes.unpaid_checkouts}
								</p>
							</CardContent>
						</Card>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Daily cash flow</CardTitle>
									<CardDescription>{revenue.labels.daily_series}</CardDescription>
								</CardHeader>
								<CardContent>
									{hasDailyActivity ? (
										<ChartContainer config={REVENUE_CONFIG} className="h-[260px] w-full">
											<ComposedChart data={dailyRows} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis tickLine={false} axisLine={false} width={56} tickFormatter={(v: number) => usd(v)} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Bar dataKey="gross" fill="var(--color-gross)" radius={[2, 2, 0, 0]} />
												<Bar dataKey="refunds" fill="var(--color-refunds)" radius={[2, 2, 0, 0]} />
												<Line type="monotone" dataKey="net" stroke="var(--color-net)" strokeWidth={2} dot={false} />
											</ComposedChart>
										</ChartContainer>
									) : (
										<EmptyState>No recorded payments in this window. Imported provider payments and webhook-recorded transactions will appear here by UTC day.</EmptyState>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>Cumulative net revenue</CardTitle>
									<CardDescription>Running net total for the selected window in {activeCurrency}.</CardDescription>
								</CardHeader>
								<CardContent>
									{hasDailyActivity ? (
										<ChartContainer config={CUMULATIVE_CONFIG} className="h-[260px] w-full">
											<AreaChart data={dailyRows} margin={{ top: 8, right: 8, left: -8, bottom: 0 }}>
												<defs>
													<linearGradient id="billingCumulativeNet" x1="0" y1="0" x2="0" y2="1">
														<stop offset="5%" stopColor="var(--color-cumulative)" stopOpacity={0.32} />
														<stop offset="95%" stopColor="var(--color-cumulative)" stopOpacity={0.02} />
													</linearGradient>
												</defs>
												<CartesianGrid vertical={false} strokeDasharray="3 3" />
												<XAxis dataKey="day" tickLine={false} axisLine={false} tickMargin={8} minTickGap={22} />
												<YAxis tickLine={false} axisLine={false} width={56} tickFormatter={(v: number) => usd(v)} />
												<ChartTooltip content={<ChartTooltipContent indicator="line" />} />
												<ChartLegend content={<ChartLegendContent />} />
												<Area type="monotone" dataKey="cumulative" stroke="var(--color-cumulative)" strokeWidth={2} fill="url(#billingCumulativeNet)" />
											</AreaChart>
										</ChartContainer>
									) : (
										<EmptyState>No cumulative revenue to plot until a provider payment or imported transaction is recorded.</EmptyState>
									)}
								</CardContent>
							</Card>
						</div>

						<Card>
							<CardHeader>
								<CardTitle>Recent payments and adjustments</CardTitle>
								<CardDescription>{revenue.labels.actual_provider_reported}</CardDescription>
							</CardHeader>
							<CardContent>
								<div className="mb-3 flex flex-wrap items-center justify-between gap-2">
									<Tabs value={kindFilter} onValueChange={setKindFilter}>
										<TabsList>
											<TabsTrigger value="all">All</TabsTrigger>
											<TabsTrigger value="payment">Payments</TabsTrigger>
											<TabsTrigger value="refund">Refunds</TabsTrigger>
											<TabsTrigger value="chargeback">Chargebacks</TabsTrigger>
										</TabsList>
									</Tabs>
									<p className="font-mono text-[10px] text-mathua-muted">{number(recent.length)} shown</p>
								</div>
								{recent.length === 0 ? (
									<EmptyState>{kindFilter === 'all' ? 'No payment records in this window.' : `No ${kindFilter} records in this window.`}</EmptyState>
								) : (
									<Table>
										<TableHeader>
											<TableRow>
												<TableHead>When</TableHead>
												<TableHead>Learner</TableHead>
												<TableHead>Kind</TableHead>
												<TableHead>Status</TableHead>
												<TableHead className="text-right">Gross</TableHead>
												<TableHead className="text-right">Fees</TableHead>
												<TableHead className="text-right">Net</TableHead>
											</TableRow>
										</TableHeader>
										<TableBody>
											{recent.map((tx) => (
												<TableRow key={tx.id}>
													<TableCell className="whitespace-nowrap text-mathua-secondary">{tx.occurred_at.slice(0, 10)}</TableCell>
													<TableCell className="text-mathua-primary">
														{tx.student_username ? `@${tx.student_username}` : tx.student_name || tx.student_id || 'Unlinked'}
													</TableCell>
													<TableCell className="capitalize text-mathua-secondary">{tx.kind.replace(/_/g, ' ')}</TableCell>
													<TableCell className="text-mathua-secondary">{tx.status || '-'}</TableCell>
													<TableCell className="text-right tabular-nums">{money(tx.gross_minor, tx.currency)}</TableCell>
													<TableCell className="text-right tabular-nums">{money(tx.fee_minor, tx.currency)}</TableCell>
													<TableCell className={`text-right tabular-nums ${tx.net_minor < 0 ? 'text-mathua-red' : 'text-mathua-primary'}`}>{money(tx.net_minor, tx.currency)}</TableCell>
												</TableRow>
											))}
										</TableBody>
									</Table>
								)}
							</CardContent>
						</Card>

						<div className="grid gap-4 lg:grid-cols-2">
							<Card>
								<CardHeader>
									<CardTitle>Subscription mix</CardTitle>
									<CardDescription>{revenue.mrr_estimate.note}</CardDescription>
								</CardHeader>
								<CardContent>
									{revenue.subscriptions.length === 0 ? (
										<EmptyState>No subscription records are available yet.</EmptyState>
									) : (
										<div className="space-y-2">
											{revenue.subscriptions.map((sub) => (
												<div key={`${sub.price_id}-${sub.status}`} className="flex items-center justify-between gap-3 border-b border-mathua-border pb-2 last:border-0 last:pb-0">
													<div>
														<p className="font-mono text-[11px] text-mathua-primary">{sub.price_id || 'Unmapped price'}</p>
														<p className="font-mono text-[10px] text-mathua-muted">{sub.status || 'unknown status'}</p>
													</div>
													<p className="font-mono text-sm text-mathua-primary tabular-nums">{number(sub.count)}</p>
												</div>
											))}
										</div>
									)}
								</CardContent>
							</Card>

							<Card>
								<CardHeader>
									<CardTitle>Period comparison</CardTitle>
									<CardDescription>{revenue.labels.previous_period}</CardDescription>
								</CardHeader>
								<CardContent>
									<div className="grid gap-4 sm:grid-cols-3">
										<div>
											<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Previous gross</p>
											<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{money(previous?.gross_minor ?? 0, activeCurrency)}</p>
										</div>
										<div>
											<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Previous net</p>
											<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{money(previous?.net_minor ?? 0, activeCurrency)}</p>
										</div>
										<div>
											<p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Previous payments</p>
											<p className="mt-1 font-mono text-sm text-mathua-primary tabular-nums">{number(previous?.payments ?? 0)}</p>
										</div>
									</div>
								</CardContent>
							</Card>
						</div>
					</section>
				</>
			)}
		</div>
	)
}
