// The shape string of a character (contract 69, docs/contracts/handwriting/README.md): per stroke, the median in
// the unit box resampled by arc length to SHAPE_POINTS points, each coordinate quantised to 64 steps and written as
// one base64url character. The server builds these (strokes.Shapes); encodeShape is the same rule for tests and
// measurements.
import type { Pt } from '#lib/writing/strokes.ts';

export const SHAPE_POINTS = 6;
export const SHAPE_ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';
const STEPS = SHAPE_ALPHABET.length - 1;
const PER_STROKE = 2 * SHAPE_POINTS;

const VALUE: Record<string, number> = Object.fromEntries([...SHAPE_ALPHABET].map((c, i) => [c, i]));

const d = (a: Pt, b: Pt): number => Math.sqrt((a.x - b.x) * (a.x - b.x) + (a.y - b.y) * (a.y - b.y));

/**
 * resampleShape: `n` points evenly spaced by arc length along `ps`, the first and the last kept; a path of one point
 * or of length 0 is `n` copies of its first point. The rule of the shape encoding (distances are sqrt(dx² + dy²)).
 */
export function resampleShape(ps: readonly Pt[], n: number): Pt[] {
	if (ps.length === 0 || n <= 0) return [];
	let total = 0;
	for (let i = 1; i < ps.length; i++) total += d(ps[i - 1], ps[i]);
	if (ps.length === 1 || total === 0 || n === 1) return Array.from({ length: n }, () => ({ x: ps[0].x, y: ps[0].y }));
	const step = total / (n - 1);
	const out: Pt[] = [{ x: ps[0].x, y: ps[0].y }];
	let seg = 1;
	let at = 0;
	for (let k = 1; k < n - 1; k++) {
		const target = k * step;
		while (seg < ps.length - 1 && at + d(ps[seg - 1], ps[seg]) < target) {
			at += d(ps[seg - 1], ps[seg]);
			seg++;
		}
		const a = ps[seg - 1];
		const b = ps[seg];
		const l = d(a, b);
		const t = l === 0 ? 0 : Math.min(1, Math.max(0, (target - at) / l));
		out.push({ x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t });
	}
	const last = ps[ps.length - 1];
	out.push({ x: last.x, y: last.y });
	return out;
}

const quant = (v: number): string => SHAPE_ALPHABET[Math.floor(Math.min(1, Math.max(0, v)) * STEPS + 0.5)];

/** encodeShape: a character's medians (stroke data: 1024 box, y up, baseline 900) as its shape string. */
export function encodeShape(medians: readonly (readonly (readonly [number, number])[])[]): string {
	let out = '';
	for (const m of medians) {
		const unit = m.map(([x, y]) => ({ x: x / 1024, y: (900 - y) / 1024 }));
		for (const p of resampleShape(unit, SHAPE_POINTS)) out += quant(p.x) + quant(p.y);
	}
	return out;
}

/** decodeShape: the strokes of a shape string (SHAPE_POINTS unit points each), or null when it is malformed. */
export function decodeShape(shape: string): Pt[][] | null {
	if (shape.length === 0 || shape.length % PER_STROKE !== 0) return null;
	const strokes: Pt[][] = [];
	for (let s = 0; s < shape.length; s += PER_STROKE) {
		const stroke: Pt[] = [];
		for (let k = s; k < s + PER_STROKE; k += 2) {
			const x = VALUE[shape[k]];
			const y = VALUE[shape[k + 1]];
			if (x === undefined || y === undefined) return null;
			stroke.push({ x: x / STEPS, y: y / STEPS });
		}
		strokes.push(stroke);
	}
	return strokes;
}
