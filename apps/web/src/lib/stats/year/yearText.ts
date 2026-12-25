// The words of Your year: measure and grain names, a value in its unit, the name of a bucket, the hour of a day.
// Formatting only; the numbers come from yearReview.ts and yearSeries.ts.

import { formatDay, formatNumber, formatTime } from '#lib/i18n/format.ts';
import { t } from '#lib/i18n/index.ts';
import { formatDuration } from '#lib/stats/readingTime.ts';
import type { YearBucket, YearGrain, YearMetric } from './yearSeries';

export function metricName(metric: YearMetric): string {
	switch (metric) {
		case 'time':
			return t('stats.year.metric.time');
		case 'reviews':
			return t('stats.year.metric.reviews');
		case 'newCards':
			return t('stats.year.metric.newCards');
		case 'reading':
			return t('stats.year.metric.reading');
		case 'points':
			return t('stats.year.metric.points');
	}
}

export function grainName(grain: YearGrain): string {
	switch (grain) {
		case 'day':
			return t('stats.year.grain.day');
		case 'week':
			return t('stats.year.grain.week');
		case 'month':
			return t('stats.year.grain.month');
	}
}

/** metricText: a value of a measure in words ("1 h 05 min", "41 reviews"); an average keeps one decimal ("0.3 reviews"). */
export function metricText(metric: YearMetric, value: number, average = false): string {
	const count = average ? Math.round(value * 10) / 10 : Math.round(value);
	switch (metric) {
		case 'time':
		case 'reading':
			return formatDuration(value);
		case 'reviews':
			return t('stats.year.value.reviews', { count, n: formatNumber(count) });
		case 'newCards':
			return t('stats.year.value.newCards', { count, n: formatNumber(count) });
		case 'points':
			return t('stats.year.value.points', { count, n: formatNumber(count) });
	}
}

/** tickText: a chart tick of a measure (minutes or hours for time, a plain number else). */
export function tickText(metric: YearMetric, value: number): string {
	if (metric !== 'time' && metric !== 'reading') return formatNumber(value, { maximumFractionDigits: 1 });
	return value >= 3600
		? t('stats.year.tick.hours', { n: formatNumber(value / 3600, { maximumFractionDigits: 1 }) })
		: t('stats.year.tick.minutes', { n: formatNumber(value / 60, { maximumFractionDigits: 1 }) });
}

export function dayName(date: string): string {
	return formatDay(date, { day: 'numeric', month: 'short' });
}

export function monthName(month: string, style: 'long' | 'short' = 'long'): string {
	return formatDay(`${month.slice(0, 7)}-01`, { month: style });
}

/** bucketName: a day ("12 Mar"), a week ("Week of 9 Mar") or a month ("March"). */
export function bucketName(bucket: Pick<YearBucket, 'from'>, grain: YearGrain): string {
	if (grain === 'month') return monthName(bucket.from);
	if (grain === 'week') return t('stats.year.weekOf', { date: dayName(bucket.from) });
	return dayName(bucket.from);
}

/** axisText: the label under a column, one every few columns so they do not collide ('' for the rest). */
export function axisText(buckets: readonly YearBucket[], i: number, grain: YearGrain): string {
	const b = buckets[i];
	if (grain === 'month') return monthName(b.from, 'short');
	if (grain === 'week') {
		const first = i === 0 || buckets[i - 1].from.slice(5, 7) !== b.from.slice(5, 7);
		const every = buckets.length > 26 ? 2 : 1;
		return first && Number(b.from.slice(5, 7)) % every === 0 ? monthName(b.from, 'short') : '';
	}
	if (buckets.length > 62) return b.from.endsWith('-01') ? monthName(b.from, 'short') : '';
	const step = buckets.length > 21 ? 7 : buckets.length > 10 ? 3 : 1;
	return i % step === 0 ? dayName(b.from) : '';
}

/** hourName: an hour of the day in the locale's form ("09", "9 AM"). */
export function hourName(hour: number): string {
	// A fixed instant at that hour in UTC, written in UTC: only the hour's form is wanted, never a day.
	return formatTime(`2000-01-01T${String(hour).padStart(2, '0')}:00:00Z`, { hour: 'numeric', timeZone: 'UTC' });
}

/** tickStep: the unit a measure's chart scale rounds to (a minute or an hour for time, 1 for counts). Above 50 min
 * the scale rounds to hours: minutes would round 51 to 59 min up to 100 min, a top written as 1.7 h. */
export function tickStep(metric: YearMetric, max: number): number {
	if (metric !== 'time' && metric !== 'reading') return 1;
	return max > 3000 ? 3600 : 60;
}
