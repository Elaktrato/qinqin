<script lang="ts">
	// One question of the separable-verb drill: the German verb with its meaning (in Croatian for a Croatian interface,
	// else English), what is asked (the present, a sentence after dass, the perfect), and three sentences to choose from.
	// After the answer the right one is marked. The component stays mounted across items; a pick counts only for its own
	// item.
	import { getLanguage, t, type MessageKey } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceList } from '#lib/ui/index.ts';
	import { itemChoice } from '../choice.svelte';
	import { meaningLanguage } from '../grammarData/german';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type SentenceKind, type SeparableItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as SeparableItemData);
	const lang = studyLang('de');
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => isRight(data, c)
	);
	const meaningLang = $derived(meaningLanguage(getLanguage()));
	const KIND: Record<SentenceKind, MessageKey> = {
		present: 'practice.separableVerbs.ask.present',
		subordinate: 'practice.separableVerbs.ask.subordinate',
		perfect: 'practice.separableVerbs.ask.perfect'
	};
</script>

<div class="question">
	<p class="prompt" {lang}>{data.verb}</p>
	<p class="gloss" lang={meaningLang}>{meaningLang === 'hr' ? data.hr : data.en}</p>
	<p class="ask">{t(KIND[data.kind])}</p>
</div>
<ChoiceList
	label={t('practice.separableVerbs.choicesLabel')}
	choices={data.choices}
	answered={answer.done}
	right={data.answer}
	picked={answer.picked}
	{lang}
	onpick={answer.pick}
/>
{#if answer.done}
	<p class="after">
		{data.separable ? t('practice.separableVerbs.separable') : t('practice.separableVerbs.inseparable')}
	</p>
{/if}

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
	.after {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.ask {
		margin: 0;
		overflow-wrap: anywhere;
	}
</style>
