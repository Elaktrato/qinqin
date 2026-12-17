// The geometry of a pie slice (ShareBar's pie): an SVG path on a 100×100 box, radius 48 around the middle, from one
// share of the circle to another (0 … 1), clockwise from 12 o'clock.

export const PIE_RADIUS = 48;

function point(share: number): string[] {
	const angle = share * 2 * Math.PI - Math.PI / 2;
	return [(50 + PIE_RADIUS * Math.cos(angle)).toFixed(2), (50 + PIE_RADIUS * Math.sin(angle)).toFixed(2)];
}

// Two arcs through the slice's middle, each at most half the circle: a near-whole slice (a tiny part beside it) keeps
// two distinct end points per arc, where one arc's ends would round to the same point and SVG would drop it.
export function slicePath(from: number, to: number): string {
	const mid = point((from + to) / 2);
	const r = [PIE_RADIUS, PIE_RADIUS, 0, 0, 1];
	return ['M', 50, 50, 'L', ...point(from), 'A', ...r, ...mid, 'A', ...r, ...point(to), 'Z'].join(' ');
}

/** The smallest share a slice is drawn at when there are several: a part of a few minutes beside hours still shows,
 * as the bar's parts keep 2px, and is not hidden under the 2px gap. */
export const MIN_SLICE_SHARE = 0.03;

/** pieShares: each value's share of the circle, at least MIN_SLICE_SHARE when there are several, adding up to 1. */
export function pieShares(values: readonly number[]): number[] {
	const total = values.reduce((n, v) => n + v, 0);
	if (values.length < 2 || total <= 0) return values.map(() => (total > 0 ? 1 : 0));
	const raised = values.map((v) => Math.max(v / total, MIN_SLICE_SHARE));
	const sum = raised.reduce((n, v) => n + v, 0);
	return raised.map((v) => v / sum);
}
