<script lang="ts">
	// The reading ruler (#234, appearance.readingRuler): a band behind the line
	// being read in the reading column — the line under the mouse, the line last
	// tapped, the word that has keyboard focus. In vertical text (#150) the band
	// is a column one line wide. Decoration only (aria-hidden); it never
	// animates, so reduced motion needs nothing. Placed inside the column's
	// parent, which is positioned and isolated (the band sits behind the text).
	import { isVertical, rulerBand, type Band, type Box } from './ruler';

	let { column, enabled }: { column: HTMLElement | null; enabled: boolean } = $props();

	let band = $state<Band | null>(null);

	type CaretDoc = Document & {
		caretPositionFromPoint?: (x: number, y: number) => { offsetNode: Node; offset: number } | null;
		caretRangeFromPoint?: (x: number, y: number) => Range | null;
	};

	/** A range over the character at a point in the column's text, or null outside it. */
	function rangeAt(x: number, y: number): Range | null {
		const d = document as CaretDoc;
		let node: Node | null = null;
		let offset = 0;
		if (typeof d.caretPositionFromPoint === 'function') {
			const p = d.caretPositionFromPoint(x, y);
			if (p) ({ offsetNode: node, offset } = p);
		} else if (typeof d.caretRangeFromPoint === 'function') {
			const r = d.caretRangeFromPoint(x, y);
			if (r) {
				node = r.startContainer;
				offset = r.startOffset;
			}
		}
		if (node === null || node.nodeType !== Node.TEXT_NODE || !column?.contains(node)) return null;
		const length = (node.textContent ?? '').length;
		if (length === 0) return null;
		const range = document.createRange();
		const start = Math.min(offset, length - 1);
		range.setStart(node, start);
		range.setEnd(node, start + 1);
		return range;
	}

	/** What the band follows: measured again after a scroll or a resize. */
	let follow: (() => Box | null) | null = null;
	let vertical = $state(false);

	function place(): void {
		const host = column?.parentElement;
		const glyphs = follow?.() ?? null;
		if (
			!column ||
			!host ||
			glyphs === null ||
			(glyphs.right - glyphs.left === 0 && glyphs.bottom - glyphs.top === 0)
		) {
			band = null;
			return;
		}
		const style = getComputedStyle(column);
		vertical = isVertical(style.writingMode);
		const parsed = parseFloat(style.lineHeight);
		const lineHeight = Number.isFinite(parsed) ? parsed : 0;
		// The band's containing block is the host's padding box, which scrolls with the host's content (#150: in
		// vertical text the host, the chapter's <article>, is the sideways-scrolling column).
		const r = host.getBoundingClientRect();
		const origin = {
			left: r.left + host.clientLeft - host.scrollLeft,
			top: r.top + host.clientTop - host.scrollTop,
			right: r.right,
			bottom: r.bottom
		};
		band = rulerBand(glyphs, column.getBoundingClientRect(), origin, lineHeight, vertical);
	}

	function at(x: number, y: number): void {
		const range = rangeAt(x, y);
		if (range === null) return;
		follow = () => range.getClientRects()[0] ?? null;
		place();
	}

	$effect(() => {
		const el = column;
		if (!enabled || el === null) {
			band = null;
			follow = null;
			return;
		}
		const onMove = (e: PointerEvent) => {
			if (e.pointerType === 'mouse' || e.pointerType === 'pen') at(e.clientX, e.clientY);
		};
		const onDown = (e: PointerEvent) => at(e.clientX, e.clientY);
		const onFocus = (e: FocusEvent) => {
			const target = e.target;
			if (!(target instanceof Element) || target === el) return;
			follow = () => target.getClientRects()[0] ?? null;
			place();
		};
		const onScroll = () => place();
		el.addEventListener('pointermove', onMove, { passive: true });
		el.addEventListener('pointerdown', onDown, { passive: true });
		el.addEventListener('focusin', onFocus);
		// The column or its host (the vertical column, #150) scrolls: the band follows its line.
		const host = el.parentElement;
		el.addEventListener('scroll', onScroll, { passive: true });
		host?.addEventListener('scroll', onScroll, { passive: true });
		window.addEventListener('resize', onScroll, { passive: true });
		return () => {
			el.removeEventListener('pointermove', onMove);
			el.removeEventListener('pointerdown', onDown);
			el.removeEventListener('focusin', onFocus);
			el.removeEventListener('scroll', onScroll);
			host?.removeEventListener('scroll', onScroll);
			window.removeEventListener('resize', onScroll);
			band = null;
			follow = null;
		};
	});
</script>

{#if enabled && band}
	<div
		class="reading-ruler"
		class:vertical
		data-testid="reading-ruler"
		aria-hidden="true"
		style:left="{band.left}px"
		style:top="{band.top}px"
		style:width="{band.width}px"
		style:height="{band.height}px"
	></div>
{/if}

<style>
	/* Behind the text: the host is isolated, so z-index -1 paints after its
	   background and before the text. A wash with a hairline on both long
	   edges, so the band is visible without colour too. */
	.reading-ruler {
		position: absolute;
		z-index: -1;
		pointer-events: none;
		box-sizing: border-box;
		background: var(--selected-wash);
		border: 0 solid var(--accent-58);
		border-top-width: 2px;
		border-bottom-width: 2px;
	}
	.reading-ruler.vertical {
		border-top-width: 0;
		border-bottom-width: 0;
		border-left-width: 2px;
		border-right-width: 2px;
	}
	@media (forced-colors: active) {
		.reading-ruler {
			background: transparent;
			border-color: Highlight;
		}
	}
</style>
