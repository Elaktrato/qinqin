// What the card browser shows per card beyond its row (#305): last review,
// review count and lapses, from one pass over the review log (the schedule
// comes from the decks data's scheduleIndex: no second FSRS replay). A reset
// card's earlier reviews are already detached (studycore/reset.ts), so they
// count for no card here. Pure; rule: docs/contracts/study/card-browser.json.

import { compareById, instantOf, isValidReview } from '#lib/studycore/reviewOrder.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';

/**
 * lapsesOf: the Again grades of a card's reviews (in replay order) after its
 * first one. #66 counts leeches with the same rule.
 */
export function lapsesOf(grades: readonly number[]): number {
	let n = 0;
	for (let i = 1; i < grades.length; i++) if (grades[i] === 1) n++;
	return n;
}

export interface CardFacts {
	/** The last review's instant (epoch ms). */
	lastMs: number;
	reviews: number;
	lapses: number;
}

interface Acc {
	firstMs: number;
	firstId: string;
	firstAgain: boolean;
	lastMs: number;
	reviews: number;
	agains: number;
}

/**
 * cardFacts: per reviewed card id its last review, review count and lapses.
 * O(reviews): the first review (replay order: instant, then id) is all that
 * lapses need to know about the order.
 */
export function cardFacts(reviews: readonly ReviewEvent[]): Map<string, CardFacts> {
	const acc = new Map<string, Acc>();
	for (const review of reviews) {
		if (!isValidReview(review)) continue;
		const { cardId, grade } = review.payload;
		const ms = instantOf(review.ts);
		const again = grade === 1;
		const a = acc.get(cardId);
		if (a === undefined) {
			acc.set(cardId, {
				firstMs: ms,
				firstId: review.id,
				firstAgain: again,
				lastMs: ms,
				reviews: 1,
				agains: again ? 1 : 0
			});
			continue;
		}
		a.reviews++;
		if (again) a.agains++;
		if (ms > a.lastMs) a.lastMs = ms;
		if (ms < a.firstMs || (ms === a.firstMs && compareById(review, { id: a.firstId }) < 0)) {
			a.firstMs = ms;
			a.firstId = review.id;
			a.firstAgain = again;
		}
	}
	const out = new Map<string, CardFacts>();
	for (const [id, a] of acc)
		out.set(id, { lastMs: a.lastMs, reviews: a.reviews, lapses: a.agains - (a.firstAgain ? 1 : 0) });
	return out;
}
