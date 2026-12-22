// The study plan's pace (#226): from what is left of a target (progress.ts), the study days to its date and the
// vacation runs, the amounts a day and a week, the recent pace, the projected date, the status, the expected reviews
// a day and this week's line. Pure. Rule and fixture: docs/contracts/studyplan/ (pace.json).

import { addDays, daysBetweenDates } from '#lib/time/studyDay.ts';
import { isVacationDay, type Run } from '#lib/studycore/vacation.ts';
import type { KindCount } from './progress';

/** The learner days before today the recent pace looks at. */
export const RECENT_DAYS = 14;
/** Projected at least this many days before the date: ahead. */
export const AHEAD_DAYS = 7;
/** The reviews a day one more new word a day adds once the plan runs (about five reviews in a word's first month). */
export const REVIEWS_PER_NEW_WORD = 5;
/** Above these a plan is hard to keep up. */
export const HEAVY_WORDS_PER_DAY = 25;
export const HEAVY_REVIEWS_PER_DAY = 300;
/** No projection further than this (about ten years). */
export const MAX_PROJECTION_DAYS = 3660;

export type PlanStatus = 'reached' | 'passed' | 'unknown' | 'ahead' | 'on-track' | 'behind';

export interface PaceInput {
	today: string;
	date: string;
	vacation: readonly Run[];
	words: KindCount;
	grammar: KindCount | null;
	units: KindCount | null;
	reviews: { byDay: Readonly<Record<string, number>> };
}

export interface KindPace {
	/** What was left at the start of today. */
	left: number;
	/** null once the date has passed. */
	perDay: number | null;
	perWeek: number | null;
}

export interface PlanPace {
	status: PlanStatus;
	/** The study days from today to the date (at least 1); 0 once the date has passed. */
	daysLeft: number;
	/** The learner day the words are all started at the recent pace; null without one or beyond ten years. */
	projected: string | null;
	/** Words started a study day over the last 14 days, to one decimal; null with no study day in them. */
	recentPace: number | null;
	reviewsPerDay: number;
	heavy: boolean;
	words: KindPace;
	grammar: KindPace | null;
	units: KindPace | null;
	/** This week (Monday to Sunday): the words planned and the words started so far. */
	week: { from: string; planned: number | null; done: number };
}

function ceilDiv(a: number, b: number): number {
	return Math.ceil(a / b);
}

/** mondayOf: the Monday of a learner day's week. */
function mondayOf(day: string): string {
	const weekday = new Date(`${day}T00:00:00Z`).getUTCDay();
	return addDays(day, -((weekday + 6) % 7));
}

/** The study plan's pace (#226): amounts a day and a week, the projected date, the status and this week's line. */
export function planPace(input: PaceInput): PlanPace {
	const { today, date, vacation } = input;
	const isStudyDay = (day: string): boolean => !isVacationDay(vacation, day);
	const passed = date < today;

	let daysLeft = 0;
	if (!passed) {
		let n = 0;
		for (let day = today; day <= date; day = addDays(day, 1)) if (isStudyDay(day)) n++;
		daysLeft = Math.max(1, n);
	}

	const paced = (kind: KindCount | null): KindPace | null => {
		if (kind === null) return null;
		const left = kind.remaining + (kind.byDay[today] ?? 0);
		if (passed) return { left, perDay: null, perWeek: null };
		return { left, perDay: ceilDiv(left, daysLeft), perWeek: ceilDiv(7 * left, daysLeft) };
	};
	const words = paced(input.words)!;

	let windowDays = 0;
	let started = 0;
	let reviews = 0;
	for (let i = RECENT_DAYS; i >= 1; i--) {
		const day = addDays(today, -i);
		if (isStudyDay(day)) windowDays++;
		started += input.words.byDay[day] ?? 0;
		reviews += input.reviews.byDay[day] ?? 0;
	}
	const hasPace = windowDays > 0;
	const recentPace = hasPace ? Math.round((started * 10) / windowDays) / 10 : null;
	const recentReviews = hasPace ? reviews / windowDays : 0;
	const extra = words.perDay === null ? 0 : Math.max(0, words.perDay - (hasPace ? started / windowDays : 0));
	const reviewsPerDay = Math.round(recentReviews + REVIEWS_PER_NEW_WORD * extra);
	const heavy =
		words.perDay !== null && (words.perDay > HEAVY_WORDS_PER_DAY || reviewsPerDay > HEAVY_REVIEWS_PER_DAY);

	const leftNow = input.words.remaining;
	let projected: string | null = null;
	if (leftNow === 0) projected = today;
	else if (hasPace && started > 0) {
		// The exact pace: started / windowDays words a study day.
		const need = ceilDiv(leftNow * windowDays, started);
		let day = today;
		let counted = 0;
		for (let steps = 0; counted < need && steps < MAX_PROJECTION_DAYS; steps++) {
			day = addDays(day, 1);
			if (isStudyDay(day)) counted++;
		}
		projected = counted === need ? day : null;
	}

	let status: PlanStatus;
	if (leftNow === 0) status = 'reached';
	else if (passed) status = 'passed';
	else if (!hasPace || started === 0) status = 'unknown';
	else if (projected === null) status = 'behind';
	else if (daysBetweenDates(projected, date) >= AHEAD_DAYS) status = 'ahead';
	else if (projected <= date) status = 'on-track';
	else status = 'behind';

	const monday = mondayOf(today);
	let weekStudyDays = 0;
	let done = 0;
	for (let i = 0; i < 7; i++) {
		const day = addDays(monday, i);
		if (isStudyDay(day)) weekStudyDays++;
		if (day <= today) done += input.words.byDay[day] ?? 0;
	}

	return {
		status,
		daysLeft,
		projected,
		recentPace,
		reviewsPerDay,
		heavy,
		words,
		grammar: paced(input.grammar),
		units: paced(input.units),
		week: { from: monday, planned: words.perDay === null ? null : words.perDay * weekStudyDays, done }
	};
}
