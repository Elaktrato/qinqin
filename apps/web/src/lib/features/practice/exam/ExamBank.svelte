<script lang="ts">
	// The options of a bank item (#659: a word list, or the replies to match): each with its mark (A, B, …) in the
	// study font on the raised inset, beside or above its questions, which each pick one of them by its mark.
	import { t } from '#lib/i18n/index.ts';
	import { Panel } from '#lib/ui/index.ts';
	import ExamStem from './ExamStem.svelte';
	import { choiceMark, type ChoiceStyle } from './labels';

	let { bank, lang, marks }: { bank: readonly string[]; lang: string; marks: ChoiceStyle } = $props();
</script>

<Panel raised class="exam-bank">
	<ul class="bank" aria-label={t('practice.exam.run.bank')} {lang}>
		{#each bank as option, i (i)}
			<li>
				<span class="mark">{choiceMark(i, marks)}</span><span class="text">
					<ExamStem text={option} {lang} size="inline" />
				</span>
			</li>
		{/each}
	</ul>
</Panel>

<style>
	.bank {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: var(--space-2);
		font-family: var(--font-hanzi);
		font-size: var(--font-size-m);
		line-height: 1.8;
	}
	li {
		display: flex;
		gap: var(--space-3);
		align-items: baseline;
	}
	.mark {
		min-width: 1.4em;
		font-family: var(--font-ui);
		font-weight: var(--weight-bold);
		color: var(--accent);
	}
	:global(.exam-bank) {
		border-radius: var(--radius-large);
	}
</style>
