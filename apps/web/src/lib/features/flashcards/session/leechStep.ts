// The leech rule in a study session (#66, docs/contracts/study/leeches.json):
// at the answer that reaches the threshold the page asks `leechAtAnswer`,
// writes the card when online (commands/leeches.ts markLeeches) and says so.
// Pure.

import { t } from '#lib/i18n/index.ts';
import { leechDue, markedLeech, type LeechPolicy, type LeechTarget } from '#lib/studycore/leech.ts';
import type { ReviewEvent, StudyCard } from '#lib/studycore/types.ts';
import { lapsesByCard } from '../commands/leeches';

/** cardLapses: one card's lapses in a review log (the loaded history plus this session's reviews). */
export function cardLapses(reviews: readonly ReviewEvent[], cardId: string): number {
	return lapsesByCard(reviews.filter((review) => review.payload.cardId === cardId)).get(cardId) ?? 0;
}

/** What the rule does at an answer: nothing, or act on the card at these lapses. */
export type LeechAtAnswer = { due: false } | { due: true; lapses: number };

/** leechAtAnswer: whether the answer just recorded makes the card a leech now. */
export function leechAtAnswer(
	policy: LeechPolicy,
	card: StudyCard | undefined,
	reviews: readonly ReviewEvent[]
): LeechAtAnswer {
	if (card === undefined) return { due: false };
	const lapses = cardLapses(reviews, card.id);
	return leechDue(policy, card, lapses) ? { due: true, lapses } : { due: false };
}

/**
 * sessionCopy: the page's copy of the card once the rule acted. Offline only the
 * mark (nothing is written: the next online start writes the tag and the rest;
 * the mark keeps the note from repeating at the next Again).
 */
export function sessionCopy(
	policy: LeechPolicy,
	card: StudyCard,
	lapses: number,
	at: string,
	offline: boolean
): StudyCard {
	return offline ? { ...card, leech: { at, lapses } } : markedLeech(policy, card, lapses, at);
}

/** withMarks: the cards with the rule applied to the targets (after a catch-up). */
export function withMarks(
	cards: readonly StudyCard[],
	targets: readonly LeechTarget[],
	policy: LeechPolicy,
	at: string
): StudyCard[] {
	const lapses = new Map(targets.map((target) => [target.cardId, target.lapses]));
	return cards.map((card) => {
		const n = lapses.get(card.id);
		return n === undefined ? card : markedLeech(policy, card, n, at);
	});
}

/** leechNote: the status line at the answer. `suspended`: this answer suspended it. */
export function leechNote(lapses: number, how: 'tagged' | 'suspended' | 'offline'): string {
	switch (how) {
		case 'tagged':
			return t('study.session.leech.tagged', { count: lapses });
		case 'suspended':
			return t('study.session.leech.suspended', { count: lapses });
		case 'offline':
			return t('study.session.leech.offline', { count: lapses });
	}
}

/** The card browser's Leeches view. */
export const LEECHES_QUERY = 'leech=1';
