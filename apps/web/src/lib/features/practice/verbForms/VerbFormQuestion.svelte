<script lang="ts">
	// One question of the verb-form drill (#746): the Portuguese, Spanish (#207), Italian or French verb with its meaning, the tense's name and the person's
	// cue with a gap (tu ___), and the tense's forms to choose from. After the answer the form is shown in the gap. The
	// component stays mounted across items; a pick counts only for its own item.
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { RomanceTense } from '../grammarData/romance';
	import { itemChoice } from '../choice.svelte';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type VerbFormItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as VerbFormItemData);
	const lang = $derived(studyLang(data.language));
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => isRight(data, c)
	);
	// The tense's name with its name in the studied language (teacher review: Pretérito perfeito is not German's
	// Perfekt; Spain's pretérito indefinido is not its pretérito perfecto).
	const TENSE_NAME: Partial<Record<RomanceTense, MessageKey>> = {
		present: 'practice.verbForms.tense.present',
		preterite: 'practice.verbForms.tense.preterite',
		imperfect: 'practice.verbForms.tense.imperfect'
	};
	const TENSE_NAME_ES: Partial<Record<RomanceTense, MessageKey>> = {
		present: 'practice.verbForms.tenseEs.present',
		preterite: 'practice.verbForms.tenseEs.preterite',
		imperfect: 'practice.verbForms.tenseEs.imperfect'
	};
	// Italian asks the present, the imperfetto and the futuro semplice (Italian plan I6).
	const TENSE_NAME_IT: Record<RomanceTense, MessageKey> = {
		present: 'practice.verbForms.tenseIt.present',
		preterite: 'practice.verbForms.tenseIt.preterite',
		imperfect: 'practice.verbForms.tenseIt.imperfect',
		future: 'practice.verbForms.tenseIt.future'
	};
	// French asks the présent, the imparfait and the futur simple.
	const TENSE_NAME_FR: Partial<Record<RomanceTense, MessageKey>> = {
		present: 'practice.verbForms.tenseFr.present',
		imperfect: 'practice.verbForms.tenseFr.imperfect',
		future: 'practice.verbForms.tenseFr.future'
	};
	const BY_LANGUAGE: Record<string, Partial<Record<RomanceTense, MessageKey>>> = {
		es: TENSE_NAME_ES,
		it: TENSE_NAME_IT,
		fr: TENSE_NAME_FR
	};
	const names = $derived(BY_LANGUAGE[data.language] ?? TENSE_NAME);
	const tenseName = $derived(names[data.tense] ?? TENSE_NAME_IT[data.tense]);
	const choices = $derived(data.choices.map((value) => ({ value })));
	const right = $derived(data.choices.filter((c) => isRight(data, c)));
</script>

<div class="question">
	<p class="prompt" {lang}>{data.written}</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="tense">{t(tenseName)}</p>
	<p class="frame" {lang} data-testid="verb-frame">
		{data.frame.before}{#if answer.done}<strong>{data.answer}</strong>{:else}<span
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
