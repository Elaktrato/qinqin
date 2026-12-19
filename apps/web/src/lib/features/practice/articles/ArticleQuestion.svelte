<script lang="ts">
	// One question of the der/die/das drill: the German noun with its meaning, and der, die and das to choose from.
	// After the pick the right article is marked and the dictionary's article line (das Haus, die Häuser) is shown.
	// The noun takes its gender colour only after the answer, so the colour never gives the article away. The component
	// stays mounted across items; a pick counts only for its own item.
	import GenderWord from '#lib/aids/GenderWord.svelte';
	import type { Article } from '#lib/aids/genders.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { ARTICLES, isRight, type ArticleItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as ArticleItemData);
	const lang = studyLang('de');
	// The pick belongs to its item: when the next noun comes, the old pick stops counting in the same render (an effect
	// would clear it one render late, with the new noun already coloured).
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		const right = isRight(data, choice);
		onAnswer({ mode: 'choose', grade: right ? 3 : 1, extra: { given: choice } });
	}

	// Every accepted article is marked: a noun of two genders (der/die See) has two.
	const right = $derived(data.articles);
	const done = $derived(answered || picked !== null);
	// A noun of two genders stays plain, as everywhere else.
	const gender = $derived(done && data.articles.length === 1 ? (data.articles[0] as Article) : null);
</script>

<div class="question">
	<p class="prompt" {lang}><GenderWord text={data.written} {gender} /></p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="ask">{t('practice.articles.ask')}</p>
</div>
<ChoiceGrid
	label={t('practice.articles.choicesLabel')}
	choices={ARTICLES.map((value) => ({ value }))}
	answered={done}
	{right}
	{picked}
	columns={3}
	big
	{lang}
	onpick={pick}
/>
{#if done && data.line}
	<p class="line" {lang}>{data.line}</p>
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
	.gloss {
		margin: 0;
		color: var(--readable-muted);
		overflow-wrap: anywhere;
	}
	.ask,
	.line {
		margin: 0;
		overflow-wrap: anywhere;
	}
</style>
