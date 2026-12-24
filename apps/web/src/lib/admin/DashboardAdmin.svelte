<script lang="ts">
	// Settings -> Admin -> Dashboard (#338, docs/contracts/dashboard/): totals for the whole server, each part linking
	// to its detail section. Nothing here names a person.
	import { onDestroy, onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import {
		dashboardHealth,
		getDashboard,
		type DashboardAnswer,
		type DashboardDays,
		type DashboardHealth
	} from '#lib/api/dashboard.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime, formatNumber, formatBytes } from '#lib/i18n/format.ts';
	import { ADMIN_SECTION_LABELS, adminSectionHref, type AdminSection } from './sections';
	import { Button, Section, SectionHeading, Select, Stat } from '#lib/ui/index.ts';
	import {
		METRIC_LABELS,
		USAGE_METRICS,
		runResult,
		updateResult,
		usageBars,
		usageTotal,
		type UsageMetric
	} from './dashboardView';
	import { LEVEL_LABELS } from './healthView';
	import { CATEGORY_LABELS } from './storageView';
	import { auditActionText } from './securityView';

	let answer = $state<DashboardAnswer | null>(null);
	let error = $state('');
	let loading = $state(false);
	let days = $state<string>('30');
	let metric = $state<string>('activeUsers');
	// The health counts: the answer's, else those of a run of the checks started after it (null while it runs).
	let health = $state<DashboardHealth | null>(null);
	let healthError = $state(false);
	let loads = 0;
	// The health run in flight: a refresh or another window while it runs waits for the same run (the server runs
	// one at a time, and the counts do not depend on the window); leaving the page cancels it.
	let healthRun: Promise<DashboardHealth> | null = null;
	const stop = new AbortController();
	onDestroy(() => stop.abort());

	function fillHealth(got: DashboardAnswer): void {
		if (healthRun) return; // its answer fills the counts in
		const started = dashboardHealth(got, stop.signal);
		healthRun = started;
		started.then(
			(h) => {
				health = h;
			},
			() => {
				if (!stop.signal.aborted) healthError = true;
			}
		);
		const done = () => {
			if (healthRun === started) healthRun = null;
		};
		started.then(done, done);
	}

	const bars = $derived(answer ? usageBars(answer.usage, metric as UsageMetric) : []);
	const topCategories = $derived(
		answer?.storage
			? [...answer.storage.categories]
					.filter((c) => c.bytes > 0)
					.sort((a, b) => b.bytes - a.bytes)
					.slice(0, 4)
			: []
	);

	async function load(): Promise<void> {
		const run = ++loads;
		loading = true;
		try {
			const got = await getDashboard(Number(days) as DashboardDays);
			if (run !== loads) return;
			answer = got;
			health = got.healthRecent ? got.health : null;
			healthError = false;
			error = '';
			if (!got.healthRecent) fillHealth(got);
		} catch (err) {
			if (run === loads) error = errorText(err, t('admin.dashboard.loadError'));
		} finally {
			if (run === loads) loading = false;
		}
	}

	function open(section: AdminSection): { href: string; text: string } {
		return {
			href: adminSectionHref(section),
			text: t('admin.dashboard.open', { section: ADMIN_SECTION_LABELS[section] })
		};
	}

	const n = (v: number) => formatNumber(v);
	const onOff = (v: boolean) => (v ? t('admin.dashboard.on') : t('admin.dashboard.off'));

	onMount(() => void load());
</script>

{#snippet more(section: AdminSection)}
	{@const link = open(section)}
	<p class="more"><a href={link.href}>{link.text}</a></p>
{/snippet}

<Section title={t('admin.dashboard.title')}>
	<p class="hint">{t('admin.dashboard.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<div class="status">
		<p class="hint" aria-live="polite">
			{#if loading && !answer}{t('admin.dashboard.loading')}{:else if answer}{t('admin.dashboard.computedAt', {
					time: formatDateTime(answer.computedAt)
				})}{/if}
		</p>
		<Button disabled={loading} onclick={load}>{t('admin.dashboard.refresh')}</Button>
	</div>

	{#if answer}
		<div class="parts" data-testid="dashboard">
			<section class="part" aria-labelledby="dash-users">
				<SectionHeading text={t('admin.dashboard.users')} level={3} id="dash-users" />
				<div class="stats">
					<Stat value={n(answer.users.total)} label={t('admin.dashboard.usersTotal')} />
					<Stat value={n(answer.users.active7)} label={t('admin.dashboard.active7')} />
					<Stat value={n(answer.users.active30)} label={t('admin.dashboard.active30')} />
					<Stat value={n(answer.users.disabled)} label={t('admin.dashboard.disabled')} />
				</div>
				{@render more('overview')}
			</section>

			<section class="part" aria-labelledby="dash-queues">
				<SectionHeading text={t('admin.dashboard.queues')} level={3} id="dash-queues" />
				<div class="stats">
					<Stat value={n(answer.queues.openReports)} label={t('admin.dashboard.openReports')} />
					<Stat value={n(answer.queues.waitingSignUps)} label={t('admin.dashboard.waitingSignUps')} />
				</div>
				<p class="more">
					<a href={open('reports').href}>{open('reports').text}</a> ·
					<a href={open('signups').href}>{open('signups').text}</a>
				</p>
			</section>

			<section class="part wide" aria-labelledby="dash-usage">
				<SectionHeading text={t('admin.dashboard.usage')} level={3} id="dash-usage" />
				<div class="controls">
					<Select
						label={t('admin.dashboard.metric')}
						bind:value={metric}
						options={USAGE_METRICS.map((m) => ({ value: m, label: METRIC_LABELS[m] }))}
					/>
					<Select
						label={t('admin.dashboard.window')}
						value={days}
						onchange={(e) => {
							days = e.currentTarget.value;
							void load();
						}}
						options={[
							{ value: '30', label: t('admin.dashboard.window30') },
							{ value: '90', label: t('admin.dashboard.window90') }
						]}
					/>
				</div>
				<p data-testid="dashboard-total">{usageTotal(answer.usage, metric as UsageMetric)}</p>
				<ol
					class="chart"
					style:--days={bars.length}
					data-testid="dashboard-chart"
					aria-label={METRIC_LABELS[metric as UsageMetric]}
				>
					{#each bars as b (b.day)}
						<li title={b.label}>
							<span class="bar" class:some={b.value > 0} style:height="{Math.max(b.height * 100, 1)}%"
							></span>
							<span class="visually-hidden">{b.label}</span>
						</li>
					{/each}
				</ol>
				<p class="hint">{t('admin.dashboard.utcNote')}</p>
			</section>

			<section class="part" aria-labelledby="dash-storage">
				<SectionHeading text={t('admin.dashboard.storage')} level={3} id="dash-storage" />
				{#if answer.storage}
					<div class="stats">
						<Stat
							value={formatBytes(answer.storage.totalBytes)}
							label={t('admin.dashboard.storageTotal')}
						/>
						<Stat
							value={formatBytes(answer.storage.databaseBytes + answer.storage.walBytes)}
							label={t('admin.dashboard.storageDatabase')}
						/>
					</div>
					<ul class="plain">
						{#each topCategories as c (c.id)}
							<li>{CATEGORY_LABELS[c.id] ?? c.id}: {formatBytes(c.bytes)}</li>
						{/each}
					</ul>
				{:else}
					<p class="hint">{t('admin.dashboard.storageNone')}</p>
				{/if}
				{@render more('storage')}
			</section>

			<section class="part" aria-labelledby="dash-health">
				<SectionHeading text={t('admin.dashboard.health')} level={3} id="dash-health" />
				{#if health}
					<div class="stats">
						<Stat value={n(health.problem)} label={LEVEL_LABELS.problem} />
						<Stat value={n(health.warning)} label={LEVEL_LABELS.warning} />
						<Stat value={n(health.ok)} label={LEVEL_LABELS.ok} />
					</div>
				{:else}
					<p class="hint" aria-live="polite" data-testid="dash-health-checking">
						{healthError ? t('admin.health.loadError') : t('admin.health.checking')}
					</p>
				{/if}
				{@render more('health')}
			</section>

			<section class="part" aria-labelledby="dash-jobs">
				<SectionHeading text={t('admin.dashboard.jobs')} level={3} id="dash-jobs" />
				<dl class="pairs">
					<dt>{t('admin.dashboard.maintenance')}</dt>
					<dd><a href={adminSectionHref('announcements')}>{onOff(answer.jobs.maintenance)}</a></dd>
					<dt>{t('admin.dashboard.inactivity')}</dt>
					<dd><a href={adminSectionHref('inactivity')}>{onOff(answer.jobs.inactivityPolicy)}</a></dd>
					<dt>{t('admin.dashboard.mailQueue')}</dt>
					<dd>
						<a href={adminSectionHref('email')}>
							{answer.jobs.mailQueue === null ? t('admin.dashboard.mailOff') : n(answer.jobs.mailQueue)}
						</a>
					</dd>
					<dt>{t('admin.dashboard.offsite')}</dt>
					<dd>
						<a href={adminSectionHref('backup')}>
							{answer.jobs.offsite
								? t('admin.dashboard.runLine', {
										result: t(runResult(answer.jobs.offsite.status)),
										time: formatDateTime(answer.jobs.offsite.startedAt)
									})
								: t('admin.dashboard.never')}
						</a>
					</dd>
					<dt>{t('admin.dashboard.update')}</dt>
					<dd>
						<a href={adminSectionHref('updates')}>
							{answer.jobs.update
								? t('admin.dashboard.runLine', {
										result: t(updateResult(answer.jobs.update.state)),
										time: formatDateTime(answer.jobs.update.requestedAt)
									})
								: t('admin.dashboard.never')}
						</a>
					</dd>
				</dl>
			</section>

			<section class="part" aria-labelledby="dash-since">
				<SectionHeading text={t('admin.dashboard.sinceStart')} level={3} id="dash-since" />
				<p class="hint">
					{t('admin.dashboard.startedAt', { time: formatDateTime(answer.sinceStart.startedAt) })}
				</p>
				<dl class="pairs" data-testid="dashboard-since">
					<dt>{t('admin.dashboard.mailSent')}</dt>
					<dd>{n(answer.sinceStart.mailSent)}</dd>
					<dt>{t('admin.dashboard.mailFailed')}</dt>
					<dd>{n(answer.sinceStart.mailFailed + answer.sinceStart.mailDropped)}</dd>
					<dt>{t('admin.dashboard.backups')}</dt>
					<dd>{n(answer.sinceStart.backupsOk)}</dd>
					<dt>{t('admin.dashboard.backupsFailed')}</dt>
					<dd>{n(answer.sinceStart.backupsFailed)}</dd>
					<dt>{t('admin.dashboard.syncErrors')}</dt>
					<dd>{n(answer.sinceStart.syncErrors)}</dd>
					<dt>{t('admin.dashboard.aiErrors')}</dt>
					<dd>{n(answer.sinceStart.aiErrors)}</dd>
					<dt>{t('admin.dashboard.updateCheckErrors')}</dt>
					<dd>{n(answer.sinceStart.updateCheckErrors)}</dd>
					<dt>{t('admin.dashboard.loginFailures')}</dt>
					<dd>{n(answer.sinceStart.loginFailures)}</dd>
				</dl>
			</section>

			<section class="part" aria-labelledby="dash-actions">
				<SectionHeading text={t('admin.dashboard.actions')} level={3} id="dash-actions" />
				{#if answer.adminActions.length === 0}
					<p class="hint">{t('admin.dashboard.noActions')}</p>
				{:else}
					<dl class="pairs">
						{#each answer.adminActions as a (a.action)}
							<dt>{auditActionText(a.action)}</dt>
							<dd>{n(a.count)}</dd>
						{/each}
					</dl>
				{/if}
				{@render more('security')}
			</section>
		</div>
	{/if}
</Section>

<style>
	.status {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		justify-content: space-between;
	}
	.parts {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 18rem), 1fr));
		gap: var(--space-5);
		margin-top: var(--space-4);
	}
	.part {
		min-width: 0;
	}
	.part.wide {
		grid-column: 1 / -1;
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-3);
	}
	.controls {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 10rem), 1fr));
		gap: var(--space-3);
	}
	.chart {
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(var(--days), minmax(0, 1fr));
		gap: 1px;
		align-items: end;
		height: 6rem;
		border-bottom: 1px solid var(--line);
	}
	.chart li {
		height: 100%;
		display: flex;
		align-items: end;
	}
	.bar {
		display: block;
		width: 100%;
		background: var(--line);
		border-radius: 2px 2px 0 0;
	}
	.bar.some {
		background: var(--accent);
	}
	.pairs {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: var(--space-1) var(--space-3);
		margin: 0;
		overflow-wrap: anywhere;
	}
	.pairs dd {
		margin: 0;
		text-align: end;
	}
	/* A value that opens its section is a 44px target (#369), however short its text ("On"). */
	.pairs dd a {
		display: inline-flex;
		align-items: center;
		justify-content: flex-end;
		min-width: var(--hit);
		min-height: var(--hit);
	}
	.plain {
		list-style: none;
		margin: var(--space-2) 0 0;
		padding: 0;
		overflow-wrap: anywhere;
	}
	.more {
		margin: var(--space-2) 0 0;
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	@media (forced-colors: active) {
		.bar.some {
			background: CanvasText;
		}
	}
</style>
