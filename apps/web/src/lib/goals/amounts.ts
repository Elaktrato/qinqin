// Per learner day amounts a daily goal is measured by: new cards and capped
// answer time from the local review log (with the time of finished course
// lessons), and the activity cells the server returns for one workspace.
// Pure. Rule and fixtures: docs/contracts/goals/.

import type { ActivityCell } from '../api/stats';
import { isValidReview, sortedReviews } from '#lib/studycore/scheduler.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { parseCourseEvent } from '#lib/studycore/courseProgress.ts';

/** Answer time counted per review at most (an idle tab is not an hour of study). */
export const MAX_REVIEW_MS = 60_000;
/** Time counted per finished course lesson at most (a lesson left open is not an evening of study). */
export const MAX_LESSON_MS = 30 * 60_000;

export interface DayAmounts {
	/** The cell `raw` per activity type: a count, or clamped seconds. */
	activity: Readonly<Record<string, number>>;
	newCards: number;
	studySeconds: number;
}

export const NO_AMOUNTS: DayAmounts = Object.freeze({
	activity: Object.freeze({}),
	newCards: 0,
	studySeconds: 0
});

export interface FlashcardDay {
	newCards: number;
	studySeconds: number;
}

function answerMs(review: ReviewEvent): number {
	const ms: unknown = review.payload.meta?.durationMs;
	if (typeof ms !== 'number' || !Number.isFinite(ms) || ms < 0) return 0;
	return Math.min(ms, MAX_REVIEW_MS);
}

/**
 * lessonTimes: the study time of finished course lessons, per learner day of the finish: each `lesson-finished` event
 * counts the time since the latest `lesson-started` of the same lesson (course, unit, lesson) after that lesson's
 * previous finish, capped at MAX_LESSON_MS; a finish without such a start (or before it) counts nothing. Unit tests,
 * section exams and placements have no start and count nothing.
 */
export function lessonTimes(
	events: readonly Pick<StudyEvent, 'id' | 'ts' | 'type' | 'payload'>[],
	dayOf: (ms: number) => string
): Map<string, number> {
	const parsed = events
		.map(parseCourseEvent)
		.filter((e) => e !== null && (e.kind === 'lesson-started' || e.kind === 'lesson-finished'))
		.map((e) => e!)
		.sort((a, b) => a.at - b.at || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
	const started = new Map<string, number>();
	const out = new Map<string, number>();
	for (const e of parsed) {
		const key = JSON.stringify([e.course, e.unit, e.lesson]);
		if (e.kind === 'lesson-started') {
			started.set(key, e.at);
			continue;
		}
		const from = started.get(key);
		started.delete(key);
		if (from === undefined) continue;
		const day = dayOf(e.at);
		out.set(day, (out.get(day) ?? 0) + Math.min(e.at - from, MAX_LESSON_MS));
	}
	return out;
}

/**
 * New cards (first valid review per cardId) and capped answer time, per learner day; the time of finished course
 * lessons (lessonTimes, from `course` events) adds to the study time.
 */
export function flashcardAmounts(
	reviews: readonly ReviewEvent[],
	dayOf: (ms: number) => string,
	courseEvents: readonly Pick<StudyEvent, 'id' | 'ts' | 'type' | 'payload'>[] = []
): Map<string, FlashcardDay> {
	const valid = sortedReviews(reviews.filter(isValidReview));
	const ms = new Map<string, number>(lessonTimes(courseEvents, dayOf));
	const fresh = new Map<string, number>();
	const seen = new Set<string>();
	for (const review of valid) {
		const day = dayOf(Date.parse(review.ts));
		ms.set(day, (ms.get(day) ?? 0) + answerMs(review));
		if (!seen.has(review.payload.cardId)) {
			seen.add(review.payload.cardId);
			fresh.set(day, (fresh.get(day) ?? 0) + 1);
		}
	}
	const out = new Map<string, FlashcardDay>();
	for (const day of [...ms.keys()].sort()) {
		out.set(day, { newCards: fresh.get(day) ?? 0, studySeconds: (ms.get(day) ?? 0) / 1000 });
	}
	return out;
}

/** The `raw` of each type per day for one workspace; other workspaces ignored. */
export function activityAmounts(
	cells: readonly ActivityCell[],
	workspaceId: number
): Map<string, Record<string, number>> {
	const out = new Map<string, Record<string, number>>();
	for (const cell of cells) {
		if (cell.workspace !== workspaceId || typeof cell.raw !== 'number' || !Number.isFinite(cell.raw)) continue;
		let day = out.get(cell.day);
		if (day === undefined) {
			day = {};
			out.set(cell.day, day);
		}
		day[cell.type] = (day[cell.type] ?? 0) + cell.raw;
	}
	return out;
}

/** amountsOf joins both sources into one lookup per learner day. */
export function amountsOf(
	flash: ReadonlyMap<string, FlashcardDay>,
	activity: ReadonlyMap<string, Record<string, number>>
): (day: string) => DayAmounts {
	return (day) => {
		const f = flash.get(day);
		const a = activity.get(day);
		if (f === undefined && a === undefined) return NO_AMOUNTS;
		return { activity: a ?? {}, newCards: f?.newCards ?? 0, studySeconds: f?.studySeconds ?? 0 };
	};
}
