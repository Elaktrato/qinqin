import 'fake-indexeddb/auto';
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/offline/longest-match.json';
import searchFixture from '../../../../../docs/contracts/offline/search.json';
import jaRules from '../../../../../docs/contracts/lemma/ja.rules.json?raw';
import type { OverlayItem } from '#lib/api/offline.ts';
import { offlineDbWith } from '#lib/testing/offlineDb.ts';
import { LemmaTable } from './lemma';
import { offlineLookup } from './longestMatch';

const ja = LemmaTable.parse(jaRules);
const rulesOf = (lang: string) => (lang === 'ja' ? ja : null);

describe('docs/contracts/offline/longest-match.json (offlineLookup = lookup.Service.Lookup)', () => {
	const db = offlineDbWith(fixture.dictionaries);
	for (const c of fixture.cases as {
		name: string;
		lang: string;
		text: string;
		offset: number;
		kinds?: string[];
		expect: unknown[];
	}[]) {
		it(c.name, async () => {
			const got = await offlineLookup(await db, {
				lang: c.lang,
				text: c.text,
				offset: c.offset,
				kinds: c.kinds,
				rules: rulesOf(c.lang),
				userId: null
			});
			expect(
				got.map((r) => ({
					entryId: r.entryId,
					term: r.term,
					reading: r.reading,
					matched: r.matched,
					start: r.start,
					end: r.end,
					reasons: r.reasons,
					tags: r.tags
				}))
			).toEqual(c.expect);
		});
	}
});

describe('offlineLookup', () => {
	it('answers the GET /api/lookup shape, marked offline, without frequencies or levels', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const [r] = await offlineLookup(db, { lang: 'ja', text: '飲んだ', offset: 0, rules: ja, userId: null });
		expect(r).toEqual({
			entryId: 25,
			kind: 'word',
			term: '飲む',
			reading: 'のむ',
			forms: [{ text: '飲む', flags: [] }],
			readings: [{ type: 'kana', value: 'のむ', plain: 'のむ', flags: [] }],
			matched: '飲んだ',
			start: 0,
			end: 3,
			reasons: ['past'],
			tags: [],
			frequencies: [],
			senses: [
				{
					dictionaryId: 2,
					dictionaryName: 'Dict ja-fixture',
					pos: ['v5m'],
					tags: [],
					glosses: ['to drink'],
					xrefs: [],
					// The fixture's record names no meaning language (one kept before contract 191).
					glossLanguage: ''
				}
			],
			pri: 92,
			levels: [],
			offline: true
		});
	});

	it('without a rule table matches surface forms only', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		expect(await offlineLookup(db, { lang: 'ja', text: '飲んだ', offset: 0, rules: null, userId: null })).toEqual(
			[]
		);
		expect(
			(await offlineLookup(db, { lang: 'ja', text: '食べる', offset: 0, rules: null, userId: null })).map(
				(r) => r.entryId
			)
		).toEqual([13, 34]);
	});

	it('reads Korean text as written: the initials and romanization keys of the form index are search-only (#209)', async () => {
		const db = await offlineDbWith(searchFixture.dictionaries);
		const look = async (text: string) =>
			(await offlineLookup(db, { lang: 'ko', text, offset: 0, rules: null, userId: null })).map((r) => r.entryId);
		expect(await look('사람')).toHaveLength(1);
		expect(await look('ㅅㄹ')).toEqual([]);
		expect(await look('saram')).toEqual([]);
	});

	it("reads a typographic apostrophe as the dictionaries write it in a language with elision (l’uomo: l')", async () => {
		const db = await offlineDbWith([
			{
				id: 9,
				language: 'it',
				lines: ['["e",1,"word",0,false,{},[["l\'",[],0]],[]]', '["s",1,0,[],[],["the"],[],""]']
			}
		]);
		const look = async (lang: string) =>
			(await offlineLookup(db, { lang, text: 'l’uomo', offset: 0, rules: null, userId: null })).map((r) => [
				r.entryId,
				r.matched
			]);
		expect(await look('it')).toEqual([[1, 'l’']]);
		expect(await look('de')).toEqual([]);
	});

	it("shows the signed-in person's corrections on the result, never another person's", async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const items: OverlayItem[] = [
			{
				id: 21,
				entryId: 25,
				kind: 'meaning',
				groupId: null,
				groupName: null,
				patch: { sense: { dictionaryId: 2, ord: 0, pos: ['v5m'], glosses: ['to swallow'] } },
				decidedAt: ''
			}
		];
		await db.putCorrections({ language: 'ja', userId: 5, body: JSON.stringify(items), items, fetchedAt: '' });
		const mine = await offlineLookup(db, { lang: 'ja', text: '飲む', offset: 0, rules: ja, userId: 5 });
		expect(mine[0].senses[0].glosses).toEqual(['to swallow']);
		// The popup's label, as the lookup route gives it (#381).
		expect(mine[0].senses[0].corrected).toBe('server');
		const theirs = await offlineLookup(db, { lang: 'ja', text: '飲む', offset: 0, rules: ja, userId: 6 });
		expect(theirs[0].senses[0].glosses).toEqual(['to drink']);
		expect(theirs[0].senses[0].corrected).toBeUndefined();
	});

	it('translates offsets into the whole text', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const [r] = await offlineLookup(db, { lang: 'zh', text: '我们在书店', offset: 3, rules: null, userId: null });
		expect([r.entryId, r.start, r.end, r.matched]).toEqual([7, 3, 5, '书店']);
	});
});
