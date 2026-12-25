// The printable sheets of a set of cards (the deck page's and the card browser's Export → Print or save as PDF): a
// word list (one line per word, with its reading and meaning, either column left blank to test yourself on paper)
// and, for a language written in characters, a writing sheet (one block per character: the model, its stroke order
// built up one stroke per box, and practice boxes, the first ones faint to trace). Pure: what goes on the sheet.

import { profileOf } from '#lib/languages/profiles.ts';
import type { BrowseRow } from '../browse/browseRows';

export type SheetKind = 'words' | 'writing';

/** What a word list leaves blank: nothing, the meaning (recall it from the word) or the word (write it from the meaning). */
export type WordBlank = 'none' | 'meaning' | 'word';

/** The guide lines of a writing box: none, a cross (田) or a cross with the diagonals (米). */
export type BoxGuide = 'none' | 'cross' | 'star';

export interface WordLine {
	written: string;
	/** The first reading, or null without one (the sheet shows it through the romanisation setting). */
	reading: string | null;
	meaning: string;
}

/** The boxes in one practice row of a writing sheet (A4 portrait, 15 mm boxes). */
export const BOXES_PER_ROW = 12;

/** The most characters one writing sheet takes (each fetches its stroke data). */
export const MAX_WRITING_CHARS = 300;

/** The most lines one word list takes. */
export const MAX_WORD_LINES = 2000;

/** The most meanings a word list line shows. */
const MAX_MEANINGS = 3;

/** writingSheetFits: whether the language is written in characters with stroke order (Chinese, Japanese). */
export function writingSheetFits(language: string): boolean {
	return profileOf(language).script === 'han';
}

/**
 * wordLines: one line per word, in the rows' order: a word's several cards (word, reverse, writing…) are one line,
 * the first row's. A row without a written form is left out. At most `max`; `truncated` says whether some were left out.
 */
export function wordLines(rows: readonly BrowseRow[], max = MAX_WORD_LINES): { lines: WordLine[]; truncated: boolean } {
	const seen = new Set<string>();
	const out: WordLine[] = [];
	for (const row of rows) {
		const written = row.written.trim();
		if (written === '') continue;
		const key = `${row.card.entryId}|${written}`;
		if (seen.has(key)) continue;
		seen.add(key);
		if (out.length === max) return { lines: out, truncated: true };
		out.push({ written, reading: row.reading, meaning: row.glosses.slice(0, MAX_MEANINGS).join('; ') });
	}
	return { lines: out, truncated: false };
}

const WRITABLE = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}]/u;

/** writable: a character a writing sheet practises (a Han character or a kana, not a mark like ー or 々's neighbours). */
export function writable(ch: string): boolean {
	return WRITABLE.test(ch);
}

export interface WritingChar {
	char: string;
	/** The first word of the rows that has it (the sheet prints it beside the character). */
	word: string;
}

/**
 * writingChars: each character of the rows' written forms once, in the order they first come, with the word it
 * first came in; at most `max`. `truncated` says whether some were left out.
 */
export function writingChars(
	rows: readonly BrowseRow[],
	max = MAX_WRITING_CHARS
): { chars: WritingChar[]; truncated: boolean } {
	const seen = new Set<string>();
	const chars: WritingChar[] = [];
	for (const row of rows) {
		const word = row.written.trim();
		for (const ch of word) {
			if (!writable(ch) || seen.has(ch)) continue;
			seen.add(ch);
			if (chars.length === max) return { chars, truncated: true };
			chars.push({ char: ch, word });
		}
	}
	return { chars, truncated: false };
}

/** The trace counts a learner can pick for the faint boxes of a practice row. */
export const TRACE_CHOICES = [0, 1, 3, 6, BOXES_PER_ROW] as const;

/** The practice row counts a learner can pick per character. */
export const ROW_CHOICES = [1, 2, 3] as const;

/**
 * practiceBoxes: the boxes of a character's practice rows, row by row: `true` for a faint box to trace (the first
 * `trace` boxes of the first row), `false` for an empty one.
 */
export function practiceBoxes(rows: number, trace: number): boolean[][] {
	const out: boolean[][] = [];
	for (let r = 0; r < rows; r++) {
		out.push(Array.from({ length: BOXES_PER_ROW }, (_, i) => r === 0 && i < trace));
	}
	return out;
}

/**
 * strokeSteps: the boxes of a stroke-order strip for a character of `count` strokes: box k (from 0) draws strokes
 * 0..k, its last one the new stroke.
 */
export function strokeSteps(count: number): number[] {
	return Array.from({ length: Math.max(0, count) }, (_, i) => i);
}
