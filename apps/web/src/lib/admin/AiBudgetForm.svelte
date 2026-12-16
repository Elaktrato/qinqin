<script lang="ts">
	// One AI budget's limits (#342): a whole-number field for calls and one for tokens a month (empty: not set, 0: no
	// limit). Saving both empty removes the budget.
	import type { BudgetLimits } from '#lib/api/aiServer.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field } from '#lib/ui/index.ts';
	import { BUDGET_KEYS, BUDGET_KEY_LABELS, budgetText, parseBudgets, type BudgetKey } from './aiBudgetView';

	type Props = { limits: BudgetLimits; busy: boolean; onsave: (limits: BudgetLimits) => void; testid?: string };
	let { limits, busy, onsave, testid }: Props = $props();

	const initial = (): Record<BudgetKey, string> => ({
		calls: budgetText(limits.calls),
		tokens: budgetText(limits.tokens)
	});
	let texts = $state(initial());
	let bad = $state<BudgetKey | null>(null);

	function save(): void {
		const r = parseBudgets(texts);
		if ('bad' in r) {
			bad = r.bad;
			return;
		}
		bad = null;
		onsave(r.limits);
	}
</script>

<div class="form" data-testid={testid}>
	{#each BUDGET_KEYS as k (k)}
		<Field
			label={t('admin.aiServer.budget.field', { what: BUDGET_KEY_LABELS[k] })}
			inputmode="numeric"
			bind:value={texts[k]}
			error={bad === k ? t('admin.aiServer.budget.badNumber') : undefined}
		/>
	{/each}
	<p class="hint">{t('admin.aiServer.budget.fieldHint')}</p>
	<Button disabled={busy} onclick={save}>{t('admin.aiServer.budget.save')}</Button>
</div>

<style>
	.form {
		display: grid;
		gap: var(--space-2);
		grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr));
		align-items: end;
	}
	.hint {
		grid-column: 1 / -1;
		margin: 0;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
</style>
