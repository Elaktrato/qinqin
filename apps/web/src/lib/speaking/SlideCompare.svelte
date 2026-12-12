<script lang="ts">
	// Model and take as sound waves (#492, the owner's view): each voice a row of rounded bars like a messenger's voice
	// message, labelled and with its length, the model's row above the learner's on one time line, or both on one row
	// (Overlay: the model's bars as outlines, the take's filled and see-through). The take slides: dragged sideways, by
	// the arrow keys (10 ms; Page Up/Down 100 ms; the position is the slider's value text), or to the engine's best
	// match (Align, from the banded DTW path) as a start for adjusting. Model, take or both together play, lined up as
	// drawn, with the heard bars filled in as it plays (left out with reduced motion). The pitch lines are a switch
	// (Show pitch, off by default). A voice's model row names the voice (the AI voice, or the device voice spoken into
	// a file in the Android app, #519). Without model audio (the browser's device voice cannot be captured) only the
	// take's row shows.
	// Everything stays on the device and in memory: the waves and clips go when the panel goes.
	import { onDestroy, untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import SwitchRow from '#lib/ui/SwitchRow.svelte';
	import { prefersReducedMotion } from '#lib/ui/water.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import type { Contour } from './contour';
	import { barLayout, bars, type Waveform } from './waveform';
	import {
		axisFor,
		clampOffset,
		describeOffset,
		dragOffset,
		keyOffset,
		offsetRange,
		playbacks,
		playPlan,
		roundOffset,
		visibleRange,
		waveLayout,
		type Playback
	} from './slide';
	import { drawOverlay, drawTrack, pitchScale, type Ink, type Size } from './slideDraw';
	import { createSlidePlayer, type PlaySources, type SlidePlayer } from './slidePlayer';
	import type { ModelSource } from './modelSource';

	interface Voice {
		wave: Waveform;
		contour: Contour | null;
	}

	interface Props {
		/** The model's wave, or null when there is none to draw (the browser's device voice, or audio that would not decode). */
		model: Voice | null;
		/** Where the model's audio came from (#519): a voice's row says which voice; a clip's says only Model. */
		modelSource?: ModelSource;
		take: Voice;
		/** The engine's best match: seconds added to the take's time (Align). */
		suggested?: number;
		/** The clips, for playback. */
		sources: PlaySources;
		/** Test seam: the playback. */
		player?: SlidePlayer;
		/** Both waves on one row (kept by the panel for the next take). */
		overlay?: boolean;
		/** The pitch lines over the bars (kept by the panel for the next take). */
		pitch?: boolean;
	}

	let {
		model,
		modelSource,
		take,
		suggested = 0,
		sources,
		player,
		overlay = $bindable(false),
		pitch = $bindable(false)
	}: Props = $props();

	const uid = $props.id();
	let offset = $state(0);
	let announcement = $state('');
	let head = $state<number | null>(null);
	let playing = $state<Playback | null>(null);
	let width = $state(0);
	let inkTick = $state(0);
	let box = $state<HTMLElement>();
	let modelCanvas = $state<HTMLCanvasElement>();
	let takeCanvas = $state<HTMLCanvasElement>();
	let overlayCanvas = $state<HTMLCanvasElement>();
	let modelInk = $state<HTMLElement>();
	let takeInk = $state<HTMLElement>();
	let ownPlayer: SlidePlayer | null = null;
	let alignFrame = 0;
	let headFrame = 0;
	let endTimer: ReturnType<typeof setTimeout> | null = null;
	let playRun = 0;
	let drag: { id: number; x: number; start: number } | null = null;

	const modelSeconds = $derived(model?.wave.seconds ?? 0);
	const layout = $derived(waveLayout(model !== null, overlay));
	// The axis is fixed (made for the unmoved take and the match); the slider's range keeps the take on it.
	const suggestedOffset = $derived(model ? clampOffset(suggested, offsetRange(modelSeconds, take.wave.seconds)) : 0);
	const axis = $derived(axisFor(modelSeconds, take.wave.seconds, suggestedOffset));
	const range = $derived(visibleRange(modelSeconds, take.wave.seconds, axis));
	const target = $derived(clampOffset(suggestedOffset, range));
	// As many bars as fit the row; both voices share the bar length, so on one row they line up bar for bar.
	const step = $derived(barLayout(width || 300, axis.to - axis.from).step);
	const modelBars = $derived(model ? bars(model.wave, step) : new Float32Array(0));
	const takeBars = $derived(bars(take.wave, step));
	const offered = $derived(playbacks(model !== null));
	const ms = (s: number) => Math.round(s * 1000);

	function seconds(s: number): string {
		return formatNumber(s, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
	}

	function length(s: number): string {
		return formatNumber(s, { minimumFractionDigits: 1, maximumFractionDigits: 1 });
	}

	/** Where the take is, in words: the slider's value text and what Align and a drag announce. */
	function position(o: number): string {
		const d = describeOffset(o);
		if (d.direction === 'later') return t('study.speaking.slide.later', { seconds: seconds(d.seconds) });
		if (d.direction === 'earlier') return t('study.speaking.slide.earlier', { seconds: seconds(d.seconds) });
		return t('study.speaking.slide.even');
	}

	function announce(text: string): void {
		// The same words twice must still be read: a no-break space makes it a change.
		announcement = text === announcement ? `${text} ` : text;
	}

	function cancelFrame(id: number): void {
		if (id !== 0 && typeof cancelAnimationFrame === 'function') cancelAnimationFrame(id);
	}

	function stopAlign(): void {
		cancelFrame(alignFrame);
		alignFrame = 0;
	}

	function stopHead(): void {
		cancelFrame(headFrame);
		headFrame = 0;
		head = null;
		if (endTimer !== null) clearTimeout(endTimer);
		endTimer = null;
	}

	function playerOf(): SlidePlayer {
		if (player) return player;
		ownPlayer ??= createSlidePlayer();
		return ownPlayer;
	}

	function setOffset(next: number): void {
		stopAlign();
		offset = next;
	}

	function align(): void {
		stopAlign();
		const to = target;
		const done = () => announce(t('study.speaking.slide.aligned', { position: position(to) }));
		if (prefersReducedMotion() || typeof requestAnimationFrame !== 'function' || to === offset) {
			offset = to;
			done();
			return;
		}
		// A short glide to the match, so the eye can follow where the take went; none when motion is reduced.
		const from = offset;
		let start: number | null = null;
		const stepFrame = (now: number) => {
			start ??= now;
			const k = Math.min(1, (now - start) / 250);
			const eased = 1 - (1 - k) ** 3;
			offset = k < 1 ? roundOffset(from + (to - from) * eased) : to;
			if (k < 1) alignFrame = requestAnimationFrame(stepFrame);
			else {
				alignFrame = 0;
				done();
			}
		};
		alignFrame = requestAnimationFrame(stepFrame);
	}

	function stopPlaying(): void {
		playRun++;
		stopHead();
		playing = null;
		playerOf().stop();
	}

	/** Plays the model, the take or both together; pressed again while it plays, it stops. */
	async function play(which: Playback): Promise<void> {
		if (playing === which) return stopPlaying();
		stopHead();
		const run = ++playRun;
		playing = which;
		const plan = playPlan(which, offset, modelSeconds, take.wave.seconds);
		const now = await playerOf().play(plan, sources);
		if (run !== playRun) return;
		if (!now) {
			playing = null;
			return;
		}
		const done = () => {
			if (run !== playRun) return;
			stopHead();
			playing = null;
		};
		// With reduced motion the bars stay as they are (the sound says where it is); the button still knows the end.
		if (prefersReducedMotion() || typeof requestAnimationFrame !== 'function') {
			endTimer = setTimeout(done, (now.startsAt - now.now() + plan.seconds) * 1000 + 50);
			return;
		}
		// Bounded by the wall clock too: an audio clock that stands still (iOS "interrupted") must not keep it going.
		const wallStart = performance.now();
		const frame = () => {
			const elapsed = now.now() - now.startsAt;
			const wall = (performance.now() - wallStart) / 1000;
			if (!now.active() || elapsed > plan.seconds || wall > plan.seconds + 1) {
				headFrame = 0;
				done();
				return;
			}
			head = plan.axisStart + Math.max(0, elapsed);
			headFrame = requestAnimationFrame(frame);
		};
		headFrame = requestAnimationFrame(frame);
	}

	function onkeydown(e: KeyboardEvent): void {
		const next = keyOffset(e.key, offset, range);
		if (next === null) return;
		e.preventDefault();
		setOffset(next);
	}

	function onpointerdown(e: PointerEvent): void {
		if (e.pointerType === 'mouse' && e.button !== 0) return;
		stopAlign();
		drag = { id: e.pointerId, x: e.clientX, start: offset };
		try {
			(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
		} catch {
			// A synthetic pointer: dragging still works while it stays over the row.
		}
	}

	function onpointermove(e: PointerEvent): void {
		if (!drag || e.pointerId !== drag.id) return;
		const w = (e.currentTarget as HTMLElement).clientWidth || width;
		offset = dragOffset(drag.start, e.clientX - drag.x, w, axis, range);
	}

	function onpointerup(e: PointerEvent): void {
		if (!drag || e.pointerId !== drag.id) return;
		const moved = offset !== drag.start;
		drag = null;
		if (moved) announce(position(offset));
	}

	/** Canvas cannot use var(): the inks are the computed colours of the labels (theme tokens, or system colours). */
	function inks(): Ink {
		const colour = (el: HTMLElement | undefined, fallback: string) =>
			el ? getComputedStyle(el).color || fallback : fallback;
		const rule = colour(box, '#888');
		return { model: colour(modelInk, rule), take: colour(takeInk, rule), rule };
	}

	function fit(
		canvas: HTMLCanvasElement,
		fallbackHeight: number
	): { ctx: CanvasRenderingContext2D; size: Size } | null {
		const dpr = (typeof window !== 'undefined' && window.devicePixelRatio) || 1;
		const size: Size = {
			width: canvas.clientWidth || width || 300,
			height: canvas.clientHeight || fallbackHeight,
			dpr
		};
		const w = Math.round(size.width * dpr);
		const h = Math.round(size.height * dpr);
		if (canvas.width !== w) canvas.width = w;
		if (canvas.height !== h) canvas.height = h;
		const ctx = canvas.getContext('2d');
		return ctx ? { ctx, size } : null;
	}

	function draw(): void {
		const ink = inks();
		const takeVoice = { bars: takeBars, contour: take.contour };
		if (layout === 'overlay' && model) {
			const o = overlayCanvas && fit(overlayCanvas, 96);
			if (o)
				drawOverlay(o.ctx, o.size, ink, {
					model: { bars: modelBars, contour: model.contour },
					take: takeVoice,
					step,
					shift: offset,
					axis,
					pitch,
					head
				});
			return;
		}
		const top = pitch ? pitchScale(model?.contour ?? null, take.contour) : null;
		// Only the row that sounds fills in as it plays.
		const headOf = (track: 'model' | 'take') => (playing === track || playing === 'both' ? head : null);
		const m = model && modelCanvas && fit(modelCanvas, 56);
		if (m && model)
			drawTrack(m.ctx, m.size, ink, {
				track: 'model',
				voice: { bars: modelBars, contour: model.contour },
				step,
				shift: 0,
				axis,
				top,
				head: headOf('model')
			});
		const k = takeCanvas && fit(takeCanvas, 56);
		if (k)
			drawTrack(k.ctx, k.size, ink, {
				track: 'take',
				voice: takeVoice,
				step,
				shift: offset,
				axis,
				top,
				head: headOf('take')
			});
	}

	// Redraw whenever what is drawn, the size or the theme changes.
	$effect(() => {
		void [
			layout,
			pitch,
			offset,
			head,
			playing,
			width,
			inkTick,
			axis,
			step,
			modelBars,
			takeBars,
			modelCanvas,
			takeCanvas,
			overlayCanvas,
			model,
			take
		];
		untrack(draw);
	});

	// Real pixel size: the rows' width, observed.
	$effect(() => {
		const el = box;
		if (!el) return;
		const measure = () => (width = el.clientWidth);
		measure();
		if (typeof ResizeObserver !== 'function') return;
		const observer = new ResizeObserver(measure);
		observer.observe(el);
		return () => observer.disconnect();
	});

	// A theme, mode or contrast change repaints with the new colours.
	$effect(() => {
		if (typeof window === 'undefined') return;
		const bump = () => inkTick++;
		const queries = ['(prefers-color-scheme: dark)', '(forced-colors: active)', '(prefers-contrast: more)']
			.map((q) => (typeof window.matchMedia === 'function' ? window.matchMedia(q) : null))
			.filter((q): q is MediaQueryList => q !== null && typeof q.addEventListener === 'function');
		for (const q of queries) q.addEventListener('change', bump);
		const observer = typeof MutationObserver === 'function' ? new MutationObserver(bump) : null;
		observer?.observe(document.documentElement, {
			attributes: true,
			attributeFilter: ['class', 'style', 'data-theme']
		});
		return () => {
			for (const q of queries) q.removeEventListener('change', bump);
			observer?.disconnect();
		};
	});

	onDestroy(() => {
		untrack(() => {
			playRun++;
			stopAlign();
			stopHead();
			ownPlayer?.dispose();
			player?.stop();
		});
	});

	const modelLabel = $derived(
		modelSource === 'ai'
			? t('study.speaking.slide.modelAi')
			: modelSource === 'natural'
				? t('study.speaking.slide.modelNatural')
				: modelSource === 'device'
					? t('study.speaking.slide.modelDevice')
					: t('study.speaking.slide.model')
	);

	const playLabel: Record<Playback, () => string> = {
		model: () => t('study.speaking.slide.playModel'),
		take: () => t('study.speaking.slide.playTake'),
		both: () => t('study.speaking.slide.playBoth')
	};
</script>

{#snippet duration(s: number)}
	<span class="length" aria-hidden="true">{t('study.speaking.slide.duration', { seconds: length(s) })}</span>
	<span class="visually-hidden">{t('study.speaking.slide.durationLong', { seconds: length(s) })}</span>
{/snippet}

{#snippet slider(kind: 'track' | 'overlay')}
	<div
		class="slider bars {kind}"
		role="slider"
		tabindex="0"
		aria-label={t('study.speaking.slide.position')}
		aria-orientation="horizontal"
		aria-valuemin={ms(range.min)}
		aria-valuemax={ms(range.max)}
		aria-valuenow={ms(offset)}
		aria-valuetext={position(offset)}
		data-testid="slide-take"
		{onkeydown}
		{onpointerdown}
		{onpointermove}
		{onpointerup}
		onpointercancel={onpointerup}
	>
		{#if kind === 'track'}
			<canvas bind:this={takeCanvas} aria-hidden="true"></canvas>
		{:else}
			<canvas bind:this={overlayCanvas} aria-hidden="true"></canvas>
		{/if}
	</div>
{/snippet}

<div
	class="slide-compare"
	role="group"
	aria-label={model ? t('study.speaking.slide.group') : t('study.speaking.slide.takeWave')}
	data-testid="slide-compare"
	data-layout={layout}
>
	<div class="rows" dir="ltr" bind:this={box}>
		{#if layout === 'overlay' && model}
			<div class="row">
				<p class="head legend">
					<span class="who">
						<span class="label model" bind:this={modelInk}>{modelLabel}</span>{@render duration(
							model.wave.seconds
						)}
					</span>
					<span class="who">
						<span class="label take" bind:this={takeInk}>
							{t('study.speaking.slide.take')}
						</span>{@render duration(take.wave.seconds)}
					</span>
				</p>
				{@render slider('overlay')}
			</div>
		{:else}
			{#if model}
				<div class="row">
					<p class="head">
						<span class="label model" bind:this={modelInk}>{modelLabel}</span>{@render duration(
							model.wave.seconds
						)}
					</p>
					<div class="bars" role="img" aria-label={t('study.speaking.slide.modelWave')}>
						<canvas bind:this={modelCanvas} aria-hidden="true"></canvas>
					</div>
				</div>
			{/if}
			<div class="row">
				<p class="head">
					<span class="label take" bind:this={takeInk}>
						{t('study.speaking.slide.take')}
					</span>{@render duration(take.wave.seconds)}
				</p>
				{#if model}
					{@render slider('track')}
				{:else}
					<div class="bars" role="img" aria-label={t('study.speaking.slide.takeWave')}>
						<canvas bind:this={takeCanvas} aria-hidden="true"></canvas>
					</div>
				{/if}
			</div>
		{/if}
	</div>
	<div class="play" role="group" aria-labelledby="{uid}-play">
		<span id="{uid}-play" class="play-label">{t('study.speaking.slide.play')}</span>
		{#each offered as which (which)}
			<Button
				variant="secondary"
				icon={playing === which ? 'stop' : 'play'}
				aria-pressed={playing === which ? 'true' : 'false'}
				onclick={() => void play(which)}
				data-testid="slide-play-{which}"
			>
				{playLabel[which]()}
			</Button>
		{/each}
	</div>
	{#if model}
		<p class="where" aria-hidden="true" data-testid="slide-where">{position(offset)}</p>
		<p class="hint">{t('study.speaking.slide.hint')}</p>
		<div class="actions">
			<Button variant="plain" icon="move" onclick={align} data-testid="slide-align">
				{t('study.speaking.slide.align')}
			</Button>
		</div>
	{/if}
	<div class="switches">
		{#if model}
			<SwitchRow label={t('study.speaking.slide.overlay')} bind:checked={overlay} />
		{/if}
		<SwitchRow label={t('study.speaking.slide.pitch')} bind:checked={pitch} />
	</div>
	<p class="visually-hidden" role="status" data-testid="slide-status">{announcement}</p>
</div>

<style>
	.slide-compare {
		display: grid;
		gap: var(--space-2);
		width: 100%;
		max-width: 40rem;
		text-align: start;
	}
	.slide-compare p {
		margin: 0;
	}
	.rows {
		display: grid;
		gap: var(--space-3);
		color: var(--text);
	}
	.row {
		display: grid;
		gap: var(--space-1);
	}
	.head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.legend {
		flex-wrap: wrap;
	}
	.who {
		display: inline-flex;
		align-items: baseline;
		gap: var(--space-2);
	}
	.label {
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
	}
	/* The labels name the rows and lend the canvas its colours (read with getComputedStyle). The swatch before each
	   repeats how its bars are drawn on top of each other (the model's hollow, the take's filled), so colour is never
	   the only difference. */
	.label.model {
		color: var(--readable-muted);
	}
	.label.take {
		color: var(--accent);
	}
	.label::before {
		content: '';
		display: inline-block;
		width: 0.375rem;
		height: 0.75rem;
		margin-inline-end: var(--space-1);
		border: var(--outline-width) solid currentColor;
		border-radius: 999px;
		vertical-align: -0.05em;
	}
	.label.take::before {
		background: currentColor;
	}
	.length {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-variant-numeric: tabular-nums;
	}
	.bars {
		/* No side padding: the bars are laid out for the rows' measured width (the time line has room at either end). */
		padding: var(--space-1) 0;
		border-radius: var(--radius-large);
		background: var(--raised);
	}
	canvas {
		display: block;
		width: 100%;
		height: 3.5rem;
	}
	.slider {
		cursor: grab;
		/* A horizontal drag slides the take; a vertical one still scrolls the page on a phone. */
		touch-action: pan-y;
	}
	.slider:active {
		cursor: grabbing;
	}
	.slider:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}
	.slider.overlay canvas {
		height: 6rem;
	}
	.play {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}
	.play-label {
		width: 100%;
		color: var(--readable-muted);
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
	}
	.where {
		font-weight: var(--weight-strong);
	}
	.hint {
		color: var(--readable-muted);
		font-size: var(--font-size-label);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.switches {
		display: grid;
	}
	@media (min-width: 40rem) {
		canvas {
			height: 4rem;
		}
		.slider.overlay canvas {
			height: 7rem;
		}
		.play-label {
			width: auto;
		}
	}
	@media (forced-colors: active) {
		.label.model {
			color: CanvasText;
		}
		.label.take {
			color: LinkText;
		}
		.bars {
			border: 1px solid CanvasText;
		}
	}
</style>
