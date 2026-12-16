<script lang="ts">
	// The entry page's stroke order: a word with several characters picks which one the player draws.
	import type { Entry } from '#lib/api/types.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import StrokePlayer from './StrokePlayer.svelte';

	let {
		entry,
		char,
		onpick
	}: {
		entry: Pick<Entry, 'kind' | 'language' | 'characters'>;
		/** The character drawn. */
		char: string;
		onpick: (char: string) => void;
	} = $props();
</script>

<section class="section" aria-labelledby="stroke-heading">
	<SectionHeading id="stroke-heading" text={t('entry.page.strokeOrder')} />
	{#if entry.kind === 'word' && entry.characters && entry.characters.length > 1}
		<p class="pick">
			{#each entry.characters as c (c.id)}
				<button
					type="button"
					class="pick-char"
					aria-pressed={char === c.written}
					aria-label={t('entry.strokes.pick', { char: c.written })}
					onclick={() => onpick(c.written)}
					lang={studyLang(entry.language)}
				>
					{c.written}
				</button>
			{/each}
		</p>
	{/if}
	<StrokePlayer {char} lang={entry.language} />
</section>

<style>
	.pick {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		margin: 0 0 var(--space-2);
	}

	.pick-char {
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: transparent;
		color: var(--text);
		font-size: 1.125rem;
		padding: var(--space-1) var(--space-2);
		cursor: pointer;
	}

	.pick-char[aria-pressed='true'] {
		background: var(--selected-wash);
		border-color: var(--accent);
	}
</style>
