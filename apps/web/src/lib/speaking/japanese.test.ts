import { describe, expect, it } from 'vitest';
import { toContour } from './contour';
import { accentKind, countMorae, judgeAccent, patternPitches } from './japanese';
import { trackPitch } from './yin';
import { concat, hz, silence, tone } from '#lib/testing/speechSignals.ts';

const RATE = 16000;
const MORA = 0.15;
const GLIDE = 0.03;

/** A take whose pitch steps between L (0 st) and H (+5 st) per mora, gliding over 30 ms at each change. */
function say(levels: string, base = 200): ReturnType<typeof toContour> {
	const st = [...levels].map((c) => (c === 'H' ? 5 : 0));
	const seconds = st.length * MORA;
	const f0 = (t: number) => {
		const k = Math.min(st.length - 1, Math.floor(t / MORA));
		const into = t - k * MORA;
		if (k > 0 && into < GLIDE) return hz(base, st[k - 1] + ((st[k] - st[k - 1]) * into) / GLIDE);
		return hz(base, st[k]);
	};
	return toContour(
		trackPitch(concat(silence(RATE, 0.1), tone({ sampleRate: RATE, seconds, f0 }), silence(RATE, 0.1)), RATE)
	);
}

describe('countMorae', () => {
	it('counts kana, not the small ones that join a mora', () => {
		expect(countMorae('きょう')).toBe(2);
		expect(countMorae('がっこう')).toBe(4);
		expect(countMorae('コーヒー')).toBe(4);
		expect(countMorae('しんぶん')).toBe(4);
		expect(countMorae('ファイル')).toBe(3);
	});
});

describe('patternPitches', () => {
	it('gives high and low per mora and for a following particle', () => {
		expect(patternPitches({ morae: 4, downstep: 0 })).toEqual({ morae: ['L', 'H', 'H', 'H'], particle: 'H' });
		expect(patternPitches({ morae: 4, downstep: 1 })).toEqual({ morae: ['H', 'L', 'L', 'L'], particle: 'L' });
		expect(patternPitches({ morae: 4, downstep: 2 })).toEqual({ morae: ['L', 'H', 'L', 'L'], particle: 'L' });
		expect(patternPitches({ morae: 3, downstep: 3 })).toEqual({ morae: ['L', 'H', 'H'], particle: 'L' });
		expect(patternPitches({ morae: 1, downstep: 0 })).toEqual({ morae: ['L'], particle: 'H' });
	});

	it('names the four kinds', () => {
		expect(accentKind({ morae: 3, downstep: 0 })).toBe('heiban');
		expect(accentKind({ morae: 3, downstep: 1 })).toBe('atamadaka');
		expect(accentKind({ morae: 3, downstep: 2 })).toBe('nakadaka');
		expect(accentKind({ morae: 3, downstep: 3 })).toBe('odaka');
	});
});

describe('judgeAccent (stage 2)', () => {
	it('finds the downstep after the 1st mora (atamadaka)', () => {
		const f = judgeAccent(say('HLL'), { morae: 3, downstep: 1 });
		expect(f.heard).toBe(1);
		expect(f.match).toBe(true);
		expect(f.sure).toBe(true);
		expect(f.fall!.size).toBeGreaterThan(3.5);
	});

	it('finds it after the 2nd mora (nakadaka), and after the 3rd of four', () => {
		expect(judgeAccent(say('LHL'), { morae: 3, downstep: 2 }).heard).toBe(2);
		expect(judgeAccent(say('LHHL'), { morae: 4, downstep: 3 }).heard).toBe(3);
	});

	it('hears no downstep in a flat (heiban) take', () => {
		const f = judgeAccent(say('LHH'), { morae: 3, downstep: 0 });
		expect(f.heard).toBe(0);
		expect(f.fall).toBeNull();
		expect(f.match).toBe(true);
	});

	it('says when the downstep was left out', () => {
		const f = judgeAccent(say('LHH'), { morae: 3, downstep: 2 });
		expect(f.heard).toBe(0);
		expect(f.match).toBe(false);
	});

	it('cannot tell odaka from heiban without a particle, and says it is unsure', () => {
		const f = judgeAccent(say('LHH'), { morae: 3, downstep: 3 });
		expect(f.match).toBeNull();
		expect(f.sure).toBe(false);
	});

	it('is unsure without a voice', () => {
		const f = judgeAccent(toContour([]), { morae: 3, downstep: 1 });
		expect(f).toMatchObject({ heard: null, match: null, sure: false, fall: null });
	});
});
