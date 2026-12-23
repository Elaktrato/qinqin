<script lang="ts">
	// One question of the Malay prefix drill: the verb root with its meaning, a sentence with a gap, and four forms to
	// choose from. After the answer the sentence is shown whole, with the right form in the gap, and its English. The
	// component stays mounted across items; a pick counts only for its own item.
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type AffixItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as AffixItemData);
	const lang = studyLang('ms');
	// The meanings, the sentence's translation and what a counting word counts are written in English.
	const english = glossLang('en');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	const choices = $derived(data.choices.map((value) => ({ value })));
	const right = $derived(data.choices.filter((c) => isRight(data, c)));
</script>

<div class="question">
	<p class="prompt" {lang}>{data.root}</p>
	<p class="gloss" lang={english}>{data.gloss}</p>
	<p class="frame" {lang} data-testid="affix-frame">
		{data.frame.before}{#if done}<strong>{data.answer}</strong>{:else}<span
				class="gap"
				aria-label={t('practice.affixes.gap')}
			>
				___
			</span>{/if}{data.frame.after}
	</p>
	{#if done}<p class="english" lang={english} data-testid="affix-english">{data.english}</p>{/if}
</div>
<ChoiceGrid
	label={t('practice.affixes.choicesLabel')}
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
	.english {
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
