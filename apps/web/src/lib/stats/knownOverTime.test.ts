import { describe, expect, it } from 'vitest';
import { knownOverTime, KNOWN_WEEKS } from '#lib/stats/knownOverTime.ts';
import { card } from '#lib/testing/study.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import { givenTimelines } from '#lib/weekly/replay.ts';

const day = studyDay([]);
// Thursday 17 December 2026: this week's Monday is the 14th.
const NOW = Date.parse('2026-12-17T12:00:00Z');
const REVIEW = 2;
const strong = (ts: string) => ({ ts, state: REVIEW, stability: 400 });
const weak = (ts: string) => ({ ts, state: REVIEW, stability: 1 });

describe('knownOverTime', () => {
	it('one point a week, oldest first, the last one now; a card counts from the review that made it known', () => {
		const cards = [card({ id: 'a', entryId: 1 }), card({ id: 'b', entryId: 2 }), card({ id: 'c', entryId: 3 })];
		const timelines = givenTimelines({
			a: [weak('2026-11-20T10:00:00Z'), strong('2026-12-02T10:00:00Z')],
			// Known at the end of its week, then forgotten.
			b: [strong('2026-12-06T23:00:00Z'), weak('2026-12-09T10:00:00Z')],
			c: [strong('2026-12-16T10:00:00Z')]
		});
		const { start, points } = knownOverTime({ cards, timelines, marks: [], now: NOW, day, weeks: 4 });
		expect(start).toBe(0);
		expect(points).toEqual([
			{ monday: '2026-11-23', count: 0, current: false },
			{ monday: '2026-11-30', count: 2, current: false },
			{ monday: '2026-12-07', count: 1, current: false },
			{ monday: '2026-12-14', count: 2, current: true }
		]);
	});

	it('a mark counts from when it was made; a mark with no time counts everywhere; every mark counts now', () => {
		const { start, points } = knownOverTime({
			cards: [],
			timelines: givenTimelines({}),
			marks: [10, 11, 12],
			since: [
				{ entryId: 10, createdAt: '2026-12-08T09:00:00Z' },
				{ entryId: 12, createdAt: '2027-01-01T00:00:00Z' }
			],
			now: NOW,
			day,
			weeks: 3
		});
		expect(points.map((p) => p.count)).toEqual([1, 2, 3]);
		// The start of the oldest week (Monday 30 November): only the mark with no time.
		expect(start).toBe(1);
	});

	it('shows KNOWN_WEEKS weeks by default', () => {
		const { points } = knownOverTime({ cards: [], timelines: givenTimelines({}), marks: [], now: NOW, day });
		expect(points).toHaveLength(KNOWN_WEEKS);
		expect(points[0].monday).toBe('2026-09-28');
	});
});
