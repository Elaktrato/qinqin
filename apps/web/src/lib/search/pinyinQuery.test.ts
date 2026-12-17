import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { gunzipSync } from 'node:zlib';
import {
	isSyllable,
	readingSyllables,
	readPinyinQuery,
	SYLLABLE_COUNT,
	SYLLABLES,
	matchTones,
	readingTones,
	readQueryTones
} from './pinyinQuery';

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

describe('matchTones', () => {
	// The table of the server's TestMatchTones (server/internal/pinyin/tones_test.go): both must agree.
	const cases: [string, string, boolean, boolean][] = [
		['ma3', 'mǎ', false, true],
		['ma3', 'mā', false, false],
		['wo3men5', 'wǒ men', false, true],
		['wo3men0', 'wǒ men', false, true],
		['wo3men0', 'wǒmen', false, false],
		['ke3neng2', 'kěnéng', false, false],
		['ke3neng2', 'kě néng', false, true],
		['m1', 'm̄', false, true],
		['m4', 'm̄', false, false],
		['hao3', 'ha\u030co', false, true],
		['upan2', 'u pán', false, true],
		['mjin1', 'M jin1', false, false],
		['Zhong1guo2', 'Zhōng guó', false, true],
		['wo3men5', 'wo3 men5', false, true],
		['wo3men', 'wǒ men', false, true],
		['women5', 'wǒ men', false, true],
		['wo4men', 'wǒ men', false, false],
		['wo3men1', 'wǒ men', false, false],
		['wǒmen', 'wǒ men', false, true],
		['ma3', 'mǎ shàng', false, false],
		['ma3', 'mǎ shàng', true, true],
		['ma3', 'mǎi', true, false],
		['mǎ', 'mǎi', true, false],
		['zhong1g', 'zhōng guó', true, true],
		['zhong1g', 'zhòng guó', true, false],
		['zhong1guo2', 'zhōng guó rén', true, true],
		['xi1an', 'xiān', false, false],
		["xi'an1", 'xiān', false, false],
		['xian1', 'xiān', false, true],
		['sāngè', 'sān gè', false, true],
		['san1ge4', 'sān gè', false, true],
		['lv4', 'lǜ', false, true],
		['nu:3', 'nǚ', false, true],
		['nü3er2', 'nǚ ér', false, true],
		['ju2', 'jú', false, true],
		['dian3r', 'diǎnr', false, true],
		['Jie2ke4', 'Jié kè · Lún dūn', true, true],
		['bu4pa4', 'bù pà guān , zhǐ pà guǎn', true, true],
		['dian3r', 'dian3r5', false, true],
		['na3', 'na3 r5', true, true],
		['na3', 'nǎr', true, true],
		['na3r', 'na3 r5', false, true],
		['na3r1', 'na3 r5', false, false]
	];
	it.each(cases)('%s against %s (prefix %s) is %s', (query, reading, prefix, want) => {
		const q = readQueryTones(query);
		expect(q).not.toBeNull();
		// A reading readingTones cannot read never matches.
		const r = readingTones(reading);
		expect(q !== null && r !== null && matchTones(q, r, prefix)).toBe(want);
	});

	it('refuses a reading written with tone 0, as the server does (0 is a query spelling)', () => {
		expect(readingTones('ma0')).toBeNull();
		expect(readingTones('wo3 men0')).toBeNull();
		expect(readingTones('wo3 men5')).not.toBeNull();
		// A number between syllables (HanDeDict) is skipped, 0 included.
		// No letters of the plain form, as the server's pinyin.Plain sees it: skipped.
		expect(readingTones('ma3 ñ')).toEqual([{ letters: 2, tone: 3 }]);
		expect(readingTones('3 yue4 1 0 ri4')).toEqual([
			{ letters: 3, tone: 4 },
			{ letters: 2, tone: 4 }
		]);
	});

	it('reads no tones from a query that gives none or is no pinyin', () => {
		for (const q of ['women', 'ma', 'hello', '中国', '3ma', 'ma33', 'ma-3', '', 'nǐ hǎo ẃ', 'mý3'])
			expect(readQueryTones(q), q).toBeNull();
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
