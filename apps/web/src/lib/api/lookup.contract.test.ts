import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/dictionary/lookup.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { lookupAt } from './lookup';
import type { LookupResult } from './types';

// docs/contracts/dictionary/lookup.json (compared with a live server by contract_dictionary_test.go): the results
// decode through lookupAt() with every member the client's type declares, and nothing the type lacks.
type Sense = LookupResult['senses'][number];
type Frequency = LookupResult['frequencies'][number];
type Form = LookupResult['forms'][number];
type LookupReading = LookupResult['readings'][number];

describe('dictionary lookup.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('lookupAt() returns the results, start and end shifted by the offset', async () => {
		const answer: Wire<{ results: LookupResult[] }> = fx.lookup.answer;
		// The client sends the window at offset 0; the fixture's server read 宿題をした at 3, so the window is した.
		const fetchMock = answerWith({
			results: answer.results.map((r) => ({ ...r, start: r.start - 3, end: r.end - 3 }))
		});
		const got = await lookupAt('ja', '宿題をした', 3);
		expect(got).toEqual(fx.lookup.answer.results);
		const { url } = requestOf(fetchMock);
		expect(url.pathname).toBe('/api/lookup');
		expect(Object.fromEntries(url.searchParams)).toEqual({ lang: 'ja', text: 'した', offset: '0' });
	});

	it('every member of a result is one the type declares', () => {
		for (const r of fx.lookup.answer.results) {
			expect(keys(r)).toEqual(
				members<LookupResult>({
					entryId: true,
					kind: true,
					term: true,
					reading: true,
					forms: true,
					readings: true,
					matched: true,
					start: true,
					end: true,
					reasons: true,
					tags: true,
					frequencies: true,
					senses: true,
					pri: true,
					levels: true,
					// stressed: an inflected Russian match with stress in its form index only (#719; lemma/forms.json).
					stressed: false
				})
			);
			for (const f of r.forms) expect(keys(f)).toEqual(members<Form>({ text: true, flags: true }));
			for (const x of r.readings)
				expect(keys(x)).toEqual(members<LookupReading>({ type: true, value: true, plain: true, flags: true }));
			// display: only when the pack gives one (the fixture's pack does not).
			for (const x of r.frequencies)
				expect(keys(x)).toEqual(
					members<Frequency>({ packId: true, packName: true, rank: true, display: false })
				);
			// rich: a Yomitan sense only; scope and corrected: a group or personal dictionary, a corrected sense (#381).
			for (const s of r.senses) {
				expect(keys(s)).toEqual(
					members<Sense>({
						dictionaryId: true,
						dictionaryName: true,
						pos: true,
						tags: true,
						glosses: true,
						xrefs: true,
						glossLanguage: true,
						rich: false,
						scope: false,
						corrected: false
					})
				);
			}
			expect(['word', 'character']).toContain(r.kind);
			expect(r.levels).toEqual([]);
		}
	});
});
