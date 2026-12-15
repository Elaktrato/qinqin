// How strict (#136 part 2, SettingsSound board): the named levels, the thresholds each sets for #213's on-device
// feedback, and the per-person setting of this device. The level only decides how clear a mistake must be before it
// is named; a "sounds right" verdict keeps #213's tuned certainty at every level.

import { describe, expect, it } from 'vitest';
import { toContour } from './contour';
import { judgeAccent, TUNED_ACCENT } from './japanese';
import { classifyTone, expectedTones, judgeTones, TUNED_TONE_MARGIN } from './mandarin';
import {
	DEFAULT_STRICTNESS,
	STRICTNESS_LEVELS,
	readStrictness,
	strictThresholds,
	strictnessKey,
	writeStrictness,
	type Strictness
} from './strictness';
import { trackPitch } from './yin';
import { concat, hz, silence, tone } from '#lib/testing/speechSignals.ts';

const RATE = 16000;
const BASE = 200;

function memoryStorage(): Storage {
	const m = new Map<string, string>();
	return {
		get length() {
			return m.size;
		},
		clear: () => m.clear(),
		getItem: (k) => m.get(k) ?? null,
		key: (i) => [...m.keys()][i] ?? null,
		removeItem: (k) => void m.delete(k),
		setItem: (k, v) => void m.set(k, String(v))
	};
}

describe('the levels and their thresholds', () => {
	it('offers three named levels, Normal by default', () => {
		expect(STRICTNESS_LEVELS).toEqual(['easy', 'normal', 'strict']);
		expect(DEFAULT_STRICTNESS).toBe('normal');
	});

	it('maps each level to how clear a mistake must be before it is named', () => {
		expect(strictThresholds('strict')).toEqual({ toneWrongMargin: 0.5, accentWrongFall: 3, accentWrongFlat: 2 });
		expect(strictThresholds('normal')).toEqual({ toneWrongMargin: 1, accentWrongFall: 3.5, accentWrongFlat: 1.5 });
		expect(strictThresholds('easy')).toEqual({ toneWrongMargin: 1.5, accentWrongFall: 4, accentWrongFlat: 1 });
	});

	it("Strict is exactly #213's tuned values: no level is less sure than what was checked", () => {
		expect(strictThresholds('strict').toneWrongMargin).toBe(TUNED_TONE_MARGIN);
		expect(strictThresholds('strict').accentWrongFall).toBe(TUNED_ACCENT.downstep);
		expect(strictThresholds('strict').accentWrongFlat).toBe(TUNED_ACCENT.noFall);
		for (const level of STRICTNESS_LEVELS) {
			const t = strictThresholds(level);
			expect(t.toneWrongMargin).toBeGreaterThanOrEqual(TUNED_TONE_MARGIN);
			expect(t.accentWrongFall).toBeGreaterThanOrEqual(TUNED_ACCENT.downstep);
			expect(t.accentWrongFlat).toBeLessThanOrEqual(TUNED_ACCENT.noFall);
		}
	});

	it('gets more cautious from Strict to Easy', () => {
		const [easy, normal, strict] = STRICTNESS_LEVELS.map(strictThresholds);
		expect(easy.toneWrongMargin).toBeGreaterThan(normal.toneWrongMargin);
		expect(normal.toneWrongMargin).toBeGreaterThan(strict.toneWrongMargin);
		expect(easy.accentWrongFall).toBeGreaterThan(normal.accentWrongFall);
		expect(easy.accentWrongFlat).toBeLessThan(normal.accentWrongFlat);
	});
});

describe('the setting on this device', () => {
	it('is Normal until the person picks a level, per person', () => {
		const s = memoryStorage();
		expect(readStrictness(s, 7)).toBe('normal');
		writeStrictness(s, 7, 'easy');
		expect(s.getItem(strictnessKey(7))).toBe('easy');
		expect(readStrictness(s, 7)).toBe('easy');
		expect(readStrictness(s, 8)).toBe('normal');
	});

	it('reads anything unknown, no storage or no person as Normal', () => {
		const s = memoryStorage();
		s.setItem(strictnessKey(7), 'harsh');
		expect(readStrictness(s, 7)).toBe('normal');
		expect(readStrictness(null, 7)).toBe('normal');
		expect(readStrictness(s, null)).toBe('normal');
		const broken = {
			getItem: () => {
				throw new Error('blocked');
			}
		} as unknown as Storage;
		expect(readStrictness(broken, 7)).toBe('normal');
	});
});

// --- what the levels change in the feedback ---

function path(points: number[], seconds: number): (t: number) => number {
	return (t) => {
		const x = Math.min(1, Math.max(0, t / seconds)) * (points.length - 1);
		const k = Math.min(points.length - 2, Math.floor(x));
		return hz(BASE, points[k] + (points[k + 1] - points[k]) * (x - k));
	};
}

/** One syllable rising by `rise` semitones, with silence around. */
function rising(rise: number) {
	const seconds = 0.3;
	const x = tone({ sampleRate: RATE, seconds, f0: path([0, rise], seconds), amplitude: 0.5 });
	return toContour(trackPitch(concat(silence(RATE, 0.1), x, silence(RATE, 0.1)), RATE));
}

const verdicts = (rise: number, expected: string) =>
	Object.fromEntries(
		STRICTNESS_LEVELS.map((level) => [
			level,
			judgeTones(rising(rise), expectedTones(expected), strictThresholds(level)).syllables[0].match
		])
	) as Record<Strictness, boolean | null>;

/** The rises (semitones, as said) whose measured margin is about 0.78 (Strict only) and 1.2 (Strict and Normal). */
const BORDER = { strictOnly: 4, notEasy: 4.6 };

describe('tones at each level', () => {
	it('names a clear wrong tone at every level', () => {
		// A 1st tone said with a big rise: clearly a 2nd.
		expect(verdicts(9, 'mā')).toEqual({ easy: false, normal: false, strict: false });
	});

	it("names a wrong tone that only just clears #213's threshold on Strict alone", () => {
		expect(verdicts(BORDER.strictOnly, 'mā')).toEqual({ easy: null, normal: null, strict: false });
	});

	it('names a fairly clear wrong tone on Strict and Normal, not on Easy', () => {
		expect(verdicts(BORDER.notEasy, 'mā')).toEqual({ easy: null, normal: false, strict: false });
	});

	it('calls a right tone right at every level (the same certainty everywhere)', () => {
		for (const rise of [BORDER.strictOnly, BORDER.notEasy, 9]) {
			expect(verdicts(rise, 'má')).toEqual({ easy: true, normal: true, strict: true });
		}
	});

	it('an unnamed mistake leaves the take unsure', () => {
		const f = judgeTones(rising(BORDER.strictOnly), expectedTones('mā'), strictThresholds('normal'));
		expect(f.syllables[0].sure).toBe(false);
		expect(f.sure).toBe(false);
	});

	it('without thresholds judges as Strict (#213)', () => {
		expect(judgeTones(rising(BORDER.strictOnly), expectedTones('mā')).syllables[0].match).toBe(false);
	});

	it('exposes how clearly a shape cleared its threshold', () => {
		expect(classifyTone([0, 0, 0, 0, 0, 0, 0, 0, 0, 0]).margin).toBe(2);
	});
});

const MORA = 0.15;
const GLIDE = 0.03;

/** A take whose pitch steps between L (0 st) and H (`high` st) per mora. */
function sayAccent(levels: string, high: number) {
	const st = [...levels].map((c) => (c === 'H' ? high : 0));
	const seconds = st.length * MORA;
	const f0 = (t: number) => {
		const k = Math.min(st.length - 1, Math.floor(t / MORA));
		const into = t - k * MORA;
		if (k > 0 && into < GLIDE) return hz(BASE, st[k - 1] + ((st[k] - st[k - 1]) * into) / GLIDE);
		return hz(BASE, st[k]);
	};
	return toContour(
		trackPitch(concat(silence(RATE, 0.1), tone({ sampleRate: RATE, seconds, f0 }), silence(RATE, 0.1)), RATE)
	);
}

const accentVerdicts = (levels: string, high: number, downstep: number) =>
	Object.fromEntries(
		STRICTNESS_LEVELS.map((level) => [
			level,
			judgeAccent(sayAccent(levels, high), { morae: 3, downstep }, strictThresholds(level)).match
		])
	) as Record<Strictness, boolean | null>;

describe('the downstep at each level', () => {
	it('names a big wrong fall at every level', () => {
		expect(accentVerdicts('HLL', 6, 0)).toEqual({ easy: false, normal: false, strict: false });
	});

	it("names a fall just over #213's downstep on Strict alone", () => {
		expect(accentVerdicts('HLL', 3.25, 0)).toEqual({ easy: null, normal: null, strict: false });
	});

	it('names a fall over 3.5 semitones on Strict and Normal', () => {
		expect(accentVerdicts('HLL', 3.75, 0)).toEqual({ easy: null, normal: false, strict: false });
	});

	it('names a missing downstep when the line stays flat, and only on Strict when it falls a little', () => {
		expect(accentVerdicts('LLL', 0, 1)).toEqual({ easy: false, normal: false, strict: false });
		expect(accentVerdicts('HLL', 1.75, 1)).toEqual({ easy: null, normal: null, strict: false });
	});

	it('calls a right downstep right at every level', () => {
		expect(accentVerdicts('HLL', 3.25, 1)).toEqual({ easy: true, normal: true, strict: true });
		expect(accentVerdicts('HLL', 6, 1)).toEqual({ easy: true, normal: true, strict: true });
	});
});
