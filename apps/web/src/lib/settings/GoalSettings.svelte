<script lang="ts">
	import Msg from '#lib/ui/Msg.svelte';
	import { tick, untrack } from 'svelte';
	// Settings → Study: the workspace's daily goal. The rules live in
	// lib/goals (row, texts) and ./goalForm.ts (form view model).
	import { fetchActivity, type ActivitySource } from '#lib/api/stats.ts';
	import { t } from '#lib/i18n/index.ts';
	import { BUILTIN_SOURCES } from '#lib/goals/builtinSources.ts';
	import { MAX_GOALS, PRIMARY_GOAL, goalsOn, type GoalMetric, type GoalsRow } from '#lib/goals/goals.ts';
	import { goalName, metricOptions, type MetricOption } from '#lib/goals/goalText.ts';
	import { onContextStale } from '#lib/studycore/currentContext.ts';
	import { effectiveLimits } from '#lib/studycore/limits.ts';
	import { saveGoals } from '#lib/studycore/commands/keyed.ts';
	import { getStudyData, onStudyChange, touches } from '#lib/studycore/data.ts';
	import {
		formFrom,
		limitHint,
		newGoalId,
		optionsFor,
		otherFormFrom,
		planForm,
		planOther,
		planOtherAction,
		type GoalFormState,
		type OtherGoalFormState
	} from './goalForm';
	import OtherGoalForm from './OtherGoalForm.svelte';
	import { Button, Field, Section, Select } from '#lib/ui/index.ts';
	import { useSession } from '#lib/context/context.ts';

	const session = useSession();

	let day = $state.raw(session.zone.day());
	$effect(() => onContextStale(session.zone, () => (day = session.zone.day())));
	const today = $derived(day.today());

	let row = $state.raw<GoalsRow | null>(null);
	let newer = $state(false);
	let sources = $state.raw<readonly ActivitySource[]>(BUILTIN_SOURCES);
	// The activity list failed (offline): the built-in choices are shown.
	let sourcesFailed = $state(false);
	// The workspace the shown row was read from; a save writes only there.
	let loadedFor = $state<number | null>(null);
	let loadFailed = $state(false);
	let newLimit = $state<number | null>(null);
	let form = $state<GoalFormState>({ metric: '', target: '', showStreak: true });
	let loaded = $state(false);
	let busy = $state(false);
	let message = $state('');
	let error = $state('');
	let seq = 0;
	let sourcesSeq = 0;

	const workspaceId = $derived(session.workspaces.current?.id ?? null);
	const allOptions = $derived(metricOptions(sources));
	// A goal whose activity is no longer a source stays selectable, so the
	// form can still save the streak switch or remove it; metrics another
	// goal of today counts are left out (#162).
	const options = $derived<MetricOption[]>(optionsFor(allOptions, row, today, PRIMARY_GOAL, form.metric));
	const unit = $derived(options.find((o) => o.metric === form.metric)?.unit ?? 'count');
	const hint = $derived(limitHint(form, newLimit));
	const hasGoal = $derived(formFrom(row, today).metric !== '');
	const disabled = $derived(!loaded || busy || newer || workspaceId === null);
	// The other goals of today (#162), in the row's order.
	const goalsToday = $derived(goalsOn(row, today));
	const others = $derived(goalsToday.filter((g) => g.id !== PRIMARY_GOAL));
	const full = $derived(goalsToday.length >= MAX_GOALS);
	let adding = $state(false);
	// Where the last action's status line shows: by the main form or under the other goals.
	let messageAt = $state<'main' | 'others'>('main');
	const otherOptions = (id: string | null) => (metric: GoalMetric | '') => optionsFor(allOptions, row, today, id, metric);

	async function load(workspace: number | null, force = false): Promise<void> {
		const mine = ++seq;
		// Another workspace closes the new-goal form; a reload after a save keeps it.
		if (workspace !== untrack(() => loadedFor)) adding = false;
		loaded = false;
		loadFailed = false;
		loadedFor = null;
		message = '';
		error = '';
		if (workspace === null) {
			row = null;
			newer = false;
			form = formFrom(null, today);
			return;
		}
		// The row and the activity list load independently: the row is all a
		// flashcards goal needs, so the form also works offline.
		void loadSources(workspace);
		try {
			const data = await getStudyData(session.study, workspace, { force });
			if (mine !== seq) return;
			const goals = data.goals ?? null;
			newer = goals === 'newer';
			row = goals === 'newer' ? null : goals;
			newLimit = effectiveLimits(data.limits?.workspace ?? null, null).new;
			form = formFrom(row, today);
			loadedFor = workspace;
			loaded = true;
		} catch {
			if (mine !== seq) return;
			loadFailed = true;
			error = t('settings.goal.loadFailed');
		}
	}

	async function loadSources(workspace: number): Promise<void> {
		const mine = ++sourcesSeq;
		try {
			const activity = await fetchActivity(today, today, workspace);
			if (mine !== sourcesSeq) return;
			sources = activity.sources ?? [];
			sourcesFailed = false;
		} catch {
			if (mine !== sourcesSeq) return;
			sources = BUILTIN_SOURCES;
			sourcesFailed = true;
		}
	}

	$effect(() => {
		void load(workspaceId);
	});

	/**
	 * follow: the goals row as the study cache holds it now, after a pull round
	 * changed this workspace's rows — a row written in the second of the load
	 * arrives only with the next round (docs/contracts/sync), or another tab or
	 * device wrote it. The main form follows unless something is typed in it;
	 * the other goals' forms remount on their own key when their goal changed.
	 */
	async function follow(workspace: number): Promise<void> {
		if (!loaded || busy || workspace !== loadedFor) return;
		const mine = ++seq;
		try {
			const data = await getStudyData(session.study, workspace);
			if (mine !== seq || workspace !== loadedFor) return;
			const shown = formFrom(row, today);
			const untouched = form.metric === shown.metric && form.target === shown.target && form.showStreak === shown.showStreak;
			const goals = data.goals ?? null;
			newer = goals === 'newer';
			row = goals === 'newer' ? null : goals;
			newLimit = effectiveLimits(data.limits?.workspace ?? null, null).new;
			if (untouched) form = formFrom(row, today);
		} catch {
			// A failed re-read keeps what is shown; the next round tries again.
		}
	}

	$effect(() => {
		const id = workspaceId;
		if (id === null) return;
		return onStudyChange(session.study, (changed) => {
			if (touches(changed, id)) void follow(id);
		});
	});

	async function write(next: GoalsRow | null, done = t('common.state.saved')): Promise<boolean> {
		if (next === null) {
			message = t('settings.goal.noChanges');
			return false;
		}
		const target = loadedFor;
		if (target === null || target !== workspaceId) {
			error = t('settings.goal.workspaceChanged');
			return false;
		}
		busy = true;
		try {
			await saveGoals(session.study, target, next);
			await load(target, true);
			message = done;
			return true;
		} catch {
			error = t('settings.goal.saveFailed');
			return false;
		} finally {
			busy = false;
		}
	}

	/** run: clears the lines, then writes the planned row or shows why not; `at` is where the status shows. */
	async function run(
		plan: { row: GoalsRow | null } | { error: string },
		done?: string,
		at: 'main' | 'others' = 'main'
	): Promise<boolean> {
		message = '';
		error = '';
		messageAt = at;
		if ('error' in plan) {
			error = plan.error;
			return false;
		}
		return write(plan.row, done);
	}

	async function save(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		await run(planForm(row, form, options, today));
	}

	async function remove(): Promise<void> {
		const plan = planForm(row, { ...form, metric: '', target: '' }, options, today);
		const promoted = 'promoted' in plan && plan.promoted !== undefined ? plan.promoted : null;
		await run(plan, promoted === null ? undefined : t('settings.goal.promoted', { goal: goalName(promoted, sources) }));
	}

	async function saveOther(id: string | null, other: OtherGoalFormState, choices: MetricOption[]): Promise<void> {
		const saved = await run(planOther(row, other, choices, today, id, newGoalId()), undefined, 'others');
		if (saved && id === null) adding = false;
	}

	// The new-goal form takes the focus, and gives it back to Add a goal on Cancel.
	async function openAdd(): Promise<void> {
		adding = true;
		await tick();
		document.getElementById('goal-new-metric')?.focus();
	}

	async function closeAdd(): Promise<void> {
		adding = false;
		await tick();
		document.getElementById('goal-add')?.focus();
	}
</script>

<Section title={t('settings.goal.title')}>
	<p class="hint">{t('settings.goal.hint')}</p>
	{#if sourcesFailed}
		<p class="note" role="status">
			{t('settings.goal.sourcesFailed')}
			<Button onclick={() => workspaceId !== null && void loadSources(workspaceId)}
				>{t('common.action.retry')}</Button
			>
		</p>
	{/if}
	{#if newer}
		<p class="note" role="status">
			{t('settings.goal.newer')}
		</p>
	{/if}
	{#if hasGoal || others.length > 0}
		<h3 class="sub">{t('settings.goal.main')}</h3>
		<p class="hint">{t('settings.goal.mainHint')}</p>
	{/if}
	<form novalidate onsubmit={save} aria-label={t('settings.goal.formLabel')}>
		<div class="field">
			<Select
				label={t('settings.goal.count')}
				id="goal-metric"
				bind:value={form.metric}
				{disabled}
				options={[
					{ value: '', label: t('settings.goal.none') },
					...options.map((option) => ({ value: option.metric, label: option.label }))
				]}
			/>
		</div>
		{#if form.metric !== ''}
			<div class="field target">
				<Field
					label={t('settings.goal.target')}
					id="goal-target"
					type="number"
					value={form.target}
					oninput={(event) => (form.target = event.currentTarget.value)}
					{disabled}
				/>
				<span class="unit">{unit === 'minutes' ? t('settings.goal.unitMinutes') : t('settings.goal.unitPerDay')}</span>
			</div>
		{/if}
		<label class="check">
			<input type="checkbox" bind:checked={form.showStreak} {disabled} />
			{t('settings.goal.showStreak')}
		</label>
		<div class="actions">
			<Button type="submit" variant="primary" {disabled}>{t('settings.goal.save')}</Button>
			{#if hasGoal}
				<Button tone="danger" {disabled} onclick={() => void remove()}>{t('settings.goal.remove')}</Button>
			{/if}
			{#if message && messageAt === 'main'}<span role="status">{message}</span>{/if}
		</div>
	</form>
	{#if hint}
		<p class="hint">{hint}</p>
	{/if}
	{#if loaded && !newer && (hasGoal || others.length > 0)}
		<!-- The other goals (#162): one form each, then Add a goal. -->
		<h3 class="sub">{t('settings.goal.others')}</h3>
		<p class="hint">{t('settings.goal.othersHint', { max: MAX_GOALS })}</p>
		{#each others as other (`${other.id}|${other.metric}|${other.target}`)}
			<OtherGoalForm
				idPrefix="goal-{other.id}"
				label={t('settings.goal.otherLabel', { goal: goalName(other, sources) })}
				initial={otherFormFrom(other)}
				optionsOf={otherOptions(other.id)}
				{disabled}
				{newLimit}
				onsave={(next, choices) => void saveOther(other.id, next, choices)}
				onremove={() => void run(planOtherAction(row, { remove: other.id }, today), undefined, 'others')}
				onmakemain={() => void run(planOtherAction(row, { makePrimary: other.id }, today), undefined, 'others')}
			/>
		{/each}
		{#if adding}
			<OtherGoalForm
				idPrefix="goal-new"
				label={t('settings.goal.newLabel')}
				initial={otherFormFrom(null)}
				optionsOf={otherOptions(null)}
				{disabled}
				{newLimit}
				isNew
				onsave={(next, choices) => void saveOther(null, next, choices)}
				oncancel={() => void closeAdd()}
			/>
		{:else if full}
			<p class="note">{t('settings.goal.full', { max: MAX_GOALS })}</p>
		{:else}
			<div class="add"><Button id="goal-add" {disabled} onclick={() => void openAdd()}>{t('settings.goal.add')}</Button></div>
		{/if}
		{#if message && messageAt === 'others'}<p class="note" role="status">{message}</p>{/if}
	{/if}
	<!-- The study plan (#226) suggests a goal from an exam target. -->
	<p class="hint"><Msg key="settings.goal.planLink">{#snippet link(text: string)}<a href="/plan">{text}</a>{/snippet}</Msg></p>
	{#if error}
		<p class="error" role="alert">
			{error}
			{#if loadFailed}
				<Button onclick={() => void load(workspaceId, true)}>{t('common.action.retry')}</Button>
			{/if}
		</p>
	{/if}
</Section>

<style>
	form {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3) var(--space-4);
		align-items: end;
		margin-block: var(--space-3);
	}

	.field {
		flex: 1 1 12rem;
	}

	.target {
		display: flex;
		align-items: end;
		gap: var(--space-2);
	}

	.target :global(.field) {
		flex: 1 1 6rem;
	}

	.check {
		display: inline-flex;
		gap: var(--space-1);
		align-items: center;
		min-height: var(--hit);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		width: 100%;
	}

	.sub {
		margin: var(--space-4) 0 var(--space-1);
		font-size: 0.95rem;
	}

	.add {
		margin-block: var(--space-2);
	}

	.unit {
		color: var(--readable-muted);
		padding-block: var(--space-2);
	}

	.error,
	.note {
		margin-block: var(--space-2);
	}

	.error {
		color: var(--readable-bad);
		padding-inline-start: var(--space-2);
		border-inline-start: 3px solid var(--bad);
	}
</style>
