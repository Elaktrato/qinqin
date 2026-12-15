// The drag of Home's edit mode (#493): pure, so it is tested without a pointer. The boxes are the widgets' places
// when the drag began (measured once, like SortList: the preview moves widgets around, and measuring again would
// make them jump back and forth). The grid has two columns on a wide screen, so both axes count.

export interface Box {
	left: number;
	top: number;
	width: number;
	height: number;
}

function distance(x: number, y: number, b: Box): number {
	const dx = Math.max(b.left - x, 0, x - (b.left + b.width));
	const dy = Math.max(b.top - y, 0, y - (b.top + b.height));
	return Math.hypot(dx, dy);
}

/** nearestIndex: the box under the pointer, else the nearest one; -1 without boxes. A widget moved in the grid lands there. */
export function nearestIndex(x: number, y: number, boxes: readonly Box[]): number {
	let best = -1;
	let bestDistance = Infinity;
	boxes.forEach((b, i) => {
		const d = distance(x, y, b);
		if (d < bestDistance) {
			best = i;
			bestDistance = d;
		}
	});
	return best;
}

/**
 * insertIndex: where a widget that is not in the grid yet goes (one dragged in from the list of hidden widgets): before
 * the nearest box when the pointer is above it or in its first half (reading order), after it otherwise.
 */
export function insertIndex(x: number, y: number, boxes: readonly Box[]): number {
	const i = nearestIndex(x, y, boxes);
	if (i < 0) return 0;
	const b = boxes[i];
	if (y < b.top) return i;
	if (y > b.top + b.height) return i + 1;
	return x > b.left + b.width / 2 ? i + 1 : i;
}
