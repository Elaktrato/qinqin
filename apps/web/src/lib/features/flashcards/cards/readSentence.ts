// Read the sentence (#184, docs/contracts/cards/read-sentence.json): a card
// the learner makes from one of their own sentences. The front is the
// sentence, the back its translation (typed, or written by AI with the
// learner's own key), the readings of the words not known yet and where it was
// read. Pure: the card component and the entry page call these.

import type { SegmentMatch } from '#lib/api/types.ts';
import { familiarity, type KnownIndex } from '#lib/studycore/known.ts';
import { MASTERY_THRESHOLD } from '#lib/studycore/mastery.ts';

/** The most code points a translation keeps (the contract's limits.translationRunes). */
export const MAX_TRANSLATION_RUNES = 400;

// Go's unicode.IsSpace: the ASCII white space, NEL, NBSP and the Unicode Z categories.
const SPACE = /[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/u;
// Unicode Cc (NEL is white space above and checked first) and the replacement character.
const DROPPED = /[\u0000-\u001f\u007f-\u009f\ufffd]/u;

export type TranslationCheck = { ok: true; text: string } | { ok: false; error: 'too_long' };

/**
 * cleanTranslation applies the contract's rule (the server applies the same):
 * a white-space run is one space, control characters and U+FFFD go, the ends
 * are trimmed; more than MAX_TRANSLATION_RUNES code points is too long. An
 * empty result clears the translation.
 */
export function cleanTranslation(raw: string): TranslationCheck {
	let out = '';
	let space = false;
	for (const ch of raw) {
		if (SPACE.test(ch)) {
			space = true;
		} else if (!DROPPED.test(ch)) {
			if (space && out !== '') out += ' ';
			space = false;
			out += ch;
		}
	}
	return [...out].length > MAX_TRANSLATION_RUNES ? { ok: false, error: 'too_long' } : { ok: true, text: out };
}

/**
 * readSentenceOf: the sentence a read card shows, exactly its own, or null when
 * it is gone or blank (the item is dropped; no other sentence stands in).
 */
export function readSentenceOf<T extends { id: number; hanzi: string }>(
	card: { sentenceId?: number },
	sentences: readonly T[]
): T | null {
	if (card.sentenceId === undefined) return null;
	const found = sentences.find((s) => s.id === card.sentenceId);
	return found !== undefined && found.hanzi.trim() !== '' ? found : null;
}

/** One word of the back: its place in the sentence, its entry and its reading. */
export interface ReadWord {
	start: number;
	end: number;
	surface: string;
	entryId: number;
	reading: { type: string; value: string };
}

/**
 * unknownWords: the words the back lists with their readings, in sentence
 * order: a match with a reading, not a function word, whose first candidate
 * is not known (reader/word-states.json at `threshold`), each entry once.
 */
export function unknownWords(
	matches: readonly SegmentMatch[],
	index: KnownIndex,
	threshold: number = MASTERY_THRESHOLD
): ReadWord[] {
	const seen = new Set<number>();
	const out: ReadWord[] = [];
	for (const m of matches) {
		const first = m.entries[0];
		if (first === undefined || m.function === true || !m.reading || m.reading.value === '') continue;
		if (seen.has(first.id)) continue;
		seen.add(first.id);
		if (familiarity(first.id, index, threshold) === 'known') continue;
		out.push({
			start: m.start,
			end: m.end,
			surface: m.surface,
			entryId: first.id,
			reading: { type: m.reading.type, value: m.reading.value }
		});
	}
	return out;
}
