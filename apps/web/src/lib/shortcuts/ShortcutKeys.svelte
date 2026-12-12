<script lang="ts">
	// The keys of one shortcut as the learner has them (#306): each key in <kbd> (⌥ on Apple devices),
	// "or" between them, the text-field variant of the hint, "Hold Shift" for a held key, "No key" when a
	// later default lost its key to one of the learner's. `field={false}` leaves the text-field note to the
	// caller (Settings → Keyboard puts it on its own line, so it doesn't widen the keys and shift them).
	import { t } from '#lib/i18n/index.ts';
	import { fieldKeyLabel, keyLabel } from './labels';
	import type { ShortcutDef } from './registry';

	let { def, keys, field = true }: { def: ShortcutDef; keys: readonly string[]; field?: boolean } = $props();

	const labels = $derived(keys.map((key) => keyLabel(key)));
	const fieldKey = $derived(field ? fieldKeyLabel(def, keys) : null);
</script>

{#snippet kbd(label: { text: string; spoken: string })}
	{#if label.spoken === label.text}<kbd>{label.text}</kbd>{:else}<kbd>
			<span aria-hidden="true">{label.text}</span><span class="sr-only">{label.spoken}</span>
		</kbd>{/if}
{/snippet}

<span class="keys">
	{#if labels.length === 0}
		<span class="none">{t('app.shortcuts.noKey')}</span>
	{:else if def.hold}
		<span>{t('app.shortcuts.hold', { key: labels[0].text })}</span>
	{:else}
		{#each labels as label, i (keys[i])}
			{#if i > 0}<span class="or">{t('app.shortcuts.or')}</span>{/if}
			{@render kbd(label)}
		{/each}
		{#if fieldKey}<span class="field">{t('app.shortcuts.inField', { key: fieldKey.text })}</span>{/if}
	{/if}
</span>

<style>
	.keys {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: flex-end;
		gap: var(--space-1);
		min-width: 0;
	}
	kbd {
		display: inline-block;
		min-width: 1.75em;
		padding: 0 var(--space-1);
		border: 1px solid var(--hair);
		border-bottom-width: 2px;
		border-radius: var(--radius);
		background: var(--panel);
		color: var(--text);
		font: inherit;
		font-size: var(--font-size-s);
		font-weight: var(--weight-strong);
		line-height: 1.6;
		text-align: center;
		white-space: nowrap;
	}
	.or,
	.field,
	.none {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.field {
		flex-basis: 100%;
		text-align: end;
	}
</style>
