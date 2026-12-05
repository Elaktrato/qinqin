<script lang="ts">
	// Draw a character to find it (#70): a pad that keeps the ink, Undo and Clear, and the matching characters of the
	// study language after every stroke (stroke order does not matter: lib/handwriting/recognise.ts). Used by the
	// search's draw page (a result is a link) and the dictation card's Write button (a result is typed into the
	// answer). The candidates come from GET /api/stroke-shapes, loaded once per language for the session.
	import { onMount } from 'svelte';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { fetchStrokeShapes, type StrokeShapes } from '#lib/api/strokeShapes.ts';
	import { useSession } from '#lib/context/context.ts';
	import { recognise, type Hit } from '#lib/handwriting/recognise.ts';
	import { t } from '#lib/i18n/index.ts';
	import { studyLang } from '#lib/i18n/lang.ts';
	import Button from '#lib/ui/Button.svelte';
	import { appendInk, createPalmGate, toPadUnit } from '#lib/writing/ink.ts';
	import type { Pt } from '#lib/writing/strokes.ts';

	interface Props {
		/** The study language (a workspace code; `zh-TW` asks for `zh`'s candidates). */
		language: string;
		/** A result is a link to this address... */
		href?: (char: string) => string;
		/** ...or a button that hands the character over (the pad is cleared for the next one). */
		onpick?: (char: string) => void;
		/** How many results are shown. */
		limit?: number;
	}

	let { language, href, onpick, limit = 10 }: Props = $props();
	const session = useSession();

	let shapes = $state.raw<StrokeShapes | null>(null);
	let loadError = $state('');
	let strokes = $state.raw<Pt[][]>([]);
	let seq = 0;

	async function load(code: string): Promise<void> {
		const mine = ++seq;
		shapes = null;
		loadError = '';
		try {
			const loaded = await fetchStrokeShapes(session.caches.strokeShapes, code);
			if (mine === seq) shapes = loaded;
		} catch (err) {
			if (mine === seq) loadError = errorText(err, t('search.handwriting.loadFailed'));
		}
	}

	$effect(() => {
		void load(language);
	});

	/** rank runs the matcher; the measure lets a speed check read how long it took (e2e, a throttled CPU). */
	function rank(ink: Pt[][], loaded: StrokeShapes | null): Hit[] {
		if (loaded === null || ink.length === 0) return [];
		const started = performance.now();
		const hits = recognise(ink, loaded.candidates);
		try {
			performance.measure('handwriting:recognise', { start: started });
		} catch {
			// No User Timing (an old WebView): nothing to record.
		}
		return hits.slice(0, limit);
	}

	const hits = $derived(rank(strokes, shapes));
	const empty = $derived(shapes !== null && shapes.candidates.chars.length === 0);
	const glyphLang = $derived(studyLang(language));
	const status = $derived(
		shapes === null || strokes.length === 0
			? ''
			: hits.length === 0
				? t('search.handwriting.noMatch')
				: t('search.handwriting.matches', { count: hits.length })
	);

	function undo(): void {
		strokes = strokes.slice(0, -1);
		schedule();
	}

	function clear(): void {
		strokes = [];
		schedule();
	}

	function pick(char: string): void {
		onpick?.(char);
		clear();
	}

	// --- The pad: pointer input on a canvas, as the writing card's pad (lib/writing/ink.ts). ---

	const acceptsDown = createPalmGate();
	let canvas: HTMLCanvasElement | null = null;
	let ctx: CanvasRenderingContext2D | null = null;
	let side = 240;
	let dpr = 1;
	let raf = 0;
	let live: Pt[] = [];
	let activePointer: number | null = null;

	function line(pts: readonly Pt[]): void {
		if (ctx === null || pts.length === 0) return;
		ctx.beginPath();
		ctx.moveTo(pts[0].x * side, pts[0].y * side);
		if (pts.length === 1) ctx.lineTo(pts[0].x * side + 0.01, pts[0].y * side);
		for (let i = 1; i < pts.length; i++) ctx.lineTo(pts[i].x * side, pts[i].y * side);
		ctx.stroke();
	}

	function draw(): void {
		raf = 0;
		if (ctx === null || canvas === null) return;
		ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
		ctx.clearRect(0, 0, side, side);
		ctx.lineWidth = Math.max(4, side * 0.03);
		ctx.lineCap = 'round';
		ctx.lineJoin = 'round';
		// Canvas cannot use var(): the ink reads the theme's tokens (#101).
		const style = getComputedStyle(canvas);
		ctx.strokeStyle = style.getPropertyValue('--text').trim() || style.color;
		for (const s of strokes) line(s);
		ctx.strokeStyle = style.getPropertyValue('--accent').trim() || style.color;
		line(live);
	}

	function schedule(): void {
		if (raf === 0 && typeof requestAnimationFrame === 'function') raf = requestAnimationFrame(draw);
	}

	function down(e: PointerEvent): void {
		if (canvas === null) return;
		if (activePointer !== null) {
			if (e.pointerId !== activePointer) return;
			activePointer = null;
			live = [];
		}
		if (!acceptsDown(e)) return;
		e.preventDefault();
		activePointer = e.pointerId;
		try {
			canvas.setPointerCapture(e.pointerId);
		} catch {
			// Synthetic or already-released pointer: drawing still works.
		}
		live = [];
		appendInk(live, toPadUnit(e.clientX, e.clientY, canvas.getBoundingClientRect()));
		schedule();
	}

	function move(e: PointerEvent): void {
		if (e.pointerId !== activePointer || canvas === null) return;
		const rect = canvas.getBoundingClientRect();
		const batch = typeof e.getCoalescedEvents === 'function' ? e.getCoalescedEvents() : [];
		for (const c of batch.length > 0 ? batch : [e]) appendInk(live, toPadUnit(c.clientX, c.clientY, rect));
		schedule();
	}

	function up(e: PointerEvent): void {
		if (e.pointerId !== activePointer || canvas === null) return;
		activePointer = null;
		appendInk(live, toPadUnit(e.clientX, e.clientY, canvas.getBoundingClientRect()));
		const ink = live;
		live = [];
		if (ink.length > 0) strokes = [...strokes, ink];
		schedule();
	}

	function cancel(e: PointerEvent): void {
		if (e.pointerId !== activePointer) return;
		activePointer = null;
		live = [];
		schedule();
	}

	onMount(() => {
		if (canvas === null) return;
		ctx = canvas.getContext('2d');
		const fit = () => {
			if (canvas === null) return;
			dpr = window.devicePixelRatio || 1;
			side = canvas.clientWidth || side;
			canvas.width = Math.round(side * dpr);
			canvas.height = Math.round(side * dpr);
			schedule();
		};
		fit();
		const observer = typeof ResizeObserver === 'function' ? new ResizeObserver(fit) : null;
		observer?.observe(canvas);
		return () => {
			observer?.disconnect();
			if (raf !== 0) cancelAnimationFrame(raf);
			ctx = null;
		};
	});
</script>

<div class="handwriting" data-testid="handwriting">
	<div class="pad" role="img" aria-label={t('search.handwriting.pad')}>
		<svg class="layer" viewBox="0 0 1024 1024" aria-hidden="true">
			<line x1="0" y1="0" x2="1024" y2="1024" class="grid diag" />
			<line x1="1024" y1="0" x2="0" y2="1024" class="grid diag" />
			<line x1="512" y1="0" x2="512" y2="1024" class="grid" />
			<line x1="0" y1="512" x2="1024" y2="512" class="grid" />
		</svg>
		<canvas
			bind:this={canvas}
			class="layer ink"
			data-testid="handwriting-pad"
			onpointerdown={down}
			onpointermove={move}
			onpointerup={up}
			onpointercancel={cancel}
			onlostpointercapture={cancel}
		></canvas>
	</div>
	<div class="actions">
		<Button disabled={strokes.length === 0} onclick={undo} data-testid="handwriting-undo">{t('search.handwriting.undo')}</Button>
		<Button disabled={strokes.length === 0} onclick={clear} data-testid="handwriting-clear">{t('search.handwriting.clear')}</Button>
	</div>

	<p class="visually-hidden" role="status" aria-live="polite">{status}</p>
	{#if loadError}
		<p class="error" role="alert">{loadError}</p>
		<Button onclick={() => void load(language)}>{t('common.action.retry')}</Button>
	{:else if shapes === null}
		<p class="hint" aria-live="polite">{t('common.loading')}</p>
	{:else if empty}
		<p class="hint" role="status" data-testid="handwriting-no-data">{t('search.handwriting.noData')}</p>
	{:else if strokes.length === 0}
		<p class="hint">{t('search.handwriting.hint')}</p>
	{:else if hits.length === 0}
		<p class="hint">{t('search.handwriting.noMatch')}</p>
	{:else}
		<ul class="results" aria-label={t('search.handwriting.results')} lang={glyphLang} data-testid="handwriting-results">
			{#each hits as hit (hit.char)}
				<li>
					{#if onpick}
						<button type="button" class="cell" onclick={() => pick(hit.char)}>{hit.char}</button>
					{:else}
						<a class="cell" href={href?.(hit.char) ?? `/search?q=${encodeURIComponent(hit.char)}`}>{hit.char}</a>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.handwriting {
		display: grid;
		gap: var(--space-2);
		justify-items: start;
		min-width: 0;
	}

	.pad {
		position: relative;
		width: min(100%, 20rem);
		aspect-ratio: 1;
		box-sizing: border-box;
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		color: var(--text);
		touch-action: none;
		user-select: none;
	}

	.layer {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}

	svg.layer {
		pointer-events: none;
	}

	.ink {
		touch-action: none;
		cursor: crosshair;
	}

	/* The guide lines: --hair, dashed (design §9), as the writing card's pad. */
	.grid {
		stroke: var(--hair);
		stroke-width: 3;
		stroke-dasharray: 18 14;
	}

	.grid.diag {
		stroke-dasharray: 12 14;
		stroke-width: 2;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}

	.results {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		max-width: 100%;
	}

	.cell {
		display: inline-grid;
		place-items: center;
		min-width: 2.75rem;
		min-height: 2.75rem;
		padding: 0.2rem 0.35rem;
		box-sizing: border-box;
		font: inherit;
		font-size: 1.5rem;
		line-height: 1;
		border: 1px solid var(--hair);
		border-radius: var(--radius);
		background: transparent;
		color: var(--text);
		text-decoration: none;
		cursor: pointer;
	}

	.cell:hover {
		background: var(--raised);
	}

	.cell:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
	}

	@media (forced-colors: active) {
		.pad,
		.cell {
			border-color: ButtonText;
		}
	}
</style>
