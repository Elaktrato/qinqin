<script lang="ts">
	// Look-alike characters (#228) on the entry page: each character of the entry with the ones it is confused with.
	import type { Confusion } from '#lib/features/practice/lookAlikes/confused.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import SectionHeading from '#lib/ui/SectionHeading.svelte';

	let { confusions, written, language }: { confusions: readonly Confusion[]; written: string; language: string } =
		$props();
</script>

<section class="section" aria-labelledby="confused-heading">
	<SectionHeading id="confused-heading" text={t('entry.page.confusedWith')} />
	<ul class="plain-list confused">
		{#each confusions as c (c.char)}
			<li>
				{#if confusions.length > 1 || c.char !== written}<span lang={studyLang(language)}>
						{c.char}
					</span><span class="sep" aria-hidden="true">→</span>{/if}
				{#each c.others as other, i (other)}
					{#if i > 0}<span class="sep" aria-hidden="true">·</span>{/if}
					<a href={`/search?q=${encodeURIComponent(other)}`} lang={studyLang(language)}>
						{other}
					</a>
				{/each}
			</li>
		{/each}
	</ul>
</section>

<style>
	.plain-list {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: var(--space-1);
	}

	.plain-list li {
		display: flex;
		align-items: baseline;
		gap: var(--space-1);
	}

	.plain-list.confused li {
		flex-wrap: wrap;
		font-size: 1.5rem;
	}

	.plain-list a {
		color: var(--text);
		text-decoration: none;
		box-shadow: inset 0 -1px 0 var(--line);
	}

	.sep {
		color: var(--readable-muted);
	}
</style>
