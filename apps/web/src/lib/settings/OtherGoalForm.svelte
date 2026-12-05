<script lang="ts">
	// Settings → Study → Daily goal: the form of one other goal (#162), or of
	// a new one. The parent plans and writes the row (goalForm.ts); this only
	// holds what is typed.
	import { t } from '#lib/i18n/index.ts';
	import type { GoalMetric } from '#lib/goals/goals.ts';
	import type { MetricOption } from '#lib/goals/goalText.ts';
	import { limitHint, type OtherGoalFormState } from './goalForm';
	import { Button, Field, Select } from '#lib/ui/index.ts';

	interface Props {
		/** Prefix of the field ids, unique on the page. */
		idPrefix: string;
		/** The form's accessible name. */
		label: string;
		initial: OtherGoalFormState;
		/** The metric choices for the form's current metric. */
		optionsOf: (metric: GoalMetric | '') => MetricOption[];
		disabled: boolean;
		newLimit: number | null;
		/** A new goal: Save adds it and Cancel closes the form; otherwise Remove and Make main goal. */
		isNew?: boolean;
		onsave: (form: OtherGoalFormState, options: MetricOption[]) => void;
		onremove?: () => void;
		onmakemain?: () => void;
		oncancel?: () => void;
	}

	let { idPrefix, label, initial, optionsOf, disabled, newLimit, isNew = false, onsave, onremove, onmakemain, oncancel }: Props =
		$props();

	// Seeded once: the parent remounts the form when the saved goal changes.
	// svelte-ignore state_referenced_locally
	let form = $state<OtherGoalFormState>({ ...initial });
	const options = $derived(optionsOf(form.metric));
	const unit = $derived(options.find((o) => o.metric === form.metric)?.unit ?? 'count');
	const hint = $derived(limitHint(form, newLimit));

	function submit(event: SubmitEvent): void {
		event.preventDefault();
		onsave({ ...form }, options);
	}
</script>

<form class="other" novalidate onsubmit={submit} aria-label={label}>
	<div class="field">
		<Select
			label={t('settings.goal.count')}
			id="{idPrefix}-metric"
			bind:value={form.metric}
			{disabled}
			options={[
				...(isNew ? [{ value: '', label: t('settings.goal.chooseMetric') }] : []),
				...options.map((option) => ({ value: option.metric, label: option.label }))
			]}
		/>
	</div>
	{#if form.metric !== ''}
		<div class="field target">
			<Field
				label={t('settings.goal.target')}
				id="{idPrefix}-target"
				type="number"
				value={form.target}
				oninput={(event) => (form.target = event.currentTarget.value)}
				{disabled}
			/>
			<span class="unit">{unit === 'minutes' ? t('settings.goal.unitMinutes') : t('settings.goal.unitPerDay')}</span>
		</div>
	{/if}
	<div class="actions">
		<!-- Not primary: the main goal's Save is the one primary action of the section. -->
		<Button type="submit" {disabled}>{t('settings.goal.save')}</Button>
		{#if isNew}
			<Button {disabled} onclick={() => oncancel?.()}>{t('common.action.cancel')}</Button>
		{:else}
			<Button {disabled} onclick={() => onmakemain?.()}>{t('settings.goal.makeMain')}</Button>
			<Button tone="danger" {disabled} onclick={() => onremove?.()}>{t('settings.goal.remove')}</Button>
		{/if}
	</div>
	{#if hint}<p class="hint">{hint}</p>{/if}
</form>

<style>
	.other {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3) var(--space-4);
		align-items: end;
		padding-block: var(--space-3);
		border-top: 1px solid var(--hair);
	}

	.field {
		flex: 1 1 12rem;
		min-width: 0;
	}

	.target {
		display: flex;
		align-items: end;
		gap: var(--space-2);
	}

	.target :global(.field) {
		flex: 1 1 6rem;
	}

	.unit {
		color: var(--readable-muted);
		padding-block: var(--space-2);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		align-items: center;
		width: 100%;
	}

	.hint {
		margin: 0;
		width: 100%;
		color: var(--readable-muted);
	}
</style>
