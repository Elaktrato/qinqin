import { describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/cards/eligibility-api.json';
import { keys } from '#lib/testing/contract.ts';
import { fetchEligibility } from './eligibility';

// docs/contracts/cards/eligibility-api.json (compared with a live server by contract_dictionary_test.go).
describe('cards eligibility-api.json', () => {
	it('fetchEligibility() returns the kinds by entry id', async () => {
		const answer: { entries: Record<string, string[]> } = fx.eligibility.answer;
		const api = vi.fn(async () => answer);
		expect(await fetchEligibility(api as never, [1, 3])).toEqual(answer.entries);
		expect(api).toHaveBeenCalledWith('/api/study/eligibility', { method: 'POST', body: { ids: [1, 3] } });
		expect(keys(answer)).toEqual(['entries']);
		for (const kinds of Object.values(answer.entries)) for (const k of kinds) expect(typeof k).toBe('string');
	});
});
