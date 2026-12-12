import { describe, expect, it } from 'vitest';
import { BAR_GAP, BAR_WIDTH, barLayout, bars, columns, waveform, WAVEFORM_RATE } from './waveform';

describe('waveform (#492)', () => {
	it('keeps the lowest and highest sample of every 5 ms bucket, and the peak', () => {
		const rate = 1000; // 5 samples a bucket
		const x = new Float32Array([0, 0.5, -0.2, 0.1, 0, 0, 0, -0.8, 0.3, 0, 0.1]);
		const w = waveform(x, rate);
		expect(w.rate).toBe(WAVEFORM_RATE);
		expect(w.seconds).toBeCloseTo(0.011, 6);
		expect(w.min.length).toBe(3);
		expect([...w.min].map((v) => Math.round(v * 10) / 10)).toEqual([-0.2, -0.8, 0.1]);
		expect([...w.max].map((v) => Math.round(v * 10) / 10)).toEqual([0.5, 0.3, 0.1]);
		expect(w.peak).toBeCloseTo(0.8, 6);
	});

	it('reduces a long take to a small envelope (20 s at 48 kHz: 4000 buckets)', () => {
		const w = waveform(new Float32Array(48000 * 20), 48000);
		expect(w.min.length).toBe(4000);
		expect(w.peak).toBe(0);
	});

	it('takes an empty take and a bad sample rate', () => {
		expect(waveform(new Float32Array(0), 16000).min.length).toBe(0);
		const w = waveform(new Float32Array(10), 0);
		expect(w.min.length).toBe(0);
		expect(w.seconds).toBe(0);
	});
});

describe('columns', () => {
	// 1 s of buckets: silence, then a loud half second.
	const loud = new Float32Array(16000).map((_, i) => (i >= 8000 ? (i % 2 ? 0.9 : -0.6) : 0));
	const w = waveform(loud, 16000);

	it('draws the envelope into as many columns as there are pixels', () => {
		const c = columns(w, 0, 1, 4);
		expect(c.min.length).toBe(4);
		expect([...c.max].map((v) => Math.round(v * 10) / 10)).toEqual([0, 0, 0.9, 0.9]);
		expect([...c.min].map((v) => Math.round(v * 10) / 10)).toEqual([0, 0, -0.6, -0.6]);
	});

	it('is silent before the start and after the end (a slid take)', () => {
		const c = columns(w, -1, 2, 3);
		expect([...c.max].map((v) => Math.round(v * 10) / 10)).toEqual([0, 0.9, 0]);
	});

	it('zoomed in past a bucket, takes the bucket under the column’s middle', () => {
		const c = columns(w, 0.75, 0.751, 4);
		expect([...c.max].every((v) => Math.abs(v - 0.9) < 1e-6)).toBe(true);
	});

	it('gives nothing for no pixels or an empty span', () => {
		expect(columns(w, 0, 1, 0).min.length).toBe(0);
		expect([...columns(w, 1, 1, 3).max]).toEqual([0, 0, 0]);
	});
});

describe('voice-message bars (#492)', () => {
	// 1 s at 1 kHz: a quiet half (±0.2), then a loud one whose peak is below the line (−0.8 / +0.4).
	const x = new Float32Array(1000).map((_, i) => (i < 500 ? (i % 2 ? 0.2 : -0.2) : i % 2 ? 0.4 : -0.8));
	const w = waveform(x, 1000);
	const round = (b: Float32Array) => [...b].map((v) => Math.round(v * 100) / 100);

	it('takes the loudest sample under each bar, either side of the line, over the clip’s peak', () => {
		expect(round(bars(w, 0.25))).toEqual([0.25, 0.25, 1, 1]);
	});

	it('normalises each voice to its own peak: a quiet take is drawn as tall as a loud one', () => {
		const quiet = waveform(
			x.map((v) => v / 10),
			1000
		);
		expect(round(bars(quiet, 0.25))).toEqual([0.25, 0.25, 1, 1]);
	});

	it('covers the clip to its end: a last bar that runs past it takes what is left', () => {
		const b = bars(w, 0.3);
		expect(b.length).toBe(4);
		expect(b[3]).toBeCloseTo(1, 6);
		expect(bars(w, 0.5).length).toBe(2);
	});

	it('is flat for silence and empty for no clip or no step', () => {
		expect([...bars(waveform(new Float32Array(1000), 1000), 0.25)]).toEqual([0, 0, 0, 0]);
		expect(bars(waveform(new Float32Array(0), 1000), 0.25).length).toBe(0);
		expect(bars(w, 0).length).toBe(0);
	});

	it('lays out as many 3 px bars with 2 px gaps as fit the track', () => {
		expect(BAR_WIDTH + BAR_GAP).toBe(5);
		expect(barLayout(300, 1.5)).toEqual({ count: 60, step: 0.025 });
		expect(barLayout(302, 1).count).toBe(60);
		expect(barLayout(303, 1).count).toBe(61);
		expect(barLayout(0, 1)).toEqual({ count: 1, step: 1 });
		expect(barLayout(300, 0).step).toBe(0);
	});
});
