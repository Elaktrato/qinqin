import { describe, expect, it } from 'vitest';
import { slicePath } from './pieSlice.ts';

describe('slicePath', () => {
	it("goes clockwise from 12 o'clock through the middle of the slice", () => {
		expect(slicePath(0, 0.5)).toBe('M 50 50 L 50.00 2.00 A 48 48 0 0 1 98.00 50.00 A 48 48 0 0 1 50.00 98.00 Z');
	});

	it('a near-whole slice beside a tiny one keeps distinct arc ends (SVG would drop an arc whose ends meet)', () => {
		const ends = (d: string): string[] => d.match(/A 48 48 0 0 1 [\d.]+ [\d.]+/g)!.map((a) => a.slice(14));
		const d = slicePath(0, 0.99999);
		const [start] = d.match(/L ([\d.]+ [\d.]+)/)!.slice(1);
		const [mid, end] = ends(d);
		expect(mid).not.toBe(start);
		expect(end).not.toBe(mid);
	});
});
