<script lang="ts">
	// One question of the German case drill: a sentence frame with a gap before the noun (Was ist mit ___ Hund los?),
	// the noun with its article and meaning above it (der Hund), and the six definite articles to choose from. After the
	// answer the sentence is shown whole and the case is named. The component stays mounted across items; a pick counts
	// only for its own item.
	import { t, type MessageKey } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { ChoiceGrid } from '#lib/ui/index.ts';
	import type { CaseSlot } from '../grammarData/german';
	import { itemChoice } from '../choice.svelte';
	import type { DrillQuestionProps } from '../types';
	import { DEFINITE_ARTICLES, isRight, type CasesItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as CasesItemData);
	const lang = studyLang('de');
	const answer = itemChoice(
		() => ({ item, answered, onAnswer }),
		(c) => isRight(data, c)
	);
	const CASE_NAME: Record<CaseSlot, MessageKey> = {
		accusative: 'practice.cases.case.accusative',
		dative: 'practice.cases.case.dative',
		genitive: 'practice.cases.case.genitive',
		'dative-plural': 'practice.cases.case.dativePlural'
	};
</script>

<div class="question">
	<p class="prompt" {lang}>{data.article} {data.written}</p>
	{#if data.gloss}<p class="gloss">{data.gloss}</p>{/if}
	<p class="ask">{t('practice.cases.ask')}</p>
	<p class="frame" {lang} data-testid="cases-frame">
		{data.before}{#if answer.done}<strong>{data.answer}</strong>{:else}<span
				class="gap"
				aria-label={t('practice.cases.gap')}
			>
				___
			</span>{/if}
		{data.form}{data.after}
	</p>
</div>
<ChoiceGrid
	label={t('practice.cases.choicesLabel')}
	choices={DEFINITE_ARTICLES.map((value) => ({ value }))}
	answered={answer.done}
	right={data.answer}
	picked={answer.picked}
	columns={3}
	big
	{lang}
	onpick={answer.pick}
/>
{#if answer.done}
	<p class="after">{t(CASE_NAME[data.case])} · <span {lang}>{data.line}</span></p>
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
	.gloss,
	.ask,
	.after {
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
