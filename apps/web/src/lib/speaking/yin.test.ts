import { describe, expect, it } from 'vitest';
import { trackPitch } from './yin';
import { chirp, concat, hz, noise, silence, tone } from '#lib/testing/speechSignals.ts';

const RATE = 16000;

function median(xs: number[]): number {
	const s = [...xs].sort((a, b) => a - b);
	return s[Math.floor(s.length / 2)];
}

/** The frames whose window lies wholly inside [from, to] seconds. */
function inside<T extends { time: number }>(frames: T[], from: number, to: number): T[] {
	return frames.filter((f) => f.time - 0.03 >= from && f.time + 0.03 <= to);
}

describe('trackPitch (YIN)', () => {
	it('frames every 10 ms, centred on their window', () => {
		const frames = trackPitch(tone({ sampleRate: RATE, seconds: 0.5, f0: 200 }), RATE);
		expect(frames.length).toBeGreaterThanOrEqual(45);
		expect(frames.length).toBeLessThanOrEqual(50);
		for (let i = 1; i < frames.length; i++) expect(frames[i].time - frames[i - 1].time).toBeCloseTo(0.01, 6);
		expect(frames[0].time).toBeCloseTo(0.0125, 4);
	});

	for (const f0 of [70, 110, 220, 330, 480]) {
		it(`finds ${f0} Hz in a voice-like harmonic tone`, () => {
			const frames = inside(trackPitch(tone({ sampleRate: RATE, seconds: 0.6, f0 }), RATE), 0, 0.6);
			const found = frames.map((f) => f.hz ?? 0);
			expect(Math.abs(median(found) - f0) / f0).toBeLessThan(0.01);
			for (const f of frames) expect(f.aperiodicity).toBeLessThan(0.15);
		});
	}

	it('does not jump an octave when the 2nd harmonic is stronger than the fundamental', () => {
		const frames = inside(
			trackPitch(tone({ sampleRate: RATE, seconds: 0.5, f0: 150, harmonics: [0.4, 1, 0.6, 0.3] }), RATE),
			0,
			0.5
		);
		for (const f of frames) expect(Math.abs((f.hz ?? 0) - 150)).toBeLessThan(3);
	});

	it('follows a chirp frame by frame', () => {
		const frames = inside(trackPitch(chirp(RATE, 1, 120, 360), RATE), 0, 1);
		for (const f of frames) {
			const expected = 120 + 240 * f.time;
			expect(Math.abs((f.hz ?? 0) - expected) / expected).toBeLessThan(0.03);
		}
	});

	it('follows a falling glide over an octave (a 4th tone)', () => {
		const frames = inside(
			trackPitch(tone({ sampleRate: RATE, seconds: 0.4, f0: (t) => hz(300, (-12 * t) / 0.4) }), RATE),
			0,
			0.4
		);
		const first = frames[0].hz ?? 0;
		const last = frames[frames.length - 1].hz ?? 0;
		expect(first).toBeGreaterThan(last * 1.6);
	});

	it('marks white noise as aperiodic', () => {
		const frames = trackPitch(noise(RATE, 0.5, 0.3, 7), RATE);
		const aperiodic = frames.filter((f) => f.aperiodicity > 0.3).length;
		expect(aperiodic / frames.length).toBeGreaterThan(0.9);
	});

	it('gives silence no pitch and no energy', () => {
		const frames = trackPitch(silence(RATE, 0.3), RATE);
		expect(frames.length).toBeGreaterThan(0);
		for (const f of frames) {
			expect(f.hz).toBeNull();
			expect(f.energy).toBe(0);
			expect(f.aperiodicity).toBe(1);
		}
	});

	it('finds a tone between silences, with the energy of each part', () => {
		const x = concat(silence(RATE, 0.2), tone({ sampleRate: RATE, seconds: 0.3, f0: 180 }), silence(RATE, 0.2));
		const frames = trackPitch(x, RATE);
		const mid = inside(frames, 0.2, 0.5);
		expect(median(mid.map((f) => f.hz ?? 0))).toBeCloseTo(180, -0.5);
		for (const f of inside(frames, 0, 0.2)) expect(f.energy).toBe(0);
		for (const f of mid) expect(f.energy).toBeGreaterThan(0.05);
	});

	it('returns no frames for a signal shorter than one window, and honours a narrower range', () => {
		expect(trackPitch(new Float32Array(100), RATE)).toEqual([]);
		// 480 Hz is outside 60–300 Hz: whatever is found is not 480 Hz.
		const frames = inside(
			trackPitch(tone({ sampleRate: RATE, seconds: 0.4, f0: 480 }), RATE, { maxHz: 300 }),
			0,
			0.4
		);
		for (const f of frames) expect(Math.abs((f.hz ?? 0) - 480)).toBeGreaterThan(20);
	});
});
