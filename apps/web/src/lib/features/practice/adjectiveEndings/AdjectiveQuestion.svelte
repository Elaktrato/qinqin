<script lang="ts">
	// One question of the adjective-ending drill: the noun with its article and the adjective above (der Freund · gut),
	// the sentence with a gap for the adjective (Was ist mit einem ___ Freund?), and the adjective's five endings to
	// choose from. After the answer the sentence is shown whole. The component stays mounted across items; a pick counts
	// only for its own item.
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import { itemChoice } from '../choice.svelte';
	import type { DrillQuestionProps } from '../types';
	import { isRight, type AdjectiveItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as AdjectiveItemData);
	const lang = studyLang('de');
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => isRight(data, c)
	);
</script>

<div class="question">
	<p class="prompt" {lang}>{data.noun} · {data.adjective}</p>
	<p class="ask">{t('practice.adjectiveEndings.ask')}</p>
	<p class="frame" {lang} data-testid="adjective-frame">
		{data.before}{#if data.determiner}{data.determiner}{' '}{/if}{#if answer.done}<strong>
				{data.answer}
			</strong>{:else}<span class="gap" aria-label={t('practice.adjectiveEndings.gap')}>___</span>{/if}
		{data.form}{data.after}
	</p>
</div>
<ChoiceGrid
	label={t('practice.adjectiveEndings.choicesLabel')}
	choices={data.choices.map((value) => ({ value }))}
	answered={answer.done}
	right={data.answer}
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
	.ask {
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
