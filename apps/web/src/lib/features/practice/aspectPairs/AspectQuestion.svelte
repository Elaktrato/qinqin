<script lang="ts">
	// One question of the aspect-pair drill (#722): a Russian verb with its stress and meaning, and four verbs of the
	// other aspect to choose its partner from, each drawn with its stress (StressedText). The component stays mounted
	// across items; a pick counts only for its own item.
	import StressedText from '#lib/components/StressedText.svelte';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { stripStress } from '#lib/languages/stress.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type AspectItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as AspectItemData);
	const lang = studyLang('ru');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	const choices = $derived(data.choices.map((value) => ({ value, label: stripStress(value) })));
</script>

<div class="question">
	<p class="prompt" {lang}><StressedText text={data.written} stressed={data.stressed} /></p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="ask">
		{data.aspect === 'imperfective'
			? t('practice.aspectPairs.askPerfective')
			: t('practice.aspectPairs.askImperfective')}
	</p>
</div>
<ChoiceGrid
	label={t('practice.aspectPairs.choicesLabel')}
	{choices}
	answered={done}
	right={data.answer}
	{picked}
	big
	{lang}
	onpick={pick}
>
	{#snippet text(choice)}<StressedText text={choice.label ?? ''} stressed={choice.value} />{/snippet}
</ChoiceGrid>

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
	.gloss {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.ask {
		margin: 0;
		overflow-wrap: anywhere;
	}
</style>
