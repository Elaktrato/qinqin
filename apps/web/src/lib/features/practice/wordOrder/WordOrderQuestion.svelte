<script lang="ts">
	// One question of the word-order drill: the sentence's translation (Croatian for a Croatian interface, else
	// English), the blocks already in place, and the shuffled blocks to tap into order. A block tapped goes to the end of
	// the sentence; a block tapped in the sentence goes back. Once every block is placed the order is the answer; then
	// the sentence is shown whole with the rule it trains. The component stays mounted across items: the blocks placed
	// belong to their question and count only for it.
	import { tick } from 'svelte';
	import { getLanguage, t, type MessageKey } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import { Button } from '#lib/ui/index.ts';
	import { meaningLanguage, type WordOrderRule } from '../grammarData/german';
	import type { DrillQuestionProps } from '../types';
	import { GIVEN_JOIN, isRight, ORDER_MODE, type WordOrderItemData } from './items';

	let { item, answered, onAnswer }: DrillQuestionProps = $props();

	const data = $derived(item.data as WordOrderItemData);
	const lang = studyLang('de');
	const meaningLang = $derived(meaningLanguage(getLanguage()));
	const RULE: Record<WordOrderRule, MessageKey> = {
		'verb-second': 'practice.wordOrder.rule.verbSecond',
		question: 'practice.wordOrder.rule.question',
		'yes-no': 'practice.wordOrder.rule.yesNo',
		modal: 'practice.wordOrder.rule.modal',
		separable: 'practice.wordOrder.rule.separable',
		perfect: 'practice.wordOrder.rule.perfect',
		connectors: 'practice.wordOrder.rule.connectors',
		subordinate: 'practice.wordOrder.rule.subordinate',
		'clause-first': 'practice.wordOrder.rule.clauseFirst',
		'zu-infinitive': 'practice.wordOrder.rule.zuInfinitive',
		relative: 'practice.wordOrder.rule.relative'
	};

	// The positions (in `tiles`) placed, in order, for the question they were placed in.
	let placing = $state<{ question: string; placed: number[] }>({ question: '', placed: [] });
	const placed = $derived(placing.question === data.question ? placing.placed : []);
	const complete = $derived(placed.length === data.tiles.length);
	const done = $derived(answered || complete);
	const right = $derived(
		complete &&
			isRight(
				data,
				placed.map((p) => data.tiles[p])
			)
	);
	// The first block shows capitalised where nothing is fixed.
	const shown = (text: string, first: boolean): string =>
		first ? text.charAt(0).toUpperCase() + text.slice(1) : text;

	let pool = $state<HTMLElement | null>(null);
	let sentence = $state<HTMLElement | null>(null);

	// The block used is disabled, so focus moves on rather than falling to the page (keyboard users).
	async function focusAfter(): Promise<void> {
		await tick();
		const next =
			pool?.querySelector<HTMLButtonElement>('button:not(:disabled)') ??
			sentence?.querySelector<HTMLButtonElement>('button:last-of-type');
		next?.focus();
	}

	function place(i: number): void {
		if (done || placed.includes(i)) return;
		const next = [...placed, i];
		placing = { question: data.question, placed: next };
		if (next.length < data.tiles.length) {
			void focusAfter();
			return;
		}
		const blocks = next.map((p) => data.tiles[p]);
		onAnswer({ mode: ORDER_MODE, grade: isRight(data, blocks) ? 3 : 1, extra: { given: blocks.join(GIVEN_JOIN) } });
	}

	function clear(): void {
		placing = { question: data.question, placed: [] };
		void focusAfter();
	}

	function unplace(i: number): void {
		if (done) return;
		placing = { question: data.question, placed: placed.filter((p) => p !== i) };
		void focusAfter();
	}
</script>

<section class="order" aria-labelledby="order-ask">
	<p class="ask" id="order-ask">{t('practice.wordOrder.ask')}</p>
	<p class="prompt" lang={meaningLang}>{meaningLang === 'hr' ? data.hr : data.en}</p>
	<div
		class="sentence"
		class:right={complete && right}
		class:wrong={complete && !right}
		role="group"
		aria-label={t('practice.wordOrder.sentence')}
		bind:this={sentence}
	>
		{#each data.fixed as block, i (i)}
			<span class="tile fixed" {lang}>{shown(block, i === 0)}</span>
		{/each}
		{#each placed as p, i (p)}
			<button type="button" class="tile" {lang} disabled={done} onclick={() => unplace(p)}>
				{shown(data.tiles[p], i === 0 && data.fixed.length === 0)}
			</button>
		{/each}
		{#if data.fixed.length === 0 && placed.length === 0}
			<span class="empty">{t('practice.wordOrder.empty')}</span>
		{/if}
	</div>
	<div class="pool" role="group" aria-label={t('practice.wordOrder.tiles')} bind:this={pool}>
		{#each data.tiles as tile, i (i)}
			<button
				type="button"
				class="tile"
				{lang}
				disabled={done || placed.includes(i)}
				aria-hidden={placed.includes(i) ? 'true' : undefined}
				onclick={() => place(i)}
			>
				{tile}
			</button>
		{/each}
	</div>
	{#if !done && placed.length > 0}
		<Button onclick={clear}>
			{t('practice.wordOrder.clear')}
		</Button>
	{/if}
	{#if done}
		{#if complete}
			<p class="result" role="status">{right ? t('practice.wordOrder.right') : t('practice.wordOrder.wrong')}</p>
		{/if}
		<p class="answer" {lang}>{data.sentence}</p>
		<p class="rule">{t(RULE[data.rule])}</p>
	{/if}
</section>

<style>
	.order {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		align-items: stretch;
	}

	p {
		margin: 0;
		overflow-wrap: anywhere;
	}

	.ask,
	.rule {
		color: var(--readable-muted);
	}

	.prompt,
	.answer {
		font-size: var(--font-size-l);
	}

	.sentence,
	.pool {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		min-block-size: calc(var(--hit) + var(--space-2));
		align-items: center;
	}

	.sentence {
		padding: var(--space-2);
		border-block-end: 1px solid var(--hair);
	}

	.sentence.right {
		border-color: var(--good);
	}

	.sentence.wrong {
		border-color: var(--bad);
	}

	.empty {
		color: var(--readable-muted);
	}

	.tile {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--hit);
		min-inline-size: var(--hit);
		padding-inline: var(--space-3);
		font-size: var(--font-size-l);
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: var(--panel);
		color: inherit;
		cursor: pointer;
	}

	.tile.fixed {
		cursor: default;
		border-style: none;
		background: none;
	}

	.tile:disabled {
		cursor: default;
	}

	/* A block already placed stays in the pool as an empty outline, so the pool does not jump. */
	.pool .tile:disabled {
		color: transparent;
		border-style: dashed;
	}

	.result {
		font-weight: var(--weight-bold);
	}
</style>
