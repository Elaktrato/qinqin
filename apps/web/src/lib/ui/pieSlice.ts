// The geometry of a pie slice (ShareBar's pie): an SVG path on a 100×100 box, radius 48 around the middle, from one
// share of the circle to another (0 … 1), clockwise from 12 o'clock.

export const PIE_RADIUS = 48;

function point(share: number): string[] {
	const angle = share * 2 * Math.PI - Math.PI / 2;
	return [(50 + PIE_RADIUS * Math.cos(angle)).toFixed(2), (50 + PIE_RADIUS * Math.sin(angle)).toFixed(2)];
}

export function slicePath(from: number, to: number): string {
	const large = to - from > 0.5 ? 1 : 0;
	return ['M', 50, 50, 'L', ...point(from), 'A', PIE_RADIUS, PIE_RADIUS, 0, large, 1, ...point(to), 'Z'].join(' ');
}
