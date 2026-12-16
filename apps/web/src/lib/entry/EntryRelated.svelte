<script lang="ts">
	// The entry page's Related section (#104): the dictionaries' cross-references, each a search link.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';

	let { words, language }: { words: readonly string[]; language: string } = $props();
</script>

<section class="section related" aria-labelledby="related-heading">
	<SectionHeading id="related-heading" text={t('entry.page.related')} />
	<p class="related-row">
		{#each words as word, i (word)}
			{#if i > 0}<span class="sep" aria-hidden="true">·</span>{/if}
			<a href={`/search?q=${encodeURIComponent(word)}`} lang={studyLang(language)}>
				{word}
			</a>
		{/each}
	</p>
</section>

<style>
	.related-row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: 0;
		font-size: 1.0625rem;
	}

	.related-row a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.sep {
		color: var(--readable-muted);
	}
</style>
