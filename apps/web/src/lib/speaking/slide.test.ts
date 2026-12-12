import { describe, expect, it } from 'vitest';
import type { Contour, ContourPoint } from './contour';
import { compareContours } from './compare';
import {
	axisFor,
	BIG_STEP,
	clampOffset,
	describeOffset,
	dragOffset,
	keyOffset,
	offsetRange,
	pathOffset,
	playPlan,
	playbacks,
	STEP,
	timeToX,
	visibleRange,
	waveLayout
} from './slide';

/** A contour with frames every 10 ms from `start`; `st(i)` per frame (null: unvoiced). */
function contour(start: number, sts: (number | null)[]): Contour {
	const points: ContourPoint[] = sts.map((st, i) => ({ time: start + i * 0.01, st, level: st === null ? -60 : 0 }));
	return { points, medianHz: 200, start, end: start + (sts.length - 1) * 0.01 };
}

describe('offsets (#492)', () => {
	const range = offsetRange(1.2, 1.5);

	it('ranges from the take ending at the model’s start to the take starting at the model’s end', () => {
		expect(range).toEqual({ min: -1.5, max: 1.2 });
		expect(clampOffset(5, range)).toBe(1.2);
		expect(clampOffset(-5, range)).toBe(-1.5);
		expect(clampOffset(0.1 + 0.2, range)).toBe(0.3);
		expect(Object.is(clampOffset(-0.0001, range), 0)).toBe(true);
	});

	it('steps 10 ms on the arrows and 100 ms on Page Up/Down; Home and End go to the ends', () => {
		expect(STEP).toBe(0.01);
		expect(BIG_STEP).toBe(0.1);
		expect(keyOffset('ArrowRight', 0, range)).toBe(0.01);
		expect(keyOffset('ArrowUp', 0.01, range)).toBe(0.02);
		expect(keyOffset('ArrowLeft', 0, range)).toBe(-0.01);
		expect(keyOffset('ArrowDown', 0, range)).toBe(-0.01);
		expect(keyOffset('PageUp', 0, range)).toBe(0.1);
		expect(keyOffset('PageDown', 0, range)).toBe(-0.1);
		expect(keyOffset('Home', 0, range)).toBe(-1.5);
		expect(keyOffset('End', 0, range)).toBe(1.2);
		expect(keyOffset('ArrowRight', 1.2, range)).toBe(1.2);
		expect(keyOffset('a', 0, range)).toBeNull();
	});

	it('ten small steps make exactly 0.1 s (no float dust)', () => {
		let o = 0;
		for (let i = 0; i < 10; i++) o = keyOffset('ArrowRight', o, range) as number;
		expect(o).toBe(0.1);
	});

	it('turns a drag in pixels into seconds on the shown time line', () => {
		const axis = { from: 0, to: 2 };
		expect(dragOffset(0, 50, 100, axis, range)).toBe(1);
		expect(dragOffset(0.5, -25, 100, axis, range)).toBe(0);
		expect(dragOffset(0, 1000, 100, axis, range)).toBe(1.2);
		expect(dragOffset(0.3, 10, 0, axis, range)).toBe(0.3);
		expect(timeToX(1, 100, axis)).toBe(50);
	});

	it('keeps the take on the fixed time line at either end of the slider (model 2 s, take 2 s)', () => {
		const axis = axisFor(2, 2, 0);
		const r = visibleRange(2, 2, axis);
		// Home or a drag to the left end: the take's last quarter-line is still drawn, not [-2, 0] off the canvas.
		const quarter = (axis.to - axis.from) / 4;
		expect(r.min).toBeGreaterThan(-2);
		expect(r.min + 2 - axis.from).toBeCloseTo(quarter, 2);
		// End: the take's first quarter-line is still drawn.
		expect(axis.to - r.max).toBeCloseTo(quarter, 2);
		expect(keyOffset('Home', 0, r)).toBe(r.min);
		expect(dragOffset(0, -10000, 300, axis, r)).toBe(r.min);
		expect(dragOffset(0, 10000, 300, axis, r)).toBe(r.max);
	});

	it('the visible range holds the unmoved take and the suggested offset, within the full range', () => {
		for (const [m, k, s] of [
			[1, 1, 0.25],
			[1, 3, -1.2],
			[3, 0.4, 2.5],
			[0.5, 0.5, 0]
		]) {
			const axis = axisFor(m, k, s);
			const r = visibleRange(m, k, axis);
			const full = offsetRange(m, k);
			expect(r.min).toBeLessThanOrEqual(0);
			expect(r.max).toBeGreaterThanOrEqual(0);
			expect(r.min).toBeLessThanOrEqual(s + 0.001);
			expect(r.max).toBeGreaterThanOrEqual(s - 0.001);
			expect(r.min).toBeGreaterThanOrEqual(full.min);
			expect(r.max).toBeLessThanOrEqual(full.max);
		}
	});

	it('shows both clips, unmoved and at the suggested offset, with a little room', () => {
		const a = axisFor(1, 1.5, -0.4);
		expect(a.from).toBeLessThan(-0.4);
		expect(a.to).toBeGreaterThan(1.5);
		const b = axisFor(1, 0.5, 0.8);
		expect(b.from).toBeLessThan(0);
		expect(b.to).toBeGreaterThan(1.3);
	});
});

describe('Align: the shift that follows the DTW path', () => {
	it('is the median of model time − take time over the voiced pairs', () => {
		const model = contour(0.2, [0, 1, 2, 3]);
		const take = contour(0.5, [0, 1, 2, 3]);
		expect(
			pathOffset(model, take, [
				[0, 0],
				[1, 1],
				[2, 2],
				[3, 3]
			])
		).toBe(-0.3);
	});

	it('leaves out pairs that are unvoiced on either side', () => {
		const model = contour(0, [0, null, 2]);
		const take = contour(0, [0, 1, 2]);
		expect(
			pathOffset(model, take, [
				[0, 0],
				[1, 0],
				[2, 2]
			])
		).toBe(0);
	});

	it('falls back to the voices’ starts when nothing pairs', () => {
		expect(pathOffset(contour(0.4, [null]), contour(0.1, [null]), [[0, 0]])).toBe(0.3);
	});

	it('finds a take that starts 0.25 s later than the model (through compareContours)', () => {
		const shape = Array.from({ length: 40 }, (_, i) => (i < 20 ? i / 4 : 5 - (i - 20) / 4));
		const model = contour(0.1, shape);
		const take = contour(0.35, shape);
		expect(compareContours(model, take).offset).toBeCloseTo(-0.25, 3);
	});
});

describe('the announcement', () => {
	it('says later, earlier or even, in hundredths', () => {
		expect(describeOffset(0.123)).toEqual({ direction: 'later', seconds: 0.12 });
		expect(describeOffset(-0.5)).toEqual({ direction: 'earlier', seconds: 0.5 });
		expect(describeOffset(0.004)).toEqual({ direction: 'even', seconds: 0 });
		expect(describeOffset(0)).toEqual({ direction: 'even', seconds: 0 });
	});
});

describe('playing lined up', () => {
	it('plays one clip whole, as long as it is drawn', () => {
		expect(playPlan('model', 0.3, 1, 2)).toEqual({
			parts: [{ track: 'model', delay: 0, from: 0, length: 1 }],
			axisStart: 0,
			seconds: 1
		});
		expect(playPlan('take', 0.3, 1, 2)).toEqual({
			parts: [{ track: 'take', delay: 0, from: 0, length: 2 }],
			axisStart: 0.3,
			seconds: 2
		});
	});

	it('plays both from the model’s start, the take delayed by a later offset', () => {
		expect(playPlan('both', 0.25, 1, 1)).toEqual({
			parts: [
				{ track: 'model', delay: 0, from: 0, length: 1 },
				{ track: 'take', delay: 0.25, from: 0, length: 1 }
			],
			axisStart: 0,
			seconds: 1.25
		});
	});

	it('starts a take moved earlier part-way in, and leaves it out when it ends before the model starts', () => {
		expect(playPlan('both', -0.4, 1, 1).parts[1]).toEqual({ track: 'take', delay: 0, from: 0.4, length: 0.6 });
		expect(playPlan('both', -1.5, 1, 1).parts).toEqual([{ track: 'model', delay: 0, from: 0, length: 1 }]);
	});

	it('stops a clip cut by the analysis (over 20 s) where its drawing ends', () => {
		// The waves are cut at MAX_TAKE_SECONDS: the drawn length is what plays, not the whole recording.
		expect(playPlan('model', 0, 20, 3).parts[0].length).toBe(20);
		expect(playPlan('both', 2, 20, 20).parts[1]).toEqual({ track: 'take', delay: 2, from: 0, length: 20 });
	});
});

describe('the waves’ layout and what plays (#492, the owner’s view)', () => {
	it('stacks one row each by default, puts both on one row with Overlay, and shows the take alone without a model', () => {
		expect(waveLayout(true, false)).toBe('stacked');
		expect(waveLayout(true, true)).toBe('overlay');
		expect(waveLayout(false, false)).toBe('single');
		expect(waveLayout(false, true)).toBe('single');
	});

	it('offers the model, the take and both together; only the take without a model clip', () => {
		expect(playbacks(true)).toEqual(['model', 'take', 'both']);
		expect(playbacks(false)).toEqual(['take']);
	});
});
