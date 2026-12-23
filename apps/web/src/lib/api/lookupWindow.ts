// The text a lookup sends: in Chinese and Japanese a window of code points from the
// offset; in an alphabetic language the whole word around it, as the server reads it
// (server/internal/lookup/words.go, docs/contracts/lemma/README.md "Alphabetic languages"); in a language with separable
// verbs (German) a lookup sends the clause around that word (separable.go, lemma/README.md "Separable verbs").
import { profileOf } from '#lib/languages/profiles.ts';

/**
 * LOOKUP_WORD is the longest word, in code points, the server reads whole in an alphabetic language
 * (lookup.MaxWordRunes in server/internal/lookup/words.go): the client sends exactly the word.
 */
export const LOOKUP_WORD = 48;

/**
 * LOOKUP_CLAUSE is the longest clause, in code points, a lookup sends around a word of a language with separable verbs
 * (maxLookupRunes of GET /api/lookup in server/internal/api/api.go); a longer clause sends the word alone.
 */
export const LOOKUP_CLAUSE = 200;

/** Ends a clause (separable.go clauseBreak): punctuation that ends a sentence or part of one, brackets, quotes, breaks. */
const CLAUSE_BREAK = /^[.,;:!?…()[\]{}"„“”«»‹›–—\n\r]$/u;

const ALPHABETIC = /^[\p{Script=Latin}\p{Script=Greek}\p{Script=Cyrillic}]$/u;
const LETTER = /^\p{L}$/u;
const WORD_RUNE = /^[\p{L}\p{Mn}]$/u;
const MARK = /^\p{Mn}$/u;

/** wordMode: a lookup at an alphabetic letter outside Chinese and Japanese reads the whole word (words.go WordMode). */
export function wordMode(lang: string, point: string | undefined): boolean {
	const primary = lang.split(/[-_]/)[0].toLowerCase();
	return point !== undefined && primary !== 'zh' && primary !== 'ja' && ALPHABETIC.test(point) && LETTER.test(point);
}

function inWord(points: readonly string[], i: number): boolean {
	const c = points[i];
	if (c === undefined) return false;
	if (WORD_RUNE.test(c)) return true;
	return (c === '-' || c === '\u2011') && WORD_RUNE.test(points[i - 1] ?? '') && WORD_RUNE.test(points[i + 1] ?? '');
}

/**
 * wordSpan: the word around code point `offset` of `points`, [start, end), at most LOOKUP_WORD long (words.go
 * WordSpan): word runes (letters, combining marks) joined by a hyphen between two of them.
 */
export function wordSpan(points: readonly string[], offset: number): { start: number; end: number } {
	if (!inWord(points, offset)) return { start: offset, end: offset };
	let start = offset;
	let end = offset + 1;
	while (start > 0 && inWord(points, start - 1) && end - start < LOOKUP_WORD) start--;
	while (inWord(points, end) && end - start < LOOKUP_WORD) end++;
	return { start, end };
}

/**
 * lookupWindow is the text a lookup at code point `offset` of `text` sends: `window`, the offset in it (`at`) and
 * where the window starts in `text` (`base`). In an alphabetic language the window is the word around the offset
 * (the server answers the part of a compound under it); otherwise `size` code points from the offset, at 0. With
 * `clause`, in a language with separable verbs (its profile's separableParticles: German), the window is the clause
 * around the word, between clause breaks, when it is at most LOOKUP_CLAUSE long. An offset at a combining mark after a
 * letter (a Russian stress mark) is that letter's. Null when the offset is out of range.
 */
export function lookupWindow(
	lang: string,
	text: string,
	offset: number,
	size: number,
	clause = false
): { window: string; at: number; base: number } | null {
	if (!Number.isInteger(offset) || offset < 0) return null;
	const points = Array.from(text);
	if (offset >= points.length) return null;
	// A combining mark belongs to the letter before it (a stress mark: кни́гу, #728), also after another mark: the
	// lookup starts at the letter.
	let base = offset;
	while (base > 0 && MARK.test(points[base])) base--;
	if (base < offset && LETTER.test(points[base])) offset = base;
	if (wordMode(lang, points[offset])) {
		const { start, end } = wordSpan(points, offset);
		if (clause && profileOf(lang).separableParticles.length > 0) {
			let from = start;
			while (from > 0 && !CLAUSE_BREAK.test(points[from - 1])) from--;
			let to = end;
			while (to < points.length && !CLAUSE_BREAK.test(points[to])) to++;
			if (to - from <= LOOKUP_CLAUSE)
				return { window: points.slice(from, to).join(''), at: offset - from, base: from };
		}
		return { window: points.slice(start, end).join(''), at: offset - start, base: start };
	}
	return { window: points.slice(offset, offset + size).join(''), at: 0, base: offset };
}
