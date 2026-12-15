import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/frequency/api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import {
	getEntryRanks,
	getFrequencyPacks,
	getStarterEntries,
	type EntryRanksBody,
	type RankPack,
	type StarterBody,
	type StarterEntry
} from './frequency';
import type { FrequencyPack } from './types';

// docs/contracts/frequency/api.json (compared with a live server by contract_dictionary_test.go).
describe('frequency api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('the packs, the ranks and a starter deck read unchanged', async () => {
		const packs: Wire<FrequencyPack[]> = fx.packs.answer;
		const ranks: Wire<EntryRanksBody> = fx.ranks.answer;
		const top: Wire<StarterBody> = fx.top.answer;
		const fetchMock = answerWith(packs, ranks, top);
		expect(await getFrequencyPacks()).toEqual(packs);
		expect(await getEntryRanks('ja', [2])).toEqual(ranks);
		expect(await getStarterEntries(1, 500)).toEqual(top);
		expect(requestOf(fetchMock, 1)).toMatchObject({ method: 'POST', body: { language: 'ja', ids: [2] } });
		expect(requestOf(fetchMock, 2).url.pathname + requestOf(fetchMock, 2).url.search).toBe(
			'/api/frequency-packs/1/top?size=500'
		);
	});

	it('every member is declared', () => {
		for (const p of fx.packs.answer) {
			expect(keys(p)).toEqual(
				members<FrequencyPack>({
					id: true,
					packId: true,
					name: true,
					version: true,
					language: true,
					license: true,
					attribution: true,
					notice: true,
					local: true
				})
			);
		}
		expect(keys(fx.ranks.answer)).toEqual(['pack', 'ranks']);
		expect(keys(fx.ranks.answer.pack)).toEqual(
			members<RankPack>({ id: true, packId: true, name: true, license: true, attribution: true })
		);
		for (const r of fx.ranks.answer.ranks) expect(keys(r)).toEqual(['id', 'rank']);
		expect(keys(fx.top.answer)).toEqual(
			members<StarterBody>({ packId: true, name: true, size: true, entries: true })
		);
		for (const e of fx.top.answer.entries) {
			expect(keys(e)).toEqual(
				members<StarterEntry>(
					{
						id: true,
						language: true,
						kind: true,
						written: true,
						readings: true,
						attrs: true,
						radicalId: true,
						rank: true,
						gloss: true
					},
					['updatedAt', 'deletedAt']
				)
			);
		}
	});
});
