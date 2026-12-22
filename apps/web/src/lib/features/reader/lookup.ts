export type LookupKind = 'character' | 'word';

/** How long the pointer rests before a hover looks up: the reader, its nested popups and the add-on's page. */
export const HOVER_DEBOUNCE_MS = 80;

function clamp(n: number, lo: number, hi: number): number {
	return Math.min(Math.max(n, lo), hi);
}

// True when a surrogate pair starts at UTF-16 index i. A lone surrogate
// (high without a following low, or a stray low) is one code point, as
// Array.from and the server count it.
function pairAt(text: string, i: number): boolean {
	const high = text.charCodeAt(i);
	const low = text.charCodeAt(i + 1);
	return high >= 0xd800 && high <= 0xdbff && low >= 0xdc00 && low <= 0xdfff;
}

/**
 * utf16ToCodePoint converts a UTF-16 index (what the DOM reports) into a
 * code-point index (what the tokenizer uses). An index pointing inside a
 * surrogate pair maps to that pair's code point; out-of-range indexes clamp.
 */
export function utf16ToCodePoint(text: string, utf16Index: number): number {
	const end = clamp(utf16Index, 0, text.length);
	let cp = 0;
	let i = 0;
	while (i < end) {
		i += pairAt(text, i) ? 2 : 1;
		cp++;
	}
	// Overshot into the middle of a pair: the index belongs to that pair.
	return i > end ? cp - 1 : cp;
}

/** codePointToUtf16 is the inverse of utf16ToCodePoint; out-of-range indexes clamp. */
export function codePointToUtf16(text: string, cpIndex: number): number {
	let i = 0;
	for (let cp = 0; cp < cpIndex && i < text.length; cp++) {
		i += pairAt(text, i) ? 2 : 1;
	}
	return i;
}

// Whitespace, punctuation and symbols never have a dictionary entry.
const NOTHING_TO_LOOK_UP = /^[\s\p{P}\p{S}\p{Z}]*$/u;

const HAN = /^\p{Script=Han}$/u;

/**
 * selectionTarget decides what a selection looks up: one Han code point is
 * a character; anything else (more code points, or a single kana, which
 * has no character entry) is a word. Null for empty or punctuation-only text.
 */
export function selectionTarget(selected: string): { text: string; kind: LookupKind } | null {
	const text = selected.trim();
	if (NOTHING_TO_LOOK_UP.test(text)) return null;
	return { text, kind: HAN.test(text) ? 'character' : 'word' };
}

// Hovering these never looks anything up in Chinese or Japanese: whitespace, punctuation, symbols, Latin letters and
// digits (zh/ja dictionaries have no entry for them, and a "not found" popup over every Latin word is noise). In any
// other language (German) letters of every script look up; still no whitespace, punctuation, symbols or digits.
const NOT_HOVERABLE = /^[\s\p{P}\p{S}\p{Z}\p{N}\p{Script=Latin}]$/u;
const NOT_HOVERABLE_ALPHABETIC = /^[\s\p{P}\p{S}\p{Z}\p{N}]$/u;

/**
 * hoverable reports whether hovering the code point `ch` may start a lookup in language `lang`. Without a language
 * (`'*'`: the add-on's page, which does not know the workspace's) a letter of any script may; the frame then checks
 * against its language.
 */
export function hoverable(ch: string, lang: string): boolean {
	if (Array.from(ch).length !== 1) return false;
	const primary = lang.split(/[-_]/)[0].toLowerCase();
	return !(primary === 'zh' || primary === 'ja' || primary === '' ? NOT_HOVERABLE : NOT_HOVERABLE_ALPHABETIC).test(
		ch
	);
}
