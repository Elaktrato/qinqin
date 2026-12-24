// The stroke data of the Hangul jamo for the Write mode (Korean plan K10, owner answer Q7 a): drawn for qinqin
// (./data/hangul-strokes.json, CC BY-SA 4.0) as the centre line of each stroke, and turned here into the writing pad's
// stroke data (lib/writing/strokes.ts: outlines and medians in a 1024 box, y up, baseline 900), so Hangul needs no
// stroke pack from the server. The outline is the centre line drawn with a round pen of one width. Pure.

import data from './data/hangul-strokes.json';

type Point = readonly [number, number];

/** The pen's half width, in the 1024 box. */
const HALF = 30;
/** Points on a round end cap. */
const CAP = 6;

const GLYPHS = data.glyphs as unknown as Readonly<Record<string, readonly (readonly Point[])[]>>;

/** A unit-square point (y down) in the stroke data's box (y up, baseline 900). */
function toBox([x, y]: Point): [number, number] {
	return [Math.round(x * 1024), Math.round(900 - y * 1024)];
}

/** The outline of a centre line drawn with a round pen: up one side, round the end, back the other side, round the start. */
export function strokeOutline(line: readonly (readonly [number, number])[]): string {
	const pts = line.filter((p, i) => i === 0 || p[0] !== line[i - 1][0] || p[1] !== line[i - 1][1]);
	if (pts.length === 1) pts.push([pts[0][0] + 1, pts[0][1]]);
	// The normal at each point: the mean of the normals of the segments on either side.
	const normal = (i: number): [number, number] => {
		const a = pts[Math.max(0, i - 1)];
		const b = pts[Math.min(pts.length - 1, i + 1)];
		const dx = b[0] - a[0];
		const dy = b[1] - a[1];
		const len = Math.hypot(dx, dy) || 1;
		return [-dy / len, dx / len];
	};
	const left: [number, number][] = [];
	const right: [number, number][] = [];
	pts.forEach((p, i) => {
		const [nx, ny] = normal(i);
		left.push([p[0] + nx * HALF, p[1] + ny * HALF]);
		right.push([p[0] - nx * HALF, p[1] - ny * HALF]);
	});
	const cap = (centre: readonly [number, number], from: [number, number]): [number, number][] => {
		const start = Math.atan2(from[1] - centre[1], from[0] - centre[0]);
		return Array.from({ length: CAP - 1 }, (_, k) => {
			const a = start - (Math.PI * (k + 1)) / CAP;
			return [centre[0] + Math.cos(a) * HALF, centre[1] + Math.sin(a) * HALF] as [number, number];
		});
	};
	const ring = [
		...left,
		...cap(pts[pts.length - 1], left[left.length - 1]),
		...right.reverse(),
		...cap(pts[0], right[right.length - 1])
	];
	// An SVG path: move to the first point, a line to each next one, close.
	const points = ring.map(([x, y]) => [Math.round(x), Math.round(y)].join(' '));
	return ['M', points.join(' L '), 'Z'].join(' ');
}

/** hangulStrokeData: the writing pad's stroke data of a jamo (`{strokes, medians}`), or null when it has none. */
export function hangulStrokeData(glyph: string): { strokes: string[]; medians: [number, number][][] } | null {
	const lines = Object.hasOwn(GLYPHS, glyph) ? GLYPHS[glyph] : undefined;
	if (lines === undefined || lines.length === 0) return null;
	const medians = lines.map((line) => line.map(toBox));
	return { strokes: medians.map(strokeOutline), medians };
}

/** The jamo that have stroke data. */
export function hangulStrokeGlyphs(): string[] {
	return Object.keys(GLYPHS);
}
