<script lang="ts">
	// One question of the case-ending drill (#722): the Russian noun with its stress and meaning, the case's name and its
	// sentence frame with a gap (У меня́ нет ___.), and the noun's singular forms to choose from, each drawn with its
	// stress. After the answer the sentence is shown whole, with the right form in the gap. The component stays mounted
	// across items; a pick counts only for its own item.
	import StressedText from '#lib/components/StressedText.svelte';
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { stripStress } from '#lib/languages/stress.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { FrameCase } from '../grammarData/drillData';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type CaseItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as CaseItemData);
	const lang = studyLang('ru');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	// The table's case names; the Russian genitive has its own (ja 生格, entry.inflection.case.genitiveRu).
	const CASE_NAME: Record<FrameCase, MessageKey> = {
		genitive: 'entry.inflection.case.genitiveRu',
		dative: 'entry.inflection.case.dative',
		accusative: 'entry.inflection.case.accusative',
		instrumental: 'entry.inflection.case.instrumental',
		prepositional: 'entry.inflection.case.prepositional'
	};
	const choices = $derived(data.choices.map((value) => ({ value, label: stripStress(value) })));
	const right = $derived(data.choices.filter((c) => isRight(data, c)));
</script>

{#snippet stressed(s: string)}<StressedText text={stripStress(s)} stressed={s} />{/snippet}

<div class="question">
	<p class="prompt" {lang}>{@render stressed(data.stressed || data.written)}</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="case">{t(CASE_NAME[data.case])}</p>
	<p class="frame" {lang} data-testid="case-frame">
		{@render stressed(data.frame.before)}{#if done}<strong>{@render stressed(data.answer)}</strong>{:else}<span
				class="gap"
				aria-label={t('practice.caseEndings.gap')}
			>
				___
			</span>{/if}{@render stressed(data.frame.after)}
	</p>
</div>
<ChoiceGrid
	label={t('practice.caseEndings.choicesLabel')}
	{choices}
	answered={done}
	{right}
	{picked}
	big
	{lang}
	onpick={pick}
>
	{#snippet text(choice)}{@render stressed(choice.value)}{/snippet}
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
	.gloss,
	.case {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.frame {
		margin: 0;
		font-family: var(--font-hanzi);
		font-size: var(--font-size-l);
		overflow-wrap: anywhere;
	}
	.frame strong {
		font-weight: var(--weight-bold);
	}
</style>
