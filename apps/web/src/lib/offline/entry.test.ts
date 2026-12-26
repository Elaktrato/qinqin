import 'fake-indexeddb/auto';
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/offline/search.json';
import type { OverlayItem } from '#lib/api/offline.ts';
import { offlineDbWith } from '#lib/testing/offlineDb.ts';
import { offlineEntry } from './entry';

const linked = {
	id: 3,
	language: 'zh',
	name: 'Personal list',
	scope: 'personal' as const,
	lines: [
		'["e",1000,"word",0,false,{},[["学",[],0],["學",["trad"],0]],[["pinyin","xué","xue",[],0]]]',
		'["s",1000,0,["v"],["tag1"],["to learn","to study"],["學習"],"{\\"content\\":\\"x\\"}"]',
		'["s",1000,1,[],[],["-ology"],[],""]',
		'["l",1000,1001,"variant"]',
		'["l",1000,1002,"radical"]',
		'["e",1001,"word",0,false,{},[["斈",[],0]],[["pinyin","xué","xue",[],0]]]',
		'["s",1001,0,[],[],["variant of 学"],[],""]',
		'["e",1002,"character",0,false,{"strokes":"3"},[["子",[],0]],[["pinyin","zǐ","zi",[],0]]]',
		'["s",1002,0,[],[],["child"],[],""]'
	]
};

describe('offlineEntry (lib/offline/entry.ts)', () => {
	it('answers the GET /api/entries/{id} shape from the kept rows, marked offline, without sentences or badges', async () => {
		const db = await offlineDbWith([...fixture.dictionaries, linked]);
		const e = await offlineEntry(db, 1000, 5);
		expect(e).toEqual({
			id: 1000,
			language: 'zh',
			kind: 'word',
			written: '学',
			readings: [{ type: 'pinyin', value: 'xué', plain: 'xue', ord: 0 }],
			attrs: {},
			radicalId: 1002,
			badges: [],
			variants: [
				{
					id: 1001,
					language: 'zh',
					kind: 'word',
					written: '斈',
					readings: [{ type: 'pinyin', value: 'xué', plain: 'xue', ord: 0 }],
					attrs: {},
					radicalId: null
				}
			],
			sentences: [],
			senses: [
				{
					dictionaryId: 3,
					dictionaryName: 'Personal list',
					packId: 'zh-fixture',
					license: 'CC0-1.0',
					attribution: 'tests',
					gloss: 'to learn'
				},
				{
					dictionaryId: 3,
					dictionaryName: 'Personal list',
					packId: 'zh-fixture',
					license: 'CC0-1.0',
					attribution: 'tests',
					gloss: 'to study'
				},
				{
					dictionaryId: 3,
					dictionaryName: 'Personal list',
					packId: 'zh-fixture',
					license: 'CC0-1.0',
					attribution: 'tests',
					gloss: '-ology'
				}
			],
			forms: [
				{ text: '学', flags: [] },
				{ text: '學', flags: ['trad'] }
			],
			senseGroups: [
				{
					dictionaryId: 3,
					dictionaryName: 'Personal list',
					packId: 'zh-fixture',
					license: 'CC0-1.0',
					attribution: 'tests',
					pos: ['v'],
					tags: ['tag1'],
					glosses: ['to learn', 'to study'],
					xrefs: ['學習'],
					rich: { content: 'x' },
					scope: 'personal'
				},
				{
					dictionaryId: 3,
					dictionaryName: 'Personal list',
					packId: 'zh-fixture',
					license: 'CC0-1.0',
					attribution: 'tests',
					pos: [],
					tags: [],
					glosses: ['-ology'],
					xrefs: [],
					scope: 'personal'
				}
			],
			characters: [],
			pictureTargets: ['学', '學'],
			offline: true
		});
	});

	it("lists a word's characters from the kept character entries", async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const e = await offlineEntry(db, 1, null);
		expect(e?.written).toBe('中国');
		expect(e?.characters).toEqual([
			{
				id: 2,
				written: '中',
				reading: { type: 'pinyin', value: 'zhōng' },
				gloss: 'middle',
				radical: null,
				strokes: 0,
				levels: []
			}
		]);
	});

	it("names each sense's gloss language from its kept record; a character's meaning prefers the interface language", async () => {
		// A Chinese–Spanish dictionary installed before the English one: both have 学 (a word) and 子 (a character).
		const spanish = {
			id: 8,
			language: 'zh',
			glossLanguage: 'es',
			lines: [
				'["e",200,"word",0,false,{},[["学子",[],0]],[["pinyin","xuézǐ","xuezi",[],0]]]',
				'["s",200,0,[],[],["estudiante"],[],""]',
				'["e",1002,"character",0,false,{},[["子",[],0]],[["pinyin","zǐ","zi",[],0]]]',
				'["s",1002,0,[],[],["niño"],[],""]'
			]
		};
		const english = {
			id: 9,
			language: 'zh',
			glossLanguage: 'en',
			lines: [
				'["e",200,"word",0,false,{},[["学子",[],0]],[["pinyin","xuézǐ","xuezi",[],0]]]',
				'["s",200,0,[],[],["student"],[],""]',
				'["e",1002,"character",0,false,{},[["子",[],0]],[["pinyin","zǐ","zi",[],0]]]',
				'["s",1002,0,[],[],["child"],[],""]'
			]
		};
		const db = await offlineDbWith([spanish, english]);
		const e = (await offlineEntry(db, 200, null, 'en'))!;
		expect(e.senses.map((s) => [s.gloss, s.glossLanguage])).toEqual([
			['estudiante', 'es'],
			['student', 'en']
		]);
		expect(e.senseGroups?.map((g) => g.glossLanguage)).toEqual(['es', 'en']);
		const meaningOfZi = async (language: string) =>
			(await offlineEntry(db, 200, null, language))?.characters?.find((c) => c.written === '子')?.gloss;
		expect(await meaningOfZi('en')).toBe('child');
		expect(await meaningOfZi('es')).toBe('niño');
		// Another interface language: English before the rest.
		expect(await meaningOfZi('ja')).toBe('child');
		// A record kept before it named its language: no glossLanguage on its senses.
		const old = await offlineDbWith([{ ...english, glossLanguage: undefined }]);
		expect((await offlineEntry(old, 200, null, 'en'))!.senses[0]).not.toHaveProperty('glossLanguage');
	});

	it('is null for an entry no kept dictionary has', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		expect(await offlineEntry(db, 9999, 5)).toBeNull();
	});

	it("layers the signed-in person's overlay in order and labels what it changed", async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const items: OverlayItem[] = [
			{
				id: 11,
				entryId: 5,
				kind: 'reading',
				groupId: null,
				groupName: null,
				patch: {
					readings: [
						{ type: 'pinyin', value: 'hǎo' },
						{ type: 'pinyin', value: 'hào' }
					]
				},
				decidedAt: ''
			},
			{
				id: 12,
				entryId: 5,
				kind: 'meaning',
				groupId: 7,
				groupName: 'Class 2b',
				patch: { sense: { dictionaryId: 1, ord: 0, pos: ['adj'], glosses: ['fine'] } },
				decidedAt: ''
			},
			{
				id: 13,
				entryId: 5,
				kind: 'meaning',
				groupId: null,
				groupName: null,
				patch: { sense: { dictionaryId: 1, ord: -1, pos: [], glosses: ['to like'] } },
				decidedAt: ''
			},
			{
				id: 14,
				entryId: 5,
				kind: 'example',
				groupId: null,
				groupName: null,
				patch: { example: { text: '你好', translation: 'hello' } },
				decidedAt: ''
			},
			{
				id: 15,
				entryId: 5,
				kind: 'meaning',
				groupId: null,
				groupName: null,
				patch: { sense: { dictionaryId: 99, ord: 0, pos: [], glosses: ['skipped'] } },
				decidedAt: ''
			}
		];
		await db.putCorrections({ language: 'zh', userId: 5, body: JSON.stringify(items), items, fetchedAt: '' });
		const e = (await offlineEntry(db, 5, 5))!;
		expect(e.readings).toEqual([
			{ type: 'pinyin', value: 'hǎo', plain: 'hao', ord: 0 },
			{ type: 'pinyin', value: 'hào', plain: 'hào', ord: 1 }
		]);
		expect(e.senseGroups?.map((g) => [g.glosses, g.corrected, g.correctionId])).toEqual([
			[['fine'], 'group', 12],
			[['to like'], 'server', 13]
		]);
		expect(e.senses.map((s) => s.gloss)).toEqual(['fine', 'to like']);
		expect(e.corrections).toEqual([
			{ id: 11, kind: 'reading', group: null },
			{ id: 12, kind: 'meaning', group: { id: 7, name: 'Class 2b' } },
			{ id: 13, kind: 'meaning', group: null },
			{ id: 14, kind: 'example', group: null, example: { text: '你好', translation: 'hello' } }
		]);
		// Another person never sees it.
		const other = (await offlineEntry(db, 5, 6))!;
		expect(other.senses.map((s) => s.gloss)).toEqual(['good', 'well']);
		expect(other.corrections).toBeUndefined();
	});
});
