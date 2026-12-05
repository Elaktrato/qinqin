<script lang="ts">
	// Reviews per day (core, Stats → Overview, also selectable for Home):
	// one bar for each of the last 30 learner days, today emphasised. The
	// bars are decorative; the visible summary and a visually hidden list
	// carry every number (design §9, "never colour alone").
	import { featureEnabled, FLASHCARDS_ID } from '#lib/features/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay } from '#lib/i18n/format.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { reviewsPerDay, type ReviewDay } from '#lib/stats/summary.ts';
	import { contextForData, onContextStale } from '#lib/studycore/currentContext.ts';
	import { ALL_WORKSPACES, onStudyChange, loadStudyHistory } from '#lib/studycore/data.ts';
	import WidgetCard from './WidgetCard.svelte';
	import { WidgetLoad } from './widgetLoad.svelte';
	import type { WidgetStatus } from './types';
	import { useSession } from '#lib/context/context.ts';


	const session = useSession();

	let noWorkspace = $state(false);
	// The last series of this workspace shows at once on a revisit (#290).
	const shown = new WidgetLoad<ReviewDay[]>(session, 'reviews-per-day', session.workspaces.current?.id ?? null);
	const series = $derived(shown.value);

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	// Before the states are known the feature counts as on (no flash of the note).
	const flashcardsOn = $derived(
		session.features.status === 'ready'
			? featureEnabled(FLASHCARDS_ID, session.features.list)
			: true
	);
	const total = $derived(series?.reduce((sum, day) => sum + day.count, 0) ?? 0);
	const todayCount = $derived(series?.find((day) => day.today)?.count ?? 0);
	const busiest = $derived(series?.reduce((max, day) => Math.max(max, day.count), 0) ?? 0);
	const withReviews = $derived(series?.filter((day) => day.count > 0) ?? []);
	const emptyText = $derived(
		flashcardsOn ? t('widgets.reviewsPerDay.empty') : t('stats.summary.noFlashcards')
	);
	const status = $derived<WidgetStatus>(
		noWorkspace
			? 'no-workspace'
			: !flashcardsOn
				? 'empty'
				: shown.loading
					? 'loading'
					: shown.error
						? 'error'
						: series !== null && total === 0
							? 'empty'
							: 'ready'
	);

	function dayText(day: ReviewDay): string {
		const date = formatDay(day.day, { day: 'numeric', month: 'short' });
		return t(day.today ? 'stats.reviewsPerDay.dayToday' : 'stats.reviewsPerDay.day', { day: date, count: day.count });
	}

	function height(day: ReviewDay): string {
		return `${busiest === 0 ? 0 : (day.count / busiest) * 100}%`;
	}

	async function load(workspace: number | null, force = false): Promise<void> {
		noWorkspace = workspace === null;
		if (workspace === null) {
			shown.clear();
			return;
		}
		await shown.run(
			workspace,
			async () => {
				const data = await loadStudyHistory(session.study, workspace, { force });
				const ctx = contextForData(session.zone, data, workspace);
				return reviewsPerDay({ workspaceId: workspace, now: Date.now(), day: ctx.day, reviews: data.reviews });
			},
			(err) => errorText(err, t('widgets.reviewsPerDay.loadFailed'))
		);
	}

	$effect(() => {
		if (!flashcardsOn) {
			// Switching the feature off drops the series and a load still running.
			shown.clear();
			noWorkspace = workspaceId === null;
			return;
		}
		void load(workspaceId);
	});
	$effect(() => onContextStale(session.zone, () => void load(workspaceId)));

	// A posted review or a study-data write changes the chart; the history
	// cache is dropped by both. Only this workspace (or all) triggers a load.
	$effect(() => {
		const id = workspaceId;
		const again = (touched: number): void => {
			if (id !== null && (touched === id || touched === ALL_WORKSPACES)) void load(id);
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});
</script>

<WidgetCard
	title={t('widgets.reviewsPerDay.title')}
	headingId="reviews-per-day-heading"
	{status}
	error={shown.error}
	stale={shown.stale}
	onretry={() => void load(workspaceId, true)}
	{emptyText}
>
	{#if series !== null}
		<p class="summary">{t('stats.reviewsPerDay.summary', { total, today: todayCount })}</p>

		<div class="chart" aria-hidden="true">
			{#each series as day (day.day)}
				<div class="column" data-day={day.day} title={dayText(day)}>
					{#if day.count > 0}
						<span class="bar" class:today={day.today} style:height={height(day)}></span>
					{/if}
				</div>
			{/each}
		</div>
		<div class="axis" aria-hidden="true">
			<span>{formatDay(series[0].day, { day: 'numeric', month: 'short' })}</span>
			<span>{formatDay(series[Math.floor(series.length / 2)].day, { day: 'numeric', month: 'short' })}</span>
			<span>{formatDay(series[series.length - 1].day, { day: 'numeric', month: 'short' })}</span>
		</div>

		<ul class="sr-only">
			{#each withReviews as day (day.day)}
				<li>{dayText(day)}</li>
			{/each}
		</ul>
	{/if}
</WidgetCard>

<style>
	.summary {
		margin: var(--space-3) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.chart {
		display: grid;
		grid-template-columns: repeat(30, minmax(0, 1fr));
		gap: 3px;
		align-items: end;
		height: 110px;
		margin-top: var(--space-2);
		box-shadow: inset 0 -1px 0 var(--hair);
	}

	.column {
		display: flex;
		align-items: flex-end;
		height: 100%;
		min-width: 0;
	}

	.bar {
		width: 100%;
		min-height: 2px;
		border-radius: 2px 2px 0 0;
		background: var(--accent-58);
	}

	.bar.today {
		background: var(--accent-100);
	}

	.axis {
		display: flex;
		justify-content: space-between;
		margin-top: var(--space-1);
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	@media (max-width: 719px) {
		.chart {
			height: 80px;
			gap: 2px;
		}
	}

	@media (forced-colors: active) {
		.bar {
			background: CanvasText;
		}
		.bar.today {
			outline: 2px solid Highlight;
			outline-offset: 1px;
		}
	}

	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
</style>
