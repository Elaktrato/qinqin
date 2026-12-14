<script lang="ts">
	// A group's dashboard for its admins (#382, docs/contracts/dashboard/group.json): the group's totals over its
	// active members, never one member's numbers (those are on the activity board below).
	//
	// API: <GroupDashboard groupId />
	import { errorText } from '#lib/api/apiErrors.ts';
	import { getGroupDashboard, type DashboardDays, type GroupDashboardAnswer } from '#lib/api/dashboard.ts';
	import { usageBars, usageTotal } from '#lib/admin/dashboardView.ts';
	import { formatSize } from '#lib/admin/storageView.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDateTime, formatNumber } from '#lib/i18n/format.ts';
	import { SectionHeading, Select, Stat } from '#lib/ui/index.ts';
	import { GROUP_METRICS, GROUP_METRIC_LABELS, isGroupMetric, type GroupMetric } from './groupDashboardView';

	let { groupId }: { groupId: number } = $props();

	let answer = $state<GroupDashboardAnswer | null>(null);
	let error = $state('');
	let days = $state<string>('30');
	let metric = $state<GroupMetric>('activeUsers');

	const bars = $derived(
		answer
			? usageBars(answer.usage, metric).map((b, i) =>
					answer?.usage[i]?.hidden ? { ...b, label: t('groups.dashboard.dayHidden', { day: b.day }) } : b
				)
			: []
	);
	const n = (v: number) => formatNumber(v);

	/** The newest load: an older answer that arrives late (the window switched meanwhile) is dropped. */
	let latest = 0;

	async function load(): Promise<void> {
		const mine = ++latest;
		try {
			const next = await getGroupDashboard(groupId, Number(days) as DashboardDays);
			if (mine !== latest) return;
			answer = next;
			error = '';
		} catch (err) {
			if (mine !== latest) return;
			answer = null;
			error = errorText(err, t('groups.dashboard.loadError'));
		}
	}

	$effect(() => {
		void groupId;
		void days;
		void load();
	});
</script>

<section class="dashboard" aria-labelledby="group-dashboard-title" data-testid="group-dashboard">
	<SectionHeading text={t('groups.dashboard.title')} level={2} id="group-dashboard-title" />
	<p class="hint">{t('groups.dashboard.intro')}</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if answer}
		<p class="hint">{t('admin.dashboard.computedAt', { time: formatDateTime(answer.computedAt) })}</p>
		<div class="stats">
			<Stat value={n(answer.members.total)} label={t('groups.dashboard.members')} />
			<Stat value={n(answer.members.active7)} label={t('admin.dashboard.active7')} />
			<Stat value={n(answer.members.active30)} label={t('admin.dashboard.active30')} />
			<Stat value={n(answer.members.pending)} label={t('groups.dashboard.pending')} />
			<Stat value={n(answer.queues.openReports)} label={t('groups.dashboard.openReports')} />
			<Stat value={n(answer.queues.pendingCorrections)} label={t('groups.dashboard.pendingCorrections')} />
		</div>
		<div class="controls">
			<Select
				label={t('admin.dashboard.metric')}
				value={metric}
				onchange={(e) => {
					const v = e.currentTarget.value;
					if (isGroupMetric(v)) metric = v;
				}}
				options={GROUP_METRICS.map((m) => ({ value: m, label: GROUP_METRIC_LABELS[m] }))}
			/>
			<Select
				label={t('admin.dashboard.window')}
				bind:value={days}
				options={[
					{ value: '30', label: t('admin.dashboard.window30') },
					{ value: '90', label: t('admin.dashboard.window90') }
				]}
			/>
		</div>
		{#if answer.usage.length === 0}
			<!-- Too few members: the totals would be one or two people's days (docs/contracts/dashboard/). -->
			<p class="hint" data-testid="group-dashboard-too-few">{t('groups.dashboard.tooFew')}</p>
		{:else}
			<p data-testid="group-dashboard-total">{usageTotal(answer.usage, metric)}</p>
			<ol class="chart" style:--days={bars.length} aria-label={GROUP_METRIC_LABELS[metric]}>
				{#each bars as b (b.day)}
					<li title={b.label}>
						<span class="bar" class:some={b.value > 0} style:height="{Math.max(b.height * 100, 1)}%"></span>
						<span class="visually-hidden">{b.label}</span>
					</li>
				{/each}
			</ol>
			<p class="hint">{t('groups.dashboard.closedDays')} {t('admin.dashboard.utcNote')}</p>
		{/if}
		{#if answer.dictionaryBytes > 0}<p class="hint">
				{t('groups.dashboard.dictionaries', { size: formatSize(answer.dictionaryBytes) })}
			</p>{/if}
	{/if}
</section>

<style>
	.dashboard {
		margin-bottom: var(--space-5);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 9rem), 1fr));
		gap: var(--space-3);
		margin-block: var(--space-3);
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
</style>
