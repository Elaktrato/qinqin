<script lang="ts">
	// One question of the verb-form drill (#746): the Portuguese verb with its meaning, the tense's name and the person's
	// cue with a gap (tu ___), and the tense's forms to choose from. After the answer the form is shown in the gap. The
	// component stays mounted across items; a pick counts only for its own item.
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { PtTense } from '../grammarData/portuguese';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type VerbFormItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as VerbFormItemData);
	const lang = studyLang('pt');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	// The tense's name with its Portuguese name (teacher review: Pretérito perfeito is not German's Perfekt).
	const TENSE_NAME: Record<PtTense, MessageKey> = {
		present: 'practice.verbForms.tense.present',
		preterite: 'practice.verbForms.tense.preterite',
		imperfect: 'practice.verbForms.tense.imperfect'
	};
	const choices = $derived(data.choices.map((value) => ({ value })));
	const right = $derived(data.choices.filter((c) => isRight(data, c)));
</script>

<div class="question">
	<p class="prompt" {lang}>{data.written}</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="tense">{t(TENSE_NAME[data.tense])}</p>
	<p class="frame" {lang} data-testid="verb-frame">
		{data.frame.before}{#if done}<strong>{data.answer}</strong>{:else}<span
				class="gap"
				aria-label={t('practice.verbForms.gap')}
			>
				___
			</span>{/if}{data.frame.after}
	</p>
</div>
<ChoiceGrid
	label={t('practice.verbForms.choicesLabel')}
	{choices}
	answered={done}
	{right}
	{picked}
	big
	{lang}
	onpick={pick}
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
	.tense {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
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
