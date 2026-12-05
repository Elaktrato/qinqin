import { describe, expect, it } from 'vitest';
import { ANALYSIS_RATE, resample, toMono } from './resample';
import { tone } from '#lib/testing/speechSignals.ts';

function rms(x: Float32Array): number {
	let s = 0;
	for (const v of x) s += v * v;
	return Math.sqrt(s / Math.max(1, x.length));
}

function zeroCrossings(x: Float32Array): number {
	let n = 0;
	for (let i = 1; i < x.length; i++) if ((x[i - 1] < 0) !== (x[i] < 0)) n++;
	return n;
}

describe('toMono', () => {
	it('averages the channels', () => {
		const m = toMono([new Float32Array([1, 0, -1]), new Float32Array([0, 0, 1])]);
		expect([...m]).toEqual([0.5, 0, 0]);
	});

	it('returns a single channel as it is and nothing as empty', () => {
		const a = new Float32Array([0.1, 0.2]);
		expect(toMono([a])).toBe(a);
		expect(toMono([]).length).toBe(0);
	});
});

describe('resample', () => {
	it('analyses at 16 kHz', () => {
		expect(ANALYSIS_RATE).toBe(16000);
	});

	it('keeps the length in seconds and the frequency of a tone', () => {
		const x = tone({ sampleRate: 48000, seconds: 1, f0: 440, harmonics: [1] });
		const y = resample(x, 48000, 16000);
		expect(y.length).toBe(16000);
		// 440 Hz crosses zero 880 times a second.
		expect(Math.abs(zeroCrossings(y) - 880)).toBeLessThanOrEqual(2);
		expect(rms(y)).toBeGreaterThan(rms(x) * 0.95);
	});

	it('filters out what would fold over (a 12 kHz tone does not alias into 4 kHz)', () => {
		const x = tone({ sampleRate: 48000, seconds: 0.5, f0: 12000, harmonics: [1] });
		const y = resample(x, 48000, 16000);
		expect(rms(y)).toBeLessThan(rms(x) * 0.05);
	});

	it('upsamples by interpolation and returns the same rate untouched', () => {
		const x = tone({ sampleRate: 8000, seconds: 0.25, f0: 200, harmonics: [1] });
		expect(resample(x, 8000, 8000)).toBe(x);
		const y = resample(x, 8000, 16000);
		expect(y.length).toBe(4000);
		expect(Math.abs(zeroCrossings(y) - 100)).toBeLessThanOrEqual(2);
	});
});
