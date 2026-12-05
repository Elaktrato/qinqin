<script lang="ts">
	// The review forecast on Home (#304; only when added in the widget editor): this week (today and the next six
	// days) as a strip of bars with each day's total under it, for the whole workspace. Derived from the schedule the
	// sessions use, never stored (lib/stats/forecast.ts, docs/contracts/stats/). The full forecast is Progress →
	// Forecast (#363, routes/stats/forecast). The bars are decorative: each day's name says its total.
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { featureEnabled, FLASHCARDS_ID } from '#lib/features/index.ts';
	import { scheduleIndex, type ScheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
	import { sessionKinds } from '#lib/features/flashcards/decks/studyStart.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatWeekday } from '#lib/i18n/format.ts';
	import {
		HOME_FORECAST_DAYS,
		joinSentences,
		reviewForecast,
		reviewsOf,
		totalOf,
		type ForecastDay
	} from '#lib/stats/forecast.ts';
	import { contextForData, onContextStale } from '#lib/studycore/currentContext.ts';
	import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import type { StudyContext } from '#lib/studycore/studyContext.ts';
	import { isSuspended } from '#lib/studycore/suspend.ts';
	import { GENERAL_DECK_ID, type StudyHistory } from '#lib/studycore/types.ts';
	import WidgetCard from './WidgetCard.svelte';
	import { WidgetLoad } from './widgetLoad.svelte';
	import type { WidgetStatus } from './types';

	const session = useSession();

	interface Loaded {
		data: StudyHistory;
		ctx: StudyContext;
		w: readonly number[];
		index: ScheduleIndex;
		/** When the data was read: the forecast's "now" (a new day reloads). */
		at: number;
	}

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

	const days = HOME_FORECAST_DAYS;

	const existingDecks = $derived(
		loaded === null ? [GENERAL_DECK_ID] : [GENERAL_DECK_ID, ...loaded.data.decks.map((d) => d.id)]
	);
	const scope = $derived(existingDecks);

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

	function dateText(day: string): string {
		return formatDay(day, { day: 'numeric', month: 'short' });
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
	headingId="review-forecast-home-heading"
	{status}
	error={shown.error}
	stale={shown.stale}
	onretry={() => void load(workspaceId, true)}
	emptyText={flashcardsOn ? t('widgets.forecast.empty') : t('stats.summary.noFlashcards')}
>
	{#snippet actions()}
		{#if status === 'ready'}<a class="open" href="/stats/forecast">{t('widgets.forecast.open')}</a>{/if}
	{/snippet}
	{#if forecast !== null}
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
	{/if}
</WidgetCard>

<style>
	.open {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--reading-accent);
		text-decoration: none;
	}

	.summary {
		margin: var(--space-3) 0 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}

	.note {
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}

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

	@media (forced-colors: active) {
		.strip-bar {
			forced-color-adjust: none;
		}
	}
</style>
