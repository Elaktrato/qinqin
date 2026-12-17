// Known words over time (Progress → Overview): the words known at the end of each of the last KNOWN_WEEKS weeks, by
// the one known predicate (studycore/known.ts) applied to the schedules replayed from the reviews before that instant
// (weekly/replay.ts timelines, scheduleAt) and the marks made before it. The last point is now, so it is the
// overview's "Words known". Pure. Rule: docs/contracts/stats/ ("Known words over time").

import { knownEntries } from '#lib/studycore/known.ts';
import { scheduleAt } from '#lib/studycore/scheduler.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { addDays, type StudyDay } from '#lib/time/studyDay.ts';
import type { Timelines } from '#lib/weekly/replay.ts';
import { weekOf } from '#lib/weekly/week.ts';

/** How many weeks the line shows, this week included. */
export const KNOWN_WEEKS = 12;

export interface KnownPoint {
	/** The week's Monday (a learner day). */
	monday: string;
	/** Entries known at the end of the week (now for this week). */
	count: number;
	current: boolean;
}

export interface KnownOverTime {
	/** Entries known at the start of the oldest week (the base of the gain the heading says). */
	start: number;
	points: KnownPoint[];
}

export interface KnownOverTimeInput {
	/** The live cards of the workspace. */
	cards: readonly StudyCard[];
	timelines: Timelines;
	/** The live manual marks (StudyData.known). */
	marks: readonly number[];
	/** When marks were made (StudyData.knownSince); a mark not listed counts at every point. */
	since?: readonly { entryId: number; createdAt: string }[];
	now: number;
	day: StudyDay;
	weeks?: number;
}

/**
 * knownOverTime: one point per week, oldest first. A past week's point is the end of its Sunday (the start of the
 * next Monday's learner day); this week's is now. At each point a card's schedule is the one replayed from its
 * reviews before the point, and a mark counts when it was made before the point (a mark with no readable time counts
 * at every point; every live mark counts now).
 */
export function knownOverTime(input: KnownOverTimeInput): KnownOverTime {
	const weeks = input.weeks ?? KNOWN_WEEKS;
	const thisMonday = weekOf(input.day.today(input.now));
	const madeAt = new Map<number, number>();
	for (const s of input.since ?? []) {
		const at = Date.parse(s.createdAt);
		if (Number.isFinite(at)) madeAt.set(s.entryId, at);
	}
	/** The known count from the reviews and marks before `cutoff` (+Infinity: every live mark, the current schedules). */
	const countAt = (cutoff: number): number => {
		const marks =
			cutoff === Number.POSITIVE_INFINITY
				? input.marks
				: input.marks.filter((entryId) => {
						const at = madeAt.get(entryId);
						return at === undefined || at < cutoff;
					});
		return knownEntries(input.cards, (id) => scheduleAt(input.timelines.of(id), cutoff), marks).size;
	};
	const first = addDays(thisMonday, -7 * (weeks - 1));
	const points: KnownPoint[] = [];
	for (let i = weeks - 1; i >= 0; i--) {
		const monday = addDays(thisMonday, -7 * i);
		const current = i === 0;
		const cutoff = current ? Number.POSITIVE_INFINITY : input.day.dayStart(addDays(monday, 7));
		points.push({ monday, count: countAt(cutoff), current });
	}
	return { start: countAt(input.day.dayStart(first)), points };
}
