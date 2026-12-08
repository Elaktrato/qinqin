// The drag of SortList (#366; the workspace order #398, the dictionary order #397): pure, so it is tested without a
// pointer. A row's middle decides: the dragged row passes a neighbour once the pointer crosses that row's middle.

/**
 * dropIndex: the index the row dragged from `from` lands at, for a pointer at `y` and the middles of every row
 * (`mids`, in list order, the dragged row's own included and ignored).
 */
export function dropIndex(y: number, mids: readonly number[], from: number): number {
	let index = 0;
	mids.forEach((mid, i) => {
		if (i !== from && y > mid) index += 1;
	});
	return index;
}

/** previewOrder: the items with the one at `from` moved to `to` (the list as it will be); out of range: unchanged. */
export function previewOrder<T>(items: readonly T[], from: number, to: number): T[] {
	if (from < 0 || from >= items.length) return [...items];
	const out = [...items];
	const [moved] = out.splice(from, 1);
	out.splice(Math.max(0, Math.min(out.length, to)), 0, moved);
	return out;
}
