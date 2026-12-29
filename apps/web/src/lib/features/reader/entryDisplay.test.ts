import { describe, expect, it } from 'vitest';
import type { LookupResult } from '#lib/api/types.ts';
import {
	dictionaryNames,
	levelChips,
	frequencyLabel,
	hasCjk,
	joinForms,
	moreLabel,
	otherForms,
	parseXref,
	popupIpa,
	popupStress,
	readingLine,
	rubyReading,
	firstVisible,
	dictionaryLabelShown,
	senseChips,
	shownSenses,
	articleShown
} from './entryDisplay';

function result(patch: Partial<LookupResult>): LookupResult {
	return {
		entryId: 1,
		kind: 'word',
		term: '為る',
		reading: 'する',
		forms: [],
		readings: [],
		matched: 'した',
		start: 0,
		end: 2,
		reasons: [],
		tags: [],
		frequencies: [],
		levels: [],
		senses: [],
		pri: 0,
		...patch
	};
}

const sense = (patch: Partial<LookupResult['senses'][number]>) => ({
	dictionaryId: 1,
	dictionaryName: 'JMdict',
	pos: [],
	tags: [],
	glosses: ['to do'],
	xrefs: [],
	glossLanguage: 'en',
	...patch
});

describe('rubyReading', () => {
	it('is the reading of a Japanese word written differently', () => {
		expect(rubyReading(result({}), 'ja')).toBe('する');
	});

	it('is empty when the reading equals the term, for characters, and for Chinese', () => {
		expect(rubyReading(result({ term: 'する' }), 'ja')).toBe('');
		expect(rubyReading(result({ kind: 'character', term: '学', reading: 'ガク' }), 'ja')).toBe('');
		expect(rubyReading(result({ term: '行', reading: 'xíng' }), 'zh')).toBe('');
	});
});

describe('popupIpa (#745)', () => {
	const ipa = (value: string) => ({ type: 'ipa', value, plain: '', flags: [] });
	it("shows a Portuguese word's first IPA reading", () => {
		const r = result({ term: 'sede', readings: [ipa('[ˈse.ðɨ]'), ipa('[ˈsɛ.ðɨ]')] });
		expect(popupIpa(r, 'pt')).toBe('[ˈse.ðɨ]');
		expect(popupIpa(r, 'pt-PT')).toBe('[ˈse.ðɨ]');
	});

	it('shows none for a language whose profile has no ipa, or a word without one', () => {
		expect(popupIpa(result({ term: 'Feuer', readings: [ipa('[ˈfɔʏ̯ɐ]')] }), 'de')).toBeNull();
		expect(popupIpa(result({ term: 'casa', readings: [] }), 'pt')).toBeNull();
	});
});

describe('readingLine', () => {
	it('joins the pinyin readings of a Chinese entry with a middle dot', () => {
		const r = result({
			term: '行',
			reading: 'xíng',
			readings: [
				{ type: 'pinyin', value: 'xíng', plain: 'xing2', flags: [] },
				{ type: 'bopomofo', value: 'ㄒㄧㄥˊ', plain: '', flags: [] },
				{ type: 'pinyin', value: 'háng', plain: 'hang2', flags: [] },
				{ type: 'pinyin', value: 'xíng', plain: 'xing2', flags: [] }
			]
		});
		expect(readingLine(r, 'zh')).toBe('xíng · háng');
	});

	it("shows a Korean word's pronunciation in brackets only where it differs from the spelling (K7)", () => {
		const pron = (value: string) => ({ type: 'pron', value, plain: '', flags: [] });
		expect(readingLine(result({ term: '학교', readings: [pron('학꾜')] }), 'ko')).toBe('[학꾜]');
		expect(readingLine(result({ term: '값', readings: [pron('갑')] }), 'ko')).toBe('[갑]');
		expect(readingLine(result({ term: '나무', readings: [pron('나무')] }), 'ko')).toBe('');
		expect(readingLine(result({ term: '공부하다', readings: [pron('공부하다')] }), 'ko')).toBe('');
	});

	it('falls back to the single reading of a Chinese entry without typed readings', () => {
		expect(readingLine(result({ term: '学', reading: 'xué' }), 'zh')).toBe('xué');
	});

	it('groups the readings of a Japanese character by type', () => {
		const r = result({
			kind: 'character',
			term: '下',
			reading: 'カ',
			readings: [
				{ type: 'on', value: 'カ', plain: 'か', flags: [] },
				{ type: 'on', value: 'ゲ', plain: 'げ', flags: [] },
				{ type: 'kun', value: 'した', plain: 'した', flags: [] }
			]
		});
		expect(readingLine(r, 'ja')).toBe('On: カ, ゲ · Kun: した');
	});

	it('is empty for a Japanese word (its reading is ruby)', () => {
		expect(readingLine(result({}), 'ja')).toBe('');
	});

	it('leaves out a hidden romanisation (#284), the untyped fallback included', () => {
		const hidden = (type: string) => type !== 'pinyin' && type !== 'romaji';
		const r = result({
			term: '行',
			reading: 'xíng',
			readings: [{ type: 'pinyin', value: 'xíng', plain: 'xing2', flags: [] }]
		});
		expect(readingLine(r, 'zh', hidden)).toBe('');
		expect(readingLine(result({ term: '学', reading: 'xué' }), 'zh', hidden)).toBe('');
		const both = result({
			term: '行',
			readings: [
				{ type: 'pinyin', value: 'xíng', plain: 'xing2', flags: [] },
				{ type: 'bopomofo', value: 'ㄒㄧㄥˊ', plain: 'ㄒㄧㄥˊ', flags: [] }
			]
		});
		expect(readingLine(both, 'zh', hidden)).toBe('ㄒㄧㄥˊ');
		expect(readingLine(both, 'zh', (type) => type !== 'pinyin' && type !== 'bopomofo')).toBe('');
		const ja = result({
			kind: 'character',
			term: '下',
			readings: [
				{ type: 'on', value: 'カ', plain: 'か', flags: [] },
				{ type: 'romaji', value: 'ka', plain: 'ka', flags: [] }
			]
		});
		expect(readingLine(ja, 'ja', hidden)).toBe('On: カ');
	});
});

describe('otherForms', () => {
	it('lists the written forms other than the term, at most four', () => {
		const forms = ['學習', '学习', 'a', 'b', 'c', 'd'].map((text) => ({ text, flags: [] }));
		expect(otherForms(result({ term: '学习', forms }))).toEqual(['學習', 'a', 'b', 'c']);
	});

	it('hides search-only (sK) forms and keeps irregular or rare ones', () => {
		const forms = [
			{ text: '此れ', flags: ['rK'] },
			{ text: '此', flags: ['sK'] },
			{ text: '是れ', flags: ['sK'] },
			{ text: '之', flags: ['iK'] },
			{ text: '維', flags: [] }
		];
		expect(otherForms(result({ term: 'これ', forms }))).toEqual(['此れ', '之', '維']);
	});
});

describe('joinForms', () => {
	it('uses the Japanese list comma for Japanese and a middle dot for Chinese', () => {
		expect(joinForms(['為る', '爲る'], 'ja')).toBe('為る、爲る');
		expect(joinForms(['學習', '学習'], 'zh')).toBe('學習 · 学習');
	});
});

describe('frequencyLabel', () => {
	it('prefers the display value, else the rank with thousands separators', () => {
		expect(frequencyLabel({ packId: 1, packName: 'Jiten', rank: 12345 })).toBe('12,345');
		expect(frequencyLabel({ packId: 1, packName: 'Jiten', rank: 12345, display: '12k' })).toBe('12k');
	});
});

describe('dictionaryNames', () => {
	it('lists each source dictionary once, in order', () => {
		const r = result({ senses: [sense({}), sense({ dictionaryId: 2, dictionaryName: 'Other' }), sense({})] });
		expect(dictionaryNames(r)).toEqual(['JMdict', 'Other']);
	});
});

describe('shownSenses', () => {
	it('keeps only senses with glosses', () => {
		const r = result({ senses: [sense({ glosses: [] }), sense({ glosses: ['to do'] })] });
		expect(shownSenses(r)).toHaveLength(1);
	});

	it('labels a personal or group dictionary once and each corrected sense (#381)', () => {
		const r = result({
			senses: [
				sense({ glosses: ['to do'], corrected: 'server' }),
				sense({ glosses: ['to make'] }),
				sense({ dictionaryId: 2, dictionaryName: 'Mine', glosses: ['to act'], scope: 'personal' }),
				sense({
					dictionaryId: 2,
					dictionaryName: 'Mine',
					glosses: ['to try'],
					scope: 'personal',
					corrected: 'group'
				})
			]
		});
		const shown = shownSenses(r);
		expect(shown.map((s) => s.scopeKey)).toEqual([null, null, 'entry.page.scopePersonal', null]);
		expect(shown.map((s) => s.correctedKey)).toEqual([
			'entry.corrections.server',
			null,
			null,
			'entry.corrections.correctedGroup'
		]);
	});

	it('orders by the sense display rule: slang and vulgar units last, folded and marked (#345)', () => {
		const r = result({
			senses: [
				sense({
					dictionaryName: 'CC-CEDICT',
					glosses: ['fowl', 'chicken', '(slang) prostitute'],
					xrefs: ['雞']
				}),
				sense({ dictionaryName: 'CC-CEDICT', glosses: ['variant of 雞|鸡[ji1]'] })
			]
		});
		expect(shownSenses(r).map((s) => [s.glosses, s.mark, s.folded, s.xrefs])).toEqual([
			[['fowl', 'chicken'], null, false, ['雞']],
			[['variant of 雞|鸡[ji1]'], null, false, []],
			[['(slang) prostitute'], 'vulg', true, []]
		]);
	});
});

describe('shownSenses of a noun whose meanings differ in gender (Gehalt)', () => {
	it("names each meaning's article line where it changes", () => {
		const content = 'der Gehalt, die Gehalte';
		const salary = 'das Gehalt, die Gehälter';
		const r = result({
			term: 'Gehalt',
			readings: [
				{ type: 'article', value: content },
				{ type: 'article', value: salary }
			] as LookupResult['readings'],
			senses: [
				sense({ glosses: ['content'], tags: [`reading:${content}`] }),
				sense({ glosses: ['fraction'], tags: [`reading:${content}`] }),
				sense({ glosses: ['salary'], tags: [`reading:${salary}`, 'reading:ɡəˈhalt'] })
			]
		});
		const shown = shownSenses(r);
		expect(shown.map((s) => s.article)).toEqual([content, content, salary]);
		expect(shown.map((_, i) => articleShown(shown, i))).toEqual([true, false, true]);
	});
	it('names none for a noun of one article line', () => {
		const line = 'das Haus, die Häuser';
		const r = result({
			readings: [{ type: 'article', value: line }] as LookupResult['readings'],
			senses: [sense({ glosses: ['house'], tags: [`reading:${line}`] })]
		});
		expect(shownSenses(r).map((s) => s.article)).toEqual([null]);
	});
});

describe('shownSenses with a short sense (#373, #503)', () => {
	const r = result({
		senses: [
			sense({ glosses: ['to meet', 'to encounter'] }),
			sense({ glosses: ['to have (an accident)'] }),
			sense({
				dictionaryId: 2,
				dictionaryName: 'Short meanings',
				tags: ['short', 'reading:あう'],
				glosses: ['to meet']
			})
		]
	});

	it('keeps the dictionary order: the short meaning sits where its dictionary is, nothing folds', () => {
		const senses = shownSenses(r);
		expect(senses.map((s) => [s.dictionaryName, s.glosses, s.folded])).toEqual([
			['JMdict', ['to meet', 'to encounter'], false],
			['JMdict', ['to have (an accident)'], false],
			['Short meanings', ['to meet'], false]
		]);
		// The popup shows the top dictionary's senses; the short meanings follow behind "more".
		expect(firstVisible(senses)).toBe(2);
	});

	it('comes first when its dictionary is first in the order', () => {
		const first = result({ senses: [r.senses[2], r.senses[0], r.senses[1]] });
		const senses = shownSenses(first);
		expect(senses.map((s) => s.dictionaryName)).toEqual(['Short meanings', 'JMdict', 'JMdict']);
		expect(firstVisible(senses)).toBe(1);
	});

	it('shows no chip for the short tag', () => {
		expect(senseChips(sense({ tags: ['short', 'reading:あう'] }))).toEqual([]);
	});
});

describe('shownSenses: the dictionary order wins (#503)', () => {
	// 好き with a monolingual dictionary set first, JMdict second, the short meanings last.
	const r = result({
		senses: [
			sense({ dictionaryId: 3, dictionaryName: '大辞林', glosses: ['心がひかれること。'] }),
			sense({ dictionaryId: 1, glosses: ['liked', 'well-liked'] }),
			sense({ dictionaryId: 1, tags: ['arch'], glosses: ['old meaning'] }),
			sense({ dictionaryId: 2, dictionaryName: 'Short meanings', tags: ['short'], glosses: ['likeable'] })
		]
	});

	it('lists every unit in the order, a minor unit inside its own dictionary', () => {
		expect(shownSenses(r).map((s) => s.glosses[0])).toEqual([
			'心がひかれること。',
			'liked',
			'old meaning',
			'likeable'
		]);
	});

	it('shows only the top dictionary before "more"', () => {
		expect(firstVisible(shownSenses(r))).toBe(1);
	});

	it('marks the first sense of each dictionary', () => {
		expect(shownSenses(r).map((s) => s.dictionaryStart)).toEqual([true, true, false, true]);
	});

	it('names a dictionary at its first sense only once those shown span several dictionaries', () => {
		const senses = shownSenses(r);
		expect(senses.map((_, i) => dictionaryLabelShown(senses, i))).toEqual([true, true, false, true]);
		const top = senses.slice(0, firstVisible(senses));
		expect(top.map((_, i) => dictionaryLabelShown(top, i))).toEqual([false]);
	});

	it('shows at most three of the top dictionary', () => {
		const many = result({ senses: ['a', 'b', 'c', 'd'].map((g) => sense({ glosses: [g] })) });
		expect(firstVisible(shownSenses(many))).toBe(3);
	});
});

describe('firstVisible', () => {
	it('never shows a folded sense before "more"', () => {
		const ji = result({ senses: [sense({ glosses: ['fowl', '(slang) prostitute'] })] });
		expect(firstVisible(shownSenses(ji))).toBe(1);
		const many = result({ senses: ['a', 'b', 'c', 'd'].map((g) => sense({ glosses: [g] })) });
		expect(firstVisible(shownSenses(many))).toBe(3);
	});

	it('shows a vulgar-only entry as usual', () => {
		const only = result({ senses: [sense({ glosses: ['penis (vulgar)'] }), sense({ glosses: ['(slang) dick'] })] });
		expect(firstVisible(shownSenses(only))).toBe(2);
	});
});

describe('senseChips', () => {
	it('is the part of speech plus the tags except uk', () => {
		expect(senseChips(sense({ pos: ['vs-i', 'vt'], tags: ['uk', 'col'] }))).toEqual(['vs-i', 'vt', 'col']);
	});

	it('leaves out reading tags (#346)', () => {
		expect(senseChips(sense({ pos: ['n'], tags: ['reading:hē', 'col'] }))).toEqual(['n', 'col']);
	});

	it('leaves out antonym tags (#276: the word map shows them)', () => {
		expect(senseChips(sense({ pos: ['adj-i'], tags: ['ant:寒い', 'col'] }))).toEqual(['adj-i', 'col']);
	});

	it('shows a dialect tag as its label (#1041)', () => {
		expect(senseChips(sense({ pos: ['conj'], tags: ['dial:ksb'] }))).toEqual(['conj', 'Kansai dialect']);
	});

	it('leaves out the tags a mark chip says (#345)', () => {
		expect(
			senseChips(sense({ pos: ['n'], tags: ['sl', 'uk', 'derog', 'vulg', 'net-sl', 'm-sl', 'arch'] }))
		).toEqual(['n', 'arch']);
	});
});

describe('hasCjk', () => {
	it('finds Han or kana in a gloss', () => {
		expect(hasCjk('variant of 馬|马[ma3]')).toBe(true);
		expect(hasCjk('see する')).toBe(true);
		expect(hasCjk('ヘルプ')).toBe(true);
		expect(hasCjk('𠮷')).toBe(true);
		expect(hasCjk('to do; to perform')).toBe(false);
	});
});

describe('parseXref', () => {
	it('splits a JMdict xref into headword, reading and sense number', () => {
		expect(parseXref('歯・は・1')).toEqual({ headword: '歯', reading: 'は', senseNo: 1 });
		expect(parseXref('選ばれし者・えらばれしもの')).toEqual({ headword: '選ばれし者', reading: 'えらばれしもの' });
		expect(parseXref('五刑・2')).toEqual({ headword: '五刑', senseNo: 2 });
		expect(parseXref('た・1')).toEqual({ headword: 'た', senseNo: 1 });
	});

	it('keeps a plain headword as it is', () => {
		expect(parseXref('漢詩')).toEqual({ headword: '漢詩' });
		expect(parseXref('お願いします')).toEqual({ headword: 'お願いします' });
	});
});

describe('moreLabel', () => {
	it('counts what is hidden, singular and plural', () => {
		expect(moreLabel(1, 'sense')).toBe('Show 1 more sense');
		expect(moreLabel(4, 'entry')).toBe('Show 4 more entries');
	});
});

describe('levelChips (#102)', () => {
	it('one chip per scheme, in result order, none for []', () => {
		const r = {
			levels: [
				{ scheme: 'HSK', level: '3' },
				{ scheme: 'TOCFL', level: 'B1' }
			]
		} as LookupResult;
		expect(levelChips(r)).toEqual(['HSK 3', 'TOCFL B1']);
		expect(levelChips({ levels: [] } as unknown as LookupResult)).toEqual([]);
		// A level named with its scheme's word (the bundled "HSK 3.0 (words)" has levels "HSK 1"…) is not repeated.
		expect(levelChips({ levels: [{ scheme: 'HSK 3.0 (words)', level: 'HSK 6' }] } as LookupResult)).toEqual([
			'HSK 6'
		]);
		expect(levelChips({ levels: [{ scheme: 'JLPT kanji', level: 'N3' }] } as LookupResult)).toEqual([
			'JLPT kanji N3'
		]);
		// An older server sends no levels.
		expect(levelChips({} as LookupResult)).toEqual([]);
		// A pack whose manifest name is too long for a chip shows its short name (ko-levels, #209).
		expect(
			levelChips({
				levels: [{ scheme: 'Korean levels (Basic Korean Dictionary, not TOPIK)', level: 'Beginner' }]
			} as LookupResult)
		).toEqual(['Korean Beginner']);
	});
});

describe('popupStress (#719)', () => {
	const A = '\u0301';
	const stress = (...values: string[]) => values.map((value) => ({ type: 'stress', value, plain: '', flags: [] }));

	it('draws the one stressed spelling of the headword, and names an inflected form with its stress', () => {
		const r = result({
			term: 'книга',
			readings: stress(`кни${A}га`),
			matched: 'Книгами',
			stressed: [{ text: `Кни${A}гами`, reason: 'instrumental plural' }]
		});
		expect(popupStress(r, 'ru')).toEqual({
			head: `кни${A}га`,
			spellings: [],
			forms: [{ text: `Кни${A}гами`, reason: 'instrumental plural' }]
		});
	});

	it('lists several stressed spellings and draws none', () => {
		const r = result({ term: 'замок', readings: stress(`за${A}мок`, `замо${A}к`), matched: 'замок' });
		expect(popupStress(r, 'ru')).toEqual({ head: null, spellings: [`за${A}мок`, `замо${A}к`], forms: [] });
	});

	it('leaves out a stressed form of another spelling, and is null outside Russian', () => {
		const r = result({
			term: 'ещё',
			readings: stress('ещё'),
			matched: 'еще',
			stressed: [{ text: 'ещё', reason: '' }]
		});
		expect(popupStress(r, 'ru')).toEqual({ head: null, spellings: [], forms: [] });
		expect(popupStress(r, 'de')).toBeNull();
	});
});
