// Lithuanian accent marks (#206, docs/contracts/languages/accents.json; Lithuanian plan §2). Dictionaries mark a
// Lithuanian word's stress and tone with an acute (výras), a grave (rankà) or a tilde (vaĩkas, and on l, m, n, r in a
// mixed diphthong: vil̃kas); ordinary text never writes them. They are Lithuanian's reading of type stress, written in
// the word like Russian stress (stress.ts stressMarks), and search and typed answers ignore them (folding `accents`).
// A lower-case i or j keeps its dot under a mark in some sources (i̇̃: i + U+0307 + U+0303): that dot goes with the
// mark. The letters' own marks stay (ą č ę ė į š ų ū ž). The Go side is server/internal/lang/accents.go; both read the
// fixture.

export const ACUTE = '\u0301';
export const GRAVE = '\u0300';
export const TILDE = '\u0303';
const DOT_ABOVE = '\u0307';
const MARK = /^\p{Mn}$/u;
const LATIN = /^\p{Script=Latin}$/u;

/** accentMark: one of the accent marks stripAccents removes from a Latin letter. */
export function accentMark(c: string): boolean {
	return c === ACUTE || c === GRAVE || c === TILDE;
}

/** softDotted: a letter whose dot a mark above replaces (Lithuanian i and j). */
export function softDotted(c: string): boolean {
	return c === 'i' || c === 'j';
}

/** isLatin: a Latin letter. */
export function isLatin(c: string): boolean {
	return LATIN.test(c);
}

/**
 * stripAccents: the acute, grave and tilde of every Latin letter removed, composed (ã, ì) or written after it, and the
 * dot above a lower-case i or j a source keeps under such a mark (i̇̃ is i). The letters' own marks (ogonek, caron, the
 * dot of ė, macron) stay, as do marks on other scripts (молоко́). NFC.
 */
export function stripAccents(s: string): string {
	let out = '';
	let base = '';
	for (const c of s.normalize('NFD')) {
		if (MARK.test(c)) {
			if (base !== '' && LATIN.test(base) && (accentMark(c) || (c === DOT_ABOVE && softDotted(base)))) continue;
		} else base = c;
		out += c;
	}
	return out.normalize('NFC');
}
