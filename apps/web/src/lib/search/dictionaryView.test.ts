import { describe, expect, it } from 'vitest';
import type { SearchHit } from '#lib/api/types.ts';
import { builtWith, dictionaryView, fetchQuery, hitTags, queryShape, stripOrder } from './dictionaryView';

let next = 1;
function hit(written: string, kind: 'word' | 'character', pinyin: string, extra: Partial<SearchHit> = {}): SearchHit {
	return {
		id: next++,
		language: 'zh',
		kind,
		written,
		readings: [{ type: 'pinyin', value: pinyin, plain: '', ord: 0 }],
		attrs: {},
		radicalId: null,
		source: 'pinyin',
		...extra
	};
}

// What GET /api/search answers, best first: exact readings, then reading prefixes, then glosses.
const gu = [
	hit('故', 'character', 'gù'),
	hit('古', 'character', 'gǔ'),
	hit('骨', 'character', 'gǔ'),
	hit('姑', 'character', 'gū'),
	hit('故', 'word', 'gù'),
	hit('古', 'word', 'gǔ'),
	hit('鼓', 'word', 'gǔ'),
	hit('姑', 'word', 'gū'),
	hit('故乡', 'word', 'gù xiāng'),
	hit('关', 'word', 'guān'),
	hit('瓜', 'character', 'guā')
];
const guxiang = [
	hit('故乡', 'word', 'gù xiāng'),
	hit('古巷', 'word', 'gǔ xiàng'),
	hit('鼓响', 'word', 'gǔ xiǎng'),
	hit('故', 'character', 'gù', { source: 'gloss' })
];

const none = () => 0;

describe('queryShape', () => {
	it('tells a syllable, a pinyin word, a character and anything else apart (Chinese only)', () => {
		expect(queryShape('gu', 'zh').kind).toBe('syllable');
		expect(queryShape('gu3', 'zh')).toMatchObject({ kind: 'syllable', syllables: [{ plain: 'gu', tone: 3 }] });
		expect(queryShape('guxiang', 'zh').kind).toBe('pinyinWord');
		expect(queryShape('攵', 'zh')).toMatchObject({ kind: 'character', char: '攵' });
		expect(queryShape('故乡', 'zh').kind).toBe('other');
		expect(queryShape('hometown', 'zh').kind).toBe('other');
		expect(queryShape('gu', 'ja').kind).toBe('other');
		expect(queryShape('学', 'ja')).toMatchObject({ kind: 'character', char: '学' });
	});
});

describe('fetchQuery', () => {
	it('asks for a single syllable without its tone, so every tone of it comes back to pick from', () => {
		expect(fetchQuery('yi4', 'zh')).toBe('yi');
		expect(fetchQuery('yì', 'zh')).toBe('yi');
		expect(fetchQuery('lü4', 'zh')).toBe('lü');
	});

	it('asks for everything else as typed: a toned word ranks its tones first', () => {
		expect(fetchQuery('wo3men5', 'zh')).toBe('wo3men5');
		expect(fetchQuery('yi4', 'ja')).toBe('yi4');
		expect(fetchQuery('中', 'zh')).toBe('中');
		expect(fetchQuery('hello', 'zh')).toBe('hello');
		// A syllable without a tone stays as typed: the headword A, the gloss Lviv.
		expect(fetchQuery('A', 'zh')).toBe('A');
		expect(fetchQuery('lv', 'zh')).toBe('lv');
	});
});

describe('dictionaryView', () => {
	it('guxiang: a pinyin word shows words only', () => {
		const v = dictionaryView(guxiang, queryShape('guxiang', 'zh'), { tab: 'all', tone: null, mastery: none });
		expect(v.words.map((h) => h.written)).toEqual(['故乡', '古巷', '鼓响']);
		expect(v.showCharacters).toBe(false);
		expect(v.strip).toEqual([]);
	});

	it('gu4xiang1: the tones given narrow the words', () => {
		const v = dictionaryView(guxiang, queryShape('gu4xiang1', 'zh'), { tab: 'all', tone: null, mastery: none });
		expect(v.words.map((h) => h.written)).toEqual(['故乡']);
	});

	it('gu: a syllable groups by tone, with a character strip and the words that start with it', () => {
		const v = dictionaryView(gu, queryShape('gu', 'zh'), { tab: 'all', tone: null, mastery: none });
		expect(v.mode).toBe('syllable');
		expect(v.tones).toEqual([1, 3, 4]);
		expect(v.tone).toBeNull();
		expect(v.strip.map((h) => h.written)).toEqual(['故', '古', '骨', '姑']);
		// 关 and 瓜 only share the prefix: they are not "gu".
		expect(v.words.map((h) => h.written)).toEqual(['故', '古', '鼓', '姑', '故乡']);
		expect(v.showCharacters).toBe(true);
	});

	it('gu3: the tone of the query is the chosen tone', () => {
		const v = dictionaryView(gu, queryShape('gu3', 'zh'), { tab: 'all', tone: null, mastery: none });
		expect(v.tone).toBe(3);
		expect(v.strip.map((h) => h.written)).toEqual(['古', '骨']);
		expect(v.words.map((h) => h.written)).toEqual(['古', '鼓']);
	});

	it('a chosen tone wins over the query and 0 is every tone', () => {
		expect(
			dictionaryView(gu, queryShape('gu3', 'zh'), { tab: 'all', tone: 1, mastery: none }).words.map(
				(h) => h.written
			)
		).toEqual(['姑']);
		expect(dictionaryView(gu, queryShape('gu3', 'zh'), { tab: 'all', tone: 0, mastery: none }).tone).toBeNull();
	});

	it('the strip puts your characters first by mastery, then the server order (the most common)', () => {
		const scores = new Map([
			['骨', 20],
			['姑', 64]
		]);
		const v = dictionaryView(gu, queryShape('gu', 'zh'), {
			tab: 'all',
			tone: null,
			mastery: (h) => scores.get(h.written) ?? 0
		});
		expect(v.strip.map((h) => h.written)).toEqual(['姑', '骨', '故', '古']);
	});

	it('the tabs keep one section', () => {
		const words = dictionaryView(gu, queryShape('gu', 'zh'), { tab: 'words', tone: null, mastery: none });
		expect(words.showCharacters).toBe(false);
		expect(words.words.length).toBe(5);
		const chars = dictionaryView(gu, queryShape('gu', 'zh'), { tab: 'characters', tone: null, mastery: none });
		expect(chars.showWords).toBe(false);
		expect(chars.characters.map((h) => h.written)).toEqual(['故', '古', '骨', '姑']);
	});

	it('a radical: a character query shows the Characters section and asks for the characters built with it', () => {
		const pu = [hit('攵', 'character', 'pū'), hit('攵', 'word', 'pū')];
		const v = dictionaryView(pu, queryShape('攵', 'zh'), { tab: 'all', tone: null, mastery: none });
		expect(v.mode).toBe('character');
		expect(v.partOf).toBe('攵');
		expect(v.showCharacters).toBe(true);
		expect(v.characters.map((h) => h.written)).toEqual(['攵']);
		expect(v.words.map((h) => h.written)).toEqual(['攵']);
	});

	it('anything else splits by kind; a syllable with no match falls back to that', () => {
		const v = dictionaryView(guxiang, queryShape('hometown', 'zh'), { tab: 'all', tone: null, mastery: none });
		expect(v.mode).toBe('plain');
		expect(v.words.length).toBe(3);
		expect(v.characters.map((h) => h.written)).toEqual(['故']);
		expect(dictionaryView(guxiang, queryShape('ma', 'zh'), { tab: 'all', tone: null, mastery: none }).mode).toBe(
			'plain'
		);
	});
});

describe('stripOrder', () => {
	it('is stable for ties and keeps unstudied characters in the given order', () => {
		const a = hit('甲', 'character', 'jiǎ');
		const b = hit('乙', 'character', 'yǐ');
		const c = hit('丙', 'character', 'bǐng');
		expect(stripOrder([a, b, c], (h) => (h === c ? 30 : 0))).toEqual([c, a, b]);
	});
});

describe('hitTags', () => {
	it('level first, then frequency, then your own (decks, note), as library tags', () => {
		const h = hit('故乡', 'word', 'gù xiāng', { levels: [{ scheme: 'HSK', level: '3' }] });
		const tags = hitTags(h, { rank: 2140, decks: 2, note: true });
		expect(tags.map((x) => x.kind)).toEqual(['level', 'frequency', 'own', 'own']);
		expect(tags[0].label).toBe('HSK 3');
		expect(tags[1].label).toMatch(/^#2[,.  ]?140$/);
	});

	it('leaves out what is not known', () => {
		expect(hitTags(hit('鼓', 'word', 'gǔ'), {})).toEqual([]);
	});

	it('shows a level pack with a long name by its short name (ko-levels, #209)', () => {
		const levels = [{ scheme: 'Korean levels (Basic Korean Dictionary, not TOPIK)', level: 'Beginner' }];
		expect(hitTags(hit('학교', 'word', '학꾜', { levels }), {})[0].label).toBe('Korean Beginner');
	});
});

describe('builtWith', () => {
	it('the characters whose parts hold the part, in the universe order (the most common first), capped', () => {
		const components = { 故: ['古', '攵'], 教: ['孝', '攵'], 数: ['米', '女', '攵'], 好: ['女', '子'], 攵: ['攵'] };
		const universe = [
			{ i: 1, c: '数', r: 'shù' },
			{ i: 2, c: '故', r: 'gù' },
			{ i: 3, c: '好', r: 'hǎo' },
			{ i: 4, c: '教', r: 'jiāo' },
			{ i: 5, c: '攵', r: 'pū' }
		];
		expect(builtWith('攵', components, universe, 10)).toEqual({
			chars: [
				{ id: 1, glyph: '数', reading: 'shù' },
				{ id: 2, glyph: '故', reading: 'gù' },
				{ id: 4, glyph: '教', reading: 'jiāo' }
			],
			total: 3
		});
		expect(builtWith('攵', components, universe, 2)).toMatchObject({ total: 3 });
		expect(builtWith('攵', components, universe, 2).chars).toHaveLength(2);
		expect(builtWith('子', components, universe, 10).chars.map((c) => c.glyph)).toEqual(['好']);
		expect(builtWith('火', components, universe, 10)).toEqual({ chars: [], total: 0 });
	});
});
