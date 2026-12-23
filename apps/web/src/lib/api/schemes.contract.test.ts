import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/dictionary/schemes.json';
import { SchemeCache, SchemeListCache } from '#lib/context/caches.ts';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { fetchSchemeCharacters, getSchemeEntries, getSchemes } from './schemes';
import type { EntryBase, Level, Scheme } from './types';

// docs/contracts/dictionary/schemes.json (compared with a live server by contract_dictionary_test.go).
const BASE = {
	id: true,
	language: true,
	kind: true,
	written: true,
	readings: true,
	attrs: true,
	radicalId: true
} as const;

describe('dictionary schemes.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('getSchemes() returns the schemes unchanged; every member is declared or named unread', async () => {
		const answer: Scheme[] = fx.schemes.answer;
		const fetchMock = answerWith(answer);
		expect(await getSchemes(new SchemeListCache())).toEqual(answer);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/schemes');
		for (const s of fx.schemes.answer) {
			expect(keys(s)).toEqual(
				members<Scheme>(
					{
						id: true,
						name: true,
						unit: true,
						language: true,
						packId: true,
						version: true,
						license: true,
						attribution: true,
						notice: true,
						levels: true
					},
					['updatedAt', 'deletedAt']
				)
			);
			for (const l of s.levels)
				expect(keys(l)).toEqual(
					members<Level>({ id: true, ord: true, name: true }, ['schemeId', 'updatedAt', 'deletedAt'])
				);
		}
	});

	it('fetchSchemeCharacters() reads each level with its characters', async () => {
		const fetchMock = answerWith(fx.characters.answer);
		expect(await fetchSchemeCharacters(new SchemeCache(), 1)).toEqual([
			{ levelId: 1, name: '1', chars: new Set(['好']) },
			{ levelId: 2, name: '2', chars: new Set(['行']) }
		]);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/schemes/1/characters');
		expect(keys(fx.characters.answer)).toEqual(['levels']);
		for (const l of fx.characters.answer.levels) expect(keys(l)).toEqual(['chars', 'id', 'name']);
	});

	it('getSchemeEntries() returns the entry bases, of one level when asked', async () => {
		const all: Wire<EntryBase[]> = fx.entries.answer;
		const one: EntryBase[] = fx.levelEntries.answer;
		const fetchMock = answerWith(all, one);
		expect(await getSchemeEntries(1)).toEqual(all);
		expect(await getSchemeEntries(1, '1')).toEqual(one);
		expect(requestOf(fetchMock, 0).url.pathname + requestOf(fetchMock, 0).url.search).toBe(
			'/api/schemes/1/entries'
		);
		expect(requestOf(fetchMock, 1).url.pathname + requestOf(fetchMock, 1).url.search).toBe(
			'/api/schemes/1/entries?level=1'
		);
		for (const b of [...all, ...one]) expect(keys(b)).toEqual(members<EntryBase>(BASE, ['updatedAt', 'deletedAt']));
	});
});
