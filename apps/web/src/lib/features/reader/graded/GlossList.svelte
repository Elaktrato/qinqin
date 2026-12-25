<script lang="ts">
	// The words above a graded text's level (#231): each word (a German noun with its article line), its reading
	// through the hidden romanisation rule and its meaning. Shown on the Graded readers tab and, a chapter's own, at
	// the top of a graded story's chapter in the Reader.
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import type { GradedText } from '#lib/api/types.ts';
	import { withWordOf } from './catalogue';

	let { glosses, language }: { glosses: readonly GradedText['glosses'][number][]; language: string } = $props();

	const roman = useRomanisation();
</script>

<ul class="glosses">
	{#each glosses as gloss (gloss.word)}
		{@const reading = roman.text(gloss.reading, language)}
		{@const withArticle = withWordOf(reading, gloss.word)}
		<li>
			<span lang={language}>
				{withArticle ? reading : gloss.word}
			</span>{#if reading && !withArticle && reading !== gloss.word}{' '}<span class="reading" lang={language}>
					{reading}
				</span>{/if}{' — '}<span class="meaning">{gloss.meaning}</span>
		</li>
	{/each}
</ul>

<style>
	.glosses {
		margin: 0;
		padding-inline-start: var(--space-4);
		font-size: var(--font-size-label);
		overflow-wrap: anywhere;
	}

	.reading,
	.meaning {
		color: var(--readable-muted);
	}
</style>
