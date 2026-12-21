import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/dictionary/search.json';
import { answerWith, keys, members, requestOf } from '#lib/testing/contract.ts';
import { search } from './search';
import type { Reading, SearchGloss, SearchHit, SearchLevel } from './types';

// docs/contracts/dictionary/search.json (compared with a live server by contract_dictionary_test.go): the hits
// decode unchanged through search(), and every member is one the client's types declare or names as unread.
const HIT_UNREAD = ['updatedAt', 'deletedAt'];

describe('dictionary search.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('search() returns the hits unchanged', async () => {
		const answer: SearchHit[] = fx.search.answer;
		const fetchMock = answerWith(answer);
		expect(await search('zh', 'hao')).toEqual(fx.search.answer);
		const { url } = requestOf(fetchMock);
		expect(url.pathname + url.search).toBe('/api/search?q=hao&lang=zh');
	});

	it('a hit found only by a rude meaning decodes with its mark (#789)', async () => {
		const answer = fx.searchMeaning.answer as SearchHit[];
		answerWith(answer);
		const hits = await search('zh', 'come');
		expect(hits).toEqual(answer);
		expect(hits.map((h) => h.mark)).toEqual([undefined, 'vulg']);
	});

	it('every member of a hit is declared or named unread', () => {
		for (const hit of [...fx.search.answer, ...fx.searchMeaning.answer] as SearchHit[]) {
			expect(keys(hit)).toEqual(
				members<SearchHit>(
					{
						id: true,
						language: true,
						kind: true,
						written: true,
						readings: true,
						attrs: true,
						radicalId: true,
						source: true,
						mark: 'mark' in hit,
						glosses: true,
						levels: true
					},
					HIT_UNREAD
				)
			);
			for (const r of hit.readings)
				expect(keys(r)).toEqual(members<Reading>({ type: true, value: true, plain: true, ord: true }));
			for (const g of hit.glosses)
				expect(keys(g)).toEqual(members<SearchGloss>({ dictionaryId: true, gloss: true, glossLanguage: true }));
			for (const l of hit.levels) expect(keys(l)).toEqual(members<SearchLevel>({ scheme: true, level: true }));
		}
	});
});
