<script lang="ts">
	import type HanziWriter from 'hanzi-writer';
	import type { CharacterJson } from 'hanzi-writer';
	import { fetchStrokeData } from '#lib/writing/strokeData.ts';
	import { t } from '#lib/i18n/index.ts';
	import Button from '#lib/ui/Button.svelte';
	import { useSession } from '#lib/context/context.ts';
	const session = useSession();

	interface Props {
		char: string;
		size?: number;
		/** The language of what is shown: the server prefers the stroke pack made for it (Japanese shapes). */
		lang?: string;
	}

	let { char, size = 160, lang }: Props = $props();

	let host = $state<HTMLDivElement | null>(null);
	let ready = $state(false);
	// A character with no stroke data at all: the failed text, never an empty box.
	let unavailableFor = $state<string | null>(null);
	// A transient failure: the failed text with Try again.
	let failedFor = $state<string | null>(null);
	// The server cannot be reached and no kept stroke file has the character (#455): a calm "needs a connection",
	// no Try again; the player tries once more when the browser is back online.
	let offlineFor = $state<string | null>(null);
	// Bumped by Try again to run the load effect once more.
	let attempt = $state(0);
	let looping = $state(false);
	let playing = $state(false);
	// The stroke being drawn and the character's total, for "勤 · 3 of 13".
	let progress = $state(0);
	let total = $state(0);
	// The progress line has text only while it counts: not while loading, not while looping.
	const counting = $derived(ready && !looping && total > 0);
	// Bumped to stop a running per-stroke animation (Pause, a new character).
	let run = 0;

	let writer: HanziWriter | null = null;

	// Hanzi Writer reads only #rgb, #rrggbb, rgb() and rgba() and throws on anything else (currentColor
	// included), which would show "could not be loaded" for a character that has data.
	const WRITER_COLOUR = /^(#([0-9a-f]{3}){1,2}|rgba?\(\d+\s*,\s*\d+\s*,\s*\d+(\s*,\s*\d*\.?\d+)?\))$/i;

	/** The theme token if Hanzi Writer can read it, else the text colour, else a neutral grey. */
	function writerColour(style: CSSStyleDeclaration, token: string): string {
		for (const value of [style.getPropertyValue(token).trim(), style.color.trim()]) {
			if (WRITER_COLOUR.test(value)) return value;
		}
		return '#808080';
	}

	$effect(() => {
		const symbol = char;
		const language = lang;
		const node = host;
		// Read synchronously so a size change re-initialises the writer.
		const dimension = size;
		void attempt;
		// A definitively missing character is not retried; a different
		// character gets a fresh attempt.
		if (!node || unavailableFor === symbol) return;

		let cancelled = false;
		ready = false;
		looping = false;
		playing = false;
		progress = 0;
		total = 0;
		failedFor = null;

		void (async () => {
			try {
				// The server serves the stroke data package under /hanzi/ with
				// codepoint names (U597D.json); fetchStrokeData builds
				// the URL, caches good and missing results and never caches a
				// transient failure.
				if (symbol.codePointAt(0) === undefined) {
					unavailableFor = symbol;
					return;
				}
				const [module, result] = await Promise.all([
					import('hanzi-writer'),
					fetchStrokeData(session.caches.strokes, symbol, undefined, language)
				]);
				if (cancelled) return;
				if (result.kind === 'missing') {
					unavailableFor = symbol;
					return;
				}
				let found: unknown = result.kind === 'ok' ? result.data : null;
				if (result.kind === 'error') {
					// The server could not be reached: a kept stroke file (#455) may have the character.
					found = await session.offlineDictionaries.stroke(symbol, language);
					if (cancelled) return;
					if (found === null || found === undefined) {
						if (result.unreachable) offlineFor = symbol;
						else failedFor = symbol;
						return;
					}
				}
				const data = found as CharacterJson;
				total = data.strokes?.length ?? 0;
				// The player follows the theme (design §6): the stroke is the
				// readable accent, the outline the line colour, read at runtime.
				const style = getComputedStyle(node);
				writer = module.default.create(node, symbol, {
					width: dimension,
					height: dimension,
					padding: 8,
					showOutline: true,
					strokeColor: writerColour(style, '--accent'),
					outlineColor: writerColour(style, '--line'),
					// Feed the self-hosted data; never hit the CDN.
					charDataLoader: (_char, onLoad) => {
						onLoad(data);
					}
				});
				ready = true;
			} catch {
				// hanzi-writer itself failed to load or start: worth a retry.
				if (!cancelled) failedFor = symbol;
			}
		})();

		return () => {
			cancelled = true;
			run++;
			ready = false;
			looping = false;
			playing = false;
			progress = 0;
			total = 0;
			const active = writer;
			writer = null;
			if (active) void active.pauseAnimation().catch(() => {});
			// hanzi-writer has no destroy(); drop its SVG so a new
			// character does not stack on top of the old one.
			node.replaceChildren();
		};
	});

	async function play(): Promise<void> {
		if (!writer) return;
		if (playing) {
			pause();
			return;
		}
		// A one-shot animation replaces any running loop.
		looping = false;
		playing = true;
		const mine = ++run;
		progress = 0;
		// Clear the drawn character first: animateStroke draws one stroke and leaves the others as they are, so
		// without this every stroke stays visible and only one flickers (seen in the browser, #18). The outline stays.
		await writer.hideCharacter({ duration: 150 }).catch(() => {});
		for (let i = 0; i < total; i++) {
			if (mine !== run || !playing) return;
			progress = i + 1;
			let failed = false;
			await writer.animateStroke(i).catch(() => {
				failed = true;
			});
			// A newer run (Play after Pause, a new character) owns `playing`: a stroke of this run that settles
			// late (Hanzi Writer resolves a paused stroke when the next animation cancels it) leaves it alone.
			if (mine !== run) return;
			if (failed) {
				playing = false;
				return;
			}
		}
		if (mine === run) playing = false;
	}

	/** Pause stops before the next stroke; the button becomes Play. */
	function pause(): void {
		if (!playing) return;
		playing = false;
		run++;
		void writer?.pauseAnimation().catch(() => {});
	}

	/** Try again clears the failure first: the canvas must exist for the load effect. */
	function retry(): void {
		failedFor = null;
		attempt++;
	}

	/** Back online: a character that waited for the connection loads again. */
	function online(): void {
		if (offlineFor === null) return;
		offlineFor = null;
		attempt++;
	}

	function toggleLoop(): void {
		if (!writer) return;
		looping = !looping;
		if (looping) {
			playing = false;
			run++;
			writer.loopCharacterAnimation().catch(() => {});
		} else {
			// Stop the loop and settle on the fully drawn character.
			writer.showCharacter().catch(() => {});
		}
	}
</script>

<svelte:window ononline={online} />

{#if offlineFor === char}
	<div class="stroke-player">
		<p class="note" role="status" data-offline>{t('entry.strokes.offline')}</p>
	</div>
{:else if unavailableFor === char || failedFor === char}
	<div class="stroke-player">
		<p class="note" role="status">{t('entry.strokes.failed')}</p>
		{#if failedFor === char}
			<div class="controls">
				<button type="button" class="retry" onclick={retry}>{t('common.action.retry')}</button>
			</div>
		{/if}
	</div>
{:else}
	<div class="stroke-player">
		<div
			class="canvas"
			bind:this={host}
			style:width={`${size}px`}
			style:height={`${size}px`}
			role="img"
			aria-label={t('entry.strokes.label', { char })}
		></div>
		<!--
			The controls row and the progress line are there from the start, so nothing below the player moves when
			the data arrives (#18): while loading, the quiet note sits over the hidden, inert buttons in the same cell
			(the row is as tall as the buttons on any pointer), and the progress line is held empty.
		-->
		<div class="row">
			{#if !ready}
				<p class="note">{t('entry.strokes.loading')}</p>
			{/if}
			<div class="controls" class:waiting={!ready} inert={!ready} aria-hidden={ready ? undefined : 'true'}>
				<Button icon={playing ? 'pause' : 'play'} onclick={() => void play()}>
					{playing ? t('entry.strokes.pause') : t('entry.strokes.play')}
				</Button>
				<Button icon="repeat" aria-pressed={looping} onclick={toggleLoop}>{t('entry.strokes.loop')}</Button>
			</div>
		</div>
		<!-- Held empty while loading and while looping (the loop does not count strokes). -->
		<p class="progress" data-progress aria-live="off" aria-hidden={counting ? undefined : 'true'}>
			{#if counting}{t('entry.strokes.progress', { char, n: progress, total })}{/if}
		</p>
	</div>
{/if}

<style>
	.stroke-player {
		display: inline-flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.5rem;
		margin-top: 0.75rem;
	}

	.canvas {
		/* Transparent: the stroke SVG is the only thing painted. */
		background: transparent;
	}

	/* One cell: the loading note over the hidden controls, so the row keeps the buttons' height. */
	.row {
		display: grid;
	}

	.row > * {
		grid-area: 1 / 1;
	}

	.waiting {
		visibility: hidden;
	}

	.note {
		display: flex;
		align-items: center;
		margin: 0;
		font-size: 0.8rem;
		color: var(--readable-muted);
	}

	.controls {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}

	.retry {
		font: inherit;
		font-size: 0.85rem;
		padding: 0.3rem 0.7rem;
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: transparent;
		color: inherit;
		cursor: pointer;
	}

	.retry:hover,
	.retry:focus-visible {
		border-color: var(--accent);
	}

	.progress {
		margin: 0;
		/* Held empty while loading and looping: one line, the same height as with the text. */
		line-height: 1.25;
		min-height: 1.25em;
		font-size: 0.8rem;
		color: var(--readable-muted);
		font-variant-numeric: tabular-nums;
	}
</style>
