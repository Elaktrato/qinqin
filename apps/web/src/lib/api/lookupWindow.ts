// The text a lookup sends: in Chinese and Japanese a window of code points from the
// offset; in an alphabetic language the whole word around it, as the server reads it
// (server/internal/lookup/words.go, docs/contracts/lemma/README.md "Alphabetic languages").

/**
 * LOOKUP_WORD is the longest word, in code points, the server reads whole in an alphabetic language
 * (lookup.MaxWordRunes in server/internal/lookup/words.go): the client sends exactly the word.
 */
export const LOOKUP_WORD = 48;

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
 * (the server answers the part of a compound under it); otherwise `size` code points from the offset, at 0. An offset
 * at a combining mark after a letter (a Russian stress mark) is that letter's. Null when the offset is out of range.
 */
export function lookupWindow(
	lang: string,
	text: string,
	offset: number,
	size: number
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
		return { window: points.slice(start, end).join(''), at: offset - start, base: start };
	}
	return { window: points.slice(offset, offset + size).join(''), at: 0, base: offset };
}
