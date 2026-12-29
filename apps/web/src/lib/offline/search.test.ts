import 'fake-indexeddb/auto';
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/offline/search.json';
import { offlineDbWith } from '#lib/testing/offlineDb.ts';
import { glossFit, offlineSearch, offlineSearchIds } from './search';
import { searchPlain } from './searchPlain';
import { writtenPrefixes, writtenSpellings } from './spellings';
import { preReformSearchSpellings } from './pre1918';

describe("docs/contracts/offline/search.json plain (searchPlain = the Go packs' SearchPlain)", () => {
	for (const c of fixture.plain) {
		it(`${c.lang}: ${JSON.stringify(c.query)}`, () => {
			expect(searchPlain(c.lang, c.query)).toBe(c.plain);
		});
	}
});

describe('docs/contracts/offline/search.json spellings (= lang.WrittenSpellings, lang.WrittenPrefixes)', () => {
	for (const c of fixture.spellings) {
		it(`${c.lang}: ${JSON.stringify(c.query)}`, () => {
			expect(writtenSpellings(c.lang, c.query)).toEqual(c.spellings);
			expect(writtenPrefixes(c.lang, c.query)).toEqual(c.prefixes);
		});
	}
});

describe('docs/contracts/offline/search.json preReform (= lang.PreReformSearchSpellings)', () => {
	for (const c of fixture.preReform) {
		it(`${c.lang}: ${JSON.stringify(c.query)}`, () => {
			expect(preReformSearchSpellings(c.lang, c.query)).toEqual(c.spellings);
		});
	}
});

describe('docs/contracts/offline/search.json cases (offlineSearchIds = lexicon.Store.Search)', () => {
	const db = offlineDbWith(fixture.dictionaries);
	for (const c of fixture.cases as {
		name: string;
		lang: string;
		query: string;
		kind?: string;
		limit?: number;
		dicts?: number[];
		expect: ([number, string] | [number, string, string])[];
		offline?: ([number, string] | [number, string, string])[];
	}[]) {
		it(c.name, async () => {
			const got = await offlineSearchIds(await db, {
				lang: c.lang,
				text: c.query,
				kind: c.kind,
				limit: c.limit,
				dicts: c.dicts
			});
			expect(got?.map((h) => (h.mark ? [h.id, h.source, h.mark] : [h.id, h.source]))).toEqual(
				c.offline ?? c.expect
			);
		});
	}
});

describe('offlineSearch', () => {
	it('answers the GET /api/search shape: the base, the source, the first gloss of each dictionary, no levels', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const hits = await offlineSearch(db, { lang: 'zh', text: '书店' });
		expect(hits).toEqual([
			{
				id: 7,
				language: 'zh',
				kind: 'word',
				written: '书店',
				readings: [
					{ type: 'pinyin', value: 'shū diàn', plain: 'shudian', ord: 0 },
					{ type: 'bopomofo', value: 'ㄕㄨ ㄉㄧㄢˋ', plain: 'ㄕㄨ ㄉㄧㄢˋ', ord: 1 }
				],
				attrs: {},
				radicalId: null,
				source: 'written',
				glosses: [{ dictionaryId: 1, gloss: 'bookstore' }],
				levels: []
			}
		]);
	});

	it('marks a hit found only by a rude meaning and shows that meaning, as the server does (#789)', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const hits = (await offlineSearch(db, { lang: 'ru', text: 'come' }))!;
		expect(hits.map((h) => [h.written, h.mark, h.glosses?.map((g) => g.gloss)])).toEqual([
			['приходить', undefined, ['to come, to arrive']],
			['кончать', 'vulg', ['(vulgar, slang) to come, to cum']]
		]);
		expect('mark' in hits[0]).toBe(false);
	});

	it('shows a usually-kana word by its kana, as the server does', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		const [hit] = (await offlineSearch(db, { lang: 'ja', text: 'する' }))!;
		expect(hit.written).toBe('する');
	});

	it("answers null for a scheme or level filter (the level lists are the server's)", async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		expect(await offlineSearch(db, { lang: 'zh', text: 'zhong', scheme: 'hsk' })).toBeNull();
		expect(await offlineSearch(db, { lang: 'zh', text: 'zhong', level: '1' })).toBeNull();
	});

	it('reads only the kept dictionaries of the language', async () => {
		const db = await offlineDbWith(fixture.dictionaries);
		expect(await offlineSearchIds(db, { lang: 'ja', text: '中国' })).toEqual([]);
		expect(await offlineSearchIds(db, { lang: 'es', text: 'book' })).toEqual([]);
	});
});

describe("glossFit (as the server's lexicon.glossFit)", () => {
	it.each([
		['hello, hi, hey', 'hello', 0],
		['(Mexico, informal) hello', 'hello', 1],
		['hello? (used when answering a phone call)', 'hello', 2],
		['eat out', 'eat', 2],
		['eat-in', 'eat', 2],
		['great eater', 'eat', 3],
		['heat', 'eat', 3],
		['übergröße', 'größe', 3]
	])('%s for %s is %i', (gloss, query, want) => {
		expect(glossFit(gloss, query)).toBe(want);
	});
});
