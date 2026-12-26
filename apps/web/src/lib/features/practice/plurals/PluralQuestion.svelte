<script lang="ts">
	// One question of the plural drill (#746): the Portuguese, Spanish (#207) or Italian noun with its article and meaning, the plural article and a
	// gap (os ___), and three or four plurals to choose from. After the answer the plural is shown in the gap. The
	// component stays mounted across items; a pick counts only for its own item.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import { itemChoice } from '../choice.svelte';
	import type { DrillQuestionProps } from '../types';
	import { withArticle } from '../grammarData/italianArticles';
	import { isRight, type PluralItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as PluralItemData);
	const lang = $derived(studyLang(data.language));
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => isRight(data, c)
	);
	const choices = $derived(data.choices.map((value) => ({ value })));
	const right = $derived(data.choices.filter((c) => isRight(data, c)));
</script>

<div class="question">
	<p class="prompt" {lang}>{withArticle(data.article, data.written)}</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="ask">{t('practice.plurals.ask')}</p>
	<p class="frame" {lang} data-testid="plural-frame">
		{data.pluralArticle}
		{#if answer.done}<strong>{data.answer}</strong>{:else}<span class="gap" aria-label={t('practice.plurals.gap')}>
				___
			</span>{/if}
	</p>
</div>
<ChoiceGrid
	label={t('practice.plurals.choicesLabel')}
	{choices}
	answered={answer.done}
	{right}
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
		font-size: var(--font-size-xl);
		overflow-wrap: anywhere;
	}
	.gloss,
	.ask {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.gloss {
		color: var(--readable-muted);
	}
	.frame {
		margin: 0;
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.frame strong {
		font-weight: var(--weight-bold);
	}
</style>
