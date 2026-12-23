// Removing an own sentence of an entry (#279, docs/contracts/reader/README.md
// "Saved sentences"): the sentence is deleted on the server, then the cards
// made for that one sentence are tombstoned in every workspace given (those of
// the entry's language): its read cards (Read the sentence, #184) and the
// sentence (Word Salad) cards pinned to it. The word's first sentence card
// rotates through the word's sentences (saladRotates): its `sentenceId` only
// records the sentence it first showed, so it stays and the sentence just
// leaves its rotation. Reviews stay in the log.

import { saladRotates } from '#lib/features/flashcards/session/cardFlow.ts';
import type { StudyCard } from '#lib/studycore/types.ts';

/** The ids of the word's read cards and pinned sentence cards on that sentence. */
export function sentenceCardIds(cards: readonly StudyCard[], entryId: number, sentenceId: number): string[] {
	return cards
		.filter((c) => c.entryId === entryId && c.sentenceId === sentenceId)
		.filter((c) => c.kind === 'read' || (c.kind === 'sentence' && !saladRotates(c, cards)))
		.map((c) => c.id);
}

/** The calls removeOwnSentence makes (injected; the entry page passes the real ones). */
export interface RemoveDeps {
	remove(entryId: number, sentenceId: number): Promise<void>;
	/** The workspaces whose cards follow (the entry's language). */
	workspaces: readonly number[];
	cards(workspaceId: number): Promise<readonly StudyCard[]>;
	/** deleteCards: tombstones the cards and their stored duplicates. */
	deleteCards(workspaceId: number, ids: readonly string[]): Promise<unknown>;
}

/**
 * removeOwnSentence deletes the sentence (a failure throws and changes
 * nothing), then its cards. `cardsLeft` is true when a workspace's cards
 * could not be read or removed: such a card stays and shows another of the
 * word's sentences.
 */
export async function removeOwnSentence(
	deps: RemoveDeps,
	entryId: number,
	sentenceId: number
): Promise<{ cardsLeft: boolean }> {
	await deps.remove(entryId, sentenceId);
	let cardsLeft = false;
	for (const ws of deps.workspaces) {
		try {
			const ids = sentenceCardIds(await deps.cards(ws), entryId, sentenceId);
			if (ids.length > 0) await deps.deleteCards(ws, ids);
		} catch {
			cardsLeft = true;
		}
	}
	return { cardsLeft };
}
