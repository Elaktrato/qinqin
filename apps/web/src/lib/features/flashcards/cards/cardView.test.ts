import { describe, expect, it } from 'vitest';

import type { Entry, Reading, SenseGroup, SenseView, Sentence } from '#lib/api/types.ts';
import { dictionaryPrefs } from '#lib/workspace/dictionaryPrefs.ts';
import { buildVocabFaces, cardDictionaries, cardSenses, withShownWritten } from './cardView';

function reading(type: string, value: string, ord = 0): Reading {
	return { type, value, plain: value, ord };
}

function sense(dictionaryName: string, gloss: string, dictionaryId = 1): SenseView {
	return {
		dictionaryId,
		dictionaryName,
		packId: 'test-pack',
		license: 'CC BY-SA',
		attribution: 'Test dictionary',
		gloss
	};
}

function plain(text: string): { text: string; mark: null } {
	return { text, mark: null };
}

function group(dictionaryName: string, glosses: string[], dictionaryId = 1): SenseGroup {
	return {
		dictionaryId,
		dictionaryName,
		packId: 'test-pack',
		license: 'CC BY-SA',
		attribution: 'Test dictionary',
		pos: [],
		tags: [],
		glosses,
		xrefs: []
	};
}

function sentence(hanzi: string, id = 1): Sentence {
	return {
		id,
		entryId: 1,
		sourcePack: 'test-pack',
		userId: null,
		hanzi,
		pinyin: '',
		translation: ''
	};
}

function entry(overrides: Partial<Entry> = {}): Entry {
	return {
		id: 1,
		language: 'zh',
		kind: 'word',
		written: '你好',
		readings: [reading('pinyin', 'nǐ hǎo')],
		attrs: {},
		radicalId: null,
		badges: [],
		variants: [],
		sentences: [],
		senses: [],
		...overrides
	};
}

describe('buildVocabFaces: Russian stress (#719)', () => {
	it('draws the stress in the word, never as a reading row', () => {
		const faces = buildVocabFaces(
			entry({ language: 'ru', written: 'книга', readings: [reading('stress', 'кни\u0301га')] }),
			null,
			'ru'
		);
		expect(faces.front.stressed).toBe('кни\u0301га');
		expect(faces.back.stressed).toBe('кни\u0301га');
		expect(faces.front.readings).toEqual([]);
		expect(faces.back.readings).toEqual([]);
		expect(faces.front.written).toBe('книга');
	});

	it('draws none for two stresses of one spelling', () => {
		const faces = buildVocabFaces(
			entry({
				language: 'ru',
				written: 'замок',
				readings: [reading('stress', 'за\u0301мок'), reading('stress', 'замо\u0301к')]
			}),
			null,
			'ru'
		);
		expect(faces.front.stressed).toBeNull();
	});
});

describe('buildVocabFaces: a German noun whose meanings differ in gender (Gehalt)', () => {
	const gehalt = entry({
		language: 'de',
		written: 'Gehalt',
		readings: [reading('article', 'der Gehalt, die Gehalte'), reading('article', 'das Gehalt, die Gehälter', 1)],
		senseGroups: [
			{ ...group('Wiktionary', ['content']), tags: ['reading:der Gehalt, die Gehalte'] },
			{ ...group('Wiktionary', ['salary']), tags: ['reading:das Gehalt, die Gehälter'] }
		]
	});
	it('shows both article lines unpinned, and only the pinned line with its meanings', () => {
		expect(buildVocabFaces(gehalt, null, 'de').front.readings.map((r) => r.value)).toEqual([
			'der Gehalt, die Gehalte',
			'das Gehalt, die Gehälter'
		]);
		const pinned = buildVocabFaces(gehalt, null, 'de', 'das Gehalt, die Gehälter');
		expect(pinned.front.readings.map((r) => r.value)).toEqual(['das Gehalt, die Gehälter']);
		expect(JSON.stringify(pinned.back)).toContain('salary');
		expect(JSON.stringify(pinned.back)).not.toContain('content');
	});
});

describe('buildVocabFaces', () => {
	it('blanks the written form in the sentence on both faces', () => {
		const faces = buildVocabFaces(entry(), sentence('你好世界'), 'zh');

		expect(faces.front.sentenceLines).toEqual(['____世界']);
		expect(faces.back.sentenceLines).toEqual(['____世界']);
		expect(faces.front.written).toBe('你好');
		expect(faces.back.written).toBe('你好');
	});

	it('keeps the sentence unchanged when it does not contain the word', () => {
		const faces = buildVocabFaces(entry(), sentence('再见世界'), 'zh');

		expect(faces.front.sentenceLines).toEqual(['再见世界']);
		expect(faces.back.sentenceLines).toEqual(['再见世界']);
	});

	it('has no sentence lines when there is no sentence', () => {
		const faces = buildVocabFaces(entry(), null, 'zh');

		expect(faces.front.sentenceLines).toEqual([]);
		expect(faces.back.sentenceLines).toEqual([]);
	});

	it('preserves every reading in its existing order and type', () => {
		const faces = buildVocabFaces(
			entry({
				readings: [
					reading('pinyin', 'nǐ hǎo', 0),
					reading('bopomofo', 'ㄋㄧˇ ㄏㄠˇ', 1),
					reading('pack-extended', 'ni hao', 2)
				]
			}),
			null,
			'zh'
		);

		const expected = [
			{ type: 'pinyin', value: 'nǐ hǎo' },
			{ type: 'bopomofo', value: 'ㄋㄧˇ ㄏㄠˇ' },
			{ type: 'pack-extended', value: 'ni hao' }
		];
		expect(faces.front.readings).toEqual(expected);
		expect(faces.back.readings).toEqual(expected);
	});

	it('groups glosses by dictionary in first-seen order and dedupes names', () => {
		const faces = buildVocabFaces(
			entry({
				senses: [
					sense('Alpha', 'hello', 1),
					sense('Beta', 'hi', 2),
					sense('Alpha', 'how do you do', 1),
					sense('Gamma', 'greetings', 3),
					sense('Beta', 'hey', 2)
				]
			}),
			null,
			'zh'
		);

		expect(faces.back.glosses).toEqual([
			{ dictionaryName: 'Alpha', glosses: [plain('hello'), plain('how do you do')] },
			{ dictionaryName: 'Beta', glosses: [plain('hi'), plain('hey')] },
			{ dictionaryName: 'Gamma', glosses: [plain('greetings')] }
		]);
		expect(faces.back.folded).toEqual([]);
	});

	it('shows the person’s own dictionary names in their order (#397)', () => {
		const prefs = dictionaryPrefs({
			settings: { dictionaryOrder: [3, 1], dictionaryNames: { '1': 'Everyday' } }
		} as never);
		const faces = buildVocabFaces(
			entry({ senses: [sense('Alpha', 'hello', 1), sense('Beta', 'hi', 2), sense('Gamma', 'greetings', 3)] }),
			null,
			'zh',
			undefined,
			prefs
		);
		expect(faces.back.glosses.map((g) => g.dictionaryName)).toEqual(['Gamma', 'Everyday', 'Beta']);
		// Grouped senses (the entry's senseGroups) follow the same names and order.
		const grouped = buildVocabFaces(
			entry({ senseGroups: [group('Alpha', ['hello'], 1), group('Gamma', ['greetings'], 3)] }),
			null,
			'zh',
			undefined,
			prefs
		);
		expect(grouped.back.glosses.map((g) => g.dictionaryName)).toEqual(['Gamma', 'Everyday']);
	});

	it('folds slang and vulgar glosses behind the others (#345, senses/display.json)', () => {
		const groups: SenseGroup[] = [
			group('CC-CEDICT', ['fowl', 'chicken', 'CL:隻|只[zhi1]', '(slang) prostitute']),
			group('CC-CEDICT', ['variant of 雞|鸡[ji1]'])
		];
		const faces = buildVocabFaces(entry({ written: '鸡', senseGroups: groups }), null, 'zh');
		expect(faces.back.glosses).toEqual([
			{
				dictionaryName: 'CC-CEDICT',
				glosses: [plain('fowl'), plain('chicken'), plain('CL:隻|只[zhi1]'), plain('variant of 雞|鸡[ji1]')]
			}
		]);
		expect(faces.back.folded).toEqual([
			{ dictionaryName: 'CC-CEDICT', glosses: [{ text: '(slang) prostitute', mark: 'vulg' }] }
		]);
	});

	it("shows only the pinned reading's meanings, minor lines last (#346)", () => {
		const groups: SenseGroup[] = [
			{ ...group('CC-CEDICT', ['surname Mao']), tags: ['reading:Máo'] },
			{ ...group('CC-CEDICT', ['cat (CL:隻|只[zhi1])', '(dialect) to hide oneself']), tags: ['reading:māo'] },
			{ ...group('CC-CEDICT', ['used in 貓腰|猫腰[mao2 yao1]']), tags: ['reading:máo'] }
		];
		const cat = entry({ written: '猫', senseGroups: groups });
		expect(buildVocabFaces(cat, null, 'zh', 'māo').back.glosses).toEqual([
			{
				dictionaryName: 'CC-CEDICT',
				glosses: [plain('cat (CL:隻|只[zhi1])'), plain('(dialect) to hide oneself')]
			}
		]);
		expect(buildVocabFaces(cat, null, 'zh').back.glosses[0].glosses.map((g) => g.text)).toEqual([
			'cat (CL:隻|只[zhi1])',
			'(dialect) to hide oneself',
			'surname Mao',
			'used in 貓腰|猫腰[mao2 yao1]'
		]);
	});

	it('shows a vulgar-only word unfolded, marked', () => {
		const faces = buildVocabFaces(
			entry({ written: '鸡巴', senseGroups: [group('CC-CEDICT', ['dick', 'penis (vulgar)'])] }),
			null,
			'zh'
		);
		expect(faces.back.glosses).toEqual([
			{
				dictionaryName: 'CC-CEDICT',
				glosses: [
					{ text: 'dick', mark: 'vulg' },
					{ text: 'penis (vulgar)', mark: 'vulg' }
				]
			}
		]);
		expect(faces.back.folded).toEqual([]);
	});

	it('shows every dictionary open, a short meanings pack in its place (#373, #503)', () => {
		const short = {
			...group('Short meanings (JLPT words, Waller via OpenJLPT)', ['to meet'], 2),
			tags: ['short', 'reading:あう']
		};
		const faces = buildVocabFaces(
			entry({
				language: 'ja',
				written: '会う',
				senseGroups: [
					group('JMdict', ['to meet', 'to encounter']),
					group('JMdict', ['to have (an accident)']),
					short
				]
			}),
			null,
			'ja'
		);
		expect(faces.back.glosses).toEqual([
			{
				dictionaryName: 'JMdict',
				glosses: [plain('to meet'), plain('to encounter'), plain('to have (an accident)')]
			},
			{ dictionaryName: 'Short meanings (JLPT words, Waller via OpenJLPT)', glosses: [plain('to meet')] }
		]);
		expect(faces.back.folded).toEqual([]);
		// A card pinned to another reading drops the short line of the first.
		const pinned = buildVocabFaces(
			entry({
				language: 'ja',
				written: '会う',
				senseGroups: [
					{ ...group('JMdict', ['to meet']), tags: ['reading:あう'] },
					{ ...group('JMdict', ['x']), tags: ['reading:おう'] },
					short
				]
			}),
			null,
			'ja',
			'おう'
		);
		expect(pinned.back.glosses).toEqual([{ dictionaryName: 'JMdict', glosses: [plain('x')] }]);
		expect(pinned.back.folded).toEqual([]);
	});

	it("follows the person's order over a short pack, every dictionary open under its name (#503)", () => {
		const groups: SenseGroup[] = [
			group('JMdict', ['liked', 'well-liked'], 1),
			{ ...group('Short meanings', ['likeable'], 2), tags: ['short'] },
			{ ...group('JMdict', ['old meaning'], 1), tags: ['arch'] },
			group('大辞林', ['心がひかれること。'], 3)
		];
		const prefs = dictionaryPrefs({ settings: { dictionaryOrder: [3, 1, 2] } } as never);
		const faces = buildVocabFaces(
			entry({ language: 'ja', written: '好き', senseGroups: groups }),
			null,
			'ja',
			undefined,
			prefs
		);
		expect(faces.back.glosses).toEqual([
			{ dictionaryName: '大辞林', glosses: [plain('心がひかれること。')] },
			{ dictionaryName: 'JMdict', glosses: [plain('liked'), plain('well-liked'), plain('old meaning')] },
			{ dictionaryName: 'Short meanings', glosses: [plain('likeable')] }
		]);
		expect(faces.back.folded).toEqual([]);
	});

	it('shows only the meanings in the language of the first dictionary in the order, others when it has none', () => {
		const view = {
			dictionaries: [
				{ id: 1, glossLanguage: 'en' },
				{ id: 2, glossLanguage: 'de' }
			],
			language: 'en'
		};
		const daxue = entry({
			senseGroups: [group('HanDeDict', ['Universität'], 2), group('CC-CEDICT', ['university'], 1)]
		});
		const names = (prefs: ReturnType<typeof dictionaryPrefs>, e = daxue, pinned?: string) =>
			buildVocabFaces(e, null, 'zh', pinned, prefs).back.glosses.map((g) => g.dictionaryName);
		// An English learner (the default order: English first) sees CC-CEDICT alone; the entry page keeps both.
		expect(names(dictionaryPrefs(null, view))).toEqual(['CC-CEDICT']);
		// Their own order wins: HanDeDict first shows the German meanings alone.
		expect(names(dictionaryPrefs({ settings: { dictionaryOrder: [2, 1] } } as never, view))).toEqual(['HanDeDict']);
		// A word only the German dictionary has keeps its German meanings.
		const deOnly = entry({ senseGroups: [group('HanDeDict', ['Sonderwort'], 2)] });
		expect(names(dictionaryPrefs(null, view), deOnly)).toEqual(['HanDeDict']);
		// A pinned reading that only the German dictionary explains is not left blank.
		const pinned = entry({
			senseGroups: [
				{ ...group('CC-CEDICT', ['to be'], 1), tags: ['reading:shì'] },
				{ ...group('HanDeDict', ['Markt'], 2), tags: ['reading:shí'] }
			]
		});
		expect(names(dictionaryPrefs(null, view), pinned, 'shí')).toEqual(['HanDeDict']);
		expect(names(dictionaryPrefs(null, view), pinned, 'shì')).toEqual(['CC-CEDICT']);
	});

	it('leaves out the dictionaries the workspace hides and those off in lookups; all of them if nothing would be left (#503)', () => {
		const senses = [sense('Alpha', 'hello', 1), sense('Beta', 'hi', 2), sense('Gamma', 'greetings', 3)];
		const view = {
			...dictionaryPrefs({ settings: { lookupHiddenDictionaries: [2] } } as never),
			hidden: new Set([3])
		};
		expect(
			buildVocabFaces(entry({ senses }), null, 'zh', undefined, view).back.glosses.map((g) => g.dictionaryName)
		).toEqual(['Alpha']);
		const all = {
			...dictionaryPrefs({ settings: { lookupHiddenDictionaries: [1, 2] } } as never),
			hidden: new Set([3])
		};
		expect(
			buildVocabFaces(entry({ senses }), null, 'zh', undefined, all).back.glosses.map((g) => g.dictionaryName)
		).toEqual(['Alpha', 'Beta', 'Gamma']);
	});

	it('carries the structured content of a rich gloss (#503)', () => {
		const rich = { glosses: [[{ tag: 'span', style: ['bold'], content: ['好き'] }, 'な人']] };
		const faces = buildVocabFaces(
			entry({ language: 'ja', senseGroups: [{ ...group('大辞林', ['好きな人'], 3), rich }] }),
			null,
			'ja'
		);
		expect(faces.back.glosses[0].glosses[0].rich).toEqual([
			{ tag: 'span', style: ['bold'], content: ['好き'] },
			'な人'
		]);
		expect(faces.back.glosses[0].glosses[0].text).toBe('好きな人');
	});

	it('produces the same card for different languages', () => {
		const japanese = entry({
			language: 'ja',
			written: '食べる',
			readings: [reading('kana', 'たべる'), reading('romaji', 'taberu', 1)],
			senses: [sense('JMdict', 'to eat', 4)]
		});
		const example = sentence('ご飯を食べる');

		expect(buildVocabFaces(japanese, example, 'ja')).toEqual(buildVocabFaces(japanese, example, 'zh'));
	});

	it('blanks every occurrence of a multi-character word', () => {
		const faces = buildVocabFaces(entry({ written: '好' }), sentence('你好，好久不见'), 'zh');

		expect(faces.front.sentenceLines).toEqual(['你____，____久不见']);
	});

	it('does not blank a one-kana headword inside other words (の in この)', () => {
		const faces = buildVocabFaces(entry({ written: 'の' }), sentence('この本は私の本です'), 'ja');

		expect(faces.front.sentenceLines).toEqual(['この本は私の本です']);
	});

	it('still blanks a longer kana headword (こと)', () => {
		const faces = buildVocabFaces(entry({ written: 'こと' }), sentence('見たことがある'), 'ja');

		expect(faces.front.sentenceLines).toEqual(['見た____がある']);
	});

	it('does not inject blanks when the written form is empty', () => {
		const faces = buildVocabFaces(entry({ written: '' }), sentence('你好世界'), 'zh');

		expect(faces.front.sentenceLines).toEqual(['你好世界']);
	});
});

describe('buildVocabFaces for a character', () => {
	const kanji = entry({
		kind: 'character',
		language: 'ja',
		written: '学',
		readings: [reading('on', 'ガク'), reading('kun', 'まな.ぶ', 1), reading('on', 'ガッ', 2)],
		senses: [sense('KANJIDIC', 'study')]
	});

	it('shows the glyph alone on the front', () => {
		const { front } = buildVocabFaces(kanji, sentence('学校'), 'ja');
		expect(front).toEqual({ written: '学', stressed: null, readings: [], sentenceLines: [] });
	});

	it('puts every reading on the back, grouped by type, with the glosses', () => {
		const { back } = buildVocabFaces(kanji, null, 'ja');
		expect(back.readings.map((r) => r.value)).toEqual(['ガク', 'ガッ', 'まな.ぶ']);
		expect(back.glosses).toEqual([{ dictionaryName: 'KANJIDIC', glosses: [plain('study')] }]);
	});

	it('keeps a word back equal to its front readings', () => {
		const faces = buildVocabFaces(entry(), null, 'zh');
		expect(faces.back.readings).toEqual(faces.front.readings);
	});
});

describe('withShownWritten', () => {
	const inu: Entry = {
		id: 1,
		language: 'ja',
		kind: 'word',
		written: '犬',
		readings: [{ type: 'kana', value: 'いぬ', plain: 'いぬ', ord: 0 }],
		senses: [],
		sentences: [],
		variants: [],
		badges: [],
		attrs: {},
		radicalId: null
	};

	it('a starter-copied いぬ card shows いぬ on its front', () => {
		const shown = withShownWritten(inu, 'いぬ');
		expect(shown.written).toBe('いぬ');
		expect(buildVocabFaces(shown, null, 'ja').front.written).toBe('いぬ');
	});

	it('keeps the entry when there is no snapshot, a kanji snapshot or a kana that is no reading', () => {
		expect(withShownWritten(inu, undefined)).toBe(inu);
		expect(withShownWritten(inu, '狗').written).toBe('犬');
		expect(withShownWritten(inu, 'ねこ').written).toBe('犬');
	});
});

describe('cardDictionaries (#503)', () => {
	const ws = (id: number, settings: Record<string, unknown>) =>
		({ id, language: 'ja', name: '', settings, updatedAt: 't' }) as never;

	it("reads the card's own workspace, else the current one", () => {
		const own = ws(2, { dictionaryOrder: [5], hiddenDictionaries: [7], lookupHiddenDictionaries: [8] });
		const current = ws(1, { dictionaryOrder: [9] });
		const view = cardDictionaries([current, own], 2, current);
		expect(view.order).toEqual([5]);
		expect([...(view.hidden ?? [])]).toEqual([7]);
		expect([...view.lookupHidden]).toEqual([8]);
		expect(cardDictionaries([current, own], null, current).order).toEqual([9]);
		expect(cardDictionaries([current], 4, current).order).toEqual([9]);
	});

	it('gives the senses of a card in the order, renamed, hidden ones left out', () => {
		const view = cardDictionaries(
			[ws(1, { dictionaryOrder: [2], dictionaryNames: { '1': 'Mine' }, hiddenDictionaries: [3] })],
			1,
			null
		);
		const e = entry({ senses: [sense('Alpha', 'hello', 1), sense('Beta', 'hi', 2), sense('Gamma', 'yo', 3)] });
		expect(cardSenses(e, view).map((s) => s.dictionaryName)).toEqual(['Beta', 'Mine']);
	});
});
