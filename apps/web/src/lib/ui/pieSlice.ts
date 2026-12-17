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
