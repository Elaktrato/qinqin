// Habits in a year in review: the part of the day most study starts in, and recall month by month. Pure. Rule:
// docs/contracts/stats/ ("Your year").

import type { YearMonth } from './yearReview';

/** Fewer study moments than this say nothing about a part of the day. */
export const MIN_MOMENTS = 10;
/** A month with fewer reviews than this has no recall point (one bad day would swing it). */
export const MIN_MONTH_REVIEWS = 10;

export interface DayPart {
	part: 'morning' | 'evening' | 'allDay';
	/** The share of study moments in that part (the larger of the two for allDay). */
	share: number;
}

/**
 * dayPart: a morning learner starts at least half of their study moments from 04:00 to before 12:00, an evening learner
 * from 18:00 to before 04:00; anyone else studies all day. null with fewer than MIN_MOMENTS moments.
 */
export function dayPart(hours: readonly number[]): DayPart | null {
	const total = hours.reduce((n, v) => n + v, 0);
	if (total < MIN_MOMENTS) return null;
	let morning = 0;
	let evening = 0;
	hours.forEach((v, h) => {
		if (h >= 4 && h < 12) morning += v;
		else if (h >= 18 || h < 4) evening += v;
	});
	if (morning * 2 >= total) return { part: 'morning', share: morning / total };
	if (evening * 2 >= total) return { part: 'evening', share: evening / total };
	return { part: 'allDay', share: Math.max(morning, evening) / total };
}

/** recallByMonth: the share of reviews not graded Again, for each month with at least MIN_MONTH_REVIEWS reviews. */
export function recallByMonth(months: readonly YearMonth[]): { month: string; share: number; reviews: number }[] {
	return months
		.filter((m) => m.reviews >= MIN_MONTH_REVIEWS)
		.map((m) => ({ month: m.month, share: (m.reviews - m.again) / m.reviews, reviews: m.reviews }));
}
