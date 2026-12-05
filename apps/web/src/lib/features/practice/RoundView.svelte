<script lang="ts">
	// One round: the drill's question for each entry, Next, then the result. The question component stays mounted
	// across items (a typed answer keeps focus); after an answer the Next button takes the focus only when the focus
	// was lost (the answer buttons went away), never from a field. The question has the session look (v0.11.0
	// CardConjugation, CardMeasure, CardTonePair, CardLookalike boards; #359): close, the progress line and the count,
	// the drill as the accent tag, the question centred and a docked wide Next. A drill keeps its own answer check and
	// Next, no grade row (a drill answer feeds no scheduler).
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import { Button, IconButton, ProgressLine, Tag } from '#lib/ui/index.ts';
	import { PracticeRound, type RecordAnswer } from './round.svelte';
	import type { DrillAnswerInput, DrillDef, RoundEntry } from './types';

	let {
		title,
		entries,
		drills,
		record,
		backHref,
		onAgain
	}: {
		title: string;
		entries: readonly RoundEntry[];
		drills: readonly DrillDef[];
		record: RecordAnswer;
		backHref: string;
		onAgain: () => void;
	} = $props();

	// The round is fixed when the view mounts (a new round is a new view).
	// svelte-ignore state_referenced_locally
	const round = new PracticeRound(entries, record);
	const current = $derived(round.current);
	const def = $derived(current === null ? undefined : drills.find((d) => d.id === current.drill));
	let nextButton = $state<HTMLElement | undefined>();

	async function answer(input: DrillAnswerInput): Promise<void> {
		const pending = round.answer(input);
		await tick();
		const active = document.activeElement;
		if (active === null || active === document.body) nextButton?.focus();
		await pending;
	}

	function next(): void {
		round.next();
	}

	// A tap on Next leaves the focus in a typed answer field (the next question clears it), so the phone keyboard stays
	// up between questions.
	function keepFieldFocus(event: PointerEvent): void {
		const active = document.activeElement;
		if (active instanceof HTMLInputElement || active instanceof HTMLTextAreaElement) event.preventDefault();
	}

	function labelOf(entry: RoundEntry): string {
		return drills.find((d) => d.id === entry.drill)?.label(entry.item) ?? entry.item.key;
	}
</script>

{#if round.entries.length === 0 || round.done}<h1>{title}</h1>{/if}
{#if round.entries.length === 0}
	<p>{t('practice.round.empty')}</p>
	<Button href={backHref}>{t('practice.round.back')}</Button>
{:else if round.done}
	{@const result = round.result}
	<section class="result" aria-labelledby="practice-result">
		<h2 id="practice-result">{t('practice.result.title')}</h2>
		<p role="status">{t('practice.result.score', { right: String(result.right), total: String(result.total) })}</p>
		{#if result.missed.length > 0}
			<h3>{t('practice.result.missed')}</h3>
			<ul class="missed">
				{#each result.missed as entry (`${entry.drill}:${entry.item.key}`)}
					<li>{labelOf(entry)}</li>
				{/each}
			</ul>
		{/if}
		{#if round.notSaved}<p class="error" role="alert">{t('practice.round.notSaved')}</p>{/if}
		<div class="actions">
			<Button variant="primary" onclick={onAgain}>{t('practice.result.again')}</Button>
			<Button href={backHref}>{t('practice.round.back')}</Button>
		</div>
	</section>
{:else if current !== null && def !== undefined}
	{@const Question = def.question}
	<div class="drill">
		<div class="top">
			<IconButton href={backHref} icon="close" label={t('practice.round.back')} />
			<div class="line">
				<ProgressLine label={t('practice.round.position', { n: String(round.position.n), of: String(round.position.of) })} value={round.position.n - 1} max={round.position.of} />
			</div>
			<span class="count" aria-hidden="true">{formatNumber(round.position.n)} / {formatNumber(round.position.of)}</span>
		</div>
		<h1 class="kind"><Tag tone="accent">{title}</Tag></h1>
		<p class="position visually-hidden">{t('practice.round.position', { n: String(round.position.n), of: String(round.position.of) })}</p>
		<div class="question">
			<Question item={current.item} answered={round.answered} onAnswer={(a) => void answer(a)} onNext={next} />
		</div>
		{#if round.notSaved}<p class="error" role="alert">{t('practice.round.notSaved')}</p>{/if}
		{#if round.answered}
			<div class="dock">
				<Button variant="primary" wide bind:element={nextButton} onpointerdown={keepFieldFocus} onclick={next}>
					{round.position.n === round.position.of ? t('practice.round.finish') : t('practice.round.next')}
				</Button>
			</div>
		{/if}
	</div>
{/if}

<style>
	.drill {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		max-width: 34rem;
		min-height: calc(100dvh - 8rem);
		margin: 0 auto;
	}
	.top {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		color: var(--readable-muted);
	}
	.line {
		flex: 1;
		min-width: 0;
	}
	.count {
		min-width: 3rem;
		text-align: end;
		font-size: var(--font-size-s);
		font-weight: var(--weight-bold);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.kind {
		display: flex;
		margin: 0;
		font-size: inherit;
	}
	.question {
		display: grid;
		gap: var(--space-3);
		justify-items: center;
		min-width: 0;
		overflow-wrap: anywhere;
		text-align: center;
	}
	.question > :global(*) {
		max-width: 100%;
	}
	.dock {
		position: sticky;
		bottom: 0;
		margin-top: auto;
		padding: var(--space-3) 0 var(--space-5);
		background: var(--panel);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin-top: var(--space-3);
	}
	.missed {
		overflow-wrap: anywhere;
	}
</style>
