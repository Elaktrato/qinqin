// Portuguese folding (#735, docs/contracts/languages/diacritics.json; Portuguese plan rulings 8.5 and 8.6). A learner
// types cafe for café and acao for ação, and a text or a learner from before the 1990 spelling agreement writes acção
// for ação and óptimo for ótimo. Search finds the word either way (offline/search.ts: a form's key formFold, and
// currentSpellings when the query finds no word as typed); typed answers take the same folding (typedSpelling.ts) and
// keep the marks that tell two words apart (avô/avó). The Go side is server/internal/lang/diacritics.go; both read the
// fixture.

import { folds } from './profiles';

/** The current spellings of one query at most (the Go side's maxCurrentSpellings). */
const MAX_CURRENT_SPELLINGS = 8;
/** The marks stripDiacritics removes from a Latin letter: acute, grave, circumflex, tilde, diaeresis, cedilla. */
const STRIPPED = new Set(['\u0301', '\u0300', '\u0302', '\u0303', '\u0308', '\u0327']);
const MARK = /^\p{Mn}$/u;
const LATIN = /^\p{Script=Latin}$/u;

/**
 * goLower: lower case one code point at a time, as Go's strings.ToLower: İ is i (JavaScript writes i̇), a final Σ is
 * σ (JavaScript writes ς in context).
 */
export function goLower(s: string): string {
	let out = '';
	for (const ch of s) out += String.fromCodePoint(ch.toLowerCase().codePointAt(0)!);
	return out;
}

/**
 * stripDiacritics: the acute, grave, circumflex, tilde, diaeresis and cedilla of every Latin letter removed, composed
 * or written after it (café, cafe + U+0301 and ç lose them); case kept, marks on other scripts stay (ё, й). NFC.
 */
export function stripDiacritics(s: string): string {
	let out = '';
	let latin = false;
	for (const ch of s.normalize('NFD')) {
		if (MARK.test(ch)) {
			if (latin && STRIPPED.has(ch)) continue;
		} else {
			latin = LATIN.test(ch);
		}
		out += ch;
	}
	return out.normalize('NFC');
}

/**
 * formFold: the key a written form is searched by in a language whose profile folds diacritics (Portuguese): lower
 * case without marks (Café is cafe). Empty in any other language: its forms have no key.
 */
export function formFold(language: string | null | undefined, text: string): string {
	if (!folds(language, 'diacritics')) return '';
	return stripDiacritics(goLower(text));
}

/** silentConsonant: cur, between prev and next, is a c or p the 1990 agreement no longer writes. */
function silentConsonant(prev: string, cur: string, next: string): boolean {
	const c = goLower(cur);
	if (c !== 'c' && c !== 'p') return false;
	if (!['c', 'ç', 't'].includes(goLower(next))) return false;
	const base = [...stripDiacritics(goLower(prev))][0] ?? '';
	return base !== '' && 'aeiou'.includes(base);
}

function bitCount(m: number): number {
	let n = 0;
	for (let x = m; x !== 0; x &= x - 1) n++;
	return n;
}

/**
 * currentSpellings: in a language whose profile folds ao1990 (Portuguese), the current spellings a spelling from
 * before the 1990 agreement may stand for: a c or p after a vowel and before c, ç or t was silent and is no longer
 * written (acção is ação, óptimo ótimo). Each such letter dropped or kept on its own, every one dropped first, then
 * more before fewer; never s itself; at most 8. Some are no words (pacto gives pato): callers try them only when s
 * itself is not one.
 */
export function currentSpellings(language: string | null | undefined, s: string): string[] {
	if (!folds(language, 'ao1990') || s === '') return [];
	const chars = [...s];
	const silent: number[] = [];
	for (let i = 1; i + 1 < chars.length; i++) {
		if (silentConsonant(chars[i - 1], chars[i], chars[i + 1])) silent.push(i);
	}
	if (silent.length === 0) return [];
	const n = Math.min(silent.length, MAX_CURRENT_SPELLINGS);
	const out: string[] = [];
	for (let dropped = n; dropped >= 1 && out.length < MAX_CURRENT_SPELLINGS; dropped--) {
		for (let mask = 1; mask < 1 << n; mask++) {
			if (bitCount(mask) !== dropped || out.length === MAX_CURRENT_SPELLINGS) continue;
			let text = '';
			let k = 0;
			chars.forEach((ch, i) => {
				if (k < n && silent[k] === i) {
					k++;
					if ((mask & (1 << (k - 1))) !== 0) return;
				}
				text += ch;
			});
			out.push(text);
		}
	}
	return out;
}
