// The entry page's Related section (#104): the dictionaries' cross-references,
// in order, distinct, never the word itself.

import { parseXref } from '#lib/features/reader/entryDisplay.ts';
import type { Entry } from '#lib/api/types.ts';

/** The entry's cross-referenced words, in order, distinct, never the word itself (#104). */
export function relatedWords(entry: Entry): string[] {
	const out: string[] = [];
	const seen = new Set<string>();
	for (const group of entry.senseGroups ?? []) {
		for (const xref of group.xrefs ?? []) {
			const word = parseXref(xref).headword.trim();
			if (!word || word === entry.written || seen.has(word)) continue;
			seen.add(word);
			out.push(word);
		}
	}
	return out;
}

/** A character's words (#361): the search hits that start with it, never the character itself, at most `max`. */
export function wordsStartingWith<T extends { written: string }>(hits: readonly T[], char: string, max: number): T[] {
	return hits.filter((h) => h.written !== char && h.written.startsWith(char)).slice(0, max);
}

/**
 * A Hanja's words in a language that keeps them in the word's origin (Korean, #209 K9: 學 → 학교, 학생): the search hits
 * the server found by their origin, never an affix (-학, 학-), at most `max`.
 */
export function wordsWithHanja<T extends { written: string; source: string }>(hits: readonly T[], max: number): T[] {
	return hits
		.filter((h) => h.source === 'origin' && !h.written.startsWith('-') && !h.written.endsWith('-'))
		.slice(0, max);
}
