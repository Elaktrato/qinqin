<script lang="ts">
	// One question of the number drill (Korean plan K19): a number in digits with its counter (사과 3개, 3층) and the
	// readings to choose from (세 개, 삼 개, 셋 개). The component stays mounted across items; a pick counts only for its
	// own item.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import { itemChoice } from '../choice.svelte';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type NumberItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as NumberItemData);
	const lang = studyLang('ko');
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => isRight(data, c)
	);
	const choices = $derived(data.choices.map((value) => ({ value })));
</script>

<div class="question">
	<p class="prompt" {lang} data-testid="number-shown">{data.shown}</p>
	<p class="ask">{t('practice.numberReadings.ask')}</p>
</div>
<ChoiceGrid
	label={t('practice.numberReadings.choicesLabel')}
	{choices}
	answered={answer.done}
	right={data.answer}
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
	.ask {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
</style>
