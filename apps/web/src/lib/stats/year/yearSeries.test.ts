import { describe, expect, it } from 'vitest';
import { studyDay } from '#lib/time/studyDay.ts';
import { yearReview, type YearReview } from './yearReview';
import { autoGrain, metricsOf, metricValue, spanStart, yearBuckets, yearCalendar } from './yearSeries';
import { dayPart, recallByMonth } from './yearHabits';
import { yearHref, yearParam } from './loadYear';
import { metricText, tickStep } from './yearText';

const day = studyDay([]);

function review(year: number, now: string, reviewDays: string[], offline = false): YearReview {
	return yearReview({
		year,
		now: Date.parse(now),
		day,
		workspaceId: 1,
		reviews: reviewDays.map((d, i) => ({
			id: `r${i}`,
			workspaceId: 1,
			device: 'd',
			ts: `${d}T10:00:00Z`,
			type: 'review',
			payload: { cardId: `c${i}`, mode: 'vocab', grade: 3, meta: { durationMs: 30_000 } }
		})),
		cards: [],
		vacation: [{ start: '2026-06-01', end: '2026-06-01' }],
		activity: offline ? null : { cells: [] }
	});
}

describe('yearSeries', () => {
	it('picks the grain that fills the chart: days for a few weeks, weeks up to half a year, months beyond', () => {
		expect(autoGrain(review(2026, '2026-12-25T12:00:00Z', ['2026-12-01']))).toBe('day');
		expect(autoGrain(review(2026, '2026-12-25T12:00:00Z', ['2026-08-01']))).toBe('week');
		expect(autoGrain(review(2026, '2026-12-25T12:00:00Z', ['2026-02-01']))).toBe('month');
		// Nothing done: the span is the last date alone.
		const empty = review(2026, '2026-12-25T12:00:00Z', []);
		expect(spanStart(empty)).toBe('2026-12-25');
		expect(autoGrain(empty)).toBe('day');
	});

	it('days start at the first active date; a week begun in the year before starts on Jan 1', () => {
		const r = review(2027, '2027-01-10T12:00:00Z', ['2027-01-02', '2027-01-05']);
		expect(yearBuckets(r, 'reviews', 'day', '2027-01-10').map((b) => [b.from, b.value])).toEqual([
			['2027-01-02', 1],
			['2027-01-03', 0],
			['2027-01-04', 0],
			['2027-01-05', 1],
			['2027-01-06', 0],
			['2027-01-07', 0],
			['2027-01-08', 0],
			['2027-01-09', 0],
			['2027-01-10', 0]
		]);
		// 1 January 2027 is a Friday: its week began on 28 December 2026.
		expect(yearBuckets(r, 'time', 'week', '2027-01-10')).toEqual([
			{ from: '2027-01-01', to: '2027-01-03', value: 30, current: false },
			{ from: '2027-01-04', to: '2027-01-10', value: 30, current: true }
		]);
	});

	it('the calendar has every week of the year, dates outside the year null, later dates unshaded', () => {
		const r = review(2026, '2026-06-03T12:00:00Z', ['2026-06-02', '2026-06-02', '2026-06-03']);
		const weeks = yearCalendar(r, 'reviews');
		// 1 Jan 2026 is a Thursday, 31 Dec a Thursday: 53 weeks from Monday 29 December 2025.
		expect(weeks).toHaveLength(53);
		expect(weeks[0].slice(0, 3)).toEqual([null, null, null]);
		expect(weeks[0][3]).toMatchObject({ date: '2026-01-01', level: 0 });
		const cells = weeks.flat().filter((c) => c !== null);
		const at = (date: string) => cells.find((c) => c.date === date);
		expect(at('2026-06-01')).toMatchObject({ level: 0, vacation: true });
		expect(at('2026-06-02')).toMatchObject({ level: 4, value: 2 });
		expect(at('2026-06-03')).toMatchObject({ level: 2, value: 1 });
		expect(at('2026-06-04')).toMatchObject({ level: null });
		expect(weeks[52].slice(4)).toEqual([null, null, null]);
	});

	it('offers points only with the activity cells', () => {
		expect(metricsOf(review(2026, '2026-12-25T12:00:00Z', []))).toContain('points');
		const offline = review(2026, '2026-12-25T12:00:00Z', ['2026-12-01'], true);
		expect(metricsOf(offline)).not.toContain('points');
		expect(metricValue(offline.days[0], 'points')).toBe(0);
	});
});

describe('yearHabits', () => {
	const hours = (at: Record<number, number>) => Array.from({ length: 24 }, (_, h) => at[h] ?? 0);

	it('names a morning or an evening learner from half of the moments, else all day; too few say nothing', () => {
		expect(dayPart(hours({ 7: 6, 15: 4 }))).toEqual({ part: 'morning', share: 0.6 });
		expect(dayPart(hours({ 22: 3, 2: 2, 15: 5 }))).toEqual({ part: 'evening', share: 0.5 });
		expect(dayPart(hours({ 13: 6, 9: 2, 20: 2 }))).toEqual({ part: 'allDay', share: 0.2 });
		expect(dayPart(hours({ 7: 9 }))).toBeNull();
	});

	it('recall by month leaves out months with fewer than ten reviews', () => {
		const month = (m: string, reviews: number, again: number) => ({ month: m, reviews, again, activeDays: 1 });
		expect(recallByMonth([month('2026-01', 9, 0), month('2026-02', 20, 5)])).toEqual([
			{ month: '2026-02', share: 0.75, reviews: 20 }
		]);
	});
});

describe('the year in the URL', () => {
	it('reads a four-digit year up to this one, else this year; this year needs no parameter', () => {
		expect(yearParam(null, '2026-12-25')).toBe(2026);
		expect(yearParam('2025', '2026-12-25')).toBe(2025);
		expect(yearParam('2027', '2026-12-25')).toBe(2026);
		expect(yearParam('1999', '2026-12-25')).toBe(2026);
		expect(yearParam('20x5', '2026-12-25')).toBe(2026);
		expect(yearHref(2026, '2026-12-25')).toBe('/stats/year');
		expect(yearHref(2025, '2026-12-25')).toBe('/stats/year?year=2025');
	});
});

describe('yearText', () => {
	it('rounds a time scale to hours above 50 minutes, so its top is never an odd number of hours', () => {
		expect(tickStep('time', 3000)).toBe(60);
		expect(tickStep('time', 3540)).toBe(3600);
		expect(tickStep('reviews', 3540)).toBe(1);
	});

	it('keeps one decimal of an average count, so a small average does not read 0', () => {
		expect(metricText('reviews', 1 / 3, true)).toBe('0.3 reviews');
		expect(metricText('reviews', 1 / 3)).toBe('0 reviews');
	});
});
