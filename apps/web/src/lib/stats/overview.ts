// Progress → Overview (#363; docs/contracts/stats/ "The overview"): the reviews line's average, time this week by
// area and the month's days. Every amount is a rule defined elsewhere (reviews per day: summary.ts; flashcard study
// seconds: goals/amounts.ts; reading seconds: the `read` activity cells; a day's share of the goal: goals/progress.ts;
// the activity level: activity.ts). Pure.

import { levelFor } from '#lib/activity/activity.ts';
import { monthGrid } from '#lib/activity/calendar.ts';
import type { GoalDay } from '#lib/goals/progress.ts';
import { addDays } from '#lib/time/studyDay.ts';

/** reviewAverage: the reviews a day over the whole window (days without reviews count), rounded. */
export function reviewAverage(series: readonly { count: number }[]): number {
	if (series.length === 0) return 0;
	return Math.round(series.reduce((sum, day) => sum + day.count, 0) / series.length);
}

export type TimeArea = 'flashcards' | 'reading';

export interface WeekTime {
	/** The areas that measure time and have some this week, flashcards first. */
	areas: { area: TimeArea; seconds: number }[];
	total: number;
}

/**
 * weekTime: the study time of this week (Monday through today) by area: flashcards (answer time, capped per review)
 * and reading (time with a book open). The other areas count items, not time, so they are not here.
 */
export function weekTime(input: {
	monday: string;
	today: string;
	flashSeconds: (day: string) => number;
	readSeconds: (day: string) => number;
}): WeekTime {
	let flash = 0;
	let read = 0;
	for (let day = input.monday; day <= input.today; day = addDays(day, 1)) {
		flash += input.flashSeconds(day);
		read += input.readSeconds(day);
	}
	const areas = (
		[
			{ area: 'flashcards', seconds: flash },
			{ area: 'reading', seconds: read }
		] as const
	)
		.filter((a) => a.seconds > 0)
		.map((a) => ({ ...a }));
	return { areas, total: flash + read };
}

export interface DayMark {
	vacation: boolean;
	/** 0…1: the dot's size and depth. */
	share: number;
	/** The day counts in the month's line: the goal met, or (without a goal) studied. */
	done: boolean;
}

/**
 * dayMark: one day of the month. A day with a goal shows its share of the goal and is done when met; a day without
 * one shows its activity level (levelFor of its points, a quarter a step) and is done when studied. A vacation day is
 * neither.
 */
export function dayMark(input: { goal: GoalDay | null; points: number; vacation: boolean }): DayMark {
	const { goal, points, vacation } = input;
	if (vacation || goal?.status === 'vacation') return { vacation: true, share: 0, done: false };
	if (goal !== null && (goal.status === 'met' || goal.status === 'open' || goal.status === 'missed')) {
		return { vacation: false, share: goal.fraction, done: goal.status === 'met' };
	}
	return { vacation: false, share: levelFor(points) / 4, done: points > 0 };
}

export interface MonthCell extends DayMark {
	/** The learner day; null for the blanks before the first and after the last. */
	day: string | null;
	future: boolean;
	today: boolean;
}

const BLANK: MonthCell = { day: null, future: false, today: false, vacation: false, share: 0, done: false };

/** monthDays: the month's cells, Monday first, in whole weeks; days after today are future and empty. */
export function monthDays(input: { month: string; today: string; markOf: (day: string) => DayMark }): MonthCell[] {
	return monthGrid(input.month, input.today)
		.flat()
		.map((cell): MonthCell => {
			if (cell.day === null) return BLANK;
			if (cell.future) return { ...BLANK, day: cell.day, future: true };
			return { day: cell.day, future: false, today: cell.day === input.today, ...input.markOf(cell.day) };
		});
}

/** monthLine: the days so far that are not vacation ("of") and how many of them are done. */
export function monthLine(cells: readonly MonthCell[]): { done: number; of: number } {
	let done = 0;
	let of = 0;
	for (const cell of cells) {
		if (cell.day === null || cell.future || cell.vacation) continue;
		of += 1;
		if (cell.done) done += 1;
	}
	return { done, of };
}
