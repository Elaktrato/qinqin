import { describe, expect, it } from 'vitest';
import type { SegmentMatch } from '#lib/api/types.ts';
import { stressedVowels } from '#lib/languages/stress.ts';
import { partMarks, reachedEntries, readingParts, unreachedEntries } from './readingText';
import { testCourse } from './testing/course';

const m = (surface: string, start: number, id: number, reading?: { type: string; value: string }): SegmentMatch => ({
	surface,
	start,
	end: start + [...surface].length,
	lemma: surface,
	reason: '',
	entries: [{ id, kind: 'word' }],
	...(reading ? { reading } : {})
});

describe('the reading lesson text (#222, Ruling 23)', () => {
	const text = '你好！谢谢！';
	const matches = [
		m('你好', 0, 101, { type: 'pinyin', value: 'nǐ hǎo' }),
		m('谢谢', 3, 102, { type: 'pinyin', value: 'xiè xie' })
	];

	it('cuts the text into plain runs and words, with a reading on the words the learner has not reached', () => {
		expect(readingParts(text, matches, new Set([101]))).toEqual([
			{ text: '你好', entryId: 101, reading: null },
			{ text: '！', entryId: null, reading: null },
			{ text: '谢谢', entryId: 102, reading: { type: 'pinyin', value: 'xiè xie' } },
			{ text: '！', entryId: null, reading: null }
		]);
	});

	it('counts by code points, skips overlapping or out-of-range matches, and keeps the whole text', () => {
		const astral = '𠀋好';
		const parts = readingParts(astral, [m('好', 1, 7, { type: 'pinyin', value: 'hǎo' }), m('x', 9, 9)], new Set());
		expect(parts.map((p) => p.text).join('')).toBe(astral);
		expect(parts).toEqual([
			{ text: '𠀋', entryId: null, reading: null },
			{ text: '好', entryId: 7, reading: { type: 'pinyin', value: 'hǎo' } }
		]);
		// A match inside one already taken is left out.
		expect(readingParts(astral, [m('好', 1, 7), m('𠀋好', 0, 8)], new Set())).toEqual([
			{ text: '𠀋好', entryId: 8, reading: null }
		]);
	});

	it('unreachedEntries: the entries of the unreached words, once, in text order', () => {
		const parts = readingParts(
			'谢谢你好谢谢',
			[
				m('谢谢', 0, 102, { type: 'pinyin', value: 'x' }),
				m('你好', 2, 101, { type: 'pinyin', value: 'n' }),
				m('谢谢', 4, 102, { type: 'pinyin', value: 'x' })
			],
			new Set([101])
		);
		expect(unreachedEntries(parts)).toEqual([
			{ entryId: 102, text: '谢谢', reading: { type: 'pinyin', value: 'x' } }
		]);
	});
});

describe('the stress marks of a Russian text (#725)', () => {
	it('partMarks cuts the marks of the whole text to its parts, counted from each part', () => {
		const body = 'Привет! Это мама.';
		const marks = stressedVowels(body, 'Приве\u0301т! Э\u0301то ма\u0301ма.')!;
		expect(marks).toEqual([4, 8, 13]);
		const parts = readingParts(
			body,
			[m('Привет', 0, 1, { type: 'stress', value: 'Приве\u0301т' }), m('мама', 12, 3)],
			new Set([3])
		);
		expect(parts.map((p) => p.text)).toEqual(['Привет', '! Это ', 'мама', '.']);
		expect(partMarks(parts, marks)).toEqual([[4], [2], [1], []]);
	});

	it('a text without a stressed reading has no marks', () => {
		expect(partMarks([{ text: 'да', entryId: null, reading: null }], [])).toEqual([[]]);
	});
});

describe('reachedEntries', () => {
	it('holds the course words met in a lesson and the entries marked known', () => {
		const course = testCourse();
		const word = course.sections[1].units[0].words[0];
		expect(reachedEntries(course, [word.key], [999])).toEqual(new Set([word.entryId, 999]));
		expect(reachedEntries(null, [word.key], [999])).toEqual(new Set());
	});
});
