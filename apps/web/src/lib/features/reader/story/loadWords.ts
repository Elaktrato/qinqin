// The words a story is written around: the workspace's reviewed cards with their schedules, picked by pick.ts. The
// cards of a deleted deck and the suspended ones name no word; a card without a written form (added before the
// snapshot existed) is left out rather than fetched.

import type { Session } from '#lib/context/session.svelte.ts';
import type { StoryWord } from '#lib/api/story.ts';
import { scheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
import { pickStoryWords, type PickCard } from './pick';

/** loadStoryWords: the soonest-due words of the workspace (pick.ts). */
export async function loadStoryWords(session: Session, workspaceId: number): Promise<StoryWord[]> {
	const data = await loadStudyHistory(session.study, workspaceId, {});
	const weights = activeWeights(data) ?? DEFAULT_W;
	const ctx = contextForData(session.zone, data, workspaceId);
	const index = scheduleIndex(data.cards, data.reviews, weights, ctx.clock);
	const decks = new Set([GENERAL_DECK_ID, ...data.decks.map((d) => d.id)]);
	const cards: PickCard[] = [];
	for (const card of data.cards) {
		if (!card.written || !card.deckIds.some((id) => decks.has(id))) continue;
		cards.push({
			written: card.written,
			reading: card.reading,
			due: index.get(card.id)?.due ?? null,
			suspended: isSuspended(card)
		});
	}
	return pickStoryWords(cards);
}
