<script module lang="ts">
	import { nextBatchOwner } from '#lib/studycore/mapGrid.ts';

	interface BatchJob {
		order: number;
		urgent: boolean;
		run: () => void;
	}

	// One render batch per frame across all open sections, top-down (a
	// section waiting for a focus target first), so expanding everything
	// never builds 10k cells in one frame.
	const waiting: BatchJob[] = [];
	let pumping = false;

	function pump(): void {
		if (pumping || waiting.length === 0) return;
		pumping = true;
		// The batch goes in after the previous one has painted.
		requestAnimationFrame(() =>
			setTimeout(() => {
				pumping = false;
				const index = nextBatchOwner(waiting);
				if (index >= 0) waiting.splice(index, 1)[0].run();
				pump();
			}, 0)
		);
	}

	function enqueue(job: BatchJob): () => void {
		waiting.push(job);
		pump();
		return () => {
			const index = waiting.indexOf(job);
			if (index >= 0) waiting.splice(index, 1);
		};
	}
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { t } from '#lib/i18n/index.ts';
	import type { CellState } from '#lib/studycore/charGroups.ts';
	import {
		STAGE_INFO,
		columnCount,
		gridMove,
		renderedCount,
		type TipRequest
	} from '#lib/studycore/mapGrid.ts';

	let {
		sectionId,
		label,
		order,
		cells,
		active = $bindable(0),
		tipId,
		tipElementId,
		ontip,
		onhide
	}: {
		sectionId: string;
		label: string;
		/** Position on the page: earlier sections render their batches first. */
		order: number;
		cells: CellState[];
		active?: number;
		/** Entry id of the cell whose popover is showing, if any. */
		tipId: number | null;
		tipElementId: string;
		ontip: (request: TipRequest) => void;
		/** Hide the popover; `force` also hides one shown for focus. */
		onhide: (force: boolean) => void;
	} = $props();

	const STAGE_NAME = Object.fromEntries(
		STAGE_INFO.map(({ stage, label: name }) => [stage, name.toLowerCase()])
	);

	let grid = $state<HTMLElement | null>(null);
	let lastPointer = '';

	// The roving tab stop must point at an existing cell after a filter.
	const current = $derived(Math.min(Math.max(0, active), Math.max(0, cells.length - 1)));

	// A big section paints its first batch at once and fills in one batch
	// per frame. A filter that changes the cell count starts over; a
	// mastery update (same cells, new states) keeps what is rendered.
	const total = $derived(cells.length);
	let rendered = $derived.by(() => {
		void total;
		return 0;
	});
	const count = $derived(renderedCount(cells.length, rendered));
	const visible = $derived(count >= cells.length ? cells : cells.slice(0, count));
	// The tab stop is the active cell once it is rendered, else the first.
	const stop = $derived(current < count ? current : 0);

	// A keyboard or jump target that is not rendered yet: the batches go on
	// (this section first) and the cell is focused as soon as it exists.
	let target = $state<number | null>(null);
	let onTarget: ((el: HTMLElement | null) => void) | null = null;

	$effect(() => {
		const shown = count;
		if (shown >= cells.length) return;
		return enqueue({ order, urgent: target !== null, run: () => (rendered = shown) });
	});

	$effect(() => {
		const wanted = target;
		if (wanted === null || wanted >= count) return;
		void tick().then(() => {
			const resolve = onTarget;
			target = null;
			onTarget = null;
			resolve?.(cellElement(wanted));
		});
	});

	/**
	 * reveal makes cell `index` the tab stop and resolves with its element
	 * once it is rendered (batches keep running; nothing renders at once).
	 */
	export function reveal(index: number): Promise<HTMLElement | null> {
		active = index;
		onTarget?.(null);
		if (index < count) {
			target = null;
			onTarget = null;
			return tick().then(() => cellElement(index));
		}
		return new Promise((resolve) => {
			onTarget = resolve;
			target = index;
		});
	}

	function cellAt(target: EventTarget | null): { el: HTMLElement; index: number } | null {
		if (!(target instanceof Element)) return null;
		const el = target.closest<HTMLElement>('[data-i]');
		if (el === null || !grid?.contains(el)) return null;
		const index = Number(el.dataset.i);
		return Number.isInteger(index) && index < cells.length ? { el, index } : null;
	}

	function cellElement(index: number): HTMLElement | null {
		return grid?.querySelector<HTMLElement>(`[data-i="${index}"]`) ?? null;
	}

	function onkeydown(event: KeyboardEvent) {
		lastPointer = '';
		const hit = cellAt(event.target);
		if (hit === null) return;
		if (event.key === 'Escape') {
			onhide(true);
			return;
		}
		if (event.altKey || event.metaKey || event.shiftKey) return;
		const columns = grid ? columnCount(getComputedStyle(grid).gridTemplateColumns) : 1;
		const next = gridMove(hit.index, event.key, cells.length, columns, event.ctrlKey);
		if (next === null) return;
		event.preventDefault();
		void reveal(next).then((el) => {
			el?.focus({ preventScroll: true });
			el?.scrollIntoView({ block: 'nearest' });
		});
	}

	function onfocusin(event: FocusEvent) {
		const hit = cellAt(event.target);
		if (hit === null) return;
		active = hit.index;
		hit.el.setAttribute('aria-describedby', tipElementId);
		// A pointer focus is handled by hover (mouse) or the first tap
		// (touch, in onclick); only keyboard focus shows the popover here.
		if (lastPointer !== '') return;
		ontip({ cell: cells[hit.index], el: hit.el, via: 'focus' });
	}

	function onfocusout(event: FocusEvent) {
		const hit = cellAt(event.target);
		hit?.el.removeAttribute('aria-describedby');
		if (cellAt(event.relatedTarget) === null) onhide(true);
	}

	function onpointerdown(event: PointerEvent) {
		lastPointer = event.pointerType;
	}

	function onpointerover(event: PointerEvent) {
		if (event.pointerType !== 'mouse') return;
		const hit = cellAt(event.target);
		if (hit !== null) ontip({ cell: cells[hit.index], el: hit.el, via: 'hover' });
	}

	function onpointerleave(event: PointerEvent) {
		if (event.pointerType === 'mouse') onhide(false);
	}

	function onclick(event: MouseEvent) {
		const hit = cellAt(event.target);
		if (hit === null) return;
		// Touch has no hover: the first tap shows the popover, the second
		// one on the same cell opens the character's stats (#399).
		if (lastPointer === 'touch' && tipId !== cells[hit.index].char.i) {
			event.preventDefault();
			active = hit.index;
			hit.el.focus({ preventScroll: true });
			ontip({ cell: cells[hit.index], el: hit.el, via: 'tap' });
		}
		lastPointer = '';
	}
</script>

<!-- The handlers are delegated from the focusable cells (links) inside. -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	class="grid"
	role="group"
	aria-label={t('stats.map.gridLabel', { group: label })}
	data-section={sectionId}
	bind:this={grid}
	{onkeydown}
	{onfocusin}
	{onfocusout}
	{onpointerdown}
	{onpointerover}
	{onpointerleave}
	{onclick}
>
	{#each visible as cell, i (cell.char.i)}
		<a
			href="/entry/{cell.char.i}/stats"
			class="cell st-{cell.stage}"
			class:paused={cell.paused === true}
			data-i={i}
			tabindex={i === stop ? 0 : -1}
			aria-label={cell.paused === true
				? t('stats.map.cellPaused', { char: cell.char.c, stage: STAGE_NAME[cell.stage] })
				: t('stats.map.cell', { char: cell.char.c, stage: STAGE_NAME[cell.stage] })}
			><span class="glyph">{cell.char.c}</span><span class="bar" aria-hidden="true"></span></a
		>
	{/each}
</div>

<style>
	/* The map's cells are stage marks (v0.11.0 design §6, the ProgressCharacters board; lib/ui/StageMark): the glyph
	   in --text with a short bar under it in its stage colour from the shared stage module; New and Learning share
	   the lighter bar; not studied is a muted glyph with no bar. The label says the stage in words. Ten columns on a
	   phone, more on a wider screen. */
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(32px, 1fr));
		row-gap: calc(var(--space-1) / 2);
		padding: var(--space-1) 0 var(--space-1);
	}

	.cell {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: calc(var(--space-1) / 2);
		height: 34px;
		color: var(--text);
		font-size: var(--font-size-l);
		line-height: 1;
		text-decoration: none;
	}

	.glyph {
		line-height: 1;
	}

	.bar {
		width: 14px;
		height: 3px;
		border-radius: calc(var(--radius) * 0.2);
		background: transparent;
	}

	.st-none {
		color: var(--readable-muted);
	}
	.st-new .bar,
	.st-learning .bar {
		background: var(--stage-learning);
	}
	.st-young .bar {
		background: var(--stage-young);
	}
	.st-mature .bar {
		background: var(--stage-mature);
	}
	.st-mastered .bar {
		background: var(--stage-mastered);
	}

	/* Every reviewed card behind the cell is suspended (#302): a dashed edge round the glyph; the tip and the label
	   say it in words. */
	.cell.paused .glyph {
		outline: 1px dashed var(--muted);
		outline-offset: 2px;
	}

	.cell:focus-visible {
		outline: var(--focus-ring);
		outline-offset: var(--focus-ring-offset);
		border-radius: calc(var(--radius) * 0.5);
		z-index: 1;
	}

	.cell:global(.flash) {
		animation: flash 1.2s ease-out 1;
	}

	@keyframes flash {
		0%,
		40% {
			background: var(--selected-wash);
		}
		100% {
			background: transparent;
		}
	}

	/* A coarse pointer keeps the 34px look and gives each cell the app's --hit target. */
	@media (pointer: coarse) {
		.cell::before {
			content: '';
			position: absolute;
			inset: calc((34px - var(--hit)) / 2) 0;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.cell:global(.flash) {
			animation: none;
			background: var(--selected-wash);
		}
	}

	/* Forced colours: the bar's length per stage repeats it without colour. */
	@media (forced-colors: active) {
		.cell {
			color: CanvasText;
		}
		.bar {
			background: transparent;
		}
		.st-new .bar {
			width: 4px;
			background: CanvasText;
		}
		.st-learning .bar {
			width: 7px;
			background: CanvasText;
		}
		.st-young .bar {
			width: 10px;
			background: CanvasText;
		}
		.st-mature .bar {
			width: 14px;
			background: CanvasText;
		}
		.st-mastered .bar {
			width: 18px;
			height: 4px;
			background: CanvasText;
		}
	}
</style>
