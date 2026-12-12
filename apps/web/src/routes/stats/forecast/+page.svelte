<script lang="ts">
	// Progress → Forecast (#304, #363; ProgressForecast board): the reviews and new cards due on each learner day of
	// the next 7, 30 or 90 days, for the workspace or one deck, with the numbers over them (today, the average, the
	// busiest day), the study plan's exam on its day, what falls due by area, and "new cards a day" as a what-if:
	// choosing another number re-runs the forecast with it and says where the reviews settle (nothing is stored).
	// Rules: lib/stats/forecast.ts (docs/contracts/stats/forecast.json) and lib/stats/forecastView.ts (what-if.json).
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { featureEnabled, FLASHCARDS_ID } from '#lib/features/index.ts';
	import { sessionKinds } from '#lib/features/flashcards/decks/studyStart.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatNumber, formatWeekday } from '#lib/i18n/format.ts';
	import {
		DEFAULT_FORECAST_RANGE,
		FORECAST_RANGES,
		joinSentences,
		reviewForecast,
		reviewsOf,
		totalOf,
		type ForecastDay,
		type ForecastRange
	} from '#lib/stats/forecast.ts';
	import {
		areaTotals,
		forecastNumbers,
		minutesFor,
		newPerDayOptions,
		whatIf,
		withNewPerDay,
		type ForecastArea
	} from '#lib/stats/forecastView.ts';
	import { loadForecast, type ForecastData } from '#lib/stats/loadForecast.ts';
	import { stageLabel } from '#lib/stages/stages.ts';
	import { PLAN_HREF, targetTitle } from '#lib/studyplan/planText.ts';
	import { ALL_WORKSPACES, onStudyChange } from '#lib/studycore/data.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { isSuspended } from '#lib/studycore/suspend.ts';
	import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
	import { addDays } from '#lib/time/studyDay.ts';
	import DayStack from '#lib/ui/DayStack.svelte';
	import InlineChoice from '#lib/ui/InlineChoice.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import { resource } from '#lib/ui/resource.svelte.ts';
	import Row from '#lib/ui/Row.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const flashcards = $derived(
		session.features.status === 'ready' ? featureEnabled(FLASHCARDS_ID, session.features.list) : true
	);
	const ALL = 'all';

	const loaded = resource<ForecastData>(
		() => {
			const ws = workspace!;
			return loadForecast(session, { id: ws.id, language: ws.language }, session.features.list);
		},
		{
			key: () => [workspace?.id, workspace?.language],
			gate: () => (!flashcards ? 'off' : workspace === null ? 'no-workspace' : null),
			empty: () => false
		}
	);
	$effect(() => onContextStale(session.zone, () => void loaded.reload()));
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (id !== null && (touched === id || touched === ALL_WORKSPACES)) void loaded.reload();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});
	// Another device may have changed the study setup (its kinds).
	$effect(() => {
		if (workspace !== null) void session.setups.refresh(workspace.id);
	});

	let range = $state<ForecastRange>(DEFAULT_FORECAST_RANGE);
	let deck = $state<string>(ALL);
	// The what-if's number; null = the workspace's own limit (the real forecast).
	let chosen = $state<number | null>(null);

	function view(f: ForecastData) {
		const language = workspace?.language ?? '';
		const { data, ctx, w, index, at } = f;
		const existing = [GENERAL_DECK_ID, ...data.decks.map((d) => d.id)];
		const scope = deck !== ALL && existing.includes(deck) ? [deck] : existing;
		const kinds = sessionKinds(session.setups.of(workspace!.id).setup, scope, data.deckSettings, language);
		const own = newPerDayOptions(f.limitNew);
		const perDay = chosen ?? own.current;
		const whatIfOn = chosen !== null && chosen !== f.limitNew;
		const forecast = reviewForecast({
			cards: data.cards,
			reviews: data.reviews,
			deckIds: scope,
			kinds,
			deckSettings: data.deckSettings,
			now: new Date(at),
			w,
			ctx: whatIfOn ? { ...ctx, limits: withNewPerDay(ctx.limits, perDay) } : ctx,
			days: range,
			scheduleOf: (id) => index.get(id) ?? null
		});
		const wanted = new Set(scope);
		const waiting = data.cards.filter(
			(card) =>
				!isSuspended(card) &&
				kinds.includes(card.kind) &&
				card.deckIds.some((id) => wanted.has(id)) &&
				(index.get(card.id) ?? null) === null
		).length;
		const days = forecast.days;
		const last = days[days.length - 1]?.day ?? ctx.day.today(at);
		const plan = f.plan?.kind === 'ready' ? f.plan : null;
		const planLine =
			plan !== null && plan.pace.daysLeft > 0 && plan.pace.words.left > 0
				? { left: plan.pace.words.left, daysLeft: plan.pace.daysLeft }
				: null;
		const deckOptions = [
			{ value: ALL, label: t('study.decks.all') },
			...(data.cards.some((card) => card.deckIds.includes(GENERAL_DECK_ID))
				? [{ value: GENERAL_DECK_ID, label: t('flashcards.deck.general') }]
				: []),
			...data.decks
				.filter((d) => d.id !== GENERAL_DECK_ID)
				.sort((a, b) => a.name.localeCompare(b.name) || (a.id < b.id ? -1 : 1))
				.map((d) => ({ value: d.id, label: d.name }))
		];
		return {
			forecast,
			numbers: forecastNumbers(days),
			areas: areaTotals({
				flashcards: days.reduce((n, d) => n + totalOf(d), 0),
				grammarDue: f.grammarDue,
				drillDue: f.drillDue,
				end: ctx.day.dayStart(addDays(last, 1))
			}),
			perDay,
			options: own.options,
			projection: whatIf({ perDay, rates: f.rates, waiting, plan: planLine }),
			plan,
			exam: plan !== null && days.some((d) => d.day === plan.target.row.date) ? plan.target.row.date : null,
			deckOptions,
			waiting,
			hasCards: data.cards.some((card) => !isSuspended(card) && card.deckIds.some((id) => existing.includes(id))),
			secondsPer: f.secondsPer
		};
	}

	const shown = $derived(loaded.value === undefined ? null : view(loaded.value));

	function axisLabel(day: ForecastDay, i: number, count: number): string {
		if (day.today) return t('stats.forecast.today');
		const step = count <= 7 ? 1 : count <= 30 ? 7 : 14;
		// A date label is wider than its column: none in the last days, where it would run off the edge.
		if (i % step !== 0 || (count > 7 && i > count - 8)) return '';
		return count <= 7 ? formatWeekday(day.day, 'short') : formatDay(day.day, { day: 'numeric', month: 'short' });
	}

	function dateText(day: string): string {
		return formatDay(day, { day: 'numeric', month: 'short' });
	}

	function dayTip(day: ForecastDay): string {
		const label = day.today ? t('stats.forecast.today') : dateText(day.day);
		return day.vacation
			? t('stats.forecast.dayVacation', { day: label })
			: t('stats.forecast.dayTitle', { day: label, count: totalOf(day) });
	}

	function rowDate(day: ForecastDay): string {
		return day.today
			? t('stats.forecast.today')
			: formatDay(day.day, { weekday: 'short', day: 'numeric', month: 'short' });
	}

	function minutes(count: number, secondsPer: number | null): string | undefined {
		return secondsPer === null || count === 0
			? undefined
			: t('stats.forecast.minutes', { minutes: formatNumber(minutesFor(count, secondsPer)) });
	}

	const AREA: Record<ForecastArea, () => string> = {
		flashcards: () => t('stats.forecast.area.flashcards'),
		grammar: () => t('stats.forecast.area.grammar'),
		drills: () => t('stats.forecast.area.drills')
	};
	const LEGEND = [
		{ key: 'fresh', label: () => stageLabel('new') },
		{ key: 'learning', label: () => stageLabel('learning') },
		{ key: 'young', label: () => stageLabel('young') },
		{ key: 'mature', label: () => stageLabel('mature') }
	] as const;
</script>

<LoadState
	resource={loaded}
	count={4}
	errorText={loadErrorText}
	off={{ title: t('stats.forecast.offTitle') }}
	noWorkspace={{ text: t('stats.forecast.noWorkspace') }}
>
	{#snippet children(_data: ForecastData)}
		{#if shown !== null}
			{@const days = shown.forecast.days}
			{@const totals = days.reduce(
				(sum, d) => ({ reviews: sum.reviews + reviewsOf(d), fresh: sum.fresh + d.fresh }),
				{ reviews: 0, fresh: 0 }
			)}
			<div class="forecast">
				{#if !shown.hasCards}
					<StateNote kind="empty" layout="inline" title={t('widgets.forecast.empty')} />
				{:else}
					<dl class="numbers" aria-label={t('stats.forecast.numbersLabel')}>
						<div>
							<dt>{t('stats.forecast.today')}</dt>
							<dd>{formatNumber(shown.numbers.today)}</dd>
							{#if minutes(shown.numbers.today, shown.secondsPer)}<dd class="sub">
									{minutes(shown.numbers.today, shown.secondsPer)}
								</dd>{/if}
						</div>
						<div>
							<dt>{t('stats.forecast.average')}</dt>
							<dd>{t('stats.forecast.perDay', { n: formatNumber(shown.numbers.average) })}</dd>
							<dd class="sub">{t('stats.forecast.rangeDays', { count: range })}</dd>
						</div>
						<div>
							<dt>{t('stats.forecast.busiest')}</dt>
							<dd>{formatNumber(shown.numbers.busiest?.count ?? 0)}</dd>
							{#if shown.numbers.busiest !== null}
								<dd class="sub">
									{shown.numbers.busiest.day === days[0].day
										? t('stats.forecast.today')
										: formatDay(shown.numbers.busiest.day, {
												weekday: 'short',
												day: 'numeric',
												month: 'short'
											})}
								</dd>
							{/if}
						</div>
					</dl>

					<div class="controls">
						<InlineChoice
							label={t('stats.forecast.range')}
							hideLabel
							value={String(range)}
							options={FORECAST_RANGES.map((r) => ({
								value: String(r),
								label: t('stats.forecast.rangeDays', { count: r })
							}))}
							onchange={(v) => (range = Number(v) as ForecastRange)}
						/>
						{#if shown.deckOptions.length > 2}
							<div class="deck">
								<Select
									label={t('stats.forecast.deck')}
									options={shown.deckOptions}
									bind:value={deck}
									data-testid="forecast-deck"
								/>
							</div>
						{/if}
					</div>

					<DayStack
						label={joinSentences([
							t('stats.forecast.summary', {
								count: totals.reviews,
								days: range,
								today: days[0] === undefined ? 0 : reviewsOf(days[0])
							}),
							totals.fresh > 0 ? t('stats.forecast.newCards', { count: totals.fresh }) : '',
							shown.exam !== null ? t('stats.forecast.examOn', { day: dateText(shown.exam) }) : ''
						])}
						offLabel={t('stats.forecast.off')}
						keyLabel={t('stats.forecast.keyLabel')}
						names={{
							mature: stageLabel('mature'),
							young: stageLabel('young'),
							learning: stageLabel('learning'),
							fresh: stageLabel('new')
						}}
						marker={shown.exam === null ? undefined : { key: shown.exam, label: t('stats.forecast.exam') }}
						days={days.map((d, i) => ({
							key: d.day,
							label: axisLabel(d, i, days.length),
							tip: dayTip(d),
							today: d.today,
							vacation: d.vacation,
							mature: d.mature,
							young: d.young,
							learning: d.learning,
							fresh: d.fresh
						}))}
					/>
					<p class="summary" data-testid="forecast-summary">
						{joinSentences([
							t('stats.forecast.summary', {
								count: totals.reviews,
								days: range,
								today: days[0] === undefined ? 0 : reviewsOf(days[0])
							}),
							totals.fresh > 0 ? t('stats.forecast.newCards', { count: totals.fresh }) : ''
						])}
					</p>
					{#if days.length > 0 && days.every((d) => d.vacation)}
						<p class="note">{t('stats.forecast.allVacation')}</p>
					{:else if shown.forecast.overdue > 0}
						{@const first = days.find((d) => !d.vacation)}
						{#if first !== undefined}
							<p class="note">
								{first.today
									? t('stats.forecast.overdue', { count: shown.forecast.overdue })
									: t('stats.forecast.overdueAfter', {
											count: shown.forecast.overdue,
											day: dateText(first.day)
										})}
							</p>
						{/if}
					{/if}

					<details class="table">
						<summary>{t('stats.forecast.showTable')}</summary>
						<!-- Scrolls sideways when the columns do not fit; focusable so keyboards can scroll it. -->
						<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
						<div class="table-wrap" tabindex="0" role="region" aria-label={t('stats.forecast.caption')}>
							<table>
								<caption class="visually-hidden">{t('stats.forecast.caption')}</caption>
								<thead>
									<tr>
										<th scope="col">{t('stats.forecast.colDay')}</th>
										{#each LEGEND as part (part.key)}<th scope="col" class="num">
												{part.label()}
											</th>{/each}
										<th scope="col" class="num">{t('stats.forecast.colTotal')}</th>
									</tr>
								</thead>
								<tbody>
									{#each days as day (day.day)}
										<tr>
											<th scope="row">{rowDate(day)}</th>
											{#if day.vacation}
												<td colspan="5">{t('stats.forecast.vacation')}</td>
											{:else}
												{#each LEGEND as part (part.key)}<td class="num">
														{day[part.key]}
													</td>{/each}
												<td class="num">{totalOf(day)}</td>
											{/if}
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					</details>

					<section aria-labelledby="area-heading">
						<SectionHeading id="area-heading" text={t('stats.forecast.byArea')} />
						{#each shown.areas as area (area.area)}
							<Row
								label={AREA[area.area]()}
								value={area.area === 'flashcards' && minutes(area.count, shown.secondsPer)
									? t('stats.forecast.areaMinutes', {
											n: formatNumber(area.count),
											minutes: minutes(area.count, shown.secondsPer)!
										})
									: formatNumber(area.count)}
							/>
						{/each}
					</section>

					<section aria-labelledby="new-heading">
						<SectionHeading id="new-heading" text={t('stats.forecast.newPerDay')}>
							{#snippet actions()}<span class="meta">{formatNumber(shown.perDay)}</span>{/snippet}
						</SectionHeading>
						<InlineChoice
							label={t('stats.forecast.newPerDay')}
							hideLabel
							value={String(shown.perDay)}
							options={shown.options.map((n) => ({ value: String(n), label: formatNumber(n) }))}
							onchange={(v) => (chosen = Number(v))}
						/>
						<p class="projection">
							{joinSentences([
								shown.secondsPer === null
									? t('stats.forecast.whatIf.reviews', {
											perDay: formatNumber(shown.perDay),
											reviews: formatNumber(shown.projection.reviewsPerDay)
										})
									: t('stats.forecast.whatIf.reviewsMinutes', {
											perDay: formatNumber(shown.perDay),
											reviews: formatNumber(shown.projection.reviewsPerDay),
											minutes: formatNumber(
												minutesFor(shown.projection.reviewsPerDay, shown.secondsPer)
											)
										}),
								shown.projection.waitingDays === null
									? ''
									: t('stats.forecast.whatIf.waiting', { count: shown.waiting }),
								shown.projection.waitingDays === null
									? ''
									: t('stats.forecast.whatIf.waitingDays', { count: shown.projection.waitingDays })
							])}
						</p>
						<p class="note">{t('stats.forecast.whatIf.note')}</p>
					</section>

					{#if shown.plan !== null}
						<Row
							href={PLAN_HREF}
							label={targetTitle(shown.plan.target.levelName, shown.plan.target.row.date)}
							sub={shown.projection.plan === null
								? undefined
								: shown.projection.plan.onTrack
									? shown.projection.plan.spare > 0
										? t('stats.forecast.plan.onTrack', {
												perDay: formatNumber(shown.perDay),
												spare: shown.projection.plan.spare
											})
										: t('stats.forecast.plan.onTrackJust', { perDay: formatNumber(shown.perDay) })
									: t('stats.forecast.plan.behind', {
											needed: formatNumber(shown.projection.plan.needed)
										})}
						/>
					{/if}
				{/if}
			</div>
		{/if}
	{/snippet}
</LoadState>

<style>
	/* One column that never grows past the screen: the table scrolls inside its own region. */
	.forecast {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}
	.numbers {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-3);
		margin: 0;
		padding-bottom: var(--space-3);
		border-bottom: 1px solid var(--hair);
	}
	.numbers div {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	dt,
	.sub,
	.meta,
	.note {
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	dt {
		font-weight: var(--weight-strong);
	}
	dd {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}
	dd.sub {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-regular);
	}
	.controls {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: var(--space-3) var(--space-5);
	}
	.deck {
		flex: 1 1 10rem;
	}
	.summary,
	.note,
	.projection {
		margin: 0;
	}
	.projection {
		margin-top: var(--space-2);
		color: var(--readable-muted);
		line-height: var(--line-body, 1.45);
	}
	.table summary {
		min-height: var(--hit);
		display: flex;
		align-items: center;
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
		cursor: pointer;
	}
	.table-wrap {
		overflow-x: auto;
	}
	table {
		border-collapse: collapse;
		font-size: var(--font-size-s);
	}
	th,
	td {
		padding: var(--space-1) var(--space-2);
		text-align: start;
		border-bottom: 1px solid var(--hair);
		white-space: nowrap;
	}
	.num {
		text-align: end;
	}
</style>
