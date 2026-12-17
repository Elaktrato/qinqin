// The workspace's known-ness index for the level check (#82): the shared
// predicate's index (lib/studycore/known.ts) over the live cards, their derived
// schedules and the marks, read fresh. The same three lines as the lookup
// history's; the predicate itself is never forked.

import type { Session } from '#lib/context/session.svelte.ts';
import { scheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { knownIndex, type KnownIndex } from '#lib/studycore/known.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';

/** The workspace's known-ness index for the level check (#82), read fresh. */
export async function loadKnownIndex(session: Session, workspaceId: number): Promise<KnownIndex> {
	const data = await loadStudyHistory(session.study, workspaceId, { force: true });
	const schedules = scheduleIndex(
		data.cards,
		data.reviews,
		activeWeights(data),
		contextForData(session.zone, data, workspaceId).clock
	);
	return knownIndex(data.cards, (id) => schedules.get(id) ?? null, data.known);
}
