<script lang="ts">
	// One question of the gender drill (#722): the Russian noun with its stress and meaning, and masculine, feminine and
	// neuter to choose from. The noun takes its gender colour only after the answer, so the colour never gives the
	// gender away. The component stays mounted across items; a pick counts only for its own item.
	import GenderWord from '#lib/aids/GenderWord.svelte';
	import type { Article } from '#lib/aids/genders.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { DrillQuestionProps } from '../types';
	import { GENDERS, isRight, type Gender, type GenderItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as GenderItemData);
	const lang = studyLang('ru');
	let chosen = $state<{ key: string; choice: string } | null>(null);
	const picked = $derived(chosen !== null && chosen.key === item.key ? chosen.choice : null);

	function pick(choice: string): void {
		if (answered || picked !== null) return;
		chosen = { key: item.key, choice };
		onAnswer({ mode: 'choose', grade: isRight(data, choice) ? 3 : 1, extra: { given: choice } });
	}

	const done = $derived(answered || picked !== null);
	// The colour slots of the gender aid: masculine, feminine and neuter take der's, die's and das's (aids/genders.ts).
	const SLOT: Record<Gender, Article> = { m: 'der', f: 'die', n: 'das' };
	const NAME: Record<Gender, () => string> = {
		m: () => t('practice.genders.masculine'),
		f: () => t('practice.genders.feminine'),
		n: () => t('practice.genders.neuter')
	};
	const choices = $derived(GENDERS.map((value) => ({ value, label: NAME[value]() })));
</script>

<div class="question">
	<p class="prompt" {lang}>
		<GenderWord
			text={data.written}
			stressed={data.stressed}
			gender={done ? SLOT[data.gender] : null}
			language="ru"
		/>
	</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="ask">{t('practice.genders.ask')}</p>
</div>
<ChoiceGrid
	label={t('practice.genders.choicesLabel')}
	{choices}
	answered={done}
	right={data.gender}
	{picked}
	columns={3}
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
