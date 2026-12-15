import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/dictionary/entry-bases.json';
import { EntryBasesCache } from '#lib/context/caches.ts';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { BASE_EXTRAS, loadEntryBases } from './entryBases';
import type { EntryBaseRow, SearchLevel } from './types';

// docs/contracts/dictionary/entry-bases.json (compared with a live server by contract_dictionary_test.go).
const BASE = {
	id: true,
	language: true,
	kind: true,
	written: true,
	readings: true,
	attrs: true,
	radicalId: true
} as const;
const UNREAD = ['updatedAt', 'deletedAt'];

describe('dictionary entry-bases.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('loadEntryBases() asks with glosses and levels and keeps the rows by id', async () => {
		const answer: Wire<EntryBaseRow[]> = fx.withExtras.answer;
		const fetchMock = answerWith(answer);
		const ids = answer.map((b) => b.id);
		const got = await loadEntryBases(new EntryBasesCache(), ids);
		expect([...got.values()]).toEqual(answer);
		expect(requestOf(fetchMock)).toMatchObject({ method: 'POST', body: { ids, with: [...BASE_EXTRAS] } });
		expect(requestOf(fetchMock).url.pathname).toBe('/api/entries/bases');
	});

	it('every member is declared; glosses and levels only when asked', () => {
		for (const b of fx.withExtras.answer) {
			expect(keys(b)).toEqual(members<EntryBaseRow>({ ...BASE, glosses: true, levels: true }, UNREAD));
			for (const l of b.levels) expect(keys(l)).toEqual(members<SearchLevel>({ scheme: true, level: true }));
		}
		const plain: Wire<EntryBaseRow[]> = fx.plain.answer;
		for (const b of plain)
			expect(keys(b)).toEqual(members<EntryBaseRow>({ ...BASE, glosses: false, levels: false }, UNREAD));
	});
});
