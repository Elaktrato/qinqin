<script lang="ts">
	// The info lines of a Yomitan kanji sense (#299): on and kun readings, the dictionary's stats under its own
	// labels, and the frequency.
	import { t } from '#lib/i18n/index.ts';
	import type { RichInfo } from './richGloss';
	import { infoLabel } from './richView';

	let { info, lang }: { info: RichInfo[]; lang?: string } = $props();
</script>

{#if info.length > 0}
	<dl class="rich-info" aria-label={t('entry.rich.info')}>
		{#each info as line, i (i)}
			<div>
				<dt>{infoLabel(line)}</dt>
				<dd lang={line.key === 'onyomi' || line.key === 'kunyomi' ? lang : undefined}>{line.value}</dd>
			</div>
		{/each}
	</dl>
{/if}

<style>
	.rich-info {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-3);
		margin: var(--space-1) 0 0;
		font-size: var(--font-size-label);
	}
	.rich-info div {
		display: flex;
		gap: var(--space-1);
		min-width: 0;
	}
	dt {
		color: var(--readable-muted);
	}
	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
</style>
