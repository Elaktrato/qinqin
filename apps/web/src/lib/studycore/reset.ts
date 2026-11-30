// Resetting a card's schedule (#305): the client member `extra.reset = {at}`
// of the card's typed row. The card's reviews at or before `at` stop counting
// for it (schedule, lapses, last review, burying and mastery start over: it
// is new again), but they stay in the log and keep counting for EXP, streaks,
// the heatmap and review totals: `applyResets` re-points them to a detached
// id no card has, once, where the history is read (`historyOf`). Written and
// read like `extra.suspended`. Contract: docs/contracts/study/card-browser.json.
// Pure.

import { instantOf } from './reviewOrder';
import { isInstantText } from './suspend';
import type { CardReset, ReviewEvent, StudyCard } from './types';

export type { CardReset };

/** The `extra` member that holds the reset. */
export const RESET_MEMBER = 'reset';

/** The suffix of a detached review's card id: no card id contains `~` (newCardId uses [a-z0-9-], ULIDs [0-9A-Z]). */
const DETACHED = '~reset';

/** resetReviewId: the card id a review before the card's reset is re-pointed to. */
export function resetReviewId(cardId: string): string {
	return `${cardId}${DETACHED}`;
}

/** detachedFrom: the card a detached review belonged to, or null for an ordinary card id. */
export function detachedFrom(cardId: string): string | null {
	return cardId.endsWith(DETACHED) ? cardId.slice(0, -DETACHED.length) : null;
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** parseReset reads `extra.reset`: an object whose `at` is an RFC 3339 date-time; anything else is no reset. */
export function parseReset(value: unknown): CardReset | null {
	if (!isRecord(value) || !isInstantText(value.at)) return null;
	return { at: value.at };
}

/** laterReset: the later of two resets (canonical merge of duplicates). */
export function laterReset(a: CardReset | undefined, b: CardReset | undefined): CardReset | undefined {
	if (a === undefined) return b === undefined ? undefined : { ...b };
	if (b === undefined) return a;
	return instantOf(b.at) > instantOf(a.at) ? { ...b } : a;
}

/**
 * resetExtra puts a card's reset into the stored `extra` it echoes; without
 * one a readable member is dropped (undo, a deleted card's id added again)
 * and one this version cannot read is kept.
 */
export function resetExtra(extra: Record<string, unknown>, reset: CardReset | undefined): Record<string, unknown> {
	if (reset !== undefined) return { ...extra, [RESET_MEMBER]: { at: reset.at } };
	if (!(RESET_MEMBER in extra) || parseReset(extra[RESET_MEMBER]) === null) return extra;
	const { [RESET_MEMBER]: _gone, ...rest } = extra;
	void _gone;
	return rest;
}

/**
 * applyResets re-points every review of a reset card at or before its reset
 * to the detached id (a copy; other reviews come back as they are). Run after
 * the duplicate merge, so the reviews of a duplicate follow the survivor's
 * reset. Inputs without a reset come back as they are.
 */
export function applyResets(cards: readonly StudyCard[], reviews: readonly ReviewEvent[]): ReviewEvent[] {
	const cutoff = new Map<string, number>();
	for (const card of cards) if (card.reset !== undefined) cutoff.set(card.id, instantOf(card.reset.at));
	if (cutoff.size === 0) return [...reviews];
	return reviews.map((review) => {
		const cardId = review?.payload?.cardId;
		const at = typeof cardId === 'string' ? cutoff.get(cardId) : undefined;
		const ms = at === undefined || typeof review.ts !== 'string' ? NaN : Date.parse(review.ts);
		if (at === undefined || Number.isNaN(ms) || ms > at) return review;
		return { ...review, payload: { ...review.payload, cardId: resetReviewId(cardId) } };
	});
}
