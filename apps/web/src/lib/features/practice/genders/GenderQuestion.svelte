<script lang="ts">
	// One question of the gender drill (#722): the Russian noun with its stress and meaning, and masculine, feminine and
	// neuter to choose from; a Portuguese noun (#746) with its meaning and its articles o and a (a Spanish one, #207: el
	// and la), the article shown before the noun once answered. The noun takes its gender colour only after the answer, so the colour never gives the
	// gender away. The component stays mounted across items; a pick counts only for its own item.
	import GenderWord from '#lib/aids/GenderWord.svelte';
	import type { Article } from '#lib/aids/genders.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import { itemChoice } from '../choice.svelte';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type Gender, type GenderItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as GenderItemData);
	const lang = $derived(studyLang(data.language));
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => isRight(data, c)
	);
	// The colour slots of the gender aid: masculine, feminine and neuter take der's, die's and das's (aids/genders.ts).
	const SLOT: Record<Gender, Article> = { m: 'der', f: 'die', n: 'das' };
	const NAME: Record<Gender, () => string> = {
		m: () => t('practice.genders.masculine'),
		f: () => t('practice.genders.feminine'),
		n: () => t('practice.genders.neuter')
	};
	const byArticle = $derived(data.articles[data.gender] !== undefined);
	// An elided article joins the noun without a space (Italian l'amico, un'amica).
	const elided = $derived(/['’]$/u.test(data.articles[data.gender] ?? ''));
	const choices = $derived(
		data.genders.map((value) => {
			const article = data.articles[value];
			return article === undefined ? { value, label: NAME[value]() } : { value, label: article, lang };
		})
	);
</script>

<div class="question">
	<p class="prompt" {lang}>
		{#if answer.done && byArticle}{data.articles[data.gender]}{#if !elided}{' '}{/if}{/if}<GenderWord
			text={data.written}
			stressed={data.stressed}
			gender={answer.done ? SLOT[data.gender] : null}
			language={data.language}
		/>
	</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="ask">{t(byArticle ? 'practice.genders.askArticle' : 'practice.genders.ask')}</p>
</div>
<ChoiceGrid
	label={t('practice.genders.choicesLabel')}
	{choices}
	answered={answer.done}
	right={data.gender}
	picked={answer.picked}
	big={byArticle}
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
