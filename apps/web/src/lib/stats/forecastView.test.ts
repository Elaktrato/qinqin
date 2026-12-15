import { describe, expect, it } from 'vitest';
import type { ReviewEvent } from '#lib/studycore/types.ts';
import type { ForecastDay } from '#lib/stats/forecast.ts';
import {
	areaTotals,
	forecastNumbers,
	minutesFor,
	newPerDayOptions,
	recentRates,
	secondsPerReview,
	whatIf,
	withNewPerDay
} from '#lib/stats/forecastView.ts';

const day = (d: string, parts: Partial<ForecastDay> = {}): ForecastDay => ({
	day: d,
	today: false,
	vacation: false,
	learning: 0,
	young: 0,
	mature: 0,
	fresh: 0,
	...parts
});

describe('forecastNumbers', () => {
	it('today, the average of the days that are not vacation, and the busiest day (the first of equals)', () => {
		const days = [
			day('2026-12-05', { today: true, young: 10, mature: 5, fresh: 5 }),
			day('2026-12-06', { learning: 2, mature: 28 }),
			day('2026-12-07', { vacation: true }),
			day('2026-12-08', { young: 30 }),
			day('2026-12-09')
		];
		expect(forecastNumbers(days)).toEqual({ today: 20, average: 20, busiest: { count: 30, day: '2026-12-06' } });
	});

	it('nothing due has no busiest day; only vacation averages 0', () => {
		expect(forecastNumbers([day('2026-12-05', { today: true })])).toEqual({ today: 0, average: 0, busiest: null });
		expect(forecastNumbers([day('2026-12-05', { today: true, vacation: true })]).average).toBe(0);
	});
});

const review = (ts: string, durationMs?: number, grade = 3): ReviewEvent =>
	({
		id: ts,
		workspaceId: 1,
		ts,
		type: 'review',
		payload: { cardId: `c${ts}`, grade, ...(durationMs === undefined ? {} : { meta: { durationMs } }) }
	}) as unknown as ReviewEvent;

describe('secondsPerReview and minutesFor', () => {
	const now = Date.parse('2026-12-05T12:00:00Z');
	const since = now - 30 * 86_400_000;

	it('the mean answer time of the window, each capped at a minute; too few timed reviews is unknown', () => {
		const timed = Array.from({ length: 10 }, (_, i) => review(`2026-12-0${(i % 4) + 1}T10:00:0${i}Z`, 6_000));
		timed.push(review('2026-12-04T11:00:00Z', 600_000));
		timed.push(review('2026-10-01T11:00:00Z', 1_000));
		timed.push(review('2026-12-04T12:00:00Z'));
		expect(secondsPerReview(timed, since, now)).toBeCloseTo((10 * 6 + 60) / 11, 5);
		expect(secondsPerReview(timed.slice(0, 9), since, now)).toBeNull();
	});

	it('minutes round, and any work is at least a minute', () => {
		expect(minutesFor(40, 9)).toBe(6);
		expect(minutesFor(1, 5)).toBe(1);
		expect(minutesFor(0, 5)).toBe(0);
	});
});

describe('areaTotals', () => {
	it('flashcards always, grammar and drills when something falls due by the end of the range', () => {
		const end = Date.parse('2026-12-12T00:00:00Z');
		const areas = areaTotals({
			flashcards: 120,
			grammarDue: [
				Date.parse('2026-11-30T00:00:00Z'),
				Date.parse('2026-12-11T23:00:00Z'),
				Date.parse('2026-12-12T00:00:00Z')
			],
			drillDue: [],
			end
		});
		expect(areas).toEqual([
			{ area: 'flashcards', count: 120 },
			{ area: 'grammar', count: 2 }
		]);
	});
});

describe('recentRates', () => {
	it('reviews and new cards per study day over the 14 days before today; vacation days are not counted', () => {
		const amounts: Record<string, { reviews: number; fresh: number }> = {
			'2026-12-04': { reviews: 40, fresh: 6 },
			'2026-12-03': { reviews: 20, fresh: 4 },
			'2026-12-05': { reviews: 999, fresh: 999 },
			'2026-11-20': { reviews: 999, fresh: 999 }
		};
		const vacation = [{ start: '2026-11-21', end: '2026-11-22' }];
		const rates = recentRates({ today: '2026-12-05', vacation, of: (d) => amounts[d] ?? { reviews: 0, fresh: 0 } });
		expect(rates).toEqual({ reviews: 60 / 12, fresh: 10 / 12 });
		const off = [{ start: '2026-11-01', end: '2026-12-31' }];
		expect(recentRates({ today: '2026-12-05', vacation: off, of: () => ({ reviews: 1, fresh: 1 }) })).toEqual({
			reviews: 0,
			fresh: 0
		});
	});
});

describe('newPerDayOptions', () => {
	it('5, 10, 20 and 30, with the current limit among them; no limit or 0 chooses 10', () => {
		expect(newPerDayOptions(15)).toEqual({ options: [5, 10, 15, 20, 30], current: 15 });
		expect(newPerDayOptions(20)).toEqual({ options: [5, 10, 20, 30], current: 20 });
		expect(newPerDayOptions(null)).toEqual({ options: [5, 10, 20, 30], current: 10 });
		expect(newPerDayOptions(0)).toEqual({ options: [5, 10, 20, 30], current: 10 });
	});
});

describe('withNewPerDay', () => {
	it('the workspace allows that many new cards a day and no deck overrides it; reviews unchanged', () => {
		const rows = {
			workspace: { new: 20, reviews: 200 },
			decks: { a: { new: 3, reviews: 50 }, b: { new: 5 } },
			existingDecks: new Set(['general', 'a', 'b'])
		};
		const next = withNewPerDay(rows, 7);
		expect(next.workspace).toEqual({ new: 7, reviews: 200 });
		expect(next.decks).toEqual({ a: { reviews: 50 }, b: {} });
		expect(next.existingDecks).toBe(rows.existingDecks);
		expect(withNewPerDay({ workspace: null, decks: {}, existingDecks: null }, 5).workspace).toEqual({ new: 5 });
	});
});

describe('whatIf', () => {
	it('reviews settle at the recent reviews plus five for each new card above the recent pace', () => {
		const r = whatIf({ perDay: 10, rates: { reviews: 30, fresh: 4 }, waiting: 95, plan: null });
		expect(r).toEqual({ reviewsPerDay: 60, waitingDays: 10, plan: null });
		expect(whatIf({ perDay: 5, rates: { reviews: 30, fresh: 8 }, waiting: 0, plan: null })).toEqual({
			reviewsPerDay: 30,
			waitingDays: null,
			plan: null
		});
	});

	it('the plan: on track with the days to spare, or behind with the pace that would make it', () => {
		const rates = { reviews: 0, fresh: 0 };
		expect(whatIf({ perDay: 10, rates, waiting: 0, plan: { left: 95, daysLeft: 24 } }).plan).toEqual({
			onTrack: true,
			spare: 14,
			needed: 4
		});
		expect(whatIf({ perDay: 5, rates, waiting: 0, plan: { left: 300, daysLeft: 24 } }).plan).toEqual({
			onTrack: false,
			spare: 0,
			needed: 13
		});
	});
});
