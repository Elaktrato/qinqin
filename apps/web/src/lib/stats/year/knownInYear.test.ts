import { describe, expect, it } from 'vitest';
import { card } from '#lib/testing/study.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import { givenTimelines } from '#lib/weekly/replay.ts';
import { knownInYear } from './knownInYear';

const day = studyDay([]);
const REVIEW = 2;
const strong = (ts: string) => ({ ts, state: REVIEW, stability: 400 });
const weak = (ts: string) => ({ ts, state: REVIEW, stability: 1 });

describe('knownInYear', () => {
	it('one point a week from the week of the first active date; the running year ends now', () => {
		const cards = [card({ id: 'a', entryId: 1 }), card({ id: 'b', entryId: 2 })];
		const timelines = givenTimelines({
			a: [strong('2026-12-02T10:00:00Z')],
			b: [weak('2026-12-03T10:00:00Z'), strong('2026-12-16T10:00:00Z')]
		});
		const out = knownInYear({
			cards,
			timelines,
			marks: [7],
			since: [{ entryId: 7, createdAt: '2026-12-24T10:00:00Z' }],
			day,
			from: '2026-01-01',
			first: '2026-12-02',
			last: '2026-12-17',
			inProgress: true
		});
		expect(out).toEqual({
			start: 0,
			points: [
				{ from: '2026-11-30', to: '2026-12-06', count: 1 },
				{ from: '2026-12-07', to: '2026-12-13', count: 1 },
				// Now: the mark made later still counts, as every live mark does.
				{ from: '2026-12-14', to: '2026-12-17', count: 3 }
			]
		});
	});

	it('a past year ends at the end of 31 December; a week begun before Jan 1 starts on it', () => {
		const out = knownInYear({
			cards: [card({ id: 'a', entryId: 1 })],
			timelines: givenTimelines({ a: [strong('2025-12-30T10:00:00Z'), weak('2026-01-02T10:00:00Z')] }),
			marks: [],
			day,
			from: '2026-01-01',
			first: '2026-01-02',
			last: '2026-01-04',
			inProgress: false
		});
		expect(out).toEqual({ start: 1, points: [{ from: '2026-01-01', to: '2026-01-04', count: 0 }] });
	});

	it('shows nothing without an active date', () => {
		const out = knownInYear({
			cards: [],
			timelines: givenTimelines({}),
			marks: [1],
			day,
			from: '2026-01-01',
			first: null,
			last: '2026-12-31',
			inProgress: false
		});
		expect(out).toEqual({ start: 0, points: [] });
	});
});
