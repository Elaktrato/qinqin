import { describe, expect, it } from 'vitest';
import type { SegmentMatch } from '#lib/api/types.ts';
import { stressedVowels } from '#lib/languages/stress.ts';
import { partMarks, reachedWords, readingParts, unreachedEntries, type Reached } from './readingText';
import { testCourse, word } from './testing/course';

const ids = (...n: number[]): Reached => ({ ids: new Set(n), phrases: [] });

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
		expect(readingParts(text, matches, ids(101))).toEqual([
			{ text: '你好', entryId: 101, reading: null },
			{ text: '！', entryId: null, reading: null },
			{ text: '谢谢', entryId: 102, reading: { type: 'pinyin', value: 'xiè xie' } },
			{ text: '！', entryId: null, reading: null }
		]);
	});

	it('counts by code points, skips overlapping or out-of-range matches, and keeps the whole text', () => {
		const astral = '𠀋好';
		const parts = readingParts(astral, [m('好', 1, 7, { type: 'pinyin', value: 'hǎo' }), m('x', 9, 9)], ids());
		expect(parts.map((p) => p.text).join('')).toBe(astral);
		expect(parts).toEqual([
			{ text: '𠀋', entryId: null, reading: null },
			{ text: '好', entryId: 7, reading: { type: 'pinyin', value: 'hǎo' } }
		]);
		// A match inside one already taken is left out.
		expect(readingParts(astral, [m('好', 1, 7), m('𠀋好', 0, 8)], ids())).toEqual([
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
			ids(101)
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
			ids(3)
		);
		expect(parts.map((p) => p.text)).toEqual(['Привет', '! Это ', 'мама', '.']);
		expect(partMarks(parts, marks)).toEqual([[4], [2], [1], []]);
	});

	it('a text without a stressed reading has no marks', () => {
		expect(partMarks([{ text: 'да', entryId: null, reading: null }], [])).toEqual([[]]);
	});
});

describe('reachedWords', () => {
	it('holds the course words met in a lesson and the entries marked known', () => {
		const course = testCourse();
		const word = course.sections[1].units[0].words[0];
		expect(reachedWords(course, [word.key], [999])).toEqual(ids(word.entryId, 999));
		expect(reachedWords(null, [word.key], [999])).toEqual(ids());
	});
});

describe('set phrases in a reading text', () => {
	const r = (value: string) => ({ type: 'ipa', value });
	// The segmenter reads a Portuguese text a word at a time: "Faz favor" is two matches, never the entry faz favor.
	const body = 'Faz favor! Ele faz o favor? Bom dia.';
	const matches = [
		m('Faz', 0, 1, r('faʃ')),
		m('favor', 4, 2, r('fɐˈvoɾ')),
		m('faz', 15, 1, r('faʃ')),
		m('favor', 21, 2, r('fɐˈvoɾ')),
		m('Bom', 28, 3, r('bõ')),
		m('dia', 32, 4, r('ˈdiɐ'))
	];

	it('a reached phrase standing whole in the text gives its words no reading, wherever else they stand', () => {
		const parts = readingParts(body, matches, { ids: new Set(), phrases: ['faz favor', 'bom dia'] });
		expect(unreachedEntries(parts).map((u) => u.text)).toEqual(['faz', 'favor']);
		expect(parts.filter((p) => p.entryId !== null && p.reading === null).map((p) => p.text)).toEqual([
			'Faz',
			'favor',
			'Bom',
			'dia'
		]);
	});

	it('only as whole words: a phrase inside a longer word does not count', () => {
		const parts = readingParts('Bom diario', [m('Bom', 0, 3, r('bõ')), m('diario', 4, 5, r('x'))], {
			ids: new Set(),
			phrases: ['bom dia']
		});
		expect(unreachedEntries(parts).map((u) => u.text)).toEqual(['Bom', 'diario']);
	});

	it('reachedWords: the phrases are the course words of several words met in a lesson or marked known', () => {
		const course = testCourse();
		const words = course.sections[1].units[0].words;
		words.push(word('bom dia', 201), word('faz favor', 202), word('de nada', 203));
		const r = reachedWords(course, ['bom dia', words[0].key], [203]);
		expect([...r.phrases].sort()).toEqual(['bom dia', 'de nada']);
		expect(r.ids).toEqual(new Set([201, 203, words[0].entryId]));
	});
});
