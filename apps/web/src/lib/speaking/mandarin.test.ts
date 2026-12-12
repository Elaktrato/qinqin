import { describe, expect, it } from 'vitest';
import { toContour } from './contour';
import { classifyTone, expectedTones, judgeTones, segmentSyllables } from './mandarin';
import { trackPitch } from './yin';
import { concat, hz, mix, noise, silence, tone } from '#lib/testing/speechSignals.ts';

const RATE = 16000;
const BASE = 200;

/** Semitones from BASE at evenly spaced points, joined by straight lines. */
function path(points: number[], seconds: number): (t: number) => number {
	return (t) => {
		const x = Math.min(1, Math.max(0, t / seconds)) * (points.length - 1);
		const k = Math.min(points.length - 2, Math.floor(x));
		return hz(BASE, points[k] + (points[k + 1] - points[k]) * (x - k));
	};
}

// The four tones as a speaker 2 semitones per Chao step around BASE would say them (Chao 3 = 0 st).
const SHAPES = {
	1: [4, 4],
	2: [0, 4],
	3: [-2, -4, 2],
	4: [4, -4],
	half3: [-2, -4, -4],
	flat3: [0, 0],
	neutral: [-1, -2]
} as const;

function syllable(shape: readonly number[], seconds = 0.3, amplitude = 0.5): Float32Array {
	return tone({ sampleRate: RATE, seconds, f0: path([...shape], seconds), amplitude });
}

/** Syllables separated by short gaps (an unvoiced consonant), with silence around. */
function say(...parts: Float32Array[]): ReturnType<typeof toContour> {
	const gap = silence(RATE, 0.07);
	const joined = parts.flatMap((p, i) => (i === 0 ? [p] : [gap, p]));
	return toContour(trackPitch(concat(silence(RATE, 0.1), ...joined, silence(RATE, 0.1)), RATE));
}

describe('expectedTones', () => {
	it('reads the tones from pinyin, the spoken tones after sandhi', () => {
		const e = expectedTones('nǐ hǎo', '你好');
		expect(e.map((s) => s.citation)).toEqual([3, 3]);
		expect(e.map((s) => s.spoken)).toEqual([2, 3]);
		expect(e.map((s) => s.text)).toEqual(['nǐ', 'hǎo']);
	});

	it('uses the characters for 不 and 一', () => {
		expect(expectedTones('bù shì', '不是').map((s) => s.spoken)).toEqual([2, 4]);
		expect(expectedTones('bù shì').map((s) => s.spoken)).toEqual([4, 4]);
		expect(expectedTones('yī gè', '一个').map((s) => s.spoken)).toEqual([2, 4]);
	});

	it('marks the last syllable as final', () => {
		expect(expectedTones('mā ma').map((s) => s.final)).toEqual([false, true]);
	});
});

describe('classifyTone', () => {
	const st = (shape: readonly number[], n = 30) =>
		Array.from({ length: n }, (_, i) => {
			const x = (i / (n - 1)) * (shape.length - 1);
			const k = Math.min(shape.length - 2, Math.floor(x));
			return shape[k] + (shape[k + 1] - shape[k]) * (x - k);
		});

	it('names the four shapes', () => {
		expect(classifyTone(st(SHAPES[1])).shape).toBe('level');
		expect(classifyTone(st(SHAPES[2])).shape).toBe('rising');
		expect(classifyTone(st(SHAPES[3])).shape).toBe('dipping');
		expect(classifyTone(st(SHAPES[4])).shape).toBe('falling');
	});

	it('is sure of clear shapes and unsure of borderline ones and of very short ones', () => {
		expect(classifyTone(st(SHAPES[4])).sure).toBe(true);
		expect(classifyTone(st([0, 2.8])).sure).toBe(false);
		expect(classifyTone(st(SHAPES[4], 5)).sure).toBe(false);
	});

	it("tells high from low within the take's range when it is known", () => {
		expect(classifyTone(st([-3, -3]), { range: [-4, 4] }).low).toBe(true);
		expect(classifyTone(st(SHAPES[1]), { range: [-4, 4] }).low).toBe(false);
		expect(classifyTone(st([-3, -3])).low).toBeNull();
	});
});

describe('segmentSyllables', () => {
	it('cuts at the gaps between syllables', () => {
		const c = say(syllable(SHAPES[1]), syllable(SHAPES[4]), syllable(SHAPES[2]));
		const s = segmentSyllables(c, 3);
		expect(s.sure).toBe(true);
		expect(s.spans.length).toBe(3);
		const t = (k: number) => c.points[k].time;
		expect(t(s.spans[0][0])).toBeCloseTo(0.1, 1);
		expect(t(s.spans[1][0])).toBeCloseTo(0.47, 1);
		expect(t(s.spans[2][0])).toBeCloseTo(0.84, 1);
	});

	it('splits connected syllables at a dip in loudness', () => {
		const a = syllable(SHAPES[1], 0.3);
		const dip = tone({ sampleRate: RATE, seconds: 0.06, f0: hz(BASE, 4), amplitude: 0.1, fade: 0 });
		const b = syllable(SHAPES[1], 0.3);
		const c = toContour(trackPitch(concat(silence(RATE, 0.1), a, dip, b, silence(RATE, 0.1)), RATE));
		const s = segmentSyllables(c, 2);
		expect(s.sure).toBe(true);
		const cut = c.points[s.spans[1][0]].time;
		expect(cut).toBeGreaterThan(0.36);
		expect(cut).toBeLessThan(0.5);
	});

	it('falls back to equal parts, unsure, when nothing marks the boundary', () => {
		const c = say(syllable(SHAPES[1], 0.6));
		const s = segmentSyllables(c, 2);
		expect(s.spans.length).toBe(2);
		expect(s.sure).toBe(false);
	});

	it('merges extra pieces and drops tiny ones', () => {
		const c = say(syllable(SHAPES[1]), syllable(SHAPES[1], 0.03), syllable(SHAPES[1]));
		const s = segmentSyllables(c, 2);
		expect(s.spans.length).toBe(2);
	});

	it('has no spans without a voice', () => {
		expect(segmentSyllables(toContour([]), 2)).toEqual({ spans: [], sure: false });
	});
});

describe('judgeTones (stage 2)', () => {
	it('hears mā má mǎ mà as said', () => {
		const c = say(syllable(SHAPES[1]), syllable(SHAPES[2]), syllable(SHAPES[3]), syllable(SHAPES[4]));
		const f = judgeTones(c, expectedTones('mā má mǎ mà'));
		expect(f.syllables.map((s) => s.heard)).toEqual([1, 2, 3, 4]);
		expect(f.syllables.every((s) => s.match === true)).toBe(true);
		expect(f.sure).toBe(true);
	});

	it('hears the four tones from a low voice under light noise', () => {
		const low = (shape: readonly number[]) =>
			tone({ sampleRate: RATE, seconds: 0.3, f0: (t) => path([...shape], 0.3)(t) * (110 / BASE) });
		const gap = silence(RATE, 0.07);
		const x = concat(
			silence(RATE, 0.1),
			low(SHAPES[1]),
			gap,
			low(SHAPES[2]),
			gap,
			low(SHAPES[3]),
			gap,
			low(SHAPES[4]),
			silence(RATE, 0.1)
		);
		const noisy = mix(x, noise(RATE, x.length / RATE, 0.02, 11));
		const f = judgeTones(toContour(trackPitch(noisy, RATE)), expectedTones('mā má mǎ mà'));
		expect(f.syllables.map((s) => s.heard)).toEqual([1, 2, 3, 4]);
	});

	for (const t of [1, 2, 3, 4] as const) {
		it(`hears a single ${t} tone`, () => {
			const f = judgeTones(say(syllable(SHAPES[t])), expectedTones(['mā', 'má', 'mǎ', 'mà'][t - 1]));
			expect(f.syllables[0].heard).toBe(t);
			expect(f.syllables[0].match).toBe(true);
		});
	}

	it('says a 3rd tone stayed flat', () => {
		const f = judgeTones(say(syllable(SHAPES.flat3)), expectedTones('mǎ'));
		const s = f.syllables[0];
		expect(s.match).toBe(false);
		expect(s.shape).toBe('level');
		expect(s.expected).toBe(3);
		expect(s.sure).toBe(true);
	});

	it('accepts a low half 3rd tone before another syllable', () => {
		const f = judgeTones(say(syllable(SHAPES.half3), syllable(SHAPES[4])), expectedTones('mǎ mà'));
		expect(f.syllables[0].match).toBe(true);
		expect(f.syllables[0].heard).toBe(3);
		expect(f.syllables[1].match).toBe(true);
	});

	it('checks the spoken tone: nǐ hǎo said with a full 3rd then 3rd is caught on the first syllable', () => {
		const f = judgeTones(say(syllable(SHAPES.half3), syllable(SHAPES[3])), expectedTones('nǐ hǎo', '你好'));
		expect(f.syllables[0].expected).toBe(2);
		expect(f.syllables[0].citation).toBe(3);
		expect(f.syllables[0].match).toBe(false);
		expect(f.syllables[1].match).toBe(true);
	});

	it('never marks a neutral tone wrong', () => {
		const f = judgeTones(say(syllable(SHAPES[1]), syllable(SHAPES[4], 0.15)), expectedTones('mā ma'));
		expect(f.syllables[1].expected).toBe(5);
		expect(f.syllables[1].match).toBeNull();
	});

	it('gives the span and the line of each syllable', () => {
		const f = judgeTones(say(syllable(SHAPES[2]), syllable(SHAPES[4])), expectedTones('má mà'));
		expect(f.syllables[0].span.end).toBeLessThanOrEqual(f.syllables[1].span.start);
		expect(f.syllables[0].line.length).toBeGreaterThan(5);
		expect(f.syllables[0].line[f.syllables[0].line.length - 1]).toBeGreaterThan(f.syllables[0].line[0]);
	});

	it('withholds verdicts when the take has no voice', () => {
		const f = judgeTones(toContour([]), expectedTones('mā má'));
		expect(f.sure).toBe(false);
		expect(f.syllables.map((s) => s.match)).toEqual([null, null]);
		expect(f.syllables.map((s) => s.heard)).toEqual([null, null]);
	});
});
