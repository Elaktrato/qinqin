// Time alignment (#213): dynamic time warping inside a band around the diagonal, so a slower or faster take lines
// up with the model clip. The band bounds the work (and memory) to about n · 2r cells instead of n · m.

export interface Alignment {
	/** Index pairs [i, j] from [0, 0] to [n − 1, m − 1], each step one row, one column or both. */
	path: [number, number][];
	/** The summed cost along the path (Infinity when a sequence is empty). */
	cost: number;
}

const DIAGONAL = 0;
const UP = 1; // from (i − 1, j)
const LEFT = 2; // from (i, j − 1)

/**
 * dtw: the cheapest monotone path through the n × m grid of `cost(i, j)`. Only cells within `band` (a fraction of
 * the longer length, default 0.25) of the stretched diagonal are visited.
 */
export function dtw(n: number, m: number, cost: (i: number, j: number) => number, band = 0.25): Alignment {
	if (n === 0 || m === 0) return { path: [], cost: Infinity };
	const slope = n > 1 ? (m - 1) / (n - 1) : 0;
	const r = Math.ceil(band * Math.max(n, m)) + Math.ceil(slope) + 1;
	const lo = new Int32Array(n);
	const hi = new Int32Array(n);
	const rows: Float32Array[] = [];
	const steps: Uint8Array[] = [];
	for (let i = 0; i < n; i++) {
		const centre = Math.round(i * slope);
		lo[i] = Math.max(0, centre - r);
		hi[i] = Math.min(m - 1, centre + r);
		rows.push(new Float32Array(hi[i] - lo[i] + 1).fill(Infinity));
		steps.push(new Uint8Array(hi[i] - lo[i] + 1));
	}
	const at = (i: number, j: number) => (i < 0 || j < lo[i] || j > hi[i] ? Infinity : rows[i][j - lo[i]]);

	for (let i = 0; i < n; i++) {
		for (let j = lo[i]; j <= hi[i]; j++) {
			const c = cost(i, j);
			if (i === 0 && j === 0) {
				rows[0][0] = c;
				continue;
			}
			const diag = at(i - 1, j - 1);
			const up = at(i - 1, j);
			const left = at(i, j - 1);
			let best = diag;
			let step = DIAGONAL;
			if (up < best) {
				best = up;
				step = UP;
			}
			if (left < best) {
				best = left;
				step = LEFT;
			}
			rows[i][j - lo[i]] = best + c;
			steps[i][j - lo[i]] = step;
		}
	}

	const path: [number, number][] = [];
	let i = n - 1;
	let j = m - 1;
	while (i > 0 || j > 0) {
		path.push([i, j]);
		const step = steps[i][j - lo[i]];
		if (step === DIAGONAL) {
			i--;
			j--;
		} else if (step === UP) i--;
		else j--;
	}
	path.push([0, 0]);
	path.reverse();
	return { path, cost: at(n - 1, m - 1) };
}
