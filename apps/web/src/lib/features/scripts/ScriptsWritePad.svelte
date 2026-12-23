<script lang="ts">
	// The write mode of the trainer (#62): one kana or jamo drawn stroke by stroke on the writing pad the flashcards use.
	// The stroke data comes from the server's Japanese stroke pack (KanjiVG), asked for in the language of the system,
	// or from the trainer's own data (`bundled`: Hangul, Korean plan K10).
	// The pad judges the strokes; this component only loads the data, offers the stroke hint and the reveal, and
	// reports the outcome once the glyph is finished.
	import { untrack } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import { useSession } from '#lib/context/context.ts';
	import { fetchStrokeData } from '#lib/writing/strokeData.ts';
	import type { CharOutcome } from '#lib/exercises/writing.ts';
	import { parseStrokeData, type CharStrokes } from '#lib/writing/strokes.ts';
	import { fitPad } from '#lib/writing/padSize.ts';
	import WritingPad from '#lib/features/flashcards/cards/WritingPad.svelte';
	import Button from '#lib/ui/Button.svelte';

	let {
		glyph,
		sound,
		language,
		bundled = null,
		done,
		onfinish,
		onskip
	}: {
		glyph: string;
		/** What the learner is asked to write (the romanisation), for the pad's label. */
		sound: string;
		language: string;
		/** The system's own stroke data (./strokeSource.ts), or null to ask the server. */
		bundled?: ((glyph: string) => unknown) | null;
		/** The question is answered: the pad shows the finished glyph and nothing is offered. */
		done: boolean;
		onfinish: (outcome: CharOutcome, hints: number) => void;
		/** The stroke data is not there: leave this letter out of the round, uncounted. */
		onskip: () => void;
	} = $props();

	// The pad's size follows the screen as the flashcards' writing pad does (#285, lib/writing/padSize.ts): the
	// Hint / Show row, or the end of the pad once it is answered, stays on screen.
	let below = $state<HTMLElement>();
	let padBox = $state<HTMLElement>();
	const padFit = { end: () => below ?? padBox };

	const session = useSession();
	let phase = $state<'loading' | 'ready' | 'missing' | 'failed'>('loading');
	let strokes = $state.raw<CharStrokes | null>(null);
	let revealSignal = $state(0);
	let hintSignal = $state(0);
	let mistakes = $state(0);
	let attempt = $state(0);
	let finished = $state(false);

	$effect(() => {
		const ch = glyph;
		const lang = language;
		void attempt;
		let cancelled = false;
		untrack(() => {
			phase = 'loading';
			strokes = null;
		});
		const own = bundled;
		if (own !== null) {
			const raw = own(ch);
			const parsed = raw === null ? null : parseStrokeData(ch, raw);
			untrack(() => {
				strokes = parsed;
				phase = parsed === null ? 'missing' : 'ready';
			});
			return;
		}
		void fetchStrokeData(session.caches.strokes, ch, undefined, lang).then((result) => {
			if (cancelled) return;
			if (result.kind === 'missing') {
				phase = 'missing';
				return;
			}
			if (result.kind === 'error') {
				phase = 'failed';
				return;
			}
			const parsed = parseStrokeData(ch, result.data);
			strokes = parsed;
			phase = parsed === null ? 'missing' : 'ready';
		});
		return () => {
			cancelled = true;
		};
	});

	function complete(outcome: CharOutcome, hints: number): void {
		finished = true;
		onfinish(outcome, hints);
	}
</script>

<div class="write">
	{#if phase === 'loading'}
		<p class="note" role="status">{t('scripts.write.loading')}</p>
	{:else if phase === 'missing'}
		<p class="note" role="alert">{t('scripts.write.unavailable')}</p>
		<Button variant="secondary" onclick={onskip}>{t('scripts.write.skip')}</Button>
	{:else if phase === 'failed'}
		<p class="note" role="alert">{t('scripts.write.failed')}</p>
		<div class="actions">
			<Button variant="secondary" onclick={() => (attempt += 1)}>{t('scripts.write.retry')}</Button>
			<Button variant="plain" onclick={onskip}>{t('scripts.write.skip')}</Button>
		</div>
	{:else if strokes !== null}
		<div class="pad" use:fitPad={padFit} bind:this={padBox}>
			{#key strokes}
				<WritingPad
					{strokes}
					onComplete={complete}
					onChange={(progress) => (mistakes = progress.mistakes)}
					{revealSignal}
					{hintSignal}
					label={done ? t('scripts.write.padLabelDone', { glyph }) : t('scripts.write.padLabel', { sound })}
				/>
			{/key}
		</div>
		{#if !done && !finished}
			<div class="actions" bind:this={below}>
				<Button variant="secondary" onclick={() => (hintSignal += 1)}>{t('scripts.write.hint')}</Button>
				<Button variant="plain" onclick={() => (revealSignal += 1)}>{t('scripts.write.show')}</Button>
				<span class="count" role="status" aria-live="polite">
					{mistakes > 0 ? t('scripts.write.wrongStroke', { count: mistakes }) : ''}
				</span>
			</div>
		{/if}
	{/if}
</div>

<style>
	.write {
		display: grid;
		gap: var(--space-3);
	}

	.note {
		margin: 0;
		color: var(--readable-muted);
	}

	.pad {
		/* Until fitPad has measured: the flashcards' former size. */
		width: 12.5rem;
		max-width: 100%;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
	}

	.count {
		color: var(--readable-muted);
		font-size: var(--font-size-s);
	}
</style>
