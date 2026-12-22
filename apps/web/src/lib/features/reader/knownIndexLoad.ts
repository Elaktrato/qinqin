// The known index of a workspace (studycore/known.ts: cards, scores and manual marks), as the Reader's smart readings
// and word states need it: one replay of the workspace's review log. The book reader and the video page (#470) load
// it the same way.
import type { Session } from '#lib/context/session.svelte.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { knownIndex, type KnownIndex } from '#lib/studycore/known.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import type { Deck } from '#lib/studycore/types.ts';
import { scheduleIndex } from '../flashcards/decks/deckStats';

/** Reads the workspace's study history and builds the reader's known index from it, with the decks. */
export async function loadKnownIndex(session: Session, wsId: number): Promise<{ index: KnownIndex; decks: Deck[] }> {
	const data = await loadStudyHistory(session.study, wsId);
	const schedules = scheduleIndex(
		data.cards,
		data.reviews,
		activeWeights(data),
		contextForData(session.zone, data, wsId).clock
	);
	return {
		index: knownIndex(data.cards, (cardId) => schedules.get(cardId) ?? null, data.known),
		decks: data.decks
	};
}
