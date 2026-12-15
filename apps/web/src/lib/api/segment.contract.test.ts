import { afterEach, describe, expect, it, vi } from 'vitest';
import fx from '../../../../../docs/contracts/segment/api.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import { segmentAt, segmentBatch, segmentWithReadings } from './segment';
import type { SegmentCandidate, SegmentMatch } from './types';

// docs/contracts/segment/api.json (compared with a live server by contract_dictionary_test.go).
function checkMatch(m: Wire<SegmentMatch>, reading: boolean) {
	// stem and function: the seed has neither a compound stem nor a function word (languages with rules only).
	expect(keys(m)).toEqual(
		members<SegmentMatch>({
			surface: true,
			start: true,
			end: true,
			lemma: true,
			stem: false,
			reason: true,
			entries: true,
			reading,
			function: false
		})
	);
	for (const e of m.entries) {
		expect(['word', 'character']).toContain(e.kind);
		expect(keys(e)).toEqual(members<SegmentCandidate>({ id: true, kind: true, reading: 'reading' in e }));
		if ('reading' in e) expect(e.reading).toBe(true);
	}
	if (m.reading !== undefined) expect(keys(m.reading)).toEqual(['type', 'value']);
}

describe('segment api.json', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('segmentBatch() and segmentWithReadings() return the matches unchanged', async () => {
		const batch: Wire<{ matches: SegmentMatch[] }> = fx.batch.answer;
		const readings: Wire<{ matches: SegmentMatch[] }> = fx.readings.answer;
		const fetchMock = answerWith(batch, readings, fx.chinese.answer);
		expect(await segmentBatch('ja', '下をした')).toEqual(batch.matches);
		expect(await segmentWithReadings('ja', '下をした')).toEqual(readings.matches);
		expect(await segmentWithReadings('zh', '我学习')).toEqual(fx.chinese.answer.matches);
		expect(requestOf(fetchMock, 0).body).toEqual({ lang: 'ja', text: '下をした' });
		expect(requestOf(fetchMock, 1).body).toEqual({ lang: 'ja', text: '下をした', readings: true });
		for (const m of batch.matches) checkMatch(m, false);
		for (const m of [...readings.matches, ...fx.chinese.answer.matches]) checkMatch(m, true);
	});

	it('segmentAt() shifts the match by the offset, and reads null as no match', async () => {
		const at: Wire<{ match: SegmentMatch | null }> = fx.at.answer;
		const fetchMock = answerWith(at, fx.noMatch.answer);
		expect(await segmentAt('ja', 'をしたい', 1)).toEqual({ ...fx.at.answer.match, start: 1, end: 4 });
		expect(Object.fromEntries(requestOf(fetchMock).url.searchParams)).toEqual({
			lang: 'ja',
			text: 'したい',
			offset: '0'
		});
		expect(await segmentAt('ja', 'をを', 0)).toBeNull();
		checkMatch(fx.at.answer.match, false);
		expect(fx.noMatch.answer).toEqual({ match: null });
	});
});
