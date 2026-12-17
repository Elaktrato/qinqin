import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { gunzipSync } from 'node:zlib';
import { isSyllable, readingSyllables, readPinyinQuery, SYLLABLE_COUNT, SYLLABLES, tonesMatch } from './pinyinQuery';

describe('isSyllable', () => {
	it('knows the toneless Mandarin syllables', () => {
		for (const s of ['gu', 'xiang', 'zhuang', 'lü', 'nüe', 'er', 'a', 'ou', 'shei', 'yo'])
			expect(isSyllable(s), s).toBe(true);
		for (const s of ['gx', 'guxiang', 'xyz', 'hello', 'bv', '']) expect(isSyllable(s), s).toBe(false);
	});
});

describe('readPinyinQuery', () => {
	it('reads a single syllable without a tone (gu)', () => {
		expect(readPinyinQuery('gu')).toEqual([{ plain: 'gu', tone: null }]);
	});

	it('reads a tone number (gu3) and a tone mark (gǔ)', () => {
		expect(readPinyinQuery('gu3')).toEqual([{ plain: 'gu', tone: 3 }]);
		expect(readPinyinQuery('gǔ')).toEqual([{ plain: 'gu', tone: 3 }]);
		expect(readPinyinQuery('GU5')).toEqual([{ plain: 'gu', tone: 5 }]);
	});

	it('splits a run-together pinyin word (guxiang), with marks, numbers and spaces', () => {
		const two = [
			{ plain: 'gu', tone: null },
			{ plain: 'xiang', tone: null }
		];
		expect(readPinyinQuery('guxiang')).toEqual(two);
		expect(readPinyinQuery("gu'xiang")).toEqual(two);
		expect(readPinyinQuery('gu xiang')).toEqual(two);
		expect(readPinyinQuery('gùxiāng')).toEqual([
			{ plain: 'gu', tone: 4 },
			{ plain: 'xiang', tone: 1 }
		]);
		expect(readPinyinQuery('gu4xiang1')).toEqual([
			{ plain: 'gu', tone: 4 },
			{ plain: 'xiang', tone: 1 }
		]);
	});

	it('prefers fewer, longer syllables (xian is one, xi an is two)', () => {
		expect(readPinyinQuery('xian')).toEqual([{ plain: 'xian', tone: null }]);
		expect(readPinyinQuery("xi'an")).toHaveLength(2);
		expect(readPinyinQuery('xi1an1')).toHaveLength(2);
	});

	it('reads v as ü (lv4, nv3)', () => {
		expect(readPinyinQuery('lv4')).toEqual([{ plain: 'lü', tone: 4 }]);
	});

	it('is null for what is not pinyin: English, characters, digits in the wrong place', () => {
		for (const q of ['hometown', '故乡', '3gu', 'gu33', 'g', '', '  ', 'gu-xiang', 'zhx'])
			expect(readPinyinQuery(q), q).toBeNull();
	});
});

describe('tone 0', () => {
	it('reads the digit 0 as the neutral tone (wo3men0)', () => {
		expect(readPinyinQuery('wo3men0')).toEqual([
			{ plain: 'wo', tone: 3 },
			{ plain: 'men', tone: 5 }
		]);
	});
});

describe('tonesMatch', () => {
	const q = (s: string) => readPinyinQuery(s) ?? [];
	it('matches the tones the query gives, a syllable without one takes any', () => {
		expect(tonesMatch(q('ma3'), readingSyllables('mǎ'), false)).toBe(true);
		expect(tonesMatch(q('ma3'), readingSyllables('mā'), false)).toBe(false);
		expect(tonesMatch(q('wo3men0'), readingSyllables('wǒ men'), false)).toBe(true);
		expect(tonesMatch(q('wo3men'), readingSyllables('wǒ men'), false)).toBe(true);
		expect(tonesMatch(q('wo3men1'), readingSyllables('wǒ men'), false)).toBe(false);
	});

	it('in a prefix match lets the reading go on, and cuts only a last syllable without a tone short', () => {
		expect(tonesMatch(q('ma3'), readingSyllables('mǎ shàng'), false)).toBe(false);
		expect(tonesMatch(q('ma3'), readingSyllables('mǎ shàng'), true)).toBe(true);
		expect(tonesMatch(q('ma3'), readingSyllables('mǎi'), true)).toBe(false);
		expect(tonesMatch(q('zhong1gu'), readingSyllables('zhōng guó'), true)).toBe(true);
		expect(tonesMatch(q('zhong1gu'), readingSyllables('zhòng guó'), true)).toBe(false);
	});
});

describe('readingSyllables', () => {
	it('reads a dictionary pinyin reading into syllables with tones', () => {
		expect(readingSyllables('gù xiāng')).toEqual([
			{ plain: 'gu', tone: 4 },
			{ plain: 'xiang', tone: 1 }
		]);
		expect(readingSyllables('gǔ')).toEqual([{ plain: 'gu', tone: 3 }]);
		expect(readingSyllables('Zhōng guó')).toEqual([
			{ plain: 'zhong', tone: 1 },
			{ plain: 'guo', tone: 2 }
		]);
		expect(readingSyllables('gùshi')).toEqual([
			{ plain: 'gu', tone: 4 },
			{ plain: 'shi', tone: 5 }
		]);
	});
});

describe('the syllable set against the bundled CC-CEDICT readings', () => {
	// plugins/data/cedict: every toneless syllable of its readings (u: is ü), with how often it occurs.
	const seen = new Map<string, number>();
	const text = gunzipSync(
		readFileSync(join(__dirname, '..', '..', '..', '..', '..', 'plugins', 'data', 'cedict', 'dictionary.txt.gz'))
	).toString('utf8');
	for (const m of text.matchAll(/\[([^\]]+)\]/g)) {
		for (const s of m[1].toLowerCase().split(/\s+/)) {
			const plain = s.replace(/[1-5]$/, '').replace('u:', 'ü');
			if (/^[a-zü]+$/.test(plain)) seen.set(plain, (seen.get(plain) ?? 0) + 1);
		}
	}

	it('holds every syllable the dictionary uses at least 20 times (erhua r aside)', () => {
		const missing = [...seen].filter(([s, n]) => n >= 20 && s !== 'r' && !isSyllable(s)).map(([s]) => s);
		expect(missing).toEqual([]);
	});

	it('holds only syllables the dictionary uses', () => {
		expect(SYLLABLES.filter((s) => !seen.has(s))).toEqual([]);
		expect(SYLLABLE_COUNT).toBeGreaterThan(400);
	});
});
