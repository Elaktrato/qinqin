import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/dictionary/characters.json';
import { CharacterCache } from '#lib/context/caches.ts';
import { answerWith, keys, members, requestOf } from '#lib/testing/contract.ts';
import { fetchCharacters } from './characters';
import type { CharactersResponse, CharRow } from './types';

// docs/contracts/dictionary/characters.json (compared with a live server by contract_dictionary_test.go).
describe('dictionary characters.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('fetchCharacters() keeps the rows and the count, and stale only when sent', async () => {
		const answer: CharactersResponse = fx.characters.answer;
		const fetchMock = answerWith(answer);
		expect(await fetchCharacters(new CharacterCache(), 'zh-TW')).toEqual({
			chars: answer.chars,
			count: answer.count
		});
		expect(requestOf(fetchMock).url.search).toBe('?language=zh');
		const stale: CharactersResponse = fx.stale.answer;
		answerWith(stale);
		expect(await fetchCharacters(new CharacterCache(), 'ja')).toEqual({ chars: [], count: 0, stale: true });
	});

	it('every member of the answer and of a row is declared', () => {
		expect(keys(fx.characters.answer)).toEqual(
			members<CharactersResponse>({ language: true, count: true, chars: true, stale: false })
		);
		expect(keys(fx.stale.answer)).toEqual(
			members<CharactersResponse>({ language: true, count: true, chars: true, stale: true })
		);
		const all = new Set(fx.characters.answer.chars.flatMap((c) => Object.keys(c)));
		// g and f are Japanese only (KANJIDIC2): the seed has no Japanese characters.
		const declared = members<CharRow>({
			i: true,
			c: true,
			s: true,
			g: false,
			f: false,
			t: true,
			b: true,
			h: true,
			r: true,
			m: true,
			v: true,
			k: true
		});
		expect([...all].sort()).toEqual(declared);
		for (const c of fx.characters.answer.chars) expect(keys(c)).toEqual(expect.arrayContaining(['c', 'i']));
	});
});
