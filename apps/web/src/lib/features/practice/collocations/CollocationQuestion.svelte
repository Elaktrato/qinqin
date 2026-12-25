<script lang="ts">
	// One question of the collocation drill: the word, the phrase with its partner hidden (eine Entscheidung ___) and
	// the phrase's meaning when the pack has one, and four words to choose from. After the answer the phrase is shown
	// whole with the partner in bold, and its reading. The component stays mounted across items; a pick counts only
	// for its own item.
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, studyLang } from '#lib/i18n/lang.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import { itemChoice } from '../choice.svelte';
	import type { DrillQuestionProps } from '../types';
	import type { CollocationItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as CollocationItemData);
	const lang = $derived(studyLang(data.language));
	const romanisation = useRomanisation();
	// Pinyin and romaji follow Settings → Reading aids; kana always shows.
	const reading = $derived(romanisation.text(data.reading, data.language));
	// The packs' meanings are English.
	const english = glossLang('en');
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => c === data.partner
	);
	const choices = $derived(data.choices.map((c) => ({ value: c })));
</script>

<div class="question">
	<p class="prompt" {lang}>{data.word}</p>
	<p class="frame" {lang} data-testid="collocation-frame">
		{data.frame[0]}{#if answer.done}<strong>{data.partner}</strong>{:else}<span
				class="gap"
				aria-label={t('practice.collocations.gap')}
			>
				___
			</span>{/if}{data.frame[1]}
	</p>
	{#if answer.done && reading}<p class="reading">{reading}</p>{/if}
	{#if data.meaning}<p class="gloss" lang={english}>{data.meaning}</p>{/if}
</div>
<ChoiceGrid
	label={t('practice.collocations.choicesLabel')}
	{choices}
	answered={answer.done}
	right={[data.partner]}
	picked={answer.picked}
	big
	{lang}
	onpick={answer.pick}
/>

<style>
	.question {
		display: grid;
		gap: var(--space-1);
	}
	.prompt {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.frame {
		margin: 0;
		font-size: var(--font-size-xl);
		overflow-wrap: anywhere;
	}
	.frame strong {
		font-weight: var(--weight-bold);
	}
	.reading,
	.gloss {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
</style>
