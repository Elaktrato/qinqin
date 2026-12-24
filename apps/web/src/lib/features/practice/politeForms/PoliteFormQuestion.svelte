<script lang="ts">
	// One question of the polite-form drill (Korean plan K19): a Korean verb or adjective in its dictionary form, the
	// tense asked (the polite present or past, 해요체), and the forms to choose from. The component stays mounted across
	// items; a pick counts only for its own item.
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { PoliteTense } from './conjugate';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type PoliteFormItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as PoliteFormItemData);
	const lang = studyLang('ko');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	const TENSE_NAME: Record<PoliteTense, MessageKey> = {
		present: 'practice.politeForms.tense.present',
		past: 'practice.politeForms.tense.past'
	};
	const choices = $derived(data.choices.map((value) => ({ value })));
</script>

<div class="question">
	<p class="prompt" {lang}>{data.verb}</p>
	<p class="tense">{t(TENSE_NAME[data.tense])}</p>
</div>
<ChoiceGrid
	label={t('practice.politeForms.choicesLabel')}
	{choices}
	answered={done}
	right={data.answer}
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
	.tense {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
</style>
