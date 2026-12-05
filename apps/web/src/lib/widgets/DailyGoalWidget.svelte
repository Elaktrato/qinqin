<script lang="ts">
	// Home: today's progress towards the workspace's daily goal and
	// the goal streak. All logic lives in lib/goals (loadGoal.ts is the load).
	import GoalRing from '#lib/goals/GoalRing.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { otherGoalText, streakText } from '#lib/goals/goalText.ts';
	import type { GoalDay } from '#lib/goals/progress.ts';
	import { loadGoalStatus, type GoalView } from '#lib/goals/loadGoal.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { onStudyChange, touches } from '#lib/studycore/data.ts';
	import WidgetCard from './WidgetCard.svelte';
	import { WidgetLoad } from './widgetLoad.svelte';
	import type { WidgetStatus } from './types';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	const SETTINGS = '/settings?tab=study';

	// The last goal of this workspace shows at once on a revisit (#290).
	const shown = new WidgetLoad<GoalView>(session, 'daily-goal', session.workspaces.current?.id ?? null);
	const goal = $derived(shown.value);

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	// Offline with an activity goal today: the error line, not "no longer counted".
	const activityFailed = $derived(goal !== null && goal.activityError !== null && goal.today.unavailable);
	const status = $derived<WidgetStatus>(
		workspaceId === null
			? 'no-workspace'
			: shown.loading
				? 'loading'
				: shown.error || activityFailed
					? 'error'
					: 'ready'
	);
	const shownError = $derived(shown.error || (activityFailed ? (goal?.activityError ?? '') : ''));
	// Other goals (#162) count too: a primary removed by an older client leaves only the list.
	const hasGoal = $derived(
		goal !== null && (goal.today.status !== 'none' || goal.today.unavailable || goal.others.length > 0)
	);
	const barOf = (day: GoalDay): boolean =>
		!day.unavailable && (day.status === 'met' || day.status === 'open' || day.status === 'missed');

	async function load(workspace: number | null, force = false): Promise<void> {
		if (workspace === null) {
			shown.clear();
			return;
		}
		await shown.run(workspace, () => loadGoalStatus(session, workspace, { force }), (err) => errorText(err, t('widgets.goal.loadFailed')));
	}

	$effect(() => {
		void load(workspaceId);
	});
	$effect(() => onContextStale(session.zone, () => void load(workspaceId)));
	// A write, a refresh behind the held rows (#290) or a posted review moves the goal.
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
	title={t('widgets.goal.title')}
	headingId="daily-goal-heading"
	{status}
	noWorkspaceText={t('widgets.goal.noWorkspace')}
	loadingText={t('widgets.goal.loading')}
	error={shownError}
	stale={shown.stale}
	onretry={() => void load(workspaceId, true)}
>
	{#snippet actions()}
		{#if hasGoal}<a class="edit" href={SETTINGS}>{t('widgets.goal.edit')}</a>{/if}
	{/snippet}

	{#if goal !== null}
		{#if goal.newer}
			<p class="hint">{t('widgets.goal.newer')}</p>
		{:else if !hasGoal}
			<p class="hint">{t('widgets.goal.pick')}</p>
			<a class="set" href={SETTINGS}>{t('widgets.goal.set')}</a>
		{:else}
			<div class="body">
				<GoalRing day={goal.today} sources={goal.sources} />
				{#if goal.streak !== null}
					<p class="streak">{streakText(goal.streak)}</p>
				{/if}
				{#if goal.others.length > 0}
					<!-- The other goals (#162): progress only, under the main goal's ring. -->
					<h3 class="others-title" id="daily-goal-others">{t('widgets.goal.others')}</h3>
					<ul class="others" aria-labelledby="daily-goal-others">
						{#each goal.others as other (other.id)}
							<li class:reached={other.day.status === 'met'}>
								<span class="line">
									{#if other.day.status === 'met'}<span class="check" aria-hidden="true">✓</span>{/if}
									{otherGoalText(other.day, goal.sources, goal.activityError)}
								</span>
								{#if barOf(other.day)}
									<span class="bar" aria-hidden="true"><span style:width={`${other.day.fraction * 100}%`}></span></span>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		{/if}
	{/if}
</WidgetCard>

<style>
	.body {
		margin-top: 0.9rem;
		display: grid;
		gap: 0.6rem;
	}

	.hint {
		margin: 0.9rem 0 0.5rem;
		font-size: 0.9rem;
		color: var(--readable-muted);
	}

	.streak {
		margin: 0;
		font-size: 0.85rem;
	}

	.others-title {
		margin: 0.3rem 0 0;
		font-size: 0.85rem;
		font-weight: 600;
	}

	.others {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0.55rem;
	}

	.others li {
		display: grid;
		gap: 0.25rem;
		min-width: 0;
	}

	.line {
		font-size: 0.9rem;
		overflow-wrap: anywhere;
	}

	.reached .line {
		font-weight: 600;
	}

	.check {
		font-weight: var(--weight-strong);
		color: var(--good);
		margin-inline-end: 0.25rem;
	}

	/* A thin accent bar on a faint track; decorative, the line says it all. */
	.bar {
		display: block;
		height: 0.3rem;
		border-radius: 999px;
		background: color-mix(in srgb, currentColor 25%, transparent);
		overflow: hidden;
	}

	.bar > span {
		display: block;
		height: 100%;
		background: var(--accent);
		border-radius: inherit;
	}

	.edit,
	.set {
		font-size: 0.8rem;
		padding: 0.2rem 0.65rem;
		border: 1px solid var(--accent);
		border-radius: 999px;
		color: var(--reading-accent);
		font-weight: 600;
		text-decoration: none;
	}

	.set {
		display: inline-block;
	}
</style>
