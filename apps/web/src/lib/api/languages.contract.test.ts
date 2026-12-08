import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/languages/api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { listLanguages } from './languages';
import type { Language } from './types';

// docs/contracts/languages/api.json (compared with a live server by contract_dictionary_test.go).
describe('languages api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('listLanguages() returns the list unchanged; every member is declared', async () => {
		const answer: Wire<Language[]> = fx.languages.answer;
		const fetchMock = answerWith(answer);
		expect(await listLanguages()).toEqual(answer);
		expect(requestOf(fetchMock).url.pathname).toBe('/api/languages');
		for (const l of answer) {
			expect(keys(l)).toEqual(members<Language>({ code: true, name: true, installed: true, kind: true }));
			expect(['code', 'data']).toContain(l.kind);
		}
		expect(answer.map((l) => l.kind)).toEqual(['data', 'code', 'code']);
	});
});
