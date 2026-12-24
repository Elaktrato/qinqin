// Which words hands-free listening plays (/flashcards/listen): the learner's reviewed cards, one item a word (its
// entry and pinned reading), the due ones first, soonest due first, then the ones due next, at most `max`. A
// suspended card, a card buried today and a card never reviewed are left out: listening goes over what the learner
// has met, it never introduces a word. Pure; loadPlaylist.ts feeds it.

/** The most words one listening session plays. */
export const MAX_LISTEN_WORDS = 40;
/** The session lengths the page offers, in words. */
export const LISTEN_LENGTHS: readonly number[] = [10, 20, MAX_LISTEN_WORDS];

/** A card as the playlist reads it: its entry, pinned reading, due instant (null: never reviewed) and state. */
export interface ListenCard {
	entryId: number;
	written?: string;
	reading?: string;
	/** ISO instant the schedule makes it due; null when never reviewed. */
	due: string | null;
	suspended?: boolean;
	buried?: boolean;
}

/** One word of the playlist: the entry, the card's pinned reading, and whether it is due now. */
export interface ListenItem {
	entryId: number;
	written?: string;
	reading?: string;
	due: boolean;
}

/**
 * pickListenItems: the words to play. Cards of one entry and reading are one word (its soonest due); the words due at
 * `now` come first, then the others, each group soonest due first, ties by entry id.
 */
export function pickListenItems(cards: readonly ListenCard[], now: number, max = MAX_LISTEN_WORDS): ListenItem[] {
	const words = new Map<string, { item: ListenCard; due: number }>();
	for (const card of cards) {
		if (card.due === null || card.suspended || card.buried) continue;
		const due = Date.parse(card.due);
		if (Number.isNaN(due)) continue;
		const key = `${card.entryId}\u0000${card.reading?.trim() ?? ''}`;
		const seen = words.get(key);
		if (seen === undefined || due < seen.due) words.set(key, { item: card, due });
	}
	return [...words.values()]
		.sort((a, b) => a.due - b.due || a.item.entryId - b.item.entryId)
		.slice(0, Math.max(0, max))
		.map(({ item, due }) => {
			const reading = item.reading?.trim();
			return {
				entryId: item.entryId,
				...(item.written ? { written: item.written } : {}),
				...(reading ? { reading } : {}),
				due: due <= now
			};
		});
}
