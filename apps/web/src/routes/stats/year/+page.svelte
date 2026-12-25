<script lang="ts">
	// Progress → Your year: one calendar year of the current workspace in numbers and charts to play with, earlier
	// years by link (?year=2025). The head numbers, the year over time (a measure by day, week or month, its weekday
	// rhythm and the calendar), when and how you studied, the words, and the records. All logic lives in
	// lib/stats/year (yearReview.ts and yearSeries.ts for the numbers, loadYear.ts for the load, yearText.ts for the
	// words); a few weeks of data fill the charts as well as a full year (the grain follows the span).
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatNumber } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { ALL_WORKSPACES, onStudyChange } from '#lib/studycore/data.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import IconButton from '#lib/ui/IconButton.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import { resource } from '#lib/ui/resource.svelte.ts';
	import Stat from '#lib/ui/Stat.svelte';
	import { formatDuration } from '#lib/stats/readingTime.ts';
	import { loadYear, yearHref, yearParam, type YearView } from '#lib/stats/year/loadYear.ts';
	import YearOverTime from '#lib/stats/year/YearOverTime.svelte';
	import YearHabits from '#lib/stats/year/YearHabits.svelte';
	import YearWords from '#lib/stats/year/YearWords.svelte';
	import YearRecords from '#lib/stats/year/YearRecords.svelte';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	let now = $state(Date.now());
	const today = $derived(session.zone.day().today(now));
	const year = $derived(yearParam(page.url.searchParams.get('year'), today));
	const thisYear = $derived(Number(today.slice(0, 4)));

	const view = resource<YearView>(() => loadYear(session, workspace!.id, year, { now }), {
		key: () => [workspace?.id, year],
		gate: () => (workspace === null ? 'no-workspace' : null),
		empty: (v) => v.review.first === null
	});

	$effect(() =>
		onContextStale(session.zone, () => {
			now = Date.now();
			void view.reload();
		})
	);
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (id !== null && (touched === id || touched === ALL_WORKSPACES)) void view.reload();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	const firstYear = $derived(view.value?.firstYear ?? year);

	function go(target: number): void {
		void goto(yearHref(target, today), { reset: false }).catch(() => {});
	}
</script>

<section class="year" aria-labelledby="year-heading">
	<nav class="years" aria-label={t('stats.year.years')}>
		<IconButton
			label={t('stats.year.previous')}
			icon="back"
			disabled={year <= firstYear}
			onclick={() => go(year - 1)}
		/>
		<h2 id="year-heading" aria-live="polite">{String(year)}</h2>
		<IconButton
			label={t('stats.year.next')}
			icon="forward"
			placement="below-end"
			disabled={year >= thisYear}
			onclick={() => go(year + 1)}
		/>
	</nav>

	<LoadState
		resource={view}
		layout="inline"
		level={3}
		count={5}
		errorText={(err) => errorText(err, t('stats.year.loadFailed'))}
		noWorkspace={{ text: t('stats.year.noWorkspace') }}
		empty={year < thisYear
			? { title: t('stats.year.emptyPast', { year: String(year) }), text: t('stats.year.emptyPastText') }
			: { title: t('stats.year.empty', { year: String(year) }), text: t('stats.year.emptyText') }}
	>
		{#snippet children(v: YearView)}
			{@const r = v.review}
			{@const knownNow = v.known.points.at(-1)?.count ?? null}
			<div class="body">
				<p class="headline">
					{t('stats.year.headline', {
						count: r.totals.activeDays,
						n: formatNumber(r.totals.activeDays),
						time: formatDuration(r.totals.studySeconds + r.totals.readSeconds)
					})}
				</p>
				{#if r.beganThisYear && r.first !== null}
					<p class="quiet">
						{t('stats.year.began', { date: formatDay(r.first, { day: 'numeric', month: 'long' }) })}
					</p>
				{/if}

				<div class="stats">
					<Stat value={formatNumber(r.totals.activeDays)} label={t('stats.year.stat.days')} />
					<Stat
						value={formatDuration(r.totals.studySeconds + r.totals.readSeconds)}
						label={t('stats.year.stat.time')}
					/>
					<Stat value={formatNumber(r.totals.reviews)} label={t('stats.year.stat.reviews')} />
					<Stat value={formatNumber(r.totals.newCards)} label={t('stats.year.stat.newCards')} />
					{#if knownNow !== null}
						{@const gain = Math.max(0, knownNow - v.known.start)}
						<Stat
							value={formatNumber(knownNow)}
							label={t('stats.year.stat.known')}
							change={gain > 0
								? {
										text: t('stats.year.stat.knownGain', {
											count: gain,
											n: formatNumber(gain),
											year: String(r.year)
										}),
										direction: 'up'
									}
								: undefined}
						/>
					{/if}
					<Stat value={formatDuration(r.totals.readSeconds)} label={t('stats.year.stat.reading')} />
					<Stat
						value={t('stats.overview.streakDays', { count: r.streak?.days ?? 0 })}
						label={t('stats.year.stat.streak')}
					/>
				</div>

				{#if r.totals.points === null}
					<p class="quiet" role="status">{t('stats.year.offline')}</p>
				{/if}

				<YearOverTime review={r} {today} />
				<YearHabits review={r} />
				<YearWords review={r} known={v.known} language={workspace?.language ?? ''} />
				<YearRecords review={r} titles={v.titles} />
			</div>
		{/snippet}
	</LoadState>
</section>

<style>
	.year {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-3);
		max-width: 48rem;
	}
	.years {
		display: flex;
		align-items: center;
		gap: var(--space-1);
	}
	h2 {
		flex: 1;
		min-width: 0;
		margin: 0;
		text-align: center;
		font-size: var(--font-size-s);
		font-weight: var(--weight-medium);
		color: var(--readable-muted);
	}
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}
	.headline {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
	}
	.quiet {
		margin: calc(-1 * var(--space-3)) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(9rem, 1fr));
		gap: var(--space-4) var(--space-3);
		padding-bottom: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}
</style>
