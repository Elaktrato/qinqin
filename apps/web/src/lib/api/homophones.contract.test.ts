import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/dictionary/homophones.json';
import { answerWith, keys, members, requestOf } from '#lib/testing/contract.ts';
import { getHomophones, type Homophone } from './homophones';
import type { SearchGloss } from './types';

// docs/contracts/dictionary/homophones.json (compared with a live server by contract_dictionary_test.go).
describe('dictionary homophones.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('getHomophones() returns the list unchanged', async () => {
		const answer: { homophones: Homophone[] } = fx.homophones.answer;
		const fetchMock = answerWith(answer);
		expect(await getHomophones(10)).toEqual(answer.homophones);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/entries/10/homophones');
	});

	it('every member of a homophone is declared', () => {
		expect(fx.homophones.answer.homophones).toHaveLength(1);
		for (const h of fx.homophones.answer.homophones) {
			expect(keys(h)).toEqual(
				members<Homophone>(
					{
						id: true,
						language: true,
						kind: true,
						written: true,
						readings: true,
						attrs: true,
						radicalId: true,
						glosses: true
					},
					['updatedAt', 'deletedAt']
				)
			);
			for (const g of h.glosses)
				expect(keys(g)).toEqual(members<SearchGloss>({ dictionaryId: true, gloss: true, glossLanguage: true }));
		}
	});
});
