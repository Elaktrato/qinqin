// The handwriting lookup's matcher (#70, contract 69, docs/contracts/handwriting/README.md): ranks candidate
// characters against a drawing in any stroke order. Each stroke is resampled to a few points and the whole character
// normalised by its bounding box; a character's cost is the cheapest one-to-one assignment of drawn to candidate
// strokes (Hungarian method), a stroke may be drawn backwards at a small cost, and the difference in stroke count
// costs extra (the owner's ranking by stroke count). Plain loops over typed arrays: it runs after every stroke on a
// phone.
import type { Pt } from '$lib/writing/strokes';
import { HANDWRITING } from './params';
import { decodeShape, resampleShape } from './shapes';

/** The candidates, decoded and normalised once: chars in code point order, their strokes packed. */
export interface Candidates {
	readonly chars: readonly string[];
	/** Stroke offsets: character i has strokes start[i] .. start[i + 1] - 1. */
	readonly start: Int32Array;
	/** points x 2 numbers per stroke: x0, y0, x1, y1, ... normalised. */
	readonly xy: Float32Array;
	readonly maxStrokes: number;
}

export interface Hit {
	char: string;
	cost: number;
	strokes: number;
}

type Params = typeof HANDWRITING;

/** normalise: strokes of `points` points each, centred on their bounding box and scaled by its longer side. */
function normalise(strokes: readonly (readonly Pt[])[], minScale: number): Pt[][] {
	let x0 = Infinity;
	let y0 = Infinity;
	let x1 = -Infinity;
	let y1 = -Infinity;
	for (const s of strokes) {
		for (const p of s) {
			if (p.x < x0) x0 = p.x;
			if (p.x > x1) x1 = p.x;
			if (p.y < y0) y0 = p.y;
			if (p.y > y1) y1 = p.y;
		}
	}
	const cx = (x0 + x1) / 2;
	const cy = (y0 + y1) / 2;
	const size = Math.max(x1 - x0, y1 - y0, minScale);
	return strokes.map((s) => s.map((p) => ({ x: (p.x - cx) / size, y: (p.y - cy) / size })));
}

const byCodePoint = (a: string, b: string): number => (a.codePointAt(0) ?? 0) - (b.codePointAt(0) ?? 0);

/** buildCandidates decodes and normalises shape strings (char -> shape); a shape that does not decode is skipped. */
export function buildCandidates(shapes: Readonly<Record<string, string>>, params: Params = HANDWRITING): Candidates {
	const P = params.points;
	const decoded: [string, Pt[][]][] = [];
	let total = 0;
	for (const char of Object.keys(shapes).sort(byCodePoint)) {
		const strokes = typeof shapes[char] === 'string' ? decodeShape(shapes[char]) : null;
		if (strokes === null || strokes[0].length !== P) continue;
		decoded.push([char, normalise(strokes, params.minScale)]);
		total += strokes.length;
	}
	const xy = new Float32Array(total * P * 2);
	const start = new Int32Array(decoded.length + 1);
	let s = 0;
	let maxStrokes = 0;
	decoded.forEach(([, strokes], i) => {
		start[i] = s;
		maxStrokes = Math.max(maxStrokes, strokes.length);
		for (const stroke of strokes) {
			for (let k = 0; k < P; k++) {
				xy[(s * P + k) * 2] = stroke[k].x;
				xy[(s * P + k) * 2 + 1] = stroke[k].y;
			}
			s++;
		}
	});
	start[decoded.length] = s;
	return { chars: decoded.map(([c]) => c), start, xy, maxStrokes };
}

/**
 * strokeCost: drawn stroke i (in `ink`) against candidate stroke j (in `xy`) over the point indices `ks`: the mean
 * point distance, forwards or backwards plus the penalty, whichever is cheaper.
 */
function strokeCost(ink: Float32Array, i: number, xy: Float32Array, j: number, P: number, ks: readonly number[], rev: number): number {
	const a = i * P * 2;
	const b = j * P * 2;
	let fwd = 0;
	let back = 0;
	for (const k of ks) {
		const ax = ink[a + 2 * k];
		const ay = ink[a + 2 * k + 1];
		let dx = ax - xy[b + 2 * k];
		let dy = ay - xy[b + 2 * k + 1];
		fwd += Math.sqrt(dx * dx + dy * dy);
		const r = P - 1 - k;
		dx = ax - xy[b + 2 * r];
		dy = ay - xy[b + 2 * r + 1];
		back += Math.sqrt(dx * dx + dy * dy);
	}
	return Math.min(fwd / ks.length, back / ks.length + rev);
}

/** The Hungarian method (shortest augmenting paths with potentials) on an n x n matrix; buffers reused. */
function assignment(size: number): (cost: Float64Array, n: number) => number {
	const u = new Float64Array(size + 1);
	const v = new Float64Array(size + 1);
	const p = new Int32Array(size + 1);
	const way = new Int32Array(size + 1);
	const minv = new Float64Array(size + 1);
	const used = new Uint8Array(size + 1);
	return (cost, n) => {
		u.fill(0, 0, n + 1);
		v.fill(0, 0, n + 1);
		p.fill(0, 0, n + 1);
		way.fill(0, 0, n + 1);
		for (let i = 1; i <= n; i++) {
			p[0] = i;
			let j0 = 0;
			minv.fill(Infinity, 0, n + 1);
			used.fill(0, 0, n + 1);
			do {
				used[j0] = 1;
				const i0 = p[j0];
				const row = (i0 - 1) * n - 1;
				let delta = Infinity;
				let j1 = 0;
				for (let j = 1; j <= n; j++) {
					if (used[j]) continue;
					const cur = cost[row + j] - u[i0] - v[j];
					if (cur < minv[j]) {
						minv[j] = cur;
						way[j] = j0;
					}
					if (minv[j] < delta) {
						delta = minv[j];
						j1 = j;
					}
				}
				for (let j = 0; j <= n; j++) {
					if (used[j]) {
						u[p[j]] += delta;
						v[j] -= delta;
					} else {
						minv[j] -= delta;
					}
				}
				j0 = j1;
			} while (p[j0] !== 0);
			do {
				const j1 = way[j0];
				p[j0] = p[j1];
				j0 = j1;
			} while (j0 !== 0);
		}
		let total = 0;
		for (let j = 1; j <= n; j++) total += cost[(p[j] - 1) * n + j - 1];
		return total;
	};
}

/** recognise ranks `candidates` against `ink` (strokes of pad-unit points, in any order): at most params.results. */
export function recognise(ink: readonly (readonly Pt[])[], candidates: Candidates, params: Params = HANDWRITING): Hit[] {
	const P = params.points;
	const drawn = ink.filter((s) => s.length > 0);
	if (drawn.length === 0 || candidates.chars.length === 0) return [];
	const n = drawn.length;
	const shaped = normalise(
		drawn.map((s) => resampleShape(s, P)),
		params.minScale
	);
	const inkXy = new Float32Array(n * P * 2);
	shaped.forEach((s, i) =>
		s.forEach((p, k) => {
			inkXy[(i * P + k) * 2] = p.x;
			inkXy[(i * P + k) * 2 + 1] = p.y;
		})
	);
	const all = Array.from({ length: P }, (_, k) => k);
	const coarse = params.coarsePoints;
	const { start, xy, chars } = candidates;
	const rev = params.reversePenalty;
	const lo = n - params.below;
	const hi = n + params.above;

	// The cheap bound over every candidate in the stroke window.
	const bound = new Float64Array(chars.length);
	const order: number[] = [];
	const colMin = new Float64Array(candidates.maxStrokes);
	for (let c = 0; c < chars.length; c++) {
		const s0 = start[c];
		const m = start[c + 1] - s0;
		if (m < lo || m > hi) continue;
		colMin.fill(Infinity, 0, m);
		let rows = 0;
		for (let i = 0; i < n; i++) {
			let best = Infinity;
			for (let j = 0; j < m; j++) {
				const cost = strokeCost(inkXy, i, xy, s0 + j, P, coarse, rev);
				if (cost < best) best = cost;
				if (cost < colMin[j]) colMin[j] = cost;
			}
			rows += best;
		}
		let cols = 0;
		for (let j = 0; j < m; j++) cols += colMin[j];
		const diff = Math.abs(n - m);
		bound[c] = (Math.max(rows, cols) + params.unmatched * diff) / Math.max(n, m) + params.countWeight * diff;
		order.push(c);
	}
	order.sort((a, b) => bound[a] - bound[b] || a - b);

	// The exact assignment for the shortlist.
	const size = Math.max(n, candidates.maxStrokes);
	const solve = assignment(size);
	const matrix = new Float64Array(size * size);
	const hits: { c: number; cost: number; m: number }[] = [];
	for (const c of order.slice(0, params.shortlist)) {
		const s0 = start[c];
		const m = start[c + 1] - s0;
		const N = Math.max(n, m);
		for (let i = 0; i < N; i++) {
			for (let j = 0; j < N; j++) {
				matrix[i * N + j] = i < n && j < m ? strokeCost(inkXy, i, xy, s0 + j, P, all, rev) : params.unmatched;
			}
		}
		const diff = Math.abs(n - m);
		hits.push({ c, cost: solve(matrix, N) / N + params.countWeight * diff, m });
	}
	hits.sort((a, b) => a.cost - b.cost || a.c - b.c);
	return hits.slice(0, params.results).map((h) => ({ char: chars[h.c], cost: h.cost, strokes: h.m }));
}
