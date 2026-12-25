<script lang="ts">
	// The entry page's Similar words section (drill id `similar-words`; docs/contracts/drills/README.md, "Similar
	// words"): each bundled group of words with a similar meaning that has the entry's word (知道 · 认识, wissen ·
	// kennen), side by side with when to use which and an example per word, and a link to the drill where the
	// workspace practises this language. It draws nothing for a language without groups or a word in none.
	import { t } from '#lib/i18n/index.ts';
	import { Button } from '#lib/ui/index.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';
	import { loadSimilarWords, type SimilarGroup } from '#lib/features/practice/similarWords/data.ts';
	import { groupsWith, SIMILAR_WORDS_DRILL } from '#lib/features/practice/similarWords/items.ts';
	import SimilarCompare from '#lib/features/practice/similarWords/SimilarCompare.svelte';

	let {
		written,
		language,
		practice = false
	}: {
		written: string;
		/** The language whose groups and script the page uses (the workspace's when it reads the entry's language). */
		language: string;
		/** Whether to link to the drill (the workspace practises this language and Practice is on). */
		practice?: boolean;
	} = $props();

	let groups = $state<SimilarGroup[]>([]);
	$effect(() => {
		const word = written;
		const lang = language;
		groups = [];
		if (word === '' || lang === '') return;
		let live = true;
		void loadSimilarWords(lang).then((data) => {
			if (live && data !== null) groups = groupsWith(data, word);
		});
		return () => {
			live = false;
		};
	});
	const current = $derived(
		groups.flatMap((g) => g.words).find((w) => w.text === written || w.hant === written)?.text ?? null
	);
</script>

{#if groups.length > 0}
	<section class="section" aria-labelledby="similar-heading">
		<SectionHeading id="similar-heading" text={t('entry.page.similarWords')} />
		{#each groups as g (g.id)}
			<SimilarCompare group={g} {language} {current} links />
		{/each}
		{#if practice}
			<div><Button href={`/practice/${SIMILAR_WORDS_DRILL}`}>{t('entry.page.similarPractise')}</Button></div>
		{/if}
	</section>
{/if}

<style>
	.section {
		display: grid;
		gap: var(--space-3);
	}
</style>
