// A row that scrolls sideways (#487): the scrollable mode of the underline tabs (Tabs `scroll`, FilterTabs). It
// says which sides hide more (`data-more-left` / `data-more-right` on the row, which the row's CSS turns into an
// edge fade) and brings an item into view by scrolling the row only: `scrollIntoView` would also scroll the page,
// so Home would jump to a widget below the fold when it mounts.

/** The room kept beside a revealed item, so it never sits under the fade (the fade is --space-6, 2rem). */
const FADE_PX = 32;

/** rowEdges says whether more of the row lies beyond its left and right edges (right to left aware). */
export function rowEdges(row: HTMLElement): { left: boolean; right: boolean } {
	const max = row.scrollWidth - row.clientWidth;
	if (max <= 1) return { left: false, right: false };
	// Right to left, scrollLeft runs from 0 (the start, at the right) down to -max.
	const rtl = getComputedStyle(row).direction === 'rtl';
	const fromLeft = rtl ? max + row.scrollLeft : row.scrollLeft;
	return { left: fromLeft > 1, right: fromLeft < max - 1 };
}

function mark(row: HTMLElement): void {
	const edges = rowEdges(row);
	row.toggleAttribute('data-more-left', edges.left);
	row.toggleAttribute('data-more-right', edges.right);
}

/** watchEdges keeps the row's `data-more-*` marks current while it scrolls or resizes; returns the stop. */
export function watchEdges(row: HTMLElement): () => void {
	const update = () => mark(row);
	update();
	row.addEventListener('scroll', update, { passive: true });
	const observer = typeof ResizeObserver === 'function' ? new ResizeObserver(update) : null;
	if (observer) {
		observer.observe(row);
		for (const child of row.children) observer.observe(child);
	}
	return () => {
		row.removeEventListener('scroll', update);
		observer?.disconnect();
	};
}

/**
 * revealIn scrolls `row` (never the page) so `item` is in view with room for the fade beside it; `smooth` animates
 * it (callers pass false on the first paint and under reduced motion).
 */
export function revealIn(row: HTMLElement, item: HTMLElement, smooth: boolean): void {
	const box = row.getBoundingClientRect();
	const at = item.getBoundingClientRect();
	const margin = Math.min(FADE_PX, box.width / 4);
	// Under a fade counts as out of view only where the fade is (more lies on that side).
	const edges = rowEdges(row);
	let left = 0;
	if (at.left < box.left + (edges.left ? margin : 0)) left = at.left - box.left - margin;
	else if (at.right > box.right - (edges.right ? margin : 0)) left = at.right - box.right + margin;
	if (left === 0 || typeof row.scrollBy !== 'function') return;
	row.scrollBy({ left, behavior: smooth ? 'smooth' : 'auto' });
}
