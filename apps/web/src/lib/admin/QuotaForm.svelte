<script lang="ts">
	// One quota's limits (#317): a megabyte field per key (empty: not set, 0: no limit). Saving all-empty removes it.
	import { QUOTA_KEYS, type QuotaKey, type QuotaLimits } from '#lib/api/adminStorage.ts';
	import { t } from '#lib/i18n/index.ts';
	import { Button, Field } from '#lib/ui/index.ts';
	import { QUOTA_KEY_LABELS, limitText, parseLimits } from './quotaView';

	type Props = { limits: QuotaLimits; busy: boolean; onsave: (limits: QuotaLimits) => void; testid?: string };
	let { limits, busy, onsave, testid }: Props = $props();

	const initial = (): Record<QuotaKey, string> =>
		Object.fromEntries(QUOTA_KEYS.map((k) => [k, limitText(limits[k])])) as Record<QuotaKey, string>;
	let texts = $state(initial());
	let bad = $state<QuotaKey | null>(null);

	function save(): void {
		const r = parseLimits(texts);
		if ('bad' in r) {
			bad = r.bad;
			return;
		}
		bad = null;
		onsave(r.limits);
	}
</script>

<div class="form" data-testid={testid}>
	{#each QUOTA_KEYS as k (k)}
		<Field
			label={t('admin.storage.quota.field', { what: QUOTA_KEY_LABELS[k] })}
			inputmode="decimal"
			bind:value={texts[k]}
			error={bad === k ? t('admin.storage.quota.badNumber') : undefined}
		/>
	{/each}
	<p class="hint">{t('admin.storage.quota.fieldHint')}</p>
	<Button disabled={busy} onclick={save}>{t('admin.storage.quota.save')}</Button>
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
