<script lang="ts">
	// Review forecast (#304, Stats → Overview; Home only when added in the
	// widget editor): the reviews due on each learner day of the next 7, 30 or
	// 90 days by word state, plus the new cards the daily limits admit, for the
	// workspace or one deck. Derived from the schedule the sessions use, never
	// stored (lib/stats/forecast.ts, docs/contracts/stats/). The bars are
	// decorative: the summary, the legend and "Show as table" carry every
	// number (design §9, "never colour alone"). `compact` is the Home strip:
	// this week (today and the next six days), totals under the bars.
	import { stageLabel } from '#lib/stages/stages.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { featureEnabled, FLASHCARDS_ID } from '#lib/features/index.ts';
	import { scheduleIndex, type ScheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
	import { sessionKinds } from '#lib/features/flashcards/decks/studyStart.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatWeekday } from '#lib/i18n/format.ts';
	import {
		DEFAULT_FORECAST_RANGE,
		FORECAST_RANGES,
		HOME_FORECAST_DAYS,
		joinSentences,
		reviewForecast,
		reviewsOf,
		totalOf,
		type ForecastDay,
		type ForecastRange
	} from '#lib/stats/forecast.ts';
	import { contextForData, onContextStale } from '#lib/studycore/currentContext.ts';
	import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import type { StudyContext } from '#lib/studycore/studyContext.ts';
	import { isSuspended } from '#lib/studycore/suspend.ts';
	import { GENERAL_DECK_ID, type StudyHistory } from '#lib/studycore/types.ts';
	import Select from '#lib/ui/Select.svelte';
	import WidgetCard from './WidgetCard.svelte';
	import { WidgetLoad } from './widgetLoad.svelte';
	import type { WidgetStatus } from './types';

	let { compact = false }: { compact?: boolean } = $props();

	const session = useSession();
	const uid = $props.id();

	interface Loaded {
		data: StudyHistory;
		ctx: StudyContext;
		w: readonly number[];
		index: ScheduleIndex;
		/** When the data was read: the forecast's "now" (a new day reloads). */
		at: number;
	}

	const ALL = 'all';

	let noWorkspace = $state(false);
	// The last data of this workspace shows at once on a revisit (#290).
	const shown = new WidgetLoad<Loaded>(session, 'review-forecast', session.workspaces.current?.id ?? null);
	const loaded = $derived(shown.value);
	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const language = $derived(session.workspaces.current?.language ?? '');
	// The widget needs flashcards (the registry hides it otherwise); before the states are known it counts as on.
	const flashcardsOn = $derived(
		session.features.status === 'ready' ? featureEnabled(FLASHCARDS_ID, session.features.list) : true
	);

	let range = $state<ForecastRange>(DEFAULT_FORECAST_RANGE);
	let deck = $state<string>(ALL);
	const days = $derived(compact ? HOME_FORECAST_DAYS : range);

	const existingDecks = $derived(
		loaded === null ? [GENERAL_DECK_ID] : [GENERAL_DECK_ID, ...loaded.data.decks.map((d) => d.id)]
	);
	// General only when it holds cards, then the learner's decks by name (the decks list's order).
	const deckOptions = $derived.by(() => {
		if (loaded === null) return [];
		const { cards, decks } = loaded.data;
		const general = cards.some((card) => card.deckIds.includes(GENERAL_DECK_ID))
			? [{ value: GENERAL_DECK_ID, label: t('flashcards.deck.general') }]
			: [];
		const own = decks
			.filter((d) => d.id !== GENERAL_DECK_ID)
			.sort((a, b) => a.name.localeCompare(b.name) || (a.id < b.id ? -1 : 1))
			.map((d) => ({ value: d.id, label: d.name }));
		return [{ value: ALL, label: t('study.decks.all') }, ...general, ...own];
	});
	// A deck deleted elsewhere falls back to all decks.
	const scope = $derived(deck !== ALL && existingDecks.includes(deck) ? [deck] : existingDecks);

	const forecast = $derived.by(() => {
		if (loaded === null || workspaceId === null) return null;
		const { data, ctx, w, index, at } = loaded;
		const kinds = sessionKinds(session.setups.of(workspaceId).setup, scope, data.deckSettings, language);
		return reviewForecast({
			cards: data.cards,
			reviews: data.reviews,
			deckIds: scope,
			kinds,
			deckSettings: data.deckSettings,
			now: new Date(at),
			w,
			ctx,
			days,
			scheduleOf: (id) => index.get(id) ?? null
		});
	});
	// Another device may have changed the study setup (its kinds).
	$effect(() => {
		if (workspaceId !== null) void session.setups.refresh(workspaceId);
	});

	const series = $derived(forecast?.days ?? []);
	const totals = $derived(
		series.reduce(
			(sum, d) => ({
				learning: sum.learning + d.learning,
				young: sum.young + d.young,
				mature: sum.mature + d.mature,
				fresh: sum.fresh + d.fresh
			}),
			{ learning: 0, young: 0, mature: 0, fresh: 0 }
		)
	);
	const reviewTotal = $derived(totals.learning + totals.young + totals.mature);
	const todayCount = $derived(series[0] === undefined ? 0 : reviewsOf(series[0]));
	// Two sentences in one line, spaced as the language writes them (no space after 。).
	const summaryText = $derived(
		joinSentences([
			t('stats.forecast.summary', { count: reviewTotal, days, today: todayCount }),
			totals.fresh > 0 ? t('stats.forecast.newCards', { count: totals.fresh }) : ''
		])
	);
	const busiest = $derived(series.reduce((max, d) => Math.max(max, totalOf(d)), 0));
	const allVacation = $derived(series.length > 0 && series.every((d) => d.vacation));
	const firstStudyDay = $derived(series.find((d) => !d.vacation) ?? null);
	const anyVacation = $derived(series.some((d) => d.vacation));
	const hasCards = $derived(
		loaded !== null &&
			loaded.data.cards.some((card) => !isSuspended(card) && card.deckIds.some((id) => existingDecks.includes(id)))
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
						: loaded !== null && !hasCards
							? 'empty'
							: 'ready'
	);

	/** The segments of a day's bar, bottom first: mature, young, learning, new. */
	const PARTS = [
		{ key: 'mature', label: () => stageLabel('mature') },
		{ key: 'young', label: () => stageLabel('young') },
		{ key: 'learning', label: () => stageLabel('learning') },
		{ key: 'fresh', label: () => stageLabel('new') }
	] as const;
	// The legend reads like the word states: new, learning, young, mature.
	const LEGEND = [...PARTS].reverse();

	function dateText(day: string): string {
		return formatDay(day, { day: 'numeric', month: 'short' });
	}

	function rowDate(day: ForecastDay): string {
		return day.today ? t('stats.forecast.today') : formatDay(day.day, { weekday: 'short', day: 'numeric', month: 'short' });
	}

	// Seen: the short weekday; spoken: the long one (a lone 水 can be read みず).
	function stripLabel(day: ForecastDay, style: 'short' | 'long' = 'short'): string {
		return day.today ? t('stats.forecast.today') : formatWeekday(day.day, style);
	}

	function spokenDay(day: ForecastDay): string {
		return dayText(day, stripLabel(day, 'long'));
	}

	function dayText(day: ForecastDay, label: string): string {
		return day.vacation ? t('stats.forecast.dayVacation', { day: label }) : t('stats.forecast.dayTitle', { day: label, count: totalOf(day) });
	}

	function share(n: number): string {
		return `${busiest === 0 ? 0 : (n / busiest) * 100}%`;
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
				const at = Date.now();
				const ctx = contextForData(session.zone, data, workspace, at);
				const w = activeWeights(data);
				// One replay per reviewed card serves every range and deck.
				return { data, ctx, w, index: scheduleIndex(data.cards, data.reviews, w, ctx.clock), at };
			},
			(err) => errorText(err, t('widgets.forecast.loadFailed'))
		);
	}

	$effect(() => {
		if (!flashcardsOn) {
			shown.clear();
			noWorkspace = workspaceId === null;
			return;
		}
		void load(workspaceId);
	});
	// A new learner day (or a zone change) moves every bar.
	$effect(() => onContextStale(session.zone, () => void load(workspaceId)));
	// A posted review or a study-data write (a suspended card, a new deck) changes the forecast.
	$effect(() => {
		const id = workspaceId;
		const again = (touched: number): void => {
			if (touches(touched, id)) void load(id);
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
	title={t('widgets.forecast.title')}
	headingId={compact ? 'review-forecast-home-heading' : 'review-forecast-heading'}
	{status}
	error={shown.error}
	stale={shown.stale}
	onretry={() => void load(workspaceId, true)}
	emptyText={flashcardsOn ? t('widgets.forecast.empty') : t('stats.summary.noFlashcards')}
>
	{#if forecast !== null}
		{#if !compact}
			<div class="controls">
				<fieldset class="range">
					<legend class="sr">{t('stats.forecast.range')}</legend>
					{#each FORECAST_RANGES as option (option)}
						<label class="seg" class:on={range === option}>
							<input type="radio" name="{uid}-range" value={option} bind:group={range} />
							<span>{t('stats.forecast.rangeDays', { count: option })}</span>
						</label>
					{/each}
				</fieldset>
				{#if deckOptions.length > 2}
					<div class="deck">
						<Select label={t('stats.forecast.deck')} options={deckOptions} bind:value={deck} data-testid="forecast-deck" />
					</div>
				{/if}
			</div>
		{/if}

		<p class="summary" data-testid="forecast-summary">{summaryText}</p>
		{#if allVacation}
			<p class="note">{t('stats.forecast.allVacation')}</p>
		{:else if forecast.overdue > 0 && firstStudyDay !== null}
			<p class="note">
				{firstStudyDay.today
					? t('stats.forecast.overdue', { count: forecast.overdue })
					: t('stats.forecast.overdueAfter', { count: forecast.overdue, day: dateText(firstStudyDay.day) })}
			</p>
		{/if}

		{#if compact}
			<ol class="strip" aria-label={t('stats.forecast.caption')}>
				{#each series as day (day.day)}
					<li class="strip-day" class:today={day.today} class:vacation={day.vacation} aria-label={spokenDay(day)}>
						<span class="strip-track" aria-hidden="true">
							{#if !day.vacation && totalOf(day) > 0}
								<span class="strip-bar" style:height={share(totalOf(day))}></span>
							{/if}
						</span>
						<span class="strip-count" aria-hidden="true">{day.vacation ? '–' : totalOf(day)}</span>
						<span class="strip-label" aria-hidden="true">{stripLabel(day)}</span>
					</li>
				{/each}
			</ol>
		{:else}
			<div class="chart" style:--days={series.length} aria-hidden="true">
				{#each series as day (day.day)}
					<div class="column" class:today={day.today} class:vacation={day.vacation} data-day={day.day} title={dayText(day, dateText(day.day))}>
						{#if !day.vacation}
							{#each PARTS as part (part.key)}
								{#if day[part.key] > 0}
									<span class="part fc-{part.key}" style:height={share(day[part.key])}></span>
								{/if}
							{/each}
						{/if}
					</div>
				{/each}
			</div>
			<div class="axis" aria-hidden="true">
				<span>{dateText(series[0].day)}</span>
				<span>{dateText(series[Math.floor(series.length / 2)].day)}</span>
				<span>{dateText(series[series.length - 1].day)}</span>
			</div>

			<ul class="legend">
				{#each LEGEND as part (part.key)}
					<li>
						<span class="swatch fc-{part.key}" aria-hidden="true"></span>
						{part.label()} <strong>{totals[part.key]}</strong>
					</li>
				{/each}
				{#if anyVacation}
					<li>
						<span class="swatch vacation-swatch" aria-hidden="true"></span>
						{t('stats.forecast.vacation')}
					</li>
				{/if}
			</ul>

			<details class="table">
				<summary>{t('stats.forecast.showTable')}</summary>
				<!-- Scrolls sideways when the columns do not fit; focusable so keyboards can scroll it. -->
				<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
				<div class="table-wrap" tabindex="0" role="region" aria-label={t('stats.forecast.caption')}>
					<table>
						<caption class="sr">{t('stats.forecast.caption')}</caption>
						<thead>
							<tr>
								<th scope="col">{t('stats.forecast.colDay')}</th>
								{#each LEGEND as part (part.key)}
									<th scope="col" class="num">{part.label()}</th>
								{/each}
								<th scope="col" class="num">{t('stats.forecast.colTotal')}</th>
							</tr>
						</thead>
						<tbody>
							{#each series as day (day.day)}
								<tr class:today={day.today}>
									<th scope="row">{rowDate(day)}</th>
									{#if day.vacation}
										<td colspan="5" class="vacation-cell">{t('stats.forecast.vacation')}</td>
									{:else}
										{#each LEGEND as part (part.key)}
											<td class="num">{day[part.key]}</td>
										{/each}
										<td class="num">{totalOf(day)}</td>
									{/if}
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			</details>

			<p class="note">{t('stats.forecast.note')}</p>
		{/if}
	{/if}
</WidgetCard>

<style>
	.controls {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: var(--space-3) var(--space-5);
		margin-top: var(--space-3);
	}

	.range {
		display: inline-flex;
		max-width: 100%;
		margin: 0;
		padding: 0;
		border: 1px solid var(--line);
		border-radius: 999px;
		overflow: hidden;
	}

	.seg {
		position: relative;
		display: inline-flex;
		align-items: center;
		min-height: 2.25rem;
		padding: 0 var(--space-3);
		font-size: var(--font-size-s);
		cursor: pointer;
		/* At the largest reading settings (#234) a segment's label wraps at its space instead of widening the page. */
		min-width: 0;
		text-align: center;
	}

	.seg + .seg {
		border-left: 1px solid var(--line);
	}

	.seg input {
		position: absolute;
		inset: 0;
		margin: 0;
		opacity: 0;
		cursor: pointer;
	}

	.seg.on {
		background: var(--accent-14);
		font-weight: var(--weight-strong);
	}

	.seg:has(input:focus-visible) {
		outline: var(--focus-ring);
		outline-offset: -2px;
	}

	.deck {
		flex: 1 1 10rem;
		min-width: 0;
		max-width: 16rem;
	}

	.summary {
		margin: var(--space-3) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.note {
		margin: var(--space-2) 0 0;
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.chart {
		display: grid;
		grid-template-columns: repeat(var(--days), minmax(0, 1fr));
		gap: 2px;
		align-items: end;
		height: 120px;
		margin-top: var(--space-2);
		box-shadow: inset 0 -1px 0 var(--hair);
	}

	.column {
		position: relative;
		display: flex;
		flex-direction: column-reverse;
		justify-content: flex-start;
		height: 100%;
		min-width: 0;
	}

	.part {
		display: block;
		width: 100%;
		min-height: 2px;
	}

	.part:last-child {
		border-radius: 2px 2px 0 0;
	}

	/* Today: a tick under its column (the colours already mean word states). */
	.column.today::after {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		bottom: -5px;
		height: 3px;
		border-radius: 2px;
		background: var(--text);
	}

	.column.vacation {
		background: repeating-linear-gradient(135deg, var(--hair) 0 2px, transparent 2px 5px);
		height: 30%;
		align-self: end;
	}

	/* The stage colours (lib/stages): one meaning per colour across Stats. */
	.fc-fresh {
		background: var(--stage-new);
	}

	.fc-learning {
		background: var(--stage-learning);
	}

	.fc-young {
		background: var(--stage-young);
	}

	.fc-mature {
		background: var(--stage-mature);
	}

	.axis {
		display: flex;
		justify-content: space-between;
		margin-top: var(--space-2);
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem 1rem;
		margin: var(--space-3) 0 0;
		padding: 0;
		list-style: none;
		font-size: 0.85rem;
	}

	.legend li {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
	}

	.swatch {
		display: inline-block;
		width: 0.7rem;
		height: 0.7rem;
		border-radius: 0.15rem;
	}

	.vacation-swatch {
		background: repeating-linear-gradient(135deg, var(--readable-muted) 0 1px, transparent 1px 3px);
		border: 1px solid var(--hair);
	}

	.table {
		margin-top: var(--space-3);
		font-size: 0.85rem;
	}

	.table summary {
		cursor: pointer;
		min-height: 2.25rem;
		display: flex;
		align-items: center;
		color: var(--accent);
	}

	.table summary:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.table-wrap {
		max-height: 24rem;
		overflow: auto;
	}

	table {
		width: 100%;
		border-collapse: collapse;
	}

	th,
	td {
		padding: 0.3rem 0.35rem;
		border-bottom: 1px solid color-mix(in srgb, currentColor 12%, transparent);
		text-align: left;
	}

	thead th {
		position: sticky;
		top: 0;
		background: var(--panel, var(--bg));
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--readable-muted);
	}

	tbody th {
		font-weight: 500;
		white-space: nowrap;
	}

	tr.today th {
		font-weight: var(--weight-strong);
	}

	.num {
		text-align: right;
		font-variant-numeric: tabular-nums;
	}

	.vacation-cell {
		color: var(--readable-muted);
	}

	/* Home: this week, seven days with their totals. */
	.strip {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: var(--space-2);
		margin: var(--space-3) 0 0;
		padding: 0;
		list-style: none;
	}

	.strip-day {
		display: grid;
		justify-items: center;
		gap: var(--space-1);
		min-width: 0;
	}

	.strip-track {
		display: flex;
		align-items: flex-end;
		width: 100%;
		height: 56px;
		box-shadow: inset 0 -1px 0 var(--hair);
	}

	.strip-day.vacation .strip-track {
		background: repeating-linear-gradient(135deg, var(--hair) 0 2px, transparent 2px 5px);
	}

	.strip-bar {
		width: 100%;
		min-height: 2px;
		border-radius: 2px 2px 0 0;
		background: var(--accent-58);
	}

	.strip-day.today .strip-bar {
		background: var(--accent-100);
	}

	.strip-count {
		font-size: var(--font-size-s);
		font-variant-numeric: tabular-nums;
	}

	.strip-label {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: var(--font-size-label);
		color: var(--readable-muted);
	}

	.strip-day.today .strip-label {
		color: var(--text);
		font-weight: var(--weight-strong);
	}

	@media (max-width: 719px) {
		.chart {
			height: 90px;
			gap: 1px;
		}
	}

	@media (forced-colors: active) {
		/* The ramp is kept; the table carries the numbers. */
		.part,
		.strip-bar,
		.swatch {
			forced-color-adjust: none;
		}
		.column.today::after {
			background: Highlight;
		}
		.seg.on {
			outline: 2px solid Highlight;
		}
	}

	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
	}
</style>
