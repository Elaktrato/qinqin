// One card's review history for the card browser's panel (#305): every
// review (the ones before a reset too, marked), its grade and the interval
// the schedule gave after it, newest first. Pure.

import { resetReviewId } from '#lib/studycore/reset.ts';
import { isValidReview, scheduleTimeline, sortedReviews } from '#lib/studycore/scheduler.ts';
import type { StudyClock } from '#lib/studycore/studyClock.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';

export interface HistoryLine {
	id: string;
	/** The review's instant (epoch ms). */
	ms: number;
	grade: number;
	/** Days from the review to the due time it gave. */
	intervalDays: number;
	/** A review from before the card's reset (#305): it no longer counts for the schedule. */
	beforeReset: boolean;
}

const DAY_MS = 86_400_000;

function linesOf(
	cardId: string,
	reviews: readonly ReviewEvent[],
	w: readonly number[],
	clock: StudyClock,
	beforeReset: boolean
): HistoryLine[] {
	const own = sortedReviews(reviews.filter((r) => isValidReview(r) && r.payload.cardId === cardId));
	if (own.length === 0) return [];
	const points = scheduleTimeline(cardId, own, w, clock);
	return own.map((review, i) => {
		const point = points[i];
		return {
			id: review.id,
			ms: point.ts,
			grade: review.payload.grade,
			intervalDays: Math.max(0, (Date.parse(point.schedule.due) - point.ts) / DAY_MS),
			beforeReset
		};
	});
}

/** cardHistory: the card's reviews and its detached ones (before a reset), newest first. */
export function cardHistory(
	cardId: string,
	reviews: readonly ReviewEvent[],
	w: readonly number[],
	clock: StudyClock
): HistoryLine[] {
	return [
		...linesOf(resetReviewId(cardId), reviews, w, clock, true),
		...linesOf(cardId, reviews, w, clock, false)
	].sort((a, b) => b.ms - a.ms || (a.id < b.id ? 1 : -1));
}
