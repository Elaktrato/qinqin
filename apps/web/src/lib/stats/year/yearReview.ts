// Your year in review (Progress → Your year): one calendar year of one workspace, counted from the study history the
// app already holds (reviews, practice answers, grammar lessons, drills, course steps, reading) and the server's
// activity cells. One pass builds the days of the year; the charts, the calendar and the records are views of them
// (yearSeries.ts). Pure. Rule and fixture: docs/contracts/stats/ ("Your year").

import type { ActivityCell } from '#lib/api/stats.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { flashcardAmounts } from '#lib/goals/amounts.ts';
import { streakRuns } from '#lib/studycore/exp.ts';
import type { CourseStep } from '#lib/studycore/courseCounting.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import type { GrammarRun } from '#lib/studycore/grammarRuns.ts';
import { isValidReview } from '#lib/studycore/scheduler.ts';
import type { PracticeEvent, ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import { isVacationDay, type Run } from '#lib/studycore/vacation.ts';
import { bookIdOf, readSeconds } from '#lib/stats/readingTime.ts';
import { addDays, type StudyDay } from '#lib/time/studyDay.ts';
import { weekOf } from '#lib/weekly/week.ts';

const HOUR = 3_600_000;
/** How many hardest words the review lists. */
export const HARDEST_WORDS = 10;
/** How many books the review lists. */
export const TOP_BOOKS = 5;

export interface YearDay {
	/** A learner day of the year (YYYY-MM-DD). */
	date: string;
	/** Valid flashcard reviews. */
	reviews: number;
	/** Cards seen for the first time (their first valid review ever). */
	newCards: number;
	/** Capped answer time and finished course lessons (goals/amounts.ts), in seconds. */
	studySeconds: number;
	/** Tracked reading (the reader's `read` events, clamped as readingTime.ts does), in seconds. */
	readSeconds: number;
	/** All activity points of the workspace on the date; null when the activity cells could not be read. */
	points: number | null;
	/** Anything was done: a study item, reading, or activity points. */
	active: boolean;
	vacation: boolean;
}

export interface YearMonth {
	/** YYYY-MM. */
	month: string;
	reviews: number;
	/** Reviews graded Again. */
	again: number;
	activeDays: number;
}

export interface HardWord {
	entryId: number;
	/** The word as its card was added (StudyCard.written); null for an old card without the snapshot. */
	written: string | null;
	/** Reviews graded Again in the year, over all the entry's cards. */
	again: number;
	reviews: number;
}

export interface YearRecord {
	/** A date, a week's Monday or a month (YYYY-MM). */
	key: string;
	value: number;
}

export interface YearStreak {
	days: number;
	start: string;
	end: string;
}

export interface YearReview {
	year: number;
	/** Jan 1 of the year. */
	from: string;
	/** The last counted date: Dec 31, or today while the year runs. */
	last: string;
	inProgress: boolean;
	/** The first active date of the year; null when nothing was done. */
	first: string | null;
	/** The workspace has no study item or reading before the year: the learner began in it. */
	beganThisYear: boolean;
	/** Jan 1 … last, one entry a date. */
	days: YearDay[];
	months: YearMonth[];
	totals: {
		activeDays: number;
		reviews: number;
		newCards: number;
		studySeconds: number;
		readSeconds: number;
		/** null offline. */
		points: number | null;
		grammarLessons: number;
		drillAnswers: number;
		practiceAnswers: number;
		courseSteps: number;
	};
	/** Valid reviews by grade: Again, Hard, Good, Easy. */
	grades: [number, number, number, number];
	/** Valid reviews by card kind (payload mode), most first. */
	kinds: { kind: string; count: number }[];
	/** Study items and reading by the hour of the learner's day they started in (0–23). */
	hours: number[];
	/** The longest run of study days inside the year (the streak's rule: vacation days are neutral). */
	streak: YearStreak | null;
	hardest: HardWord[];
	/** Reading time per book, most first; bookId null for a read event without a usable book. */
	books: { bookId: number | null; seconds: number }[];
	/** Points per activity type (the server's cells), most first; [] offline. */
	mix: { type: string; points: number }[];
	records: {
		mostReviews: YearRecord | null;
		/** Study and reading seconds. */
		longestDay: YearRecord | null;
		bestWeek: YearRecord | null;
		bestMonth: YearRecord | null;
	};
}

export interface YearInputs {
	year: number;
	now: number;
	day: StudyDay;
	workspaceId: number;
	reviews: readonly ReviewEvent[];
	practice?: readonly PracticeEvent[];
	grammarRuns?: readonly GrammarRun[];
	drillAnswers?: readonly DrillAnswer[];
	courseSteps?: readonly CourseStep[];
	courseEvents?: readonly Pick<StudyEvent, 'id' | 'ts' | 'type' | 'payload'>[];
	/** The workspace's events (only `read` ones count). */
	events?: readonly { ts: string; type: string; workspaceId?: number; payload?: unknown }[];
	cards: readonly StudyCard[];
	vacation: readonly Run[];
	/** null = the activity request failed (offline). */
	activity: { cells: readonly ActivityCell[] } | null;
}

/** The time a day counts on the charts: study and reading. */
export function dayTime(day: Pick<YearDay, 'studySeconds' | 'readSeconds'>): number {
	return day.studySeconds + day.readSeconds;
}

function best<T>(items: readonly T[], key: (item: T) => string, value: (item: T) => number): YearRecord | null {
	let top: YearRecord | null = null;
	for (const item of items) {
		const v = value(item);
		if (v > 0 && (top === null || v > top.value)) top = { key: key(item), value: v };
	}
	return top;
}

function sumBy(days: readonly YearDay[], keyOf: (day: YearDay) => string): YearRecord[] {
	const out = new Map<string, number>();
	for (const day of days) out.set(keyOf(day), (out.get(keyOf(day)) ?? 0) + dayTime(day));
	return [...out].map(([key, value]) => ({ key, value }));
}

/** The longest run of study dates (sorted, distinct, vacation dates left out) and where it starts and ends. */
function longestRun(dates: readonly string[], vacation: readonly Run[]): YearStreak | null {
	const runs = streakRuns(dates, vacation);
	let top: YearStreak | null = null;
	let start = '';
	runs.forEach((run, i) => {
		if (run === 1) start = dates[i];
		if (top === null || run > top.days) top = { days: run, start, end: dates[i] };
	});
	return top;
}

function hardestWords(
	reviews: readonly ReviewEvent[],
	cards: readonly StudyCard[],
	inYear: (ms: number) => boolean
): HardWord[] {
	const byCard = new Map(cards.map((card) => [card.id, card]));
	const byEntry = new Map<number, HardWord>();
	for (const review of reviews) {
		const at = Date.parse(review.ts);
		if (!inYear(at)) continue;
		const card = byCard.get(review.payload.cardId);
		if (card === undefined) continue;
		let word = byEntry.get(card.entryId);
		if (word === undefined) {
			word = { entryId: card.entryId, written: null, again: 0, reviews: 0 };
			byEntry.set(card.entryId, word);
		}
		if (word.written === null && typeof card.written === 'string' && card.written !== '')
			word.written = card.written;
		word.reviews += 1;
		if (review.payload.grade === 1) word.again += 1;
	}
	return [...byEntry.values()]
		.filter((word) => word.again > 0)
		.sort((a, b) => b.again - a.again || b.reviews - a.reviews || a.entryId - b.entryId)
		.slice(0, HARDEST_WORDS);
}

/**
 * yearReview counts one calendar year of one workspace. Items of other workspaces, invalid reviews and items dated
 * after today (a fast device clock) are ignored. A day is active with a valid review, a practice answer, a grammar
 * lesson, a drill answer, a course step, tracked reading or activity points; the streak counts the study items only
 * (as the app's streak does) with vacation days neutral.
 */
export function yearReview(input: YearInputs): YearReview {
	const { day, workspaceId, year } = input;
	const today = day.today(input.now);
	const from = `${String(year).padStart(4, '0')}-01-01`;
	const end = `${String(year).padStart(4, '0')}-12-31`;
	const last = end < today ? end : today;
	const startMs = day.dayStart(from);
	const endMs = day.dayStart(addDays(last, 1));
	const inYear = (ms: number): boolean => ms >= startMs && ms < endMs;
	const own = <T extends { workspaceId?: number }>(items: readonly T[] | undefined): T[] =>
		(items ?? []).filter((item) => item.workspaceId === undefined || item.workspaceId === workspaceId);

	const reviews = own(input.reviews).filter(isValidReview);
	const practice = own(input.practice).filter(isValidReview);
	const grammar = own(input.grammarRuns);
	const drills = own(input.drillAnswers);
	const steps = own(input.courseSteps);
	const reads = own(input.events).filter((e) => e.type === 'read' && readSeconds(e.payload) > 0);

	const dates: string[] = [];
	for (let d = from; d <= last; d = addDays(d, 1)) dates.push(d);
	const index = new Map(dates.map((d, i) => [d, i]));
	const days: YearDay[] = dates.map((date) => ({
		date,
		reviews: 0,
		newCards: 0,
		studySeconds: 0,
		readSeconds: 0,
		points: input.activity === null ? null : 0,
		active: false,
		vacation: isVacationDay(input.vacation, date)
	}));
	const at = (ms: number): YearDay | undefined =>
		Number.isFinite(ms) && inYear(ms) ? days[index.get(day.dayOf(ms)) ?? -1] : undefined;

	const flash = flashcardAmounts(reviews, day.dayOf, input.courseEvents ?? []);
	for (const d of days) {
		const f = flash.get(d.date);
		if (f !== undefined) {
			d.newCards = f.newCards;
			d.studySeconds = f.studySeconds;
		}
	}

	const grades: [number, number, number, number] = [0, 0, 0, 0];
	const kinds = new Map<string, number>();
	const hours = Array.from({ length: 24 }, () => 0);
	const studyDates = new Set<string>();
	const counted = { grammarLessons: 0, drillAnswers: 0, practiceAnswers: 0, courseSteps: 0 };
	const moment = (ms: number, study: boolean): YearDay | undefined => {
		const d = at(ms);
		if (d === undefined) return undefined;
		d.active = true;
		if (study && !d.vacation) studyDates.add(d.date);
		const hour = Math.floor((ms - day.dayStart(d.date)) / HOUR);
		hours[Math.max(0, Math.min(23, hour))] += 1;
		return d;
	};

	for (const review of reviews) {
		const d = moment(Date.parse(review.ts), true);
		if (d === undefined) continue;
		d.reviews += 1;
		grades[review.payload.grade - 1] += 1;
		const kind = typeof review.payload.mode === 'string' ? review.payload.mode : 'vocab';
		kinds.set(kind, (kinds.get(kind) ?? 0) + 1);
	}
	for (const answer of practice) if (moment(Date.parse(answer.ts), true)) counted.practiceAnswers += 1;
	for (const run of grammar) if (moment(run.at, true)) counted.grammarLessons += 1;
	for (const answer of drills) if (moment(answer.at, true)) counted.drillAnswers += 1;
	for (const step of steps) if (moment(step.at, true)) counted.courseSteps += 1;

	const books = new Map<number | null, number>();
	for (const event of reads) {
		const d = moment(Date.parse(event.ts), false);
		if (d === undefined) continue;
		const seconds = readSeconds(event.payload);
		d.readSeconds += seconds;
		const book = bookIdOf(event.payload);
		books.set(book, (books.get(book) ?? 0) + seconds);
	}

	const mix = new Map<string, number>();
	for (const cell of input.activity?.cells ?? []) {
		if (cell.workspace !== workspaceId || typeof cell.points !== 'number' || !Number.isFinite(cell.points))
			continue;
		const d = days[index.get(cell.day) ?? -1];
		if (d === undefined) continue;
		d.points = (d.points ?? 0) + cell.points;
		if (cell.points > 0) {
			d.active = true;
			mix.set(cell.type, (mix.get(cell.type) ?? 0) + cell.points);
		}
	}

	const months: YearMonth[] = Array.from({ length: 12 }, (_, i) => ({
		month: `${from.slice(0, 4)}-${String(i + 1).padStart(2, '0')}`,
		reviews: 0,
		again: 0,
		activeDays: 0
	}));
	for (const d of days) {
		const m = months[Number(d.date.slice(5, 7)) - 1];
		m.reviews += d.reviews;
		if (d.active) m.activeDays += 1;
	}
	for (const review of reviews) {
		if (review.payload.grade !== 1) continue;
		const d = at(Date.parse(review.ts));
		if (d !== undefined) months[Number(d.date.slice(5, 7)) - 1].again += 1;
	}

	const sum = (f: (d: YearDay) => number): number => days.reduce((n, d) => n + f(d), 0);
	const firstActive = days.find((d) => d.active)?.date ?? null;
	const before = (ms: number): boolean => Number.isFinite(ms) && ms < startMs;
	const beganThisYear =
		firstActive !== null &&
		!reviews.some((r) => before(Date.parse(r.ts))) &&
		!practice.some((p) => before(Date.parse(p.ts))) &&
		![...grammar, ...drills, ...steps].some((item) => before(item.at)) &&
		!reads.some((e) => before(Date.parse(e.ts)));

	return {
		year,
		from,
		last,
		inProgress: last < end,
		first: firstActive,
		beganThisYear,
		days,
		months,
		totals: {
			activeDays: days.filter((d) => d.active).length,
			reviews: sum((d) => d.reviews),
			newCards: sum((d) => d.newCards),
			studySeconds: sum((d) => d.studySeconds),
			readSeconds: sum((d) => d.readSeconds),
			points: input.activity === null ? null : sum((d) => d.points ?? 0),
			...counted
		},
		grades,
		kinds: [...kinds]
			.map(([kind, count]) => ({ kind, count }))
			.sort((a, b) => b.count - a.count || (a.kind < b.kind ? -1 : 1)),
		hours,
		streak: longestRun([...studyDates].sort(), input.vacation),
		hardest: hardestWords(reviews, input.cards, inYear),
		books: [...books]
			.map(([bookId, seconds]) => ({ bookId, seconds }))
			.sort((a, b) => b.seconds - a.seconds || (a.bookId ?? Infinity) - (b.bookId ?? Infinity))
			.slice(0, TOP_BOOKS),
		mix: [...mix]
			.map(([type, points]) => ({ type, points }))
			.sort((a, b) => b.points - a.points || (a.type < b.type ? -1 : 1)),
		records: {
			mostReviews: best(
				days,
				(d) => d.date,
				(d) => d.reviews
			),
			longestDay: best(days, (d) => d.date, dayTime),
			bestWeek: best(
				sumBy(days, (d) => weekOf(d.date)),
				(r) => r.key,
				(r) => r.value
			),
			bestMonth: best(
				sumBy(days, (d) => d.date.slice(0, 7)),
				(r) => r.key,
				(r) => r.value
			)
		}
	};
}
