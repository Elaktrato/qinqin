import { describe, expect, it } from 'vitest';
import { dtw } from './align';

const abs = (a: number[], b: number[]) => (i: number, j: number) => Math.abs(a[i] - b[j]);

describe('dtw', () => {
	it('walks the diagonal for identical sequences, at no cost', () => {
		const a = [0, 1, 2, 3, 2, 1];
		const r = dtw(a.length, a.length, abs(a, a));
		expect(r.path).toEqual(a.map((_, i) => [i, i]));
		expect(r.cost).toBe(0);
	});

	it('stretches a slower copy onto the faster one', () => {
		const a = [0, 1, 2, 3];
		const b = [0, 0, 1, 1, 2, 2, 3, 3];
		const r = dtw(a.length, b.length, abs(a, b));
		expect(r.cost).toBe(0);
		expect(r.path[0]).toEqual([0, 0]);
		expect(r.path[r.path.length - 1]).toEqual([3, 7]);
		for (const [i, j] of r.path) expect(a[i]).toBe(b[j]);
	});

	it('moves one step at a time, never back', () => {
		const a = [5, 3, 8, 1, 0, 4, 4, 2];
		const b = [3, 8, 8, 1, 4, 2];
		const { path } = dtw(a.length, b.length, abs(a, b));
		for (let k = 1; k < path.length; k++) {
			const di = path[k][0] - path[k - 1][0];
			const dj = path[k][1] - path[k - 1][1];
			expect(di === 0 || di === 1).toBe(true);
			expect(dj === 0 || dj === 1).toBe(true);
			expect(di + dj).toBeGreaterThan(0);
		}
	});

	it('stays inside the band, which bounds the work', () => {
		const n = 400;
		const a = Array.from({ length: n }, (_, i) => Math.sin(i / 20));
		let calls = 0;
		const r = dtw(
			n,
			n,
			(i, j) => {
				calls++;
				return Math.abs(a[i] - a[j]);
			},
			0.1
		);
		expect(calls).toBeLessThan(n * n * 0.3);
		for (const [i, j] of r.path) expect(Math.abs(i - j)).toBeLessThanOrEqual(Math.ceil(n * 0.1) + 1);
	});

	it('has an empty path for an empty sequence', () => {
		expect(dtw(0, 5, () => 0)).toEqual({ path: [], cost: Infinity });
	});
});
