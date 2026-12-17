// A card asked to come up sooner (sentence dictation, docs/contracts/study/sooner.json): a word missed in a
// dictation of a saved sentence brings its cards forward. The state is the client member `extra.sooner = {at}` of the
// card's typed row (the server keeps it verbatim); `cardOf` reads it into `StudyCard.sooner`, `cardRow` writes it
// back. While the card has no review at or after `at`, it is due at `at` at the latest; its FSRS state (stability,
// difficulty, the next intervals) is untouched, so the review that follows is an early review like any other. A card
// that was never reviewed stays new. Pure.

import { instantOf, isValidReview } from './reviewOrder';
import type { Schedule } from './scheduler';
import { isInstantText } from './suspend';
import type { CardSooner, ReviewEvent, StudyCard } from './types';

export type { CardSooner };

/** The `extra` member that holds it. */
export const SOONER_MEMBER = 'sooner';

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** parseSooner reads `extra.sooner`: an object whose `at` is an RFC 3339 date-time; anything else is none. */
export function parseSooner(value: unknown): CardSooner | null {
	if (!isRecord(value) || !isInstantText(value.at)) return null;
	return { at: value.at };
}

/** laterSooner: the later of two asks (canonical merge of duplicates). */
export function laterSooner(a: CardSooner | undefined, b: CardSooner | undefined): CardSooner | undefined {
	if (a === undefined) return b === undefined ? undefined : { ...b };
	if (b === undefined) return a;
	return instantOf(b.at) > instantOf(a.at) ? { ...b } : a;
}

/** withSooner: the card asked to come up by `at`, or with no ask for null. */
export function withSooner(card: StudyCard, at: string | null): StudyCard {
	const { sooner: _old, ...rest } = card;
	void _old;
	return at === null ? rest : { ...rest, sooner: { at } };
}

/**
 * soonerExtra puts a card's ask into the stored `extra` it echoes; without one a readable member is dropped and one
 * this version cannot read is kept (a newer client's shape is not ours to remove).
 */
export function soonerExtra(extra: Record<string, unknown>, sooner: CardSooner | undefined): Record<string, unknown> {
	if (sooner !== undefined) return { ...extra, [SOONER_MEMBER]: { at: sooner.at } };
	if (!(SOONER_MEMBER in extra) || parseSooner(extra[SOONER_MEMBER]) === null) return extra;
	const { [SOONER_MEMBER]: _gone, ...rest } = extra;
	void _gone;
	return rest;
}

/** lastReviewMs: the instant of the card's latest valid review in `history`, or null without one. */
function lastReviewMs(cardId: string, history: readonly ReviewEvent[]): number | null {
	let last: number | null = null;
	for (const review of history) {
		if (!isValidReview(review) || review.payload.cardId !== cardId) continue;
		const ms = instantOf(review.ts);
		if (last === null || ms > last) last = ms;
	}
	return last;
}

/**
 * soonerSchedule: the card's schedule with its ask applied. The ask brings the due forward to `at` while the card has
 * a review, none at or after `at`, and its FSRS due is later than `at`; otherwise the schedule comes back as it is.
 * `history` holds the card's reviews (others are ignored).
 */
export function soonerSchedule(
	card: Pick<StudyCard, 'id' | 'sooner'>,
	schedule: Schedule | null,
	history: readonly ReviewEvent[]
): Schedule | null {
	if (schedule === null || card.sooner === undefined) return schedule;
	const at = instantOf(card.sooner.at);
	const last = lastReviewMs(card.id, history);
	if (last === null || last >= at || instantOf(schedule.due) <= at) return schedule;
	return { ...schedule, due: new Date(at).toISOString() };
}

/**
 * soonerWanted: whether asking the card to come up by `at` changes anything now: it has a review, is not suspended,
 * and its due (the ask applied) is later than `at`.
 */
export function soonerWanted(
	card: Pick<StudyCard, 'id' | 'sooner' | 'suspended'>,
	schedule: Schedule | null,
	history: readonly ReviewEvent[],
	at: string
): boolean {
	if (card.suspended !== undefined) return false;
	const current = soonerSchedule(card, schedule, history);
	return current !== null && instantOf(current.due) > instantOf(at);
}
