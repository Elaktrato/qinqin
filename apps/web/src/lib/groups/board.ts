// The weekly group board's rules for showing it (docs/contracts/group-board/): the people in rank order of one
// measure (unranked last, then by name), each person's amount of that measure and the share of the bar.
import type { BoardMeasure, BoardPerson } from '#lib/api/groupBoard.ts';

export const MEASURES: readonly BoardMeasure[] = ['days', 'reviews', 'minutes'];

/** A person's amount of a measure. */
export function amountOf(p: BoardPerson, m: BoardMeasure): number {
	return m === 'days' ? p.daysActive : m === 'reviews' ? p.reviews : p.studyMinutes;
}

/** The people in rank order of m: ranked first by rank, the unranked after; ties by name. */
export function ordered(people: readonly BoardPerson[], m: BoardMeasure): BoardPerson[] {
	return [...people].sort((a, b) => {
		const ra = a.ranks[m] ?? Infinity;
		const rb = b.ranks[m] ?? Infinity;
		return ra !== rb ? ra - rb : a.username.localeCompare(b.username);
	});
}

/** The bar's share of a person: their amount over the highest amount (days over the 7 of a week). */
export function shareOf(p: BoardPerson, people: readonly BoardPerson[], m: BoardMeasure): number {
	const top = m === 'days' ? 7 : Math.max(0, ...people.map((x) => amountOf(x, m)));
	return top > 0 ? amountOf(p, m) / top : 0;
}
