// Which words hands-free listening plays (/flashcards/listen): the learner's reviewed cards, one item a word (its
// entry, with the reading its vocab card is pinned to), the due ones first, soonest due first, then the ones due next,
// at most `max`. A suspended card, a card buried today and a card never reviewed are left out. A few new words
// (newWords.ts) are mixed in, each twice: introduced, then heard again a few words later like a reviewed word
// (mixNewWords). Pure; loadPlaylist.ts feeds it.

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
	/** A new word: its introduction (word, meaning, word again, no answer pause) or its second hearing. */
	fresh?: { word: NewWord; step: 'intro' | 'recall' };
}

/** A word the learner has not met, from the course or the Starter set, and the deck its card goes to once heard. */
export interface NewWord {
	entryId: number;
	written: string;
	/** The reading the course or set names, the new card's pin. */
	pin?: string;
	/** A Starter set's character entry: its card gets no sentence or tone companions. */
	entryKind?: 'character';
	deck: { id: string; name: string; source: 'course' | 'starter' };
}

/** The new-word counts the page offers per session; the second is the default. */
export const NEW_WORD_COUNTS: readonly number[] = [0, 3, 5];

/** How many other words come between a new word's introduction and its second hearing. */
export const NEW_WORD_SPACING = 3;

function freshItem(word: NewWord, step: 'intro' | 'recall'): ListenItem {
	return {
		entryId: word.entryId,
		written: word.written,
		...(word.pin ? { reading: word.pin } : {}),
		due: false,
		fresh: { word, step }
	};
}

/**
 * sessionPlaylist: the playlist of a session of `length` words with up to `newWords` of them new: the new words first
 * claim their places, the reviewed words fill the rest, mixed by mixNewWords.
 */
export function sessionPlaylist(
	words: { reviewed: readonly ListenItem[]; fresh: readonly NewWord[] },
	length: number,
	newWords: number
): ListenItem[] {
	const fresh = words.fresh.slice(0, Math.max(0, Math.min(newWords, length)));
	return mixNewWords(words.reviewed.slice(0, Math.max(0, length - fresh.length)), fresh);
}

/**
 * mixNewWords: the session's playlist: the reviewed words with each new word introduced (every other place while new
 * words remain) and heard again NEW_WORD_SPACING places after its introduction, or as soon as possible once nothing
 * else is left.
 */
export function mixNewWords(reviewed: readonly ListenItem[], fresh: readonly NewWord[]): ListenItem[] {
	const out: ListenItem[] = [];
	const pending: { word: NewWord; at: number }[] = [];
	let r = 0;
	let f = 0;
	while (r < reviewed.length || f < fresh.length || pending.length > 0) {
		const dueAt = pending.findIndex((p) => p.at <= out.length);
		if (dueAt >= 0) {
			out.push(freshItem(pending.splice(dueAt, 1)[0].word, 'recall'));
		} else if (f < fresh.length && (r >= reviewed.length || out.length % 2 === 0)) {
			out.push(freshItem(fresh[f], 'intro'));
			pending.push({ word: fresh[f], at: out.length + NEW_WORD_SPACING });
			f += 1;
		} else if (r < reviewed.length) {
			out.push(reviewed[r]);
			r += 1;
		} else {
			out.push(freshItem(pending.shift()!.word, 'recall'));
		}
	}
	return out;
}

/**
 * pickListenItems: the words to play. The cards of one entry are one word (its soonest due); the words due at
 * `now` come first, then the others, each group soonest due first, ties by entry id.
 */
export function pickListenItems(cards: readonly ListenCard[], now: number, max = MAX_LISTEN_WORDS): ListenItem[] {
	// One word per entry: its soonest due card, and the reading a card of it is pinned to (only the vocab card
	// carries one; its companions do not), so a pinned word is never played twice.
	const words = new Map<number, { item: ListenCard; due: number; reading?: string }>();
	for (const card of cards) {
		if (card.due === null || card.suspended || card.buried) continue;
		const due = Date.parse(card.due);
		if (Number.isNaN(due)) continue;
		const reading = card.reading?.trim() || undefined;
		const seen = words.get(card.entryId);
		if (seen === undefined) {
			words.set(card.entryId, { item: card, due, reading });
			continue;
		}
		if (due < seen.due) {
			seen.item = card;
			seen.due = due;
		}
		seen.reading ??= reading;
	}
	return [...words.values()]
		.sort((a, b) => a.due - b.due || a.item.entryId - b.item.entryId)
		.slice(0, Math.max(0, max))
		.map(({ item, due, reading }) => ({
			entryId: item.entryId,
			...(item.written ? { written: item.written } : {}),
			...(reading ? { reading } : {}),
			due: due <= now
		}));
}
