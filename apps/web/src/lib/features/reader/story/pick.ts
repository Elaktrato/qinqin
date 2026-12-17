// Which words a story is written around (docs/contracts/story/story.json "pick"): the learner's reviewed cards, one
// entry a word (its written form), soonest due first, at most MAX_STORY_WORDS. Pure; loadWords.ts feeds it.
import type { StoryWord } from '#lib/api/story.ts';

/** The server's limits (ai.MinStoryWords, ai.MaxStoryWords, ai.MaxStoryTopicRunes). */
export const MIN_STORY_WORDS = 2;
export const MAX_STORY_WORDS = 12;
export const MAX_STORY_TOPIC = 80;
/** The longest written form or reading the server takes (ai.MaxStoryWordRunes). */
export const MAX_STORY_WORD_RUNES = 32;

/** A card as the pick reads it: its written form, pinned reading, due instant (null: never reviewed), suspension. */
export interface PickCard {
	written: string;
	reading?: string;
	due: string | null;
	suspended?: boolean;
}

/** pickStoryWords: the soonest-due words of the cards, at most max. */
export function pickStoryWords(cards: readonly PickCard[], max = MAX_STORY_WORDS): StoryWord[] {
	const words = new Map<string, { due: number; dueReading: number; reading?: string }>();
	for (const card of cards) {
		const written = card.written.trim();
		if (card.due === null || card.suspended || written === '' || Array.from(written).length > MAX_STORY_WORD_RUNES)
			continue;
		const due = Date.parse(card.due);
		if (Number.isNaN(due)) continue;
		// A reading the server would refuse goes without; the word stays.
		const pinned = card.reading?.trim() ?? '';
		const reading = pinned && Array.from(pinned).length <= MAX_STORY_WORD_RUNES ? pinned : undefined;
		const w = words.get(written);
		if (!w) {
			words.set(written, { due, dueReading: reading ? due : Infinity, reading });
			continue;
		}
		w.due = Math.min(w.due, due);
		if (reading && due < w.dueReading) {
			w.dueReading = due;
			w.reading = reading;
		}
	}
	return [...words.entries()]
		.sort(([a, x], [b, y]) => x.due - y.due || (a < b ? -1 : a > b ? 1 : 0))
		.slice(0, max)
		.map(([written, w]) => (w.reading ? { written, reading: w.reading } : { written }));
}
