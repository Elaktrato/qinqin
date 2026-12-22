// A workspace's known index (known.ts) from its study history: the live cards scored by their replayed schedules,
// plus the known marks. Every feature that asks "does the learner know this word?" (the Reader's smart readings and
// word states, the video page, the lookup history, the level check, the course player, read-next, a study session)
// builds the index here, so the replay and the predicate are never forked.
import type { Session } from '#lib/context/session.svelte.ts';
import { contextForData } from './currentContext';
import { loadStudyHistory } from './data';
import { knownIndex, type KnownIndex } from './known';
import { activeWeights } from './readModel';
import { scheduleIndex } from './scheduler';
import type { StudyClock } from './studyClock';
import type { StudyHistory } from './types';

/** historyKnownIndex builds the known index of loaded history on the learner's study clock. Pure, no I/O. */
export function historyKnownIndex(
	history: Pick<StudyHistory, 'cards' | 'reviews' | 'known' | 'fsrs'>,
	clock: StudyClock
): KnownIndex {
	const schedules = scheduleIndex(history.cards, history.reviews, activeWeights(history), clock);
	return knownIndex(history.cards, (id) => schedules.get(id) ?? null, history.known ?? []);
}

/**
 * loadKnownIndex reads a workspace's history (from the study cache; `force` reads it fresh) and returns its known
 * index with the history it was built from, for callers that also need the decks or the cards.
 */
export async function loadKnownIndex(
	session: Pick<Session, 'study' | 'zone'>,
	workspaceId: number,
	opts: { force?: boolean } = {}
): Promise<{ index: KnownIndex; history: StudyHistory }> {
	const history = await loadStudyHistory(session.study, workspaceId, opts.force ? { force: true } : {});
	return { index: historyKnownIndex(history, contextForData(session.zone, history, workspaceId).clock), history };
}
