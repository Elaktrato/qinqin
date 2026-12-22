<script lang="ts">
	// One question of the plural drill (#746): the Portuguese noun with its meaning, and its plural among the wrong
	// plurals of its ending's rules. The component stays mounted across items; a pick counts only for its own item.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type PluralItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as PluralItemData);
	const lang = studyLang('pt');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	const choices = $derived(data.choices.map((value) => ({ value })));
</script>

<div class="question">
	<p class="prompt" {lang}>{data.written}</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="ask">{t('practice.plurals.ask')}</p>
</div>
<ChoiceGrid
	label={t('practice.plurals.choicesLabel')}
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
