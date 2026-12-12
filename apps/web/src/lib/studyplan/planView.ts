// The study plan page (#363, StudyPlan board): the share of the target started and this week as dots. Pure.

import { addDays } from '#lib/time/studyDay.ts';
import { isVacationDay, type Run } from '#lib/studycore/vacation.ts';

/** shareStarted: the share of the target's items started (1 for an empty target). */
export function shareStarted(words: { total: number; remaining: number }): number {
	return words.total <= 0 ? 1 : Math.max(0, Math.min(1, (words.total - words.remaining) / words.total));
}

export interface WeekCell {
	day: string;
	future: boolean;
	today: boolean;
	vacation: boolean;
	/** 1 studied, 0 not. */
	share: number;
}

/** weekCells: Monday … Sunday of the plan's week; a day is studied with a review or an item started on it. */
export function weekCells(input: {
	monday: string;
	today: string;
	studied: Readonly<Record<string, number>>;
	vacation: readonly Run[];
}): WeekCell[] {
	return Array.from({ length: 7 }, (_, i) => {
		const day = addDays(input.monday, i);
		const future = day > input.today;
		return {
			day,
			future,
			today: day === input.today,
			vacation: !future && isVacationDay(input.vacation, day),
			share: !future && (input.studied[day] ?? 0) > 0 ? 1 : 0
		};
	});
}
