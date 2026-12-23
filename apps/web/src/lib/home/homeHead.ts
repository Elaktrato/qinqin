// Home's head (v0.11.0 design §7, §10; Main board; #358): the streak numbers, the last 28 learner days as water
// marks, today's minutes and "What you're studying". Pure: the caller passes one workspace's history and the
// learner's day. The streak is the shared one (studycore/exp dailyStreak), the minutes the goals' flashcard amounts
// and every stage the shared stage module's (lib/stages, wordStage); nothing here defines a rule of its own except
// how full a day looks on the strip.

import { flashcardAmounts } from '#lib/goals/amounts.ts';
import { STUDIED_STAGES, wordStage, type StudiedStage } from '#lib/stages/stages.ts';
import type { CourseStep } from '#lib/studycore/courseCounting.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import { dailyStreak } from '#lib/studycore/exp.ts';
import type { GrammarRun } from '#lib/studycore/grammarRuns.ts';
import { isValidReview } from '#lib/studycore/scheduler.ts';
import type { PracticeEvent, ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import { isVacationDay, type Run } from '#lib/studycore/vacation.ts';
import { addDays, type StudyDay } from '#lib/time/studyDay.ts';

/** What a learner day's study is made of: the items that keep the streak (exp.ts dailyStreak). */
export interface StudyItems {
	reviews: readonly ReviewEvent[];
	grammarRuns?: readonly GrammarRun[];
	drillAnswers?: readonly DrillAnswer[];
	courseSteps?: readonly Pick<CourseStep, 'at'>[];
	practice?: readonly PracticeEvent[];
}

/** The strip's days (the Main board: four weeks). */
export const STRIP_DAYS = 28;
/** Study items that make a full day on the strip (three rings); fewer draw fewer rings. */
export const FULL_DAY_ITEMS = 20;

/** studyDayCounts: how many study items each learner day holds (valid reviews and practice, runs, answers, steps). */
export function studyDayCounts(items: StudyItems, dayOf: (ms: number) => string): Map<string, number> {
	const instants = [
		...items.reviews.filter(isValidReview).map((r) => Date.parse(r.ts)),
		...(items.practice ?? []).filter(isValidReview).map((p) => Date.parse(p.ts)),
		...(items.grammarRuns ?? []).map((r) => r.at),
		...(items.drillAnswers ?? []).map((a) => a.at),
		...(items.courseSteps ?? []).map((s) => s.at)
	];
	const out = new Map<string, number>();
	for (const at of instants) {
		if (!Number.isFinite(at)) continue;
		const day = dayOf(at);
		out.set(day, (out.get(day) ?? 0) + 1);
	}
	return out;
}

export interface StreakStats {
	current: number;
	best: number;
	/** The last learner day with study (today or before), null when there is none. */
	lastStudied: string | null;
	todayDone: boolean;
}

/** streakStats: the shared streak and the last day studied (days after today, a clock set ahead, do not count). */
export function streakStats(items: StudyItems, now: number, day: StudyDay, vacation: readonly Run[]): StreakStats {
	const streak = dailyStreak(
		items.reviews,
		now,
		day,
		vacation,
		items.grammarRuns ?? [],
		items.drillAnswers ?? [],
		items.courseSteps ?? [],
		items.practice ?? []
	);
	const today = day.today(now);
	let lastStudied: string | null = null;
	for (const d of studyDayCounts(items, day.dayOf).keys()) {
		if (d <= today && (lastStudied === null || d > lastStudied)) lastStudied = d;
	}
	return { ...streak, lastStudied };
}

export interface StripDay {
	day: string;
	today: boolean;
	/** 0–1: how full the day was (RippleMark strength); 0 for a day without study. */
	strength: number;
	vacation: boolean;
	count: number;
}

/** stripDays: the last `days` learner days up to today, oldest first. */
export function stripDays(
	counts: ReadonlyMap<string, number>,
	today: string,
	vacation: readonly Run[],
	days = STRIP_DAYS
): StripDay[] {
	return Array.from({ length: days }, (_, i) => {
		const day = addDays(today, i - (days - 1));
		const count = counts.get(day) ?? 0;
		return {
			day,
			today: day === today,
			strength: count > 0 ? Math.min(1, count / FULL_DAY_ITEMS) : 0,
			vacation: isVacationDay(vacation, day),
			count
		};
	});
}

/** minutesByDay: the flashcard answer time and course lesson time (the goals' amount) of each of `days` (the strip's learner days), rounded to
 *  whole minutes, 0 for a day without answers. A plain record, not a Map: Home's head is kept on the device as JSON
 *  (#485, widgets/homeData.ts). */
export function minutesByDay(
	reviews: readonly ReviewEvent[],
	dayOf: (ms: number) => string,
	days: readonly string[],
	courseEvents: Parameters<typeof flashcardAmounts>[2] = []
): Record<string, number> {
	const amounts = flashcardAmounts(reviews, dayOf, courseEvents);
	return Object.fromEntries(days.map((day) => [day, Math.round((amounts.get(day)?.studySeconds ?? 0) / 60)]));
}

export type StudyArea = 'flashcards' | 'drills' | 'grammar' | 'listening';
/** The areas in the board's order. */
export const STUDY_AREAS: readonly StudyArea[] = ['flashcards', 'drills', 'grammar', 'listening'];
/** The card kinds that count as Listening (#135, #229); every other kind is Flashcards. */
const LISTENING_KINDS: readonly StudyCardKind[] = ['listening', 'dictation'];

export type StageCounts = Record<StudiedStage, number>;

export interface AreaStages {
	area: StudyArea;
	counts: StageCounts;
	total: number;
}

type Scheduled = { state: number; stability: number } | null;

function emptyStages(): StageCounts {
	return { new: 0, learning: 0, young: 0, mature: 0, mastered: 0 };
}

function countStages(schedules: Iterable<Scheduled>): AreaStages['counts'] & { total: number } {
	const counts = { ...emptyStages(), total: 0 };
	for (const schedule of schedules) {
		counts[wordStage(schedule)] += 1;
		counts.total += 1;
	}
	return counts;
}

/**
 * studyAreas: what the learner studies by area, each item at its stage by the shared rule (wordStage over its
 * FSRS schedule): Flashcards (the cards but listening ones), Drills (answered drill items), Grammar (learned
 * points), Listening (listening and dictation cards). An area with nothing in it is left out.
 */
export function studyAreas(input: {
	cards: readonly StudyCard[];
	schedule: (card: StudyCard) => Scheduled;
	drills: Iterable<Scheduled>;
	grammar: Iterable<Scheduled>;
}): AreaStages[] {
	const listening = (card: StudyCard): boolean => LISTENING_KINDS.includes(card.kind);
	const by: Record<StudyArea, ReturnType<typeof countStages>> = {
		flashcards: countStages(input.cards.filter((c) => !listening(c)).map(input.schedule)),
		drills: countStages(input.drills),
		grammar: countStages(input.grammar),
		listening: countStages(input.cards.filter(listening).map(input.schedule))
	};
	return STUDY_AREAS.filter((area) => by[area].total > 0).map((area) => {
		const { total, ...counts } = by[area];
		return { area, counts, total };
	});
}

/** stageTotals: the areas' counts added up per stage (the five totals over the area bars). */
export function stageTotals(areas: readonly AreaStages[]): StageCounts {
	const out = emptyStages();
	for (const area of areas) for (const stage of STUDIED_STAGES) out[stage] += area.counts[stage];
	return out;
}
