import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/starter/api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { starterSet, starterSets, type StarterSetBody, type StarterSetEntry, type StarterSetInfo } from './starter';

// docs/contracts/starter/api.json (compared with a live server by contract_dictionary_test.go).
const INFO = {
	id: true,
	language: true,
	name: true,
	license: true,
	attribution: true,
	wordCount: true,
	humanReviewed: true
} as const;

describe('starter api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('starterSets() and starterSet() read unchanged', async () => {
		const sets: Wire<StarterSetInfo[]> = fx.sets.answer;
		const set: Wire<StarterSetBody> = fx.set.answer;
		const fetchMock = answerWith(sets, set);
		expect(await starterSets()).toEqual(sets);
		expect(await starterSet('starter-ja')).toEqual(set);
		expect(requestOf(fetchMock, 1).url.pathname).toBe('/api/starter-sets/starter-ja');
	});

	it('every member is declared', () => {
		for (const s of fx.sets.answer) expect(keys(s)).toEqual(members<StarterSetInfo>(INFO));
		// The set answer carries the list element's members but wordCount (README.md), plus entries.
		expect(keys(fx.set.answer)).toEqual(
			members<StarterSetBody>({
				id: true,
				language: true,
				name: true,
				license: true,
				attribution: true,
				humanReviewed: true,
				entries: true
			})
		);
		for (const e of fx.set.answer.entries) {
			expect(keys(e)).toEqual(
				members<StarterSetEntry>(
					{
						id: true,
						language: true,
						kind: true,
						written: true,
						readings: true,
						attrs: true,
						radicalId: true,
						reading: true,
						gloss: true,
						pictureConcept: true
					},
					['updatedAt', 'deletedAt']
				)
			);
		}
	});
});
