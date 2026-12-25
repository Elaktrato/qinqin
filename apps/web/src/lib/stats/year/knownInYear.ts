// Words known over a year in review: the known count (studycore/known.ts) at the end of each week from the week of
// the first active date to the last counted date, by the schedules replayed from the reviews before that instant and
// the marks made before it, as knownOverTime does for the last 12 weeks. A running year's last point is now. Pure.
// Rule: docs/contracts/stats/ ("Your year").

import { knownEntries } from '#lib/studycore/known.ts';
import { scheduleAt } from '#lib/studycore/scheduler.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { addDays, type StudyDay } from '#lib/time/studyDay.ts';
import type { Timelines } from '#lib/weekly/replay.ts';
import { weekOf } from '#lib/weekly/week.ts';

export interface KnownWeek {
	/** The week's Monday (Jan 1 for a week that began in the year before). */
	from: string;
	/** The last date the point counts: the Sunday, or the review's last date. */
	to: string;
	count: number;
}

export interface KnownInYear {
	/** Known at the start of the first week shown. */
	start: number;
	points: KnownWeek[];
}

export interface KnownInYearInput {
	cards: readonly StudyCard[];
	timelines: Timelines;
	marks: readonly number[];
	since?: readonly { entryId: number; createdAt: string }[];
	day: StudyDay;
	/** Jan 1 of the year. */
	from: string;
	/** The first active date; null shows nothing. */
	first: string | null;
	/** The last counted date. */
	last: string;
	/** The year is still running: its last point is now (every live mark, the current schedules). */
	inProgress: boolean;
}

/** knownInYear: one point a week, oldest first; no points before the first active date. */
export function knownInYear(input: KnownInYearInput): KnownInYear {
	if (input.first === null) return { start: 0, points: [] };
	const madeAt = new Map<number, number>();
	for (const s of input.since ?? []) {
		const at = Date.parse(s.createdAt);
		if (Number.isFinite(at)) madeAt.set(s.entryId, at);
	}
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
	const firstMonday = weekOf(input.first);
	const begin = firstMonday < input.from ? input.from : firstMonday;
	const points: KnownWeek[] = [];
	for (let monday = firstMonday; monday <= input.last; monday = addDays(monday, 7)) {
		const sunday = addDays(monday, 6);
		const to = sunday < input.last ? sunday : input.last;
		const lastPoint = to === input.last;
		const cutoff = lastPoint && input.inProgress ? Number.POSITIVE_INFINITY : input.day.dayStart(addDays(to, 1));
		points.push({ from: monday < input.from ? input.from : monday, to, count: countAt(cutoff) });
	}
	return { start: countAt(input.day.dayStart(begin)), points };
}
