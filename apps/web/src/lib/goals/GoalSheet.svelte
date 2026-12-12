<script lang="ts">
	// Progress → Goals: edit a goal (#363, ProgressGoalEdit board; several goals #162). A bottom sheet with what the
	// goal counts (COUNT, a radio list of every metric the activity sources offer), how many a day (A DAY, the big
	// stepper), the streak switch for the main goal, Save, and at the bottom the quiet "Make this the main goal" (another
	// goal) and the red Remove. The rows it writes are planned by goalEdit.ts (lib/goals/goals.ts's rules); the page
	// writes them (`onwrite`) and closes the sheet on success.
	import { untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import ActionPair from '#lib/ui/ActionPair.svelte';
	import Button from '#lib/ui/Button.svelte';
	import RadioList from '#lib/ui/RadioList.svelte';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import Sheet from '#lib/ui/Sheet.svelte';
	import Stepper from '#lib/ui/Stepper.svelte';
	import SwitchRow from '#lib/ui/SwitchRow.svelte';
	import {
		formFrom,
		limitHint,
		newGoalId,
		optionsFor,
		otherFormFrom,
		planForm,
		planOther,
		planOtherAction
	} from './goalEdit';
	import {
		MAX_COUNT_TARGET,
		MAX_MINUTES_TARGET,
		PRIMARY_GOAL,
		goalsOn,
		type GoalMetric,
		type GoalsRow
	} from './goals';
	import { goalName, type MetricOption } from './goalText';
	import { defaultTarget, goalStep, stepped } from './goalsView';
	import type { ActivitySource } from '#lib/api/stats.ts';

	interface Props {
		open: boolean;
		/** PRIMARY_GOAL, another goal's id, or null for a new goal. */
		goal: string | null;
		row: GoalsRow | null;
		today: string;
		/** Every metric the activity sources offer (metricOptions). */
		choices: MetricOption[];
		sources: readonly ActivitySource[];
		/** The workspace's daily new-card limit (null: none). */
		newLimit: number | null;
		/** Writes the planned row; resolves true when saved (the sheet closes). `done` is the status line. */
		onwrite: (row: GoalsRow | null, done?: string) => Promise<boolean>;
	}

	let { open = $bindable(), goal, row, today, choices, sources, newLimit, onwrite }: Props = $props();

	const primary = $derived(goal === PRIMARY_GOAL);
	const existing = $derived(goal === null ? null : (goalsOn(row, today).find((g) => g.id === goal) ?? null));

	let metric = $state<GoalMetric | ''>('');
	let target = $state(1);
	let showStreak = $state(true);
	let error = $state('');
	let busy = $state(false);

	// Seeded each time the sheet opens, from the goal as stored (a reload while it is open keeps what is chosen).
	$effect(() => {
		if (open) untrack(seed);
	});

	function seed(): void {
		const form = primary ? formFrom(row, today) : otherFormFrom(existing);
		const first = optionsFor(choices, row, today, goal, form.metric)[0]?.metric ?? '';
		metric = form.metric === '' ? first : form.metric;
		target = form.target === '' ? defaultTarget(metric, unitOf(metric)) : Number(form.target);
		showStreak = row?.showStreak ?? true;
		error = '';
	}

	const options = $derived(optionsFor(choices, row, today, goal, metric));
	function unitOf(m: GoalMetric | ''): 'count' | 'minutes' {
		return options.find((o) => o.metric === m)?.unit ?? choices.find((o) => o.metric === m)?.unit ?? 'count';
	}
	const unit = $derived(unitOf(metric));
	const max = $derived(unit === 'minutes' ? MAX_MINUTES_TARGET : MAX_COUNT_TARGET);
	const hint = $derived(limitHint({ metric, target: String(target) }, newLimit));
	const title = $derived(
		primary ? t('settings.goal.main') : goal === null ? t('settings.goal.newLabel') : t('goals.sheet.other')
	);

	// Another kind starts at its own default; back to the stored kind, at the stored target.
	function pick(next: string): void {
		const m = next as GoalMetric;
		metric = m;
		target = existing !== null && existing.metric === m ? existing.target : defaultTarget(m, unitOf(m));
	}

	async function run(plan: { row: GoalsRow | null } | { error: string }, done?: string): Promise<void> {
		error = '';
		if ('error' in plan) {
			error = plan.error;
			return;
		}
		busy = true;
		try {
			if (await onwrite(plan.row, done)) open = false;
		} finally {
			busy = false;
		}
	}

	function save(): void {
		if (primary) void run(planForm(row, { metric, target: String(target), showStreak }, options, today));
		else void run(planOther(row, { metric, target: String(target) }, options, today, goal, newGoalId()));
	}

	function remove(): void {
		if (primary) {
			const plan = planForm(row, { metric: '', target: '', showStreak }, options, today);
			const promoted = 'promoted' in plan && plan.promoted !== undefined ? plan.promoted : null;
			void run(
				plan,
				promoted === null ? undefined : t('settings.goal.promoted', { goal: goalName(promoted, sources) })
			);
		} else if (goal !== null) void run(planOtherAction(row, { remove: goal }, today));
	}
</script>

<Sheet bind:open label={title} {title}>
	<div class="goal-sheet">
		<SectionHeading text={t('settings.goal.count')} level={3} />
		<RadioList
			label={t('goals.sheet.countLabel')}
			value={metric}
			options={options.map((o) => ({ value: o.metric, label: o.label }))}
			onchange={pick}
		/>

		{#if metric !== ''}
			<SectionHeading text={t('goals.sheet.aDay')} level={3} />
			<Stepper
				big
				label={t('goals.sheet.aDayLabel')}
				sub={unit === 'minutes' ? t('goals.sheet.unitMinutes') : t('goals.sheet.unitCount')}
				bind:value={target}
				min={1}
				{max}
				onstep={(dir) => stepped(target, goalStep(metric as GoalMetric, unit), dir, max)}
				lessLabel={t('goals.sheet.less')}
				moreLabel={t('goals.sheet.more')}
			/>
			{#if hint}<p class="hint">{hint}</p>{/if}
		{/if}

		{#if primary}
			<SwitchRow label={t('settings.goal.showStreak')} bind:checked={showStreak} />
		{/if}

		{#if error}<p class="error" role="alert">{error}</p>{/if}

		<div class="actions">
			<Button variant="primary" wide {busy} disabled={metric === ''} onclick={save}>
				{t('goals.sheet.save')}
			</Button>
			{#if existing !== null}
				<ActionPair
					quiet={primary
						? undefined
						: {
								label: t('settings.goal.makeMain'),
								disabled: busy,
								onclick: () =>
									goal !== null && void run(planOtherAction(row, { makePrimary: goal }, today))
							}}
					danger={{ label: t('settings.goal.remove'), disabled: busy, onclick: remove }}
				/>
			{/if}
		</div>
	</div>
</Sheet>

<style>
	.goal-sheet {
		display: grid;
		gap: var(--space-2);
	}
	/* The gap and the heading's margin make its 1rem step to the content. */
	.goal-sheet > :global(.section-heading) {
		margin-bottom: var(--space-2);
	}
	.goal-sheet > :global(h3) {
		margin-top: var(--space-3);
	}
	.hint,
	.error {
		margin: 0;
		text-align: center;
		font-size: var(--font-size-s);
		color: var(--readable-muted);
	}
	.error {
		color: var(--readable-bad);
	}
	.actions {
		display: grid;
		gap: var(--space-1);
		margin-top: var(--space-4);
	}
</style>
