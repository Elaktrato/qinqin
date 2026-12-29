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
	import {
		Button,
		IconButton,
		PageHead,
		ProgressLine,
		ResultHead,
		Row,
		SectionHeading,
		StateNote,
		Tag
	} from '#lib/ui/index.ts';
	import { PracticeRound, type RecordAnswer } from './round.svelte';
	import type { DrillAnswerInput, DrillDef, RoundEntry } from './types';
	import { useFocusFrame } from '#lib/frame/focusFrame.svelte.ts';

	// A task flow: the frame's top and bottom bars step aside while it is on screen (design review 2026-12-29).
	useFocusFrame();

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

{#if round.entries.length === 0}
	<PageHead {title} back={backHref} backLabel={t('practice.round.back')} />
	<StateNote
		kind="empty"
		title={t('practice.round.emptyTitle')}
		text={t('practice.round.empty')}
		action={{ label: t('practice.round.back'), href: backHref }}
	/>
{:else if round.done}
	{@const result = round.result}
	<div class="result">
		<div class="back">
			<IconButton href={backHref} icon="back" label={t('practice.round.back')} tooltip={false} />
		</div>
		<ResultHead
			title={t('practice.result.title')}
			line={t('practice.result.line', {
				drill: title,
				right: formatNumber(result.right),
				total: formatNumber(result.total)
			})}
			score={{
				value: result.right,
				max: result.total,
				text: t('practice.result.score', { right: String(result.right), total: String(result.total) })
			}}
		/>
		{#if result.missed.length > 0}
			<SectionHeading id="practice-result" text={t('practice.result.missed')} />
			<ul class="missed">
				{#each result.missed as entry (`${entry.drill}:${entry.item.key}`)}
					<li>
						<Row
							label={labelOf(entry)}
							sub={drills.length > 1 ? drills.find((d) => d.id === entry.drill)?.title : undefined}
						/>
					</li>
				{/each}
			</ul>
		{/if}
		{#if round.notSaved}<p class="error" role="alert">{t('practice.round.notSaved')}</p>{/if}
		<div class="actions">
			<Button variant="primary" wide onclick={onAgain}>{t('practice.result.again')}</Button>
			<Button variant="plain" href={backHref}>{t('practice.round.back')}</Button>
		</div>
	</div>
{:else if current !== null && def !== undefined}
	{@const Question = def.question}
	<div class="drill">
		<div class="top">
			<IconButton href={backHref} icon="close" label={t('practice.round.back')} />
			<div class="line">
				<ProgressLine
					label={t('practice.round.position', { n: String(round.position.n), of: String(round.position.of) })}
					value={round.position.n - 1}
					max={round.position.of}
				/>
			</div>
			<span class="count" aria-hidden="true">
				{formatNumber(round.position.n)} / {formatNumber(round.position.of)}
			</span>
		</div>
		<h1 class="kind"><Tag tone="accent">{title}</Tag></h1>
		<p class="position visually-hidden">
			{t('practice.round.position', { n: String(round.position.n), of: String(round.position.of) })}
		</p>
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
		bottom: var(--bottom-bar-space, 0px);
		margin-top: auto;
		padding: var(--space-3) 0 calc(var(--space-5) + var(--bottom-safe-pad));
		background: var(--panel);
	}
	.result {
		display: flex;
		flex-direction: column;
		min-height: calc(100dvh - 8rem);
		max-width: 34rem;
		margin: 0 auto;
	}
	.actions {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		margin-top: auto;
		/* The actions end the page: clear of the phone's navigation bar (#483). */
		padding-block: var(--space-4) var(--bottom-safe-pad);
	}
	.missed {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.error {
		color: var(--readable-bad);
	}
</style>
