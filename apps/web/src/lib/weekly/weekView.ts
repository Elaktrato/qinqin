// Your week (#363, WeekReview board): the headline's total time (flashcard study and reading) and how it compares with
// the week before. Pure; the rows and their words are weekText.ts.

import type { WeekSummary } from './summary';
import { compareText } from './weekText';

/** totalTime: flashcard study time plus reading time, this week and the week compared; null while one is unknown. */
export function totalTime(s: Pick<WeekSummary, 'rows'>): { value: number | null; previous: number | null } {
	const parts = s.rows.filter((r) => r.key === 'studyTime' || r.key === 'reading');
	const sum = (pick: (r: (typeof parts)[number]) => number | null): number | null =>
		parts.length === 0 || parts.some((r) => pick(r) === null)
			? null
			: parts.reduce((a, r) => a + (pick(r) as number), 0);
	return { value: sum((r) => r.value), previous: sum((r) => r.previous) };
}

/** timeChange: "38 minutes more than last week" with its direction (whole minutes); null with nothing to compare. */
export function timeChange(
	s: Pick<WeekSummary, 'rows' | 'inProgress' | 'nothingToCompare'>
): { text: string; direction: 'up' | 'down' | 'same' } | null {
	const { value, previous } = totalTime(s);
	if (s.nothingToCompare || value === null || previous === null) return null;
	const diff = Math.floor(value / 60) - Math.floor(previous / 60);
	return {
		text: compareText(value, previous, 'seconds', s.inProgress),
		direction: diff > 0 ? 'up' : diff < 0 ? 'down' : 'same'
	};
}
