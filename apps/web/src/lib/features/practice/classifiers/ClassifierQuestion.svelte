<script lang="ts">
	// One question of the Malay counting-word drill: the noun with its meaning, counted with a number and a gap (tiga ___
	// kucing), and four counting words to choose from. After the answer the phrase is shown whole, with what the right
	// counting word counts. The component stays mounted across items; a pick counts only for its own item.
	import { t } from '#lib/i18n/index.ts';
	import { glossLang, studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type ClassifierItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as ClassifierItemData);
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
	const choices = $derived(data.choices.map((c) => ({ value: c.word })));
	const right = $derived(data.choices.filter((c) => isRight(data, c.word)).map((c) => c.word));
	const counts = $derived(data.choices.find((c) => c.word === data.answer)?.counts ?? '');
</script>

<div class="question">
	<p class="prompt" {lang}>{data.noun}</p>
	<p class="gloss" lang={english}>{data.gloss}</p>
	<p class="frame" {lang} data-testid="classifier-frame">
		{data.number}
		{#if done}<strong>{data.answer}</strong>{:else}<span class="gap" aria-label={t('practice.classifiers.gap')}>
				___
			</span>{/if}
		{data.noun}
	</p>
	{#if done && counts}<p class="counts" data-testid="classifier-counts">
			<span {lang}>{data.answer}</span>: <span lang={english}>{counts}</span>
		</p>{/if}
</div>
<ChoiceGrid
	label={t('practice.classifiers.choicesLabel')}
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
	.counts {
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
