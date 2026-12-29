<script lang="ts">
	// Progress → Overview (#363, Progress board): the characters donut on the map's set with three numbers, reviews
	// over 30 days as a line, time this week by area, and the month as dots. Every number comes from
	// lib/stats/loadOverview.ts (the rules: docs/contracts/stats/ "The overview"); this page only lays them out.
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { featureEnabled, FLASHCARDS_ID } from '#lib/features/index.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatNumber, formatPercent, formatWeekday } from '#lib/i18n/format.ts';
	import { loadOverview, type OverviewView } from '#lib/stats/loadOverview.ts';
	import { downCount } from '#lib/stats/mapSet.ts';
	import type { MonthCell } from '#lib/stats/overview.ts';
	import { formatDuration } from '#lib/stats/readingTime.ts';
	import { loadWeekShape, saveWeekShape, shapeStorage, type WeekShape } from '#lib/stats/weekShape.ts';
	import type { ReviewDay } from '#lib/stats/summary.ts';
	import type { KnownPoint } from '#lib/stats/knownOverTime.ts';
	import { kindLabel } from '#lib/features/flashcards/browse/browseView.ts';
	import { STUDIED_STAGES, stageLabel } from '#lib/stages/stages.ts';
	import { ALL_WORKSPACES, onStudyChange } from '#lib/studycore/data.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { addDays } from '#lib/time/studyDay.ts';
	import Donut from '#lib/ui/Donut.svelte';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import MonthDots from '#lib/ui/MonthDots.svelte';
	import { resource } from '#lib/ui/resource.svelte.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import BarRow from '#lib/ui/BarRow.svelte';
	import ShareBar from '#lib/ui/ShareBar.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import TrendLine from '#lib/ui/TrendLine.svelte';
	import Row from '#lib/ui/Row.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const flashcards = $derived(
		session.features.status === 'ready' ? featureEnabled(FLASHCARDS_ID, session.features.list) : true
	);

	const overview = resource<OverviewView>(
		() => {
			const ws = workspace!;
			return loadOverview(session, { id: ws.id, language: ws.language, settings: ws.settings }, { flashcards });
		},
		{
			key: () => [
				workspace?.id,
				workspace?.language,
				flashcards,
				JSON.stringify(workspace?.settings?.masteryMap ?? null)
			],
			gate: () => (workspace === null ? 'no-workspace' : null),
			empty: () => false
		}
	);

	// A new learner day, a posted review or a study-data write changes the numbers.
	$effect(() => onContextStale(session.zone, () => void overview.reload()));
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (id !== null && (touched === id || touched === ALL_WORKSPACES)) void overview.reload();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	const DONUT_ORDER = [...STUDIED_STAGES].reverse();

	// "Time this week" as a bar or a pie, remembered per browser.
	let weekShape = $state<WeekShape>(loadWeekShape(shapeStorage()));
	function pickWeekShape(value: string): void {
		weekShape = value === 'pie' ? 'pie' : 'bar';
		saveWeekShape(shapeStorage(), weekShape);
	}

	function reviewTip(day: ReviewDay): string {
		const date = formatDay(day.day, { day: 'numeric', month: 'short' });
		return t(day.today ? 'stats.reviewsPerDay.dayToday' : 'stats.reviewsPerDay.day', {
			day: date,
			count: day.count
		});
	}

	function knownTip(point: KnownPoint): string {
		if (point.current) return t('stats.overview.knownNow', { count: point.count });
		return t('stats.overview.knownWeek', {
			day: formatDay(point.monday, { day: 'numeric', month: 'short' }),
			count: point.count
		});
	}

	function dayTip(cell: MonthCell, goal: boolean): string {
		if (cell.day === null) return '';
		const day = formatDay(cell.day, { day: 'numeric', month: 'short' });
		if (cell.vacation) return t('stats.forecast.dayVacation', { day });
		if (goal && cell.share > 0) return t('stats.overview.dayGoal', { day, percent: formatPercent(cell.share) });
		return t(cell.done || cell.share > 0 ? 'stats.overview.dayStudied' : 'stats.overview.dayNone', { day });
	}

	function weekdays(today: string): string[] {
		const monday = addDays(today, -((new Date(`${today}T00:00:00Z`).getUTCDay() + 6) % 7));
		return Array.from({ length: 7 }, (_, i) => formatWeekday(addDays(monday, i), 'narrow'));
	}
</script>

<LoadState
	resource={overview}
	count={4}
	errorText={loadErrorText}
	noWorkspace={{ text: t('stats.overview.noWorkspace') }}
>
	{#snippet children(view: OverviewView)}
		{@const donut = view.donut}
		{@const monthName = formatDay(`${view.month.month}-01`, { month: 'long' })}
		{@const line = t(view.month.goal ? 'stats.overview.monthGoal' : 'stats.overview.monthStudied', {
			done: formatNumber(view.month.line.done),
			of: formatNumber(view.month.line.of)
		})}
		<div class="overview">
			{#if donut !== null || view.numbers !== null}
				<section class="head" aria-label={t('stats.overview.summary')}>
					{#if donut !== null}
						{@const down = downCount(donut.stats.byStage)}
						<Donut
							href="/stats/characters"
							value={formatNumber(down)}
							caption={t('stats.overview.of', { total: formatNumber(donut.stats.total) })}
							total={donut.stats.total}
							label={t('stats.overview.donutLabel', {
								down: formatNumber(down),
								total: formatNumber(donut.stats.total),
								set: donut.label
							})}
							segments={DONUT_ORDER.map((stage) => ({
								label: stageLabel(stage),
								value: donut.stats.byStage[stage],
								tone: stage
							}))}
						/>
					{/if}
					<div class="numbers">
						{#if donut !== null}<p class="kicker">
								{t('stats.overview.charactersOf', { set: donut.label })}
							</p>{/if}
						{#if view.numbers !== null}
							<dl>
								<div>
									<dt>{t('stats.summary.streak')}</dt>
									<dd>{t('stats.overview.streakDays', { count: view.numbers.streak })}</dd>
								</div>
								<div>
									<dt>{t('stats.summary.wordsKnown')}</dt>
									<dd>{formatNumber(view.numbers.wordsKnown)}</dd>
								</div>
								<div>
									<dt>{t('stats.summary.recall')}</dt>
									<dd>
										{view.numbers.recall.share === null
											? t('stats.overview.noValue')
											: formatPercent(view.numbers.recall.share)}
									</dd>
								</div>
							</dl>
						{/if}
					</div>
				</section>
			{/if}

			<!-- One way to the other Progress pages (design review 2026-12-29), right under the head numbers. -->
			<nav class="pages" aria-label={t('nav.more')}>
				<Row
					label={t('stats.week.title')}
					value={formatDuration(view.week.total)}
					href="/stats/week"
					tone="accent"
				>
					{#snippet lead()}<Icon name="stats" />{/snippet}
				</Row>
				<Row label={t('milestones.section')} value={line} href="/stats/milestones" tone="accent">
					{#snippet lead()}<Icon name="milestone" />{/snippet}
				</Row>
				<Row label={t('stats.year.link', { year: view.today.slice(0, 4) })} href="/stats/year" tone="accent">
					{#snippet lead()}<Icon name="star" />{/snippet}
				</Row>
			</nav>

			{#if view.reviews !== null}
				{@const series = view.reviews.series}
				{@const counts = series.map((d) => d.count)}
				<section aria-labelledby="reviews-heading">
					<SectionHeading id="reviews-heading" text={t('stats.overview.reviews')}>
						{#snippet actions()}<span class="meta">
								{t('stats.overview.reviewsMeta', { average: formatNumber(view.reviews!.average) })}
							</span>{/snippet}
					</SectionHeading>
					{#if counts.every((n) => n === 0)}
						<StateNote kind="empty" layout="inline" title={t('stats.overview.reviewsNone')} />
					{:else}
						<TrendLine
							average={view.reviews.average}
							label={t('stats.overview.reviewsLabel', {
								min: formatNumber(Math.min(...counts)),
								max: formatNumber(Math.max(...counts)),
								average: formatNumber(view.reviews.average)
							})}
							points={series.map((d) => ({ value: d.count, tip: reviewTip(d) }))}
						/>
					{/if}
				</section>
			{/if}

			{#if view.recallByKind !== null}
				<section aria-labelledby="recall-kinds-heading">
					<SectionHeading id="recall-kinds-heading" text={t('stats.overview.recallKinds')}>
						{#snippet actions()}<span class="meta">{t('stats.overview.recallKindsMeta')}</span>{/snippet}
					</SectionHeading>
					{#each view.recallByKind as row (row.kind)}
						<BarRow
							label={kindLabel(row.kind)}
							value={row.share === null
								? t('stats.overview.recallKindLater', { count: row.base })
								: t('stats.overview.recallKindValue', {
										percent: formatPercent(row.share),
										count: row.base
									})}
							share={row.share ?? 0}
						/>
					{:else}
						<StateNote kind="empty" layout="inline" title={t('stats.overview.recallKindsNone')} />
					{/each}
				</section>
			{/if}

			{#if view.known !== null && view.known.points.length > 0}
				{@const series = view.known}
				{@const known = series.points}
				{@const first = known[0].count}
				{@const last = known[known.length - 1].count}
				<section aria-labelledby="known-heading">
					<SectionHeading id="known-heading" text={t('stats.overview.known')}>
						{#snippet actions()}<span class="meta">
								{t('stats.overview.knownMeta', {
									count: known.length,
									change: t('stats.overview.knownChange', {
										count: Math.max(0, last - series.start)
									})
								})}
							</span>{/snippet}
					</SectionHeading>
					{#if series.start === 0 && known.every((p) => p.count === 0)}
						<StateNote kind="empty" layout="inline" title={t('stats.overview.knownNone')} />
					{:else}
						<TrendLine
							label={t('stats.overview.knownLabel', {
								weeks: formatNumber(known.length),
								first: formatNumber(first),
								last: formatNumber(last)
							})}
							points={known.map((p) => ({ value: p.count, tip: knownTip(p) }))}
						/>
					{/if}
				</section>
			{/if}

			<section aria-labelledby="week-heading">
				<SectionHeading id="week-heading" text={t('stats.overview.week')} />
				{#if view.week.areas.length === 0}
					<p class="quiet">{t('stats.overview.weekNone')}</p>
				{:else}
					<div class="shape">
						<InlineChoice
							label={t('stats.overview.weekShape')}
							hideLabel
							value={weekShape}
							options={[
								{ value: 'bar', label: t('stats.overview.weekShapeBar') },
								{ value: 'pie', label: t('stats.overview.weekShapePie') }
							]}
							onchange={pickWeekShape}
						/>
					</div>
					<ShareBar
						shape={weekShape}
						label={t('stats.overview.weekLabel')}
						parts={view.week.areas.map((a) => ({
							label:
								a.area === 'flashcards'
									? t('stats.overview.area.flashcards')
									: t('stats.overview.area.reading'),
							value: a.seconds,
							text: formatDuration(a.seconds)
						}))}
					/>
				{/if}
			</section>

			<section aria-labelledby="month-heading">
				<SectionHeading id="month-heading" text={monthName}>
					{#snippet actions()}<span class="meta">{line}</span>{/snippet}
				</SectionHeading>
				<MonthDots
					label={t('stats.overview.monthLabel', { month: monthName, line })}
					weekdays={weekdays(view.today)}
					cells={view.month.cells.map((cell) => ({ ...cell, tip: dayTip(cell, view.month.goal) }))}
				/>
			</section>

			{#if view.activityFailed}
				<p class="quiet" role="status">{t('stats.overview.activityFailed')}</p>
			{/if}
		</div>
	{/snippet}
</LoadState>

<style>
	.overview {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-5);
	}
	.head {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		padding-bottom: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}
	.numbers {
		flex: 1 1 auto;
		min-width: 0;
		display: grid;
		gap: var(--space-1);
	}
	.kicker {
		margin: 0;
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	dl {
		display: grid;
		gap: var(--space-1);
		margin: 0;
	}
	dl div {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: var(--space-3);
	}
	dt {
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	dd {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
	}
	/* Desktop (#369): the three numbers side by side, each over its label, instead of a label at one edge of the
	   column and its number at the other. */
	@media (min-width: 720px) {
		dl {
			grid-template-columns: repeat(3, minmax(0, 1fr));
			gap: var(--space-4);
		}
		dl div {
			flex-direction: column-reverse;
			justify-content: flex-end;
			align-items: flex-start;
			gap: 0;
		}
		dd {
			font-size: var(--font-size-xl);
		}
	}
	.meta,
	.quiet {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.quiet {
		margin: 0;
	}
	.shape {
		display: flex;
		justify-content: flex-end;
		margin-top: var(--space-2);
	}
	section > :global(.trend),
	section > :global(.share),
	section > :global(.month) {
		margin-top: var(--space-2);
	}
</style>
