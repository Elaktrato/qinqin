<script lang="ts">
	// The glosses of a card's answer (vocab, Starter mode and reverse backs), grouped by dictionary: every dictionary
	// open, in the person's order, under its name (#503), the units in the order of the sense display rule
	// (docs/contracts/senses, #345). Only vulgar, derogatory and slur glosses are folded behind "Show n more meanings",
	// which names the strongest of them (slang keeps its place, marked; #789);
	// they carry their mark when shown. A Yomitan gloss shows its structured content, as in the popup (RichGloss).
	// Uses FaceAnswer's .fa-glosses and .fa-source.
	import { tick } from 'svelte';
	import { getLanguage, t } from '#lib/i18n/index.ts';
	import { measureNote, shownGloss } from '#lib/entry/cedictGloss.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { Tag } from '#lib/ui/index.ts';
	import { foldedMark, markLabel } from '#lib/entry/entrySenses.ts';
	import RichGloss from '#lib/entry/RichGloss.svelte';
	import type { VocabGlossGroup } from './cardView';

	let { glosses, folded }: { glosses: VocabGlossGroup[]; folded: VocabGlossGroup[] } = $props();

	let revealed = $state(false);
	let root = $state<HTMLElement | null>(null);
	const foldedCount = $derived(folded.reduce((n, g) => n + g.glosses.length, 0));
	// The fold names the strongest mark it hides (#789: "Show 1 more meaning · vulgar").
	const hiddenMark = $derived(
		foldedMark(folded.flatMap((g) => g.glosses.map((x) => ({ folded: true, mark: x.mark }))))
	);
	const groups = $derived(revealed ? [...glosses, ...folded] : glosses);

	// The button vanishes once pressed: keep keyboard focus on the first meaning it showed.
	async function reveal(): Promise<void> {
		revealed = true;
		await tick();
		root?.querySelector<HTMLElement>('[data-folded-start]')?.focus();
	}
</script>

<div class="glosses" bind:this={root}>
	{#each groups as group, groupIndex (groupIndex)}
		{@const start = groupIndex === glosses.length}
		<article class="dictionary">
			<ol class="fa-glosses" tabindex="-1" data-folded-start={start ? '' : undefined}>
				{#each group.glosses as gloss, glossIndex (glossIndex)}
					<li lang={group.lang}>
						{#if gloss.mark}<span class="mark">
								<Tag>{markLabel(gloss.mark)}</Tag>
							</span>{/if}{#if gloss.rich}<span class="rich">
								<RichGloss nodes={gloss.rich} dictionaryId={gloss.dictionaryId ?? 0} />
							</span>{:else}{@const measures = measureNote(gloss.text)}{#if measures}<span
									class="measures"
									lang={getLanguage()}
								>
									{t('practice.measureWords.title')}:
									<span lang={studyLang('zh')}>{measures.join(' · ')}</span>
								</span>{:else}{shownGloss(gloss.text)}{/if}{/if}
					</li>
				{/each}
			</ol>
			<p class="fa-source">{group.dictionaryName}</p>
		</article>
	{/each}
	{#if !revealed && foldedCount > 0}
		<button type="button" class="more" onclick={reveal}>
			{t('flashcards.card.moreMeanings', { count: foldedCount })}{#if hiddenMark}{' · '}{markLabel(
					hiddenMark
				)}{/if}
		</button>
	{/if}
</div>

<style>
	.glosses {
		display: contents;
	}
	.dictionary {
		display: grid;
		gap: var(--space-1);
	}
	.measures {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
	.mark {
		margin-inline-end: var(--space-1);
	}
	.rich {
		overflow-wrap: anywhere;
	}
	.fa-glosses:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.more {
		justify-self: center;
		min-height: 44px;
		padding: 0 var(--space-2);
		border: none;
		background: none;
		color: var(--reading-accent);
		font: inherit;
		font-size: var(--font-size-label);
		text-decoration: underline;
		cursor: pointer;
	}
</style>
