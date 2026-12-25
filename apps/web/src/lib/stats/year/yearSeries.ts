// The views of a year in review the learner plays with: one measure (time, reviews, new words, reading, points) over
// the year by day, week or month, its average per weekday, and the year's calendar shaded by it. Pure: every view is
// computed from YearReview.days. Rule: docs/contracts/stats/ ("Your year").

import { addDays } from '#lib/time/studyDay.ts';
import { isoWeekday, weekOf } from '#lib/weekly/week.ts';
import { dayTime, type YearDay, type YearReview } from './yearReview';

export type YearMetric = 'time' | 'reviews' | 'newCards' | 'reading' | 'points';
export type YearGrain = 'day' | 'week' | 'month';

export const YEAR_METRICS: readonly YearMetric[] = ['time', 'reviews', 'newCards', 'reading', 'points'];
export const YEAR_GRAINS: readonly YearGrain[] = ['day', 'week', 'month'];

/** Spans up to this many days are drawn day by day when the learner has not picked a grain. */
const DAYS_UP_TO = 45;
/** Spans up to this many days are drawn week by week; longer ones month by month. */
const WEEKS_UP_TO = 180;

export interface YearBucket {
	/** The bucket's first date (a date, a Monday or the 1st; never before Jan 1). */
	from: string;
	/** Its last counted date (never after the review's last). */
	to: string;
	value: number;
	/** The bucket holds today (a running year's last bucket). */
	current: boolean;
}

export interface CalendarCell {
	date: string;
	/** 0 nothing … 4 the busiest quarter of the year's best day; null for a date after the last counted one. */
	level: 0 | 1 | 2 | 3 | 4 | null;
	value: number;
	vacation: boolean;
}

/** metricValue: what one day counts in a measure (seconds for time and reading, else a count). */
export function metricValue(day: YearDay, metric: YearMetric): number {
	switch (metric) {
		case 'time':
			return dayTime(day);
		case 'reviews':
			return day.reviews;
		case 'newCards':
			return day.newCards;
		case 'reading':
			return day.readSeconds;
		case 'points':
			return day.points ?? 0;
	}
}

/** metricsOf: the measures the review can show; points need the activity cells (not offline). */
export function metricsOf(review: Pick<YearReview, 'totals'>): YearMetric[] {
	return YEAR_METRICS.filter((m) => m !== 'points' || review.totals.points !== null);
}

/** spanStart: where the charts begin, the first active date (the last date when nothing was done). */
export function spanStart(review: Pick<YearReview, 'first' | 'last'>): string {
	return review.first ?? review.last;
}

/**
 * autoGrain: the grain that fills the chart for the span from the first active date to the last counted one: days for
 * up to 45 days (a few weeks of data still make a full chart), weeks up to 180, months beyond.
 */
export function autoGrain(review: Pick<YearReview, 'first' | 'last'>): YearGrain {
	let n = 0;
	for (let d = spanStart(review); d <= review.last && n <= WEEKS_UP_TO; d = addDays(d, 1)) n += 1;
	return n <= DAYS_UP_TO ? 'day' : n <= WEEKS_UP_TO ? 'week' : 'month';
}

function bucketStart(date: string, grain: YearGrain): string {
	if (grain === 'week') return weekOf(date);
	if (grain === 'month') return `${date.slice(0, 7)}-01`;
	return date;
}

/**
 * yearBuckets sums a measure over the buckets of a grain, from the bucket of the first active date to the last counted
 * date, oldest first. A week that begins in the year before starts at Jan 1.
 */
export function yearBuckets(review: YearReview, metric: YearMetric, grain: YearGrain, today: string): YearBucket[] {
	const first = bucketStart(spanStart(review), grain);
	const out: YearBucket[] = [];
	let key = '';
	let open: YearBucket | null = null;
	for (const day of review.days) {
		if (day.date < first) continue;
		const from = bucketStart(day.date, grain);
		if (open === null || from !== key) {
			key = from;
			open = { from: from < review.from ? review.from : from, to: day.date, value: 0, current: false };
			out.push(open);
		}
		open.to = day.date;
		open.value += metricValue(day, metric);
		if (day.date === today) open.current = true;
	}
	return out;
}

/**
 * weekdayAverages: the measure's average per weekday (Monday first) over the dates from the first active one to the
 * last counted one; 0 for a weekday the span has not reached.
 */
export function weekdayAverages(review: YearReview, metric: YearMetric): number[] {
	const sums = Array.from({ length: 7 }, () => 0);
	const counts = Array.from({ length: 7 }, () => 0);
	const start = spanStart(review);
	for (const day of review.days) {
		if (day.date < start) continue;
		const i = isoWeekday(day.date) - 1;
		sums[i] += metricValue(day, metric);
		counts[i] += 1;
	}
	return sums.map((sum, i) => (counts[i] === 0 ? 0 : sum / counts[i]));
}

/**
 * yearCalendar: the year as weeks (Monday first) from the week of Jan 1 to the week of Dec 31, each a column of seven
 * cells; dates outside the year are null. A counted date's level is 0 with nothing, else its value's quarter of the
 * year's busiest day (1 up to a quarter … 4 above three quarters), so a light year still shows its shape.
 */
export function yearCalendar(review: YearReview, metric: YearMetric): (CalendarCell | null)[][] {
	const byDate = new Map(review.days.map((d) => [d.date, d]));
	const max = Math.max(0, ...review.days.map((d) => metricValue(d, metric)));
	const end = `${review.from.slice(0, 4)}-12-31`;
	const weeks: (CalendarCell | null)[][] = [];
	for (let monday = weekOf(review.from); monday <= end; monday = addDays(monday, 7)) {
		const week: (CalendarCell | null)[] = [];
		for (let i = 0; i < 7; i++) {
			const date = addDays(monday, i);
			if (date < review.from || date > end) {
				week.push(null);
				continue;
			}
			const day = byDate.get(date);
			if (day === undefined) {
				week.push({ date, level: null, value: 0, vacation: false });
				continue;
			}
			const value = metricValue(day, metric);
			const level = value <= 0 || max <= 0 ? 0 : (Math.min(4, Math.ceil((value / max) * 4)) as 1 | 2 | 3 | 4);
			week.push({ date, level, value, vacation: day.vacation });
		}
		weeks.push(week);
	}
	return weeks;
}
