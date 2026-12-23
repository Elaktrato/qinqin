import { afterEach, describe, expect, it, vi } from 'vitest';
import type { SegmentMatch } from '#lib/api/types.ts';

const segment = vi.hoisted(() => vi.fn());
vi.mock('#lib/api/segment.ts', () => ({ segmentWithReadings: segment }));

import { SENTENCE_STRESS_MAX, sentenceMarks, stressMarksOf } from './sentenceStress';
import type { StressMark } from './stress';

/** at: a Russian stress mark (U+0301) at a code-point index. */
const at = (index: number): StressMark => ({ index, mark: '\u0301' });

const A = '\u0301';
const match = (surface: string, start: number, stressed?: string): SegmentMatch => ({
	surface,
	start,
	end: start + [...surface].length,
	lemma: surface,
	reason: '',
	entries: [{ id: 1, kind: 'word' }],
	...(stressed ? { reading: { type: 'stress', value: stressed } } : {})
});

afterEach(() => segment.mockReset());

describe('stressMarksOf (#719)', () => {
	it('marks each stressed vowel at its place in the text', () => {
		const text = 'Она пошла домой.';
		expect(
			stressMarksOf(text, [match('Она', 0, `Она${A}`), match('пошла', 4, `пошла${A}`), match('домой', 10)])
		).toEqual([at(2), at(8)]);
	});

	it('skips a match that is not the text at its offsets, or a reading of another type', () => {
		expect(stressMarksOf('Она', [match('она', 0, `она${A}`)])).toEqual([]);
		expect(stressMarksOf('Он', [match('Она', 0, `Она${A}`)])).toEqual([]);
		expect(stressMarksOf('你好', [{ ...match('你好', 0), reading: { type: 'pinyin', value: 'nǐ hǎo' } }])).toEqual(
			[]
		);
	});
});

describe('sentenceMarks (#719)', () => {
	it('takes a stressed spelling the sentence carries, without a request', async () => {
		const cache = new Map<string, Promise<StressMark[]>>();
		expect(await sentenceMarks(cache, 'ru', 'Она пошла.', `Она${A} пошла${A}.`)).toEqual([at(2), at(8)]);
		expect(segment).not.toHaveBeenCalled();
	});

	it('asks the server once per sentence, and forgets a failed request', async () => {
		const cache = new Map<string, Promise<StressMark[]>>();
		segment.mockResolvedValue([match('Она', 0, `Она${A}`)]);
		expect(await sentenceMarks(cache, 'ru', 'Она.')).toEqual([at(2)]);
		expect(await sentenceMarks(cache, 'ru', 'Она.')).toEqual([at(2)]);
		expect(segment).toHaveBeenCalledTimes(1);
		segment.mockRejectedValueOnce(new Error('offline'));
		expect(await sentenceMarks(cache, 'ru', 'Дом.')).toEqual([]);
		expect(cache.has('ru\u0000Дом.')).toBe(false);
	});

	it('keeps at most SENTENCE_STRESS_MAX sentences', async () => {
		const cache = new Map<string, Promise<StressMark[]>>();
		segment.mockResolvedValue([]);
		for (let i = 0; i <= SENTENCE_STRESS_MAX; i++) void sentenceMarks(cache, 'ru', `s${i}`);
		expect(cache.size).toBe(SENTENCE_STRESS_MAX);
		expect(cache.has('ru\u0000s0')).toBe(false);
	});
});

describe('Lithuanian sentence marks (#206)', () => {
	it('keeps the accent each reading writes', async () => {
		const cache = new Map<string, Promise<StressMark[]>>();
		expect(await sentenceMarks(cache, 'lt', 'Labas rytas.', 'Lãbas rýtas.')).toEqual([
			{ index: 1, mark: '\u0303' },
			{ index: 7, mark: '\u0301' }
		]);
	});
});
