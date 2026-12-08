<script lang="ts">
	// Model and take, side by side (#492): the model's sound wave on top and the learner's below on one time line,
	// each with its pitch line from #213's engine, or both pitch lines on top of each other (Pitch on top). The take
	// slides: dragged sideways, by the arrow keys (10 ms; Page Up/Down 100 ms; the position is the slider's value
	// text), or to the engine's best match (Align, from the banded DTW path) as a start for adjusting. Model, take or
	// both play from the model's start, lined up as drawn. Collapsed until opened. Everything stays on the device and
	// in memory: the waves and clips go when the panel goes, and nothing is kept beyond what the panel keeps.
	import { onDestroy, untrack } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import SwitchRow from '#lib/ui/SwitchRow.svelte';
	import Tabs from '#lib/ui/Tabs.svelte';
	import { prefersReducedMotion } from '#lib/ui/water.ts';
	import { t } from '#lib/i18n/index.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import type { Contour } from './contour';
	import type { Waveform } from './waveform';
	import {
		axisFor,
		clampOffset,
		describeOffset,
		dragOffset,
		keyOffset,
		offsetRange,
		playPlan,
		roundOffset,
		visibleRange,
		type Playback
	} from './slide';
	import { drawOverlay, drawTrack, pitchScale, type Ink, type Size } from './slideDraw';
	import { createSlidePlayer, type PlaySources, type SlidePlayer } from './slidePlayer';

	interface Voice {
		wave: Waveform;
		contour: Contour | null;
	}

	interface Props {
		model: Voice;
		take: Voice;
		/** The engine's best match: seconds added to the take's time (Align). */
		suggested: number;
		/** The clips, for playback. */
		sources: PlaySources;
		/** Test seam: the playback. */
		player?: SlidePlayer;
		/** Whether the view is open (collapsed by default). */
		open?: boolean;
	}

	let { model, take, suggested, sources, player, open = $bindable(false) }: Props = $props();

	const uid = $props.id();
	let mode = $state('waves');
	let showPitch = $state(true);
	let offset = $state(0);
	let announcement = $state('');
	let head = $state<number | null>(null);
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
	let drag: { id: number; x: number; start: number } | null = null;

	// The axis is fixed (made for the unmoved take and the match); the slider's range keeps the take on it.
	const suggestedOffset = $derived(clampOffset(suggested, offsetRange(model.wave.seconds, take.wave.seconds)));
	const axis = $derived(axisFor(model.wave.seconds, take.wave.seconds, suggestedOffset));
	const range = $derived(visibleRange(model.wave.seconds, take.wave.seconds, axis));
	const target = $derived(clampOffset(suggestedOffset, range));
	const ms = (s: number) => Math.round(s * 1000);

	function seconds(s: number): string {
		return formatNumber(s, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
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
		announcement = text === announcement ? `${text} ` : text;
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
	}

	function playerOf(): SlidePlayer {
		if (player) return player;
		ownPlayer ??= createSlidePlayer();
		return ownPlayer;
	}

	function toggle(): void {
		open = !open;
		if (!open) {
			stopAlign();
			stopHead();
			playerOf().stop();
		}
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
		const step = (now: number) => {
			start ??= now;
			const k = Math.min(1, (now - start) / 250);
			const eased = 1 - (1 - k) ** 3;
			offset = k < 1 ? roundOffset(from + (to - from) * eased) : to;
			if (k < 1) alignFrame = requestAnimationFrame(step);
			else {
				alignFrame = 0;
				done();
			}
		};
		alignFrame = requestAnimationFrame(step);
	}

	async function play(which: Playback): Promise<void> {
		stopHead();
		const plan = playPlan(which, offset, model.wave.seconds, take.wave.seconds);
		const playing = await playerOf().play(plan, sources);
		// The play head moves; with reduced motion it is left out (the sound says where it is).
		if (!playing || prefersReducedMotion() || typeof requestAnimationFrame !== 'function') return;
		// Bounded by the wall clock too: an audio clock that stands still (iOS "interrupted") must not keep it going.
		const wallStart = performance.now();
		const frame = () => {
			const elapsed = playing.now() - playing.startsAt;
			const wall = (performance.now() - wallStart) / 1000;
			if (!playing.active() || elapsed > plan.seconds || wall > plan.seconds + 1) {
				headFrame = 0;
				head = null;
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
			// A synthetic pointer: dragging still works while it stays over the track.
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
		const colour = (el: HTMLElement | undefined, fallback: string) => (el ? getComputedStyle(el).color || fallback : fallback);
		const rule = colour(box, '#888');
		return { model: colour(modelInk, rule), take: colour(takeInk, rule), rule };
	}

	function fit(canvas: HTMLCanvasElement, fallbackHeight: number): { ctx: CanvasRenderingContext2D; size: Size } | null {
		const dpr = (typeof window !== 'undefined' && window.devicePixelRatio) || 1;
		const size: Size = { width: canvas.clientWidth || width || 300, height: canvas.clientHeight || fallbackHeight, dpr };
		const w = Math.round(size.width * dpr);
		const h = Math.round(size.height * dpr);
		if (canvas.width !== w) canvas.width = w;
		if (canvas.height !== h) canvas.height = h;
		const ctx = canvas.getContext('2d');
		return ctx ? { ctx, size } : null;
	}

	function draw(): void {
		const ink = inks();
		const top = showPitch ? pitchScale(model.contour, take.contour) : null;
		if (mode === 'waves') {
			const m = modelCanvas && fit(modelCanvas, 72);
			if (m) drawTrack(m.ctx, m.size, ink, { track: 'model', wave: model.wave, contour: model.contour, shift: 0, axis, top, head });
			const k = takeCanvas && fit(takeCanvas, 72);
			if (k) drawTrack(k.ctx, k.size, ink, { track: 'take', wave: take.wave, contour: take.contour, shift: offset, axis, top, head });
		} else {
			const o = overlayCanvas && fit(overlayCanvas, 128);
			if (o) drawOverlay(o.ctx, o.size, ink, { model: model.contour, take: take.contour, shift: offset, axis, head });
		}
	}

	// Redraw whenever what is drawn, the size or the theme changes.
	$effect(() => {
		void [open, mode, showPitch, offset, head, width, inkTick, axis, modelCanvas, takeCanvas, overlayCanvas, model, take];
		if (!open) return;
		untrack(draw);
	});

	// Real pixel size: the tracks' width, observed.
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
		if (!open || typeof window === 'undefined') return;
		const bump = () => inkTick++;
		const queries = ['(prefers-color-scheme: dark)', '(forced-colors: active)', '(prefers-contrast: more)']
			.map((q) => (typeof window.matchMedia === 'function' ? window.matchMedia(q) : null))
			.filter((q): q is MediaQueryList => q !== null && typeof q.addEventListener === 'function');
		for (const q of queries) q.addEventListener('change', bump);
		const observer = typeof MutationObserver === 'function' ? new MutationObserver(bump) : null;
		observer?.observe(document.documentElement, { attributes: true, attributeFilter: ['class', 'style', 'data-theme'] });
		return () => {
			for (const q of queries) q.removeEventListener('change', bump);
			observer?.disconnect();
		};
	});

	onDestroy(() => {
		untrack(() => {
			stopAlign();
			cancelFrame(headFrame);
			ownPlayer?.dispose();
			player?.stop();
		});
	});

	const tabs = $derived([
		{ id: 'waves', label: t('study.speaking.slide.waves') },
		{ id: 'overlay', label: t('study.speaking.slide.overlay') }
	]);
</script>

{#snippet slider(canvasHeight: 'track' | 'overlay')}
	<div
		class="slider {canvasHeight}"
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
		{#if canvasHeight === 'track'}
			<canvas bind:this={takeCanvas} aria-hidden="true"></canvas>
		{:else}
			<canvas bind:this={overlayCanvas} aria-hidden="true"></canvas>
		{/if}
	</div>
{/snippet}

{#snippet tracks(id: string)}
	<div class="tracks" dir="ltr" bind:this={box}>
		{#if id === 'waves'}
			<div class="track">
				<span class="label model" bind:this={modelInk}>{t('study.speaking.slide.model')}</span>
				<div role="img" aria-label={t('study.speaking.slide.modelWave')}>
					<canvas bind:this={modelCanvas} aria-hidden="true"></canvas>
				</div>
			</div>
			<div class="track">
				<span class="label take" bind:this={takeInk}>{t('study.speaking.slide.take')}</span>
				{@render slider('track')}
			</div>
		{:else}
			<p class="legend" aria-hidden="true">
				<span class="label model" bind:this={modelInk}>{t('study.speaking.slide.model')}</span>
				<span class="label take" bind:this={takeInk}>{t('study.speaking.slide.take')}</span>
			</p>
			{@render slider('overlay')}
		{/if}
	</div>
{/snippet}

<div class="slide-compare">
	<Button
		variant="plain"
		icon={open ? 'expand-up' : 'expand-down'}
		aria-expanded={open}
		aria-controls="{uid}-view"
		onclick={toggle}
		data-testid="slide-open">{t('study.speaking.slide.open')}</Button
	>
	{#if open}
		<div id="{uid}-view" class="view" role="group" aria-label={t('study.speaking.slide.group')}>
			<Tabs label={t('study.speaking.slide.view')} {tabs} bind:selected={mode} fill panel={tracks} />
			<p class="where" aria-hidden="true" data-testid="slide-where">{position(offset)}</p>
			<p class="hint">{t('study.speaking.slide.hint')}</p>
			{#if mode === 'waves'}
				<SwitchRow label={t('study.speaking.slide.pitch')} bind:checked={showPitch} />
			{/if}
			<div class="actions">
				<Button icon="move" onclick={align} data-testid="slide-align">{t('study.speaking.slide.align')}</Button>
				<Button variant="plain" icon="sound" onclick={() => void play('model')} data-testid="slide-play-model"
					>{t('study.speaking.playModel')}</Button
				>
				<Button variant="plain" icon="play" onclick={() => void play('take')} data-testid="slide-play-take"
					>{t('study.speaking.playYours')}</Button
				>
				<Button variant="plain" icon="play" onclick={() => void play('both')} data-testid="slide-play-both"
					>{t('study.speaking.slide.playBoth')}</Button
				>
			</div>
			<p class="visually-hidden" role="status" data-testid="slide-status">{announcement}</p>
		</div>
	{/if}
</div>

<style>
	.slide-compare {
		display: grid;
		justify-items: center;
		gap: var(--space-2);
		width: 100%;
	}
	.view {
		display: grid;
		gap: var(--space-2);
		width: 100%;
		max-width: 40rem;
		text-align: start;
	}
	.view p {
		margin: 0;
	}
	.tracks {
		display: grid;
		gap: var(--space-2);
		padding-block: var(--space-2);
		color: var(--text);
	}
	.track {
		display: grid;
		gap: var(--space-1);
	}
	.label {
		font-size: var(--font-size-label);
		font-weight: var(--weight-strong);
	}
	/* The labels name the tracks and lend the canvas its colours (read with getComputedStyle). The marks before them
	   repeat the drawing's patterns, so the colour is never the only difference. */
	.label.model {
		color: var(--readable-muted);
	}
	.label.model::before {
		/* Decoration only: the empty alternative keeps the dashes out of what a screen reader reads. */
		content: '- - ' / '';
	}
	.label.take {
		color: var(--accent);
	}
	.label.take::before {
		content: '—— ' / '';
	}
	.legend {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-4);
	}
	canvas {
		display: block;
		width: 100%;
		height: 4.5rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
	}
	.slider {
		border-radius: var(--radius);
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
		height: 8rem;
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
	@media (min-width: 40rem) {
		canvas {
			height: 5.5rem;
		}
		.slider.overlay canvas {
			height: 10rem;
		}
	}
	@media (forced-colors: active) {
		.label.model {
			color: CanvasText;
		}
		.label.take {
			color: LinkText;
		}
		canvas {
			border: 1px solid CanvasText;
		}
	}
</style>
