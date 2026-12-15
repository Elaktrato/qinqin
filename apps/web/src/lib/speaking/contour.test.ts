import { describe, expect, it } from 'vitest';
import { semitones, toContour, voicing } from './contour';
import { trackPitch, type PitchFrame } from './yin';
import { concat, hz, mix, noise, silence, tone } from '#lib/testing/speechSignals.ts';

const RATE = 16000;

function frames(spec: Array<[number | null, number?]>): PitchFrame[] {
	return spec.map(([f, ap], i) => ({
		time: i * 0.01,
		hz: f,
		aperiodicity: ap ?? (f === null ? 1 : 0.05),
		energy: f === null ? 0 : 0.2
	}));
}

describe('semitones', () => {
	it('is 12 per octave relative to the reference', () => {
		expect(semitones(440, 220)).toBeCloseTo(12, 6);
		expect(semitones(200, 200)).toBe(0);
		expect(semitones(hz(150, -5), 150)).toBeCloseTo(-5, 6);
	});
});

describe('voicing', () => {
	it('keeps periodic frames and drops aperiodic and silent ones', () => {
		const v = voicing(frames([[null], [200], [200], [200], [200, 0.6], [200], [200], [200], [null]]));
		expect(v).toEqual([false, true, true, true, false, true, true, true, false]);
	});

	it('drops voiced islands shorter than three frames', () => {
		const v = voicing(frames([[null], [200], [200], [null], [null], [210], [210], [210], [null]]));
		expect(v).toEqual([false, false, false, false, false, true, true, true, false]);
	});

	it('drops frames far quieter than the loudest (background hum)', () => {
		const f = frames([[200], [200], [200], [200], [200], [200]]);
		for (const x of f.slice(3)) x.energy = 0.2 * 10 ** (-45 / 20);
		expect(voicing(f)).toEqual([true, true, true, false, false, false]);
	});
});

describe('toContour', () => {
	it('repairs single octave jumps', () => {
		const c = toContour(frames([[200], [201], [202], [404], [203], [204], [205]]));
		const st = c.points.map((p) => p.st ?? NaN);
		for (const s of st) expect(Math.abs(s)).toBeLessThan(0.5);
		expect(c.medianHz).toBeGreaterThan(199);
		expect(c.medianHz).toBeLessThan(206);
	});

	it("measures semitones from the speaker's median and trims the silence around the voice", () => {
		const x = concat(
			silence(RATE, 0.2),
			tone({ sampleRate: RATE, seconds: 0.3, f0: 200 }),
			tone({ sampleRate: RATE, seconds: 0.3, f0: 200 }),
			tone({ sampleRate: RATE, seconds: 0.3, f0: hz(200, 4) }),
			silence(RATE, 0.3)
		);
		const c = toContour(trackPitch(x, RATE));
		expect(c.medianHz).toBeCloseTo(200, -0.5);
		expect(c.start).toBeGreaterThan(0.17);
		expect(c.start).toBeLessThan(0.25);
		expect(c.end).toBeGreaterThan(1.05);
		expect(c.end).toBeLessThan(1.15);
		const at = (t: number) => c.points.reduce((a, b) => (Math.abs(b.time - t) < Math.abs(a.time - t) ? b : a));
		expect(at(0.45).st).toBeCloseTo(0, 0);
		expect(at(0.95).st).toBeCloseTo(4, 0);
		expect(c.points[0].time).toBeCloseTo(c.start, 6);
		expect(c.points[c.points.length - 1].time).toBeCloseTo(c.end, 6);
	});

	it('leaves a noise burst unvoiced', () => {
		const x = concat(
			noise(RATE, 0.3, 0.3, 3),
			tone({ sampleRate: RATE, seconds: 0.4, f0: 160 }),
			silence(RATE, 0.1)
		);
		const c = toContour(trackPitch(x, RATE));
		expect(c.start).toBeGreaterThan(0.26);
		for (const p of c.points.filter((p) => p.time > 0.35 && p.time < 0.65)) expect(p.st).not.toBeNull();
	});

	it('gives each point its level in dB below the loudest frame', () => {
		const loud = tone({ sampleRate: RATE, seconds: 0.3, f0: 200, amplitude: 0.5 });
		const quiet = tone({ sampleRate: RATE, seconds: 0.3, f0: 200, amplitude: 0.05 });
		const c = toContour(trackPitch(concat(loud, quiet), RATE));
		const max = Math.max(...c.points.map((p) => p.level));
		expect(max).toBeCloseTo(0, 6);
		const late = c.points.filter((p) => p.time > 0.4 && p.time < 0.55);
		for (const p of late) expect(p.level).toBeCloseTo(-20, 0);
	});

	it('has no contour for silence or pure noise', () => {
		for (const x of [silence(RATE, 0.5), noise(RATE, 0.5, 0.3, 9)]) {
			const c = toContour(trackPitch(x, RATE));
			expect(c.medianHz).toBeNull();
			expect(c.points).toEqual([]);
		}
	});

	it('still finds a voice under light noise', () => {
		const x = mix(tone({ sampleRate: RATE, seconds: 0.5, f0: 220 }), noise(RATE, 0.5, 0.02, 4));
		const c = toContour(trackPitch(x, RATE));
		expect(c.medianHz).toBeCloseTo(220, -1);
		expect(c.points.filter((p) => p.st !== null).length).toBeGreaterThan(35);
	});
});
