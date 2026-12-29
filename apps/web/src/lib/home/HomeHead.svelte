<script lang="ts">
	// Home's head (v0.11.0 design §7, §10; Main board; #358): the streak (current, best, last studied) over the last
	// 28 learner days as water — a studied day ripples (one to three rings by how full it was), a vacation day is a
	// dashed ring, today is the lotus, opening with the daily goal (without one: with how full the day is, #107) — a radiogroup of days (tap or arrow keys choose one, today by default) over the
	// chosen day's date (a link to that week in Stats) and minutes; Study all with the koi in its fill and the
	// quick icons; the level line; and "What you're studying", the study stages by area (the shared stage module).
	// The ripples play on the first Home open of the learner's day with "Ripples and movement" on (#357,
	// rippleDay.ts); later opens show them still. The workspace's history is read once (the shared cache) and held
	// for the session (#290): a revisit shows it at once and refreshes it behind.
	import { untrack } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { useApp, useSession } from '#lib/context/context.ts';
	import { createSetupPlanner } from '#lib/features/flashcards/setup/setupPlanner.svelte.ts';
	import { scheduleIndex } from '#lib/studycore/scheduler.ts';
	import { frameSections, membersOf, STUDY_ID } from '#lib/frame/sections.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatNumber } from '#lib/i18n/format.ts';
	import { claimRipples } from '#lib/activity/rippleDay.ts';
	import { contextForData, onContextStale } from '#lib/studycore/currentContext.ts';
	import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
	import { loadGoalStatus } from '#lib/goals/loadGoal.ts';
	import { ariaText } from '#lib/goals/goalText.ts';
	import { flowerStage, strengthStage, type FlowerStage } from '#lib/goals/stage.ts';
	import { drillStates } from '#lib/studycore/drills.ts';
	import { levelProgress, xpFromReviews } from '#lib/studycore/exp.ts';
	import { grammarPointStates } from '#lib/studycore/grammarReview.ts';
	import { activeWeights } from '#lib/studycore/readModel.ts';
	import { WidgetLoad, heldValue, holdValue } from '#lib/widgets/widgetLoad.svelte.ts';
	import {
		IconTile,
		LotusMark,
		ProgressLine,
		RippleMark,
		SectionHeading,
		Skeleton,
		StageBar,
		StageTotals,
		StateNote,
		StudyAllButton
	} from '#lib/ui/index.ts';
	import { rippleDelays } from '#lib/ui/water.ts';
	import { weekHref, weekOf } from '#lib/weekly/week.ts';
	import {
		minutesByDay,
		stageTotals,
		streakStats,
		stripDays,
		studyAreas,
		studyDayCounts,
		type AreaStages,
		type StreakStats,
		type StripDay,
		type StudyArea
	} from './homeHead';

	const app = useApp();
	const session = useSession();
	const look = $derived(app.theme.preview ?? app.theme.appearance);

	interface Head {
		streak: StreakStats;
		strip: StripDay[];
		today: string;
		/** Rounded flashcard minutes of each strip day; a plain record, as the head is kept on the device as JSON (#485). */
		minutes: Record<string, number>;
		xp: number;
		areas: AreaStages[];
		/** Today's goal stage; null without a goal (or while its activity cannot be read). */
		goalStage?: FlowerStage | null;
		/** Today's goal in words ("1 of 20 minutes of study today"): the head's date line says it, so Home needs no
		 * separate Daily goals card (design review 2026-12-29). Null without a goal. */
		goalText?: string | null;
	}

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const shown = new WidgetLoad<Head>(
		session,
		'home-head',
		untrack(() => workspaceId)
	);

	async function load(ws: number | null, force = false): Promise<void> {
		if (ws === null) {
			shown.clear();
			return;
		}
		await shown.run(
			ws,
			async (show) => {
				const history = await loadStudyHistory(session.study, ws, { force });
				const now = Date.now();
				const ctx = contextForData(session.zone, history, ws, now);
				const day = ctx.day;
				const today = day.today(now);
				const items = {
					reviews: history.reviews,
					grammarRuns: history.grammarRuns,
					drillAnswers: history.drillAnswers ?? [],
					courseSteps: history.courseSteps ?? [],
					practice: history.practice ?? []
				};
				const schedules = scheduleIndex(history.cards, history.reviews, activeWeights(history), ctx.clock);
				const strip = stripDays(studyDayCounts(items, day.dayOf), today, ctx.vacation);
				const head: Head = {
					streak: streakStats(items, now, day, ctx.vacation),
					strip,
					today,
					minutes: minutesByDay(
						history.reviews,
						day.dayOf,
						strip.map((d) => d.day),
						history.courseEvents
					),
					xp: xpFromReviews(
						history.reviews,
						day.dayOf,
						history.grammarRuns,
						items.drillAnswers,
						items.courseSteps,
						items.practice
					),
					areas: studyAreas({
						cards: history.cards,
						schedule: (card) => schedules.get(card.id) ?? null,
						drills: drillStates(items.drillAnswers, ctx.clock).values(),
						grammar: grammarPointStates(history.grammarRuns, ctx.clock).values()
					}),
					goalStage: null
				};
				if ((history.goals ?? null) === null) return head;
				// An activity goal asks the server: the head shows meanwhile, with the stage it already had today.
				const before = shown.value;
				const kept = before?.today === today;
				show({
					...head,
					goalStage: kept ? before.goalStage : null,
					goalText: kept ? (before.goalText ?? null) : null
				});
				const goal = await loadGoalStatus(session, ws, { now }).catch(() => null);
				return {
					...head,
					goalStage: goal === null ? null : flowerStage(goal.today),
					goalText: goal === null || goal.today.target === null ? null : ariaText(goal.today, goal.sources)
				};
			},
			(err) => errorText(err, t('app.home.loadFailed'))
		);
	}

	$effect(() => void load(workspaceId));
	$effect(() => onContextStale(session.zone, () => void load(workspaceId)));
	// A write, a background refresh or a posted answer changes the numbers: only this workspace loads again.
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

	// The ripples: the first Home open of the learner's day plays them (claimed once, when the head first has days).
	let firstOpen: boolean | null = null;
	const animate = $derived.by(() => {
		const head = shown.value;
		if (head === null) return false;
		if (firstOpen === null) firstOpen = untrack(() => claimRipples(session.deps.local(), session.user, head.today));
		return firstOpen && look.waterMotion;
	});
	const delays = rippleDelays(28);

	// Study all: what Start plans today (the study sheet's own rule), and the quick icons of the members that are on.
	const planner = createSetupPlanner(session, app, { active: () => workspaceId !== null });
	// The count on Study all: the plan's, or while it is worked out again (a workspace switch, a refresh) the last count
	// of this workspace, so the badge does not drop out and come back.
	// A level setup plans nothing (0) until its level's words have loaded: that 0 is not a count yet.
	const planned = $derived(
		planner.setup?.mode === 'levels' && (!planner.data.schemesLoaded || planner.data.levelLoading)
			? null
			: planner.cardsToday
	);
	const cardsToday = $derived.by(() => {
		if (planned !== null || workspaceId === null) return planned;
		const ws = workspaceId;
		return untrack(() => heldValue<number>(session, 'study-all-count', ws)) ?? null;
	});
	$effect(() => {
		const ws = workspaceId;
		const count = planned;
		if (ws !== null && count !== null) holdValue(session, 'study-all-count', ws, count);
	});
	const sections = $derived(frameSections(session.features, session.workspaces.current?.language ?? null));
	const quick = $derived(
		membersOf(STUDY_ID, sections).filter((m) => ['courses', 'practice', 'flashcards'].includes(m.id))
	);
	const QUICK_ORDER = ['courses', 'practice', 'flashcards'];
	const quickSorted = $derived([...quick].sort((a, b) => QUICK_ORDER.indexOf(a.id) - QUICK_ORDER.indexOf(b.id)));
	const canStudy = $derived(membersOf(STUDY_ID, sections).some((m) => m.id === 'flashcards'));

	const progress = $derived(shown.value === null ? null : levelProgress(shown.value.xp));
	const AREA_LABELS: Record<StudyArea, () => string> = {
		flashcards: () => t('app.home.area.flashcards'),
		drills: () => t('app.home.area.drills'),
		grammar: () => t('app.home.area.grammar'),
		listening: () => t('app.home.area.listening')
	};

	function dayLabel(d: StripDay): string {
		const date = formatDay(d.day, { weekday: 'short', day: 'numeric', month: 'short' });
		if (d.vacation) return t('app.home.day.vacation', { date });
		return d.count > 0 ? t('app.home.day.studied', { date, count: d.count }) : t('app.home.day.none', { date });
	}
	const stripLabel = $derived.by(() => {
		const head = shown.value;
		if (head === null) return '';
		return t('app.home.strip.label', {
			count: head.strip.filter((d) => d.count > 0).length,
			total: head.strip.length
		});
	});
	// The chosen day (owner request, 2026-12-08): a tap or an arrow key chooses a day and the caption under the strip
	// follows it; the caption's date opens that week in Stats. Today until the person chooses (and again when the
	// chosen day has left the strip).
	let chosen = $state<string | null>(null);
	let dayButtons = $state<(HTMLButtonElement | null)[]>([]);
	const selected = $derived.by(() => {
		const head = shown.value;
		if (head === null) return null;
		return (
			head.strip.find((d) => d.day === chosen) ??
			head.strip.find((d) => d.today) ??
			head.strip[head.strip.length - 1] ??
			null
		);
	});
	const selectedDate = $derived(
		selected === null ? '' : formatDay(selected.day, { weekday: 'short', day: 'numeric', month: 'long' })
	);
	const selectedMinutes = $derived.by(() => {
		const head = shown.value;
		if (head === null || selected === null) return '';
		// A head kept on the device by an older version has `minutes` as today's number: read it as unknown, 0.
		const count =
			(typeof head.minutes === 'object' && head.minutes !== null ? head.minutes[selected.day] : undefined) ?? 0;
		if (selected.today && head.goalText) return head.goalText;
		return selected.today ? t('app.home.minutesToday', { count }) : t('app.home.minutesOn', { count });
	});

	function onDayKey(e: KeyboardEvent): void {
		const strip = shown.value?.strip ?? [];
		if (strip.length === 0 || selected === null) return;
		const rtl = (e.currentTarget as HTMLElement).matches(':dir(rtl)');
		const at = strip.findIndex((d) => d.day === selected.day);
		const targets: Record<string, number> = {
			ArrowRight: at + (rtl ? -1 : 1),
			ArrowLeft: at + (rtl ? 1 : -1),
			ArrowDown: at + 7,
			ArrowUp: at - 7,
			Home: 0,
			End: strip.length - 1
		};
		const target = targets[e.key];
		if (target === undefined) return;
		e.preventDefault();
		const i = Math.min(strip.length - 1, Math.max(0, target));
		chosen = strip[i].day;
		dayButtons[i]?.focus();
	}

	const lastStudied = $derived.by(() => {
		const last = shown.value?.streak.lastStudied ?? null;
		if (last === null) return t('app.home.streak.never');
		if (last === shown.value?.today) return t('app.home.streak.today');
		return formatDay(last, { day: 'numeric', month: 'short' });
	});
</script>

{#if workspaceId === null && session.workspaces.loaded}
	<StateNote kind="no-workspace" layout="inline" />
{:else if workspaceId === null || shown.value === null}
	{#if shown.error}
		<StateNote
			kind="error"
			layout="inline"
			text={shown.error}
			action={{ label: t('common.action.retry'), onclick: () => void load(workspaceId, true) }}
		/>
	{:else}
		<Skeleton shape="text" count={4} label={t('app.home.loading')} />
	{/if}
{:else}
	{@const head = shown.value}
	<section class="streak" aria-label={t('app.home.streak.title')}>
		<dl class="stats">
			<div>
				<dt>{t('app.home.streak.current')}</dt>
				<dd>
					{formatNumber(head.streak.current)}<span class="unit">
						{t('app.home.streak.days', { count: head.streak.current })}
					</span>
				</dd>
			</div>
			<div>
				<dt>{t('app.home.streak.best')}</dt>
				<dd>
					{formatNumber(head.streak.best)}<span class="unit">
						{t('app.home.streak.days', { count: head.streak.best })}
					</span>
				</dd>
			</div>
			<div>
				<dt>{t('app.home.streak.last')}</dt>
				<dd>{lastStudied}</dd>
			</div>
		</dl>
		<div class="days" role="radiogroup" aria-label={stripLabel} tabindex="-1" onkeydown={onDayKey}>
			{#each head.strip as d, i (d.day)}
				<button
					type="button"
					class="day"
					role="radio"
					aria-checked={d.day === selected?.day}
					aria-label={dayLabel(d)}
					title={dayLabel(d)}
					tabindex={d.day === selected?.day ? 0 : -1}
					bind:this={dayButtons[i]}
					onclick={() => (chosen = d.day)}
				>
					{#if d.today}
						<LotusMark stage={head.goalStage ?? strengthStage(d.strength, d.vacation)} />
					{:else}
						<RippleMark strength={d.strength} vacation={d.vacation} {animate} delay={delays[i] ?? 0} />
					{/if}
				</button>
			{/each}
		</div>
		<p class="date" aria-live="polite">
			{#if selected !== null}
				<a
					href={weekHref(weekOf(selected.day), head.today)}
					aria-label={t('app.home.day.open', { date: selectedDate })}
				>
					{selectedDate}
				</a>
				<span>{selectedMinutes}</span>
			{/if}
		</p>
		{#if shown.stale}<p class="stale" role="status">{t('common.notRefreshed')}</p>{/if}
	</section>

	{#if canStudy}
		<div class="study-row">
			<div class="study-all">
				<StudyAllButton
					label={t('study.place.all')}
					count={cardsToday === null ? undefined : formatNumber(cardsToday)}
					name={cardsToday === null ? undefined : t('app.home.studyAllName', { count: cardsToday })}
					koi={look.koi}
					still={!look.waterMotion}
					onclick={() => session.studyModal.show()}
				/>
			</div>
			{#each quickSorted as q (q.id)}
				<IconTile label={q.label} href={q.href} icon={q.icon} size="small" />
			{/each}
		</div>
	{/if}

	{#if progress !== null}
		<section class="level" aria-label={t('app.home.level.title')}>
			<p class="level-line">
				<span>{t('app.home.level.level', { level: progress.level })}</span>
				<span class="to-next">
					{t('app.home.level.toNext', {
						xp: formatNumber(progress.xpForNext - progress.xpInto),
						level: progress.level + 1
					})}
				</span>
			</p>
			<ProgressLine
				label={t('app.home.level.progress')}
				value={progress.xpInto}
				max={progress.xpForNext}
				text={t('app.home.level.progressText', {
					into: formatNumber(progress.xpInto),
					next: formatNumber(progress.xpForNext)
				})}
			/>
		</section>
	{/if}

	{#if head.areas.length > 0}
		<section class="studying" aria-labelledby="home-studying">
			<SectionHeading id="home-studying" text={t('app.home.studying.title')} />
			<StageTotals label={t('app.home.studying.totals')} counts={stageTotals(head.areas)} />
			<ul class="areas">
				{#each head.areas as area (area.area)}
					<li>
						<span class="area">{AREA_LABELS[area.area]()}</span>
						<StageBar counts={area.counts} height={6} label={AREA_LABELS[area.area]()} />
						<span class="total">{formatNumber(area.total)}</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
{/if}

<style>
	.streak {
		position: relative;
		display: grid;
		gap: var(--space-3);
		padding-bottom: var(--space-4);
		border-bottom: 1px solid var(--hair);
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		margin: 0;
		text-align: center;
	}
	.stats div {
		display: flex;
		flex-direction: column-reverse;
		gap: calc(var(--space-1) / 2);
	}
	.stats dt {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.stats dd {
		margin: 0;
		font-size: var(--font-size-xl);
		font-weight: var(--weight-heavy);
		letter-spacing: -0.02em;
		font-variant-numeric: tabular-nums;
	}
	.unit {
		margin-inline-start: calc(var(--space-1) / 2);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.days {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: var(--space-2);
		justify-items: center;
		/* The full row up to 26rem, centred. Without the width the auto margins size the grid to its content, and the
		   days' min(…, 100 %) widths give it none in some engines: the strip shrank to a column of dots. */
		width: 100%;
		max-width: 26rem;
		margin: 0 auto;
	}
	.day {
		display: flex;
		align-items: center;
		justify-content: center;
		/* Never wider than its seventh of the row (200 % text, #369). */
		width: min(2.125rem, 100%);
		aspect-ratio: 1;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: inherit;
		cursor: pointer;
	}
	.days:focus {
		outline: none;
	}
	.day:hover:not([aria-checked='true']) {
		background: var(--raised);
	}
	/* The chosen day: a filled disc with an accent ring just outside the ripples, so it never reads as one more ring
	   (never colour alone: the caption names the day too). Focused, the focus ring takes its place. */
	.day[aria-checked='true'] {
		background: var(--raised);
		outline: 2px solid var(--accent);
		outline-offset: 1px;
	}
	.day:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	@media (forced-colors: active) {
		.day[aria-checked='true'] {
			outline: 3px solid Highlight;
		}
	}
	.date {
		display: flex;
		justify-content: space-between;
		gap: var(--space-2);
		margin: 0;
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.date a {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.date a:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: var(--radius);
	}
	.stale {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	.study-row {
		display: flex;
		/* The quick icons go under Study all when the row does not fit (200 % text, #369). */
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-4) 0;
	}
	.study-all {
		flex: 1;
		min-width: min(100%, 8rem);
	}
	.level {
		display: grid;
		gap: var(--space-2);
	}
	.level-line {
		display: flex;
		justify-content: space-between;
		gap: var(--space-2);
		margin: 0;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
	.to-next {
		font-weight: var(--weight-strong);
		color: var(--readable-muted);
	}
	.studying {
		margin-top: var(--space-5);
	}
	.areas {
		display: grid;
		gap: var(--space-2);
		margin: 0;
		padding: var(--space-2) 0 0;
		list-style: none;
	}
	.areas li {
		display: grid;
		grid-template-columns: 5.25rem 1fr 2.5rem;
		align-items: center;
		gap: var(--space-3);
	}
	.area,
	.total {
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
	}
	.total {
		text-align: end;
		color: var(--readable-muted);
		font-variant-numeric: tabular-nums;
	}
</style>
