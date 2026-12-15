<script lang="ts">
	// Progress → Goals (#363, ProgressGoals board; several goals #162): the main goal's ring with today's progress, the
	// last seven days as small rings with the met line and the goal streak, the other goals of today, and the study
	// plan's exam target. A goal is edited in a sheet (GoalSheet); the rules are lib/goals (goals.ts, progress.ts,
	// goalEdit.ts) and lib/studyplan; this page loads, lays out and writes the `goals:workspace` row.
	import { fetchActivity, type ActivitySource } from '#lib/api/stats.ts';
	import { loadErrorText } from '#lib/api/apiErrors.ts';
	import { useSession } from '#lib/context/context.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatDay, formatNumber, formatPercent } from '#lib/i18n/format.ts';
	import { BUILTIN_SOURCES } from '#lib/goals/builtinSources.ts';
	import GoalSheet from '#lib/goals/GoalSheet.svelte';
	import { MAX_GOALS, PRIMARY_GOAL, goalsOn, type GoalsRow } from '#lib/goals/goals.ts';
	import { ariaText, goalName, metricOptions, streakText } from '#lib/goals/goalText.ts';
	import { weekMet } from '#lib/goals/goalsView.ts';
	import { loadGoalStatus, type GoalView } from '#lib/goals/loadGoal.ts';
	import type { GoalDay } from '#lib/goals/progress.ts';
	import { saveGoals } from '#lib/studycore/commands/keyed.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { ALL_WORKSPACES, onStudyChange } from '#lib/studycore/data.ts';
	import { loadStudyPlan, type PlanView } from '#lib/studyplan/load.ts';
	import { shareStarted } from '#lib/studyplan/planView.ts';
	import {
		PLAN_HREF,
		statusText,
		targetTitle,
		wordsPerDayText,
		itemsAreCharacters
	} from '#lib/studyplan/planText.ts';
	import BarRow from '#lib/ui/BarRow.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import IconButton from '#lib/ui/IconButton.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import { resource } from '#lib/ui/resource.svelte.ts';
	import RingMeter from '#lib/ui/RingMeter.svelte';
	import Row from '#lib/ui/Row.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';

	interface GoalsPage {
		workspaceId: number;
		goal: GoalView;
		/** The activity sources for the sheet's choices (the built-in ones offline). */
		sources: readonly ActivitySource[];
		plan: PlanView | null;
	}

	const session = useSession();
	const workspace = $derived(session.workspaces.current);
	const features = $derived(session.features.status === 'ready' ? session.features.list : []);

	async function load(): Promise<GoalsPage> {
		const ws = workspace!;
		const today = session.zone.day().today();
		const [goal, sources, plan] = await Promise.all([
			loadGoalStatus(session, ws.id, { force: true }),
			fetchActivity(today, today, ws.id).then(
				(a) => a.sources ?? [],
				() => BUILTIN_SOURCES
			),
			loadStudyPlan(session, ws, features).catch(() => null)
		]);
		return { workspaceId: ws.id, goal, sources, plan };
	}

	const page = resource<GoalsPage>(load, {
		key: () => [workspace?.id, workspace?.language, features.length],
		gate: () => (workspace === null ? 'no-workspace' : null),
		empty: () => false
	});

	$effect(() => onContextStale(session.zone, () => void page.reload()));
	$effect(() => {
		const id = workspace?.id ?? null;
		const again = (touched: number): void => {
			if (id !== null && (touched === id || touched === ALL_WORKSPACES)) void page.reload();
		};
		const offLog = session.events.onChange(again);
		const offWrite = onStudyChange(session.study, again);
		return () => {
			offLog();
			offWrite();
		};
	});

	let sheetOpen = $state(false);
	let editing = $state<string | null>(PRIMARY_GOAL);
	let status = $state('');

	function edit(id: string | null): void {
		editing = id;
		status = '';
		sheetOpen = true;
	}

	/** write: saves the planned row in the workspace the page was loaded for. */
	async function write(loadedFor: number, next: GoalsRow | null, done = t('common.state.saved')): Promise<boolean> {
		if (next === null) {
			status = t('settings.goal.noChanges');
			return true;
		}
		if (loadedFor !== workspace?.id) {
			status = t('settings.goal.workspaceChanged');
			return false;
		}
		try {
			await saveGoals(session.study, loadedFor, next);
			status = done;
			await page.reload();
			return true;
		} catch {
			status = t('settings.goal.saveFailed');
			return false;
		}
	}

	const sameDay = (day: string): string => formatDay(day, { weekday: 'long' });

	function dayLabel(day: GoalDay, today: string): string {
		const name = day.day === today ? t('goals.page.today') : sameDay(day.day);
		if (day.status === 'vacation') return t('goals.page.dayBreak', { day: name });
		if (day.status === 'none' || day.unavailable) return t('goals.page.dayNone', { day: name });
		return t('goals.page.day', { day: name, percent: formatPercent(day.fraction) });
	}

	function otherValue(day: GoalDay, sources: readonly ActivitySource[], activityError: string | null): string {
		if (day.unavailable) return activityError ?? t('goals.status.unavailable');
		if (day.status === 'vacation') return t('goals.page.onBreak');
		if (day.status === 'met') return t('goals.page.done');
		return t('goals.progress.amountOfTarget', {
			amount: formatNumber(day.amount),
			target: formatNumber(day.target ?? 0)
		});
	}

	const NO_TARGET = 'none';
	const narrow = (day: string): string => formatDay(day, { weekday: 'narrow' });
</script>

<LoadState resource={page} count={4} errorText={loadErrorText} noWorkspace={{ text: t('widgets.goal.noWorkspace') }}>
	{#snippet children(view: GoalsPage)}
		{@const goal = view.goal}
		{@const today = goal.today}
		{@const others = goalsOn(goal.row, today.day).filter((g) => g.id !== PRIMARY_GOAL)}
		{@const hasMain = today.status !== 'none' || today.unavailable}
		{@const met = weekMet(goal.week)}
		<div class="goals">
			{#if goal.newer}
				<StateNote
					kind="empty"
					layout="inline"
					title={t('goals.page.newerTitle')}
					text={t('widgets.goal.newer')}
				/>
			{:else}
				{#if hasMain && today.metric !== null && today.target !== null}
					<section class="main" aria-labelledby="main-goal">
						<RingMeter
							label={ariaText(today, goal.sources)}
							value={today.fraction}
							text={today.status === 'vacation' || today.unavailable ? '' : undefined}
						/>
						<div class="main-text">
							<h2 id="main-goal" class="kicker">{t('settings.goal.main')}</h2>
							<p class="name">
								{t('goals.page.aDay', {
									goal: goalName({ metric: today.metric, target: today.target }, goal.sources)
								})}
							</p>
							<p class="sub">
								{#if today.unavailable}{goal.activityError ?? t('goals.status.unavailable')}
								{:else if today.status === 'vacation'}{t('goals.status.vacation')}
								{:else if today.status === 'met'}{t('goals.status.reached')}
								{:else}{t('goals.page.doneLeft', {
										done: formatNumber(today.amount),
										left: formatNumber(Math.max(0, today.target - today.amount))
									})}{/if}
							</p>
						</div>
						<IconButton label={t('goals.page.edit')} icon="edit" onclick={() => edit(PRIMARY_GOAL)} />
					</section>

					<ul class="week" aria-label={t('goals.page.week')}>
						{#each goal.week as day (day.day)}
							<li>
								<RingMeter
									size="s"
									label={dayLabel(day, today.day)}
									value={day.fraction}
									off={day.status === 'vacation' || day.status === 'none'}
								/>
								<span class="letter" class:now={day.day === today.day} aria-hidden="true">
									{narrow(day.day)}
								</span>
							</li>
						{/each}
					</ul>
					<div class="met">
						<p>
							{#if met !== null && goal.streak !== null}{t('goals.page.metStreak', {
									met: t('goals.page.met', { count: met.of, met: formatNumber(met.met) }),
									streak: streakText(goal.streak)
								})}
							{:else if met !== null}{t('goals.page.met', { count: met.of, met: formatNumber(met.met) })}
							{:else if goal.streak !== null}{streakText(goal.streak)}{/if}
						</p>
						<a class="link" href="/settings?tab=timeoff">{t('goals.page.break')}</a>
					</div>
				{:else}
					<StateNote
						kind="empty"
						layout="inline"
						title={t('goals.page.noneTitle')}
						text={t('widgets.goal.pick')}
						action={{ label: t('widgets.goal.set'), onclick: () => edit(PRIMARY_GOAL) }}
					/>
				{/if}

				{#if hasMain || others.length > 0}
					<section aria-labelledby="also-today">
						<SectionHeading id="also-today" text={t('goals.page.others')}>
							{#snippet actions()}<span class="meta">
									{t('goals.page.othersCount', {
										n: formatNumber(others.length),
										max: formatNumber(MAX_GOALS - 1)
									})}
								</span>{/snippet}
						</SectionHeading>
						{#each goal.others as other (other.id)}
							{@const day = other.day}
							{#if day.metric !== null && day.target !== null}
								<BarRow
									label={goalName({ metric: day.metric, target: day.target }, goal.sources)}
									value={otherValue(day, goal.sources, goal.activityError)}
									tone={day.status === 'met' ? 'good' : 'muted'}
									share={day.status === 'vacation' || day.unavailable ? 0 : day.fraction}
									onclick={() => edit(other.id)}
								/>
							{/if}
						{/each}
						{#if goalsOn(goal.row, today.day).length >= MAX_GOALS}
							<p class="meta">{t('settings.goal.full', { max: MAX_GOALS })}</p>
						{:else}
							<Button variant="plain" icon="add" onclick={() => edit(null)}>
								{t('settings.goal.add')}
							</Button>
						{/if}
					</section>
				{/if}
			{/if}

			<section aria-labelledby="target">
				<SectionHeading id="target" text={t('goals.page.target')} />
				{#if view.plan?.kind === 'ready'}
					{@const plan = view.plan}
					{@const pace = plan.pace}
					<BarRow
						label={targetTitle(plan.target.levelName, plan.target.row.date)}
						value={t('goals.page.daysLeft', { count: pace.daysLeft, n: formatNumber(pace.daysLeft) })}
						share={shareStarted(plan.progress.words)}
						sub={pace.words.perDay === null || pace.status === 'reached'
							? statusText(pace.status)
							: t('goals.page.targetSub', {
									status: statusText(pace.status),
									pace: wordsPerDayText(pace.words.perDay, itemsAreCharacters(plan.target))
								})}
						href={PLAN_HREF}
					>
						{#snippet lead()}<Icon name="flag" size={20} />{/snippet}
					</BarRow>
				{:else}
					<Row
						label={view.plan === null || view.plan.kind === NO_TARGET
							? t('goals.page.setTarget')
							: t('goals.page.openPlan')}
						href={PLAN_HREF}
					/>
				{/if}
			</section>

			<p class="status" role="status">{status}</p>
		</div>

		<GoalSheet
			bind:open={sheetOpen}
			goal={editing}
			row={goal.row}
			today={today.day}
			choices={metricOptions(view.sources)}
			sources={view.sources}
			newLimit={goal.limitsNew}
			onwrite={(next, done) => write(view.workspaceId, next, done)}
		/>
	{/snippet}
</LoadState>

<style>
	.goals {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-4);
	}
	.main {
		display: flex;
		align-items: center;
		gap: var(--space-4);
	}
	.main-text {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: var(--space-1);
	}
	.kicker {
		margin: 0;
		font-size: var(--font-size-section);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.name {
		margin: 0;
		font-size: var(--font-size-l);
		font-weight: var(--weight-heavy);
		overflow-wrap: anywhere;
	}
	.sub,
	.met p {
		margin: 0;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.week {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		gap: var(--space-1);
		margin: 0;
		padding: var(--space-3) 0;
		list-style: none;
		border-top: 1px solid var(--hair);
		border-bottom: 1px solid var(--hair);
	}
	.week li {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-1);
	}
	.letter {
		font-size: var(--font-size-xs);
		font-weight: var(--weight-bold);
		color: var(--readable-muted);
	}
	.letter.now {
		color: var(--reading-accent);
	}
	.met {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-2) var(--space-4);
		margin-top: calc(-1 * var(--space-2));
	}
	.link {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		color: var(--reading-accent);
		text-decoration: none;
	}
	.link:hover {
		text-decoration: underline;
	}
	.meta {
		margin: 0;
		font-size: var(--font-size-xs);
		color: var(--readable-muted);
	}
	section > :global(.button) {
		margin-top: var(--space-1);
	}
	.status {
		margin: 0;
		min-height: 1.2em;
		font-size: var(--font-size-s);
	}
</style>
