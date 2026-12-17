// How many distinct decks in the current workspace hold a card of an entry
// (#104). The page reads it from the cached study data; nothing new is fetched.

import type { StudyData } from '#lib/studycore/types.ts';

/** How many distinct decks hold a card of the entry (#104). */
export function decksContaining(study: Pick<StudyData, 'cards'>, entryId: number): number {
	const decks = new Set<string>();
	for (const card of study.cards) {
		if (card.entryId === entryId) for (const id of card.deckIds) decks.add(id);
	}
	return decks.size;
}

/** What the entry page reads of the study data: the decks holding the entry and the person's known mark of it. */
export function entryDeckState(
	study: Pick<StudyData, 'cards' | 'known'>,
	entryId: number
): { inDecks: number; known: boolean } {
	return { inDecks: decksContaining(study, entryId), known: (study.known ?? []).some((k) => k === entryId) };
}
