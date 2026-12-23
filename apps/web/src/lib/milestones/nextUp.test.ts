import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/milestones/next-up.json';
import { studyDay } from '#lib/time/studyDay.ts';
import * as build from '#lib/testing/study.ts';
import type { MilestoneFamily } from './catalogue';
import { enabledFamilies } from './catalogue';
import { classic } from './testing/reachedCase';
import { nextUp, type NextTotals } from './nextUp';
import { logTotals, reachedFromLog, type LogInputs, type Reached } from './reached';

type Case = { name: string; enabled: string[]; totals: Partial<NextTotals>; expect: unknown };

describe('milestones/next-up.json', () => {
	it.each(fixture.cases as Case[])('$name', (c) => {
		const totals: NextTotals = {
			reviews: 0,
			'words-studied': 0,
			streak: 0,
			'days-active': 0,
			'reading-hours': 0,
			'journal-entries': 0,
			...c.totals
		};
		const got = nextUp(totals, new Set(c.enabled as MilestoneFamily[])).map(({ id, value, threshold, left }) => ({
			id,
			value,
			threshold,
			left
		}));
		expect(got).toEqual(c.expect);
	});
});

describe('logTotals', () => {
	const UTC = studyDay([]);
	const ALL = classic(enabledFamilies({ flashcards: true, reader: true, journal: true, han: false }));
	const card = build.card({ id: 'c1', kind: 'vocab', entryId: 7, deckIds: ['general'] });
	const at = (day: string, hour = 9): string => `${day}T${String(hour).padStart(2, '0')}:00:00Z`;
	const input = (reviews: string[], now: string, extra: Partial<LogInputs> = {}): LogInputs => ({
		reviews: reviews.map((ts, i) => build.review({ id: `r${i}`, ts, cardId: 'c1', grade: 3 })),
		events: [],
		cards: [card],
		deckIds: new Set(['general']),
		day: UTC,
		vacation: [],
		now: Date.parse(now),
		families: ALL,
		...extra
	});

	it('reads the running values of the log pass, the streak while it is alive', () => {
		const memo = new Map<string, Reached[]>();
		const reached = reachedFromLog(
			memo,
			input([at('2026-11-01'), at('2026-11-02'), at('2026-11-03'), at('2026-11-03', 10)], at('2026-11-04', 8))
		);
		expect(logTotals(reached)).toEqual({
			reviews: 4,
			'words-studied': 1,
			streak: 3,
			'days-active': 3,
			'reading-hours': 0,
			'journal-entries': 0,
			// The full list's families (contract 216): vocab reviews only, two on the 3rd.
			'grammar-lessons': 0,
			'drill-answers': 0,
			'card-kinds': 1,
			'listening-reviews': 0,
			'speaking-reviews': 0,
			'dictation-reviews': 0,
			'writing-reviews': 0,
			'texts-read': 0,
			'reading-days': 0,
			'perfect-weeks': 0,
			'weekend-warrior': 0,
			'day-reviews': 2,
			'early-bird': 0,
			'night-owl': 0,
			comeback: 0
		});
	});

	it('a run that ended before yesterday is no current streak', () => {
		const memo = new Map<string, Reached[]>();
		const reached = reachedFromLog(memo, input([at('2026-11-01'), at('2026-11-02')], at('2026-11-04', 8)));
		expect(logTotals(reached)?.streak).toBe(0);
	});

	it('vacation days between keep the run alive', () => {
		const memo = new Map<string, Reached[]>();
		const vacation = [{ start: '2026-11-03', end: '2026-11-04' }];
		const reached = reachedFromLog(
			memo,
			input([at('2026-11-01'), at('2026-11-02')], at('2026-11-05', 8), { vacation })
		);
		expect(logTotals(reached)?.streak).toBe(2);
	});

	it('a memo hit keeps the totals', () => {
		const memo = new Map<string, Reached[]>();
		const one = input([at('2026-11-01')], at('2026-11-01', 12));
		reachedFromLog(memo, one);
		expect(logTotals(reachedFromLog(memo, { ...one, reviews: [...one.reviews] }))?.reviews).toBe(1);
	});
});
