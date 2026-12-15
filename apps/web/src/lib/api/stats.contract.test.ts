import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/stats/activity-api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { fetchActivity, type ActivityCell, type ActivityResponse, type ActivitySource } from './stats';

// docs/contracts/stats/activity-api.json (compared with a live server by contract_dictionary_test.go).
describe('stats activity-api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('fetchActivity() returns the answer unchanged', async () => {
		const answer: Wire<ActivityResponse> = fx.activity.answer;
		const fetchMock = answerWith(answer);
		expect(await fetchActivity('2026-11-10', '2026-11-14')).toEqual(answer);
		expect(requestOf(fetchMock).url.search).toBe('?from=2026-11-10&to=2026-11-14');
		await fetchActivity('2026-11-10', '2026-11-14', 1);
		expect(requestOf(fetchMock, 1).url.searchParams.get('workspace')).toBe('1');
	});

	it('every member is declared; the units are count or seconds', () => {
		const a = fx.activity.answer;
		expect(keys(a)).toEqual(
			members<ActivityResponse>({ from: true, to: true, timeZone: true, sources: true, cells: true })
		);
		for (const s of a.sources) {
			expect(keys(s)).toEqual(members<ActivitySource>({ type: true, feature: true, unit: true }));
			expect(['count', 'seconds']).toContain(s.unit);
		}
		for (const c of a.cells)
			expect(keys(c)).toEqual(
				members<ActivityCell>({ day: true, workspace: true, type: true, points: true, raw: true })
			);
	});
});
