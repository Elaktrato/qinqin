// Leech rescue (docs/contracts/study/README.md, "Leech rescue"): what a leech (#66, studycore/leech.ts) can be given
// instead of more of the same reviews. Two of the choices write the card's rows (through the card browser's bulk
// commands, so they are undoable from its toast): a rest buries the card for some learner days (`extra.buried` with
// `until`, bury.ts) and starting over resets its schedule and takes the leech tag away. The memory hook (an AI note on
// the entry) and learning the word's characters first write no card row. Pure.

import { addDays } from '#lib/time/studyDay.ts';
import { withBury } from '#lib/studycore/bury.ts';
import { withSuspension } from '#lib/studycore/suspend.ts';
import { LEECH_TAG, removeTag } from '#lib/studycore/tags.ts';
import type { StudyCard, StudyCardKind } from '#lib/studycore/types.ts';

/** The rests offered, in learner days (today included). */
export const REST_DAYS = [3, 7, 14] as const;
export type RestDays = (typeof REST_DAYS)[number];

/** A rescue that writes the card: a rest from `day` through `until`, or a fresh start at `at`. */
export type RescueChange = { type: 'rest'; day: string; until: string } | { type: 'restart'; at: string };

/** restChange: a rest of `days` learner days starting `today` (the card is back on the day after the last). */
export function restChange(today: string, days: number): RescueChange {
	return { type: 'rest', day: today, until: addDays(today, Math.max(1, days) - 1) };
}

/** A suspension the leech rule wrote is lifted by a rescue; one the learner chose stays. */
function withoutLeechSuspension(row: StudyCard): StudyCard {
	return row.suspended?.reason === 'leech' ? withSuspension(row, null) : row;
}

function withoutLeechTag(row: StudyCard): StudyCard {
	const tags = removeTag(row.tags ?? [], LEECH_TAG);
	if (tags.length === (row.tags ?? []).length) return row;
	const { tags: _old, ...rest } = row;
	void _old;
	return tags.length === 0 ? rest : { ...rest, tags };
}

/**
 * rescuedCard: the row after a rescue, or null when it would not change. A rest buries the card from `day` through
 * `until` and lifts a leech suspension (the rest replaces it); it stays a leech. Starting over resets the schedule
 * (its reviews stop counting for it, so its lapses and the leech rule's mark start over too), takes the `leech` tag
 * away and lifts a leech suspension.
 */
export function rescuedCard(row: StudyCard, change: RescueChange): StudyCard | null {
	switch (change.type) {
		case 'rest': {
			const next = withBury(withoutLeechSuspension(row), change.day, change.until);
			return JSON.stringify(next.buried) === JSON.stringify(row.buried) && next.suspended === row.suspended
				? null
				: next;
		}
		case 'restart':
			return { ...withoutLeechTag(withoutLeechSuspension(row)), reset: { at: change.at } };
	}
}

/** The kinds whose card studies a dictionary word (the memory hook and its characters fit them). */
const WORD_KINDS: readonly StudyCardKind[] = [
	'vocab',
	'reverse',
	'writing',
	'tone',
	'listening',
	'dictation',
	'speaking'
];

/** wordCard: the card studies a word of the dictionary (not a sentence of its own or a cloze of one). */
export function wordCard(card: Pick<StudyCard, 'kind'>): boolean {
	return WORD_KINDS.includes(card.kind);
}

/** A character of the word, as the entry lists it. */
export interface WordCharacter {
	id: number;
	written: string;
}

/**
 * charactersToAdd: the characters of a word worth a card of their own before the word: each once, never the word's
 * own entry, without those the workspace studies already (any card of that entry). A one-character word has none; a
 * word with one kanji and kana (食べる) has that kanji.
 */
export function charactersToAdd(
	entryId: number,
	written: string | undefined,
	characters: readonly WordCharacter[],
	cards: readonly Pick<StudyCard, 'entryId'>[]
): WordCharacter[] {
	const studied = new Set(cards.map((card) => card.entryId));
	const seen = new Set<number>();
	const out: WordCharacter[] = [];
	for (const c of characters) {
		// The dictionary lists a one-character word's own character as an entry of its own: never the word again.
		if (c.id === entryId || c.written === written || studied.has(c.id) || seen.has(c.id)) continue;
		seen.add(c.id);
		out.push(c);
	}
	return out;
}
