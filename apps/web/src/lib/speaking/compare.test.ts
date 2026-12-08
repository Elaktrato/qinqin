import { describe, expect, it } from 'vitest';
import { compareContours } from './compare';
import { toContour } from './contour';
import { trackPitch } from './yin';
import { concat, hz, silence, tone, type PitchPath } from '#lib/testing/speechSignals.ts';

const RATE = 16000;

function take(f0: PitchPath, seconds: number, lead = 0.1): ReturnType<typeof toContour> {
	const x = concat(silence(RATE, lead), tone({ sampleRate: RATE, seconds, f0 }), silence(RATE, 0.1));
	return toContour(trackPitch(x, RATE));
}

/** A rise then a fall (two syllables, 2nd then 4th tone), over `seconds`. */
const riseFall = (base: number, seconds: number) => (t: number) =>
	t < seconds / 2 ? hz(base, -3 + (8 * t) / (seconds / 2)) : hz(base, 5 - (10 * (t - seconds / 2)) / (seconds / 2));

describe('compareContours (stage 1)', () => {
	it('lines up a slower take of the same shape: close and fully covered', () => {
		const model = take(riseFall(220, 0.5), 0.5);
		const learner = take(riseFall(220, 0.75), 0.75, 0.3);
		const c = compareContours(model, learner);
		expect(c.sure).toBe(true);
		expect(c.distance!).toBeLessThan(0.6);
		expect(c.coverage).toBeGreaterThan(0.9);
		expect(c.durations.learner / c.durations.model).toBeCloseTo(1.5, 1);
	});

	it('compares shapes, not voices: an octave lower is still close', () => {
		const c = compareContours(take(riseFall(240, 0.5), 0.5), take(riseFall(120, 0.5), 0.5));
		expect(c.distance!).toBeLessThan(0.6);
	});

	it('finds a flat take far from a rise and fall', () => {
		const c = compareContours(take(riseFall(220, 0.5), 0.5), take(220, 0.5));
		expect(c.distance!).toBeGreaterThan(2);
	});

	it('puts the learner on the model\'s time line, one point per model point', () => {
		const model = take(riseFall(220, 0.5), 0.5);
		const c = compareContours(model, take(riseFall(200, 0.6), 0.6, 0.4));
		expect(c.model.length).toBe(model.points.length);
		expect(c.learner.length).toBe(model.points.length);
		expect(c.model[0].time).toBe(0);
		for (let k = 0; k < c.model.length; k++) expect(c.learner[k].time).toBe(c.model[k].time);
	});

	it('is not sure without a voice in the take, and says nothing about the distance', () => {
		const c = compareContours(take(riseFall(220, 0.5), 0.5), toContour([]));
		expect(c.sure).toBe(false);
		expect(c.distance).toBeNull();
		expect(c.coverage).toBe(0);
		expect(c.learner.every((p) => p.st === null)).toBe(true);
	});
});
