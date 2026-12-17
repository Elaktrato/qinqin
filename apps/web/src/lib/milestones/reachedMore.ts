// The log families of the full list (contract 194, docs/contracts/milestones/ "The full list"): grammar lessons,
// drill answers, card types and the listening, speaking, dictation and writing reviews, texts read and reading
// days, perfect weeks, weekends, the biggest day, early and late study days and comebacks. They read the same ordered
// items as reached.ts (it calls morePass with them) and cross thresholds the same way. Pure.

import { CARD_KINDS } from '#lib/studycore/types.ts';
import { isVacationDay, type Run } from '#lib/studycore/vacation.ts';
import type { StudyDay } from '#lib/time/studyDay.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { isoWeekday, weekOf } from '#lib/weekly/week.ts';
import { FAMILIES, type AchievementFamily, type MilestoneFamily } from './catalogue';
import type { Reached } from './reached';

/** One ordered item of the log pass (reached.ts builds them). */
export type Item =
	| { at: number; id: string; kind: 'review'; cardId: string; mode: unknown }
	| { at: number; id: string; kind: 'read'; seconds: number; bookId: number | null }
	| { at: number; id: string; kind: 'journal'; entryId: string }
	| { at: number; id: string; kind: 'grammar'; lesson: string | null }
	| { at: number; id: string; kind: 'drill' }
	| { at: number; id: string; kind: 'course' };

export type MoreTotals = Record<AchievementFamily, number>;

const HOUR = 3_600_000;
/** Early bird: a study item from 05:00 to before 07:00 of the learner's day. */
const EARLY_FROM = 5 * HOUR;
const EARLY_TO = 7 * HOUR;
/** Night owl: a study item from 23:00 to before 03:00 (one night: the evening's date). */
const LATE_FROM = 23 * HOUR;
const LATE_TO = 3 * HOUR;
/** Comeback: a day active after at least this many non-vacation dates without one. */
const AWAY_DATES = 7;

const MODE_FAMILY: Readonly<Record<string, AchievementFamily>> = {
	listening: 'listening-reviews',
	speaking: 'speaking-reviews',
	dictation: 'dictation-reviews',
	writing: 'writing-reviews'
};

class Crossing {
	private next = 0;
	constructor(
		private readonly family: AchievementFamily,
		private readonly thresholds: readonly number[],
		private readonly out: Reached[]
	) {}

	reach(value: number, at: number, day: string): void {
		while (this.next < this.thresholds.length && value >= this.thresholds[this.next]) {
			this.out.push({ id: `${this.family}:${this.thresholds[this.next]}`, at, day });
			this.next += 1;
		}
	}
}

const isStudy = (item: Item): boolean =>
	item.kind === 'review' || item.kind === 'grammar' || item.kind === 'drill' || item.kind === 'course';

/** Non-vacation dates strictly between `a` and `b` (a < b). */
function awayDates(a: string, b: string, vacation: readonly Run[]): number {
	let n = 0;
	for (let d = addDays(a, 1); d < b; d = addDays(d, 1)) if (!isVacationDay(vacation, d)) n += 1;
	return n;
}

/**
 * morePass: the reached milestones of the full list's log families over the ordered items (pushed into `out`) and
 * their running values at the end.
 */
export function morePass(
	items: readonly Item[],
	day: StudyDay,
	vacation: readonly Run[],
	families: ReadonlySet<MilestoneFamily>,
	out: Reached[]
): MoreTotals {
	const crossing = (family: AchievementFamily): Crossing | null =>
		families.has(family)
			? new Crossing(family, FAMILIES.find((f) => f.family === family)?.thresholds ?? [], out)
			: null;
	const c = {
		lessons: crossing('grammar-lessons'),
		drills: crossing('drill-answers'),
		kinds: crossing('card-kinds'),
		texts: crossing('texts-read'),
		readingDays: crossing('reading-days'),
		perfect: crossing('perfect-weeks'),
		weekends: crossing('weekend-warrior'),
		big: crossing('day-reviews'),
		early: crossing('early-bird'),
		late: crossing('night-owl'),
		comeback: crossing('comeback')
	};
	const modes = new Map<AchievementFamily, Crossing | null>(Object.values(MODE_FAMILY).map((f) => [f, crossing(f)]));
	const totals: MoreTotals = {
		'grammar-lessons': 0,
		'drill-answers': 0,
		'card-kinds': 0,
		'listening-reviews': 0,
		'speaking-reviews': 0,
		'dictation-reviews': 0,
		'writing-reviews': 0,
		'texts-read': 0,
		'reading-days': 0,
		'perfect-weeks': 0,
		'weekend-warrior': 0,
		'day-reviews': 0,
		'early-bird': 0,
		'night-owl': 0,
		comeback: 0
	};
	const lessons = new Set<string>();
	const kinds = new Set<string>();
	const books = new Set<number>();
	const readDates = new Set<string>();
	const activeDates = new Set<string>();
	const activeByWeek = new Map<string, number>();
	const perfectWeeks = new Set<string>();
	const weekends = new Set<string>();
	const reviewsOn = new Map<string, number>();
	const earlyDates = new Set<string>();
	const lateDates = new Set<string>();
	let lastActive: string | null = null;

	for (const item of items) {
		const date = day.dayOf(item.at);
		const vacationDay = isVacationDay(vacation, date);
		if (item.kind === 'review') {
			const n = (reviewsOn.get(date) ?? 0) + 1;
			reviewsOn.set(date, n);
			if (n > totals['day-reviews']) totals['day-reviews'] = n;
			c.big?.reach(n, item.at, date);
			const mode = typeof item.mode === 'string' ? item.mode : null;
			if (mode !== null && (CARD_KINDS as readonly string[]).includes(mode) && !kinds.has(mode)) {
				kinds.add(mode);
				totals['card-kinds'] = kinds.size;
				c.kinds?.reach(kinds.size, item.at, date);
			}
			const family = mode === null ? undefined : MODE_FAMILY[mode];
			if (family !== undefined) {
				totals[family] += 1;
				modes.get(family)?.reach(totals[family], item.at, date);
			}
		} else if (item.kind === 'grammar') {
			if (item.lesson !== null && !lessons.has(item.lesson)) {
				lessons.add(item.lesson);
				totals['grammar-lessons'] = lessons.size;
				c.lessons?.reach(lessons.size, item.at, date);
			}
		} else if (item.kind === 'drill') {
			totals['drill-answers'] += 1;
			c.drills?.reach(totals['drill-answers'], item.at, date);
		} else if (item.kind === 'read') {
			if (item.bookId !== null && !books.has(item.bookId)) {
				books.add(item.bookId);
				totals['texts-read'] = books.size;
				c.texts?.reach(books.size, item.at, date);
			}
			if (!readDates.has(date)) {
				readDates.add(date);
				totals['reading-days'] = readDates.size;
				c.readingDays?.reach(readDates.size, item.at, date);
			}
		}

		if (isStudy(item)) {
			const into = item.at - day.dayStart(date);
			if (into >= EARLY_FROM && into < EARLY_TO && !earlyDates.has(date)) {
				earlyDates.add(date);
				totals['early-bird'] = earlyDates.size;
				c.early?.reach(earlyDates.size, item.at, date);
			}
			// A night belongs to the evening it starts on: 00:00–03:00 counts for the date before.
			const night = into >= LATE_FROM ? date : into < LATE_TO ? addDays(date, -1) : null;
			if (night !== null && !lateDates.has(night)) {
				lateDates.add(night);
				totals['night-owl'] = lateDates.size;
				c.late?.reach(lateDates.size, item.at, date);
			}
		}

		// Days active, as reached.ts counts them: non-vacation dates with any counted item.
		if (vacationDay || activeDates.has(date)) continue;
		activeDates.add(date);
		if (lastActive !== null && awayDates(lastActive, date, vacation) >= AWAY_DATES) {
			totals.comeback += 1;
			c.comeback?.reach(totals.comeback, item.at, date);
		}
		lastActive = date;
		const monday = weekOf(date);
		activeByWeek.set(monday, (activeByWeek.get(monday) ?? 0) + 1);
		const needed = [0, 1, 2, 3, 4, 5, 6].filter((i) => !isVacationDay(vacation, addDays(monday, i))).length;
		if (!perfectWeeks.has(monday) && (activeByWeek.get(monday) ?? 0) >= needed) {
			perfectWeeks.add(monday);
			totals['perfect-weeks'] = perfectWeeks.size;
			c.perfect?.reach(perfectWeeks.size, item.at, date);
		}
		const weekday = isoWeekday(date);
		if (weekday >= 6 && !weekends.has(monday)) {
			const other = addDays(date, weekday === 6 ? 1 : -1);
			if (activeDates.has(other)) {
				weekends.add(monday);
				totals['weekend-warrior'] = weekends.size;
				c.weekends?.reach(weekends.size, item.at, date);
			}
		}
	}
	return totals;
}
