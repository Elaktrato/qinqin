// Portuguese folding (#735, docs/contracts/languages/diacritics.json; Portuguese plan rulings 8.5 and 8.6). A learner
// types cafe for café and acao for ação, and a text or a learner from before the 1990 spelling agreement writes acção
// for ação and óptimo for ótimo. Search finds the word either way (offline/search.ts: a form's key formFold, and
// currentSpellings when the query finds no word as typed); typed answers take the same folding (typedSpelling.ts) and
// keep the marks that tell two words apart (avô/avó). The Go side is server/internal/lang/diacritics.go; both read the
// fixture.

import { hangulQueryKey, hangulSearchKey } from './hangul';
import { folds } from './profiles';

/** The current spellings of one query at most (the Go side's maxCurrentSpellings). */
const MAX_CURRENT_SPELLINGS = 8;
/**
 * The marks stripDiacritics removes from a Latin letter: acute, grave, circumflex, tilde, diaeresis, cedilla, and
 * Lithuanian's ogonek, caron, dot above and macron (ą č ė ū, #206: zmogus finds žmogus).
 */
const STRIPPED = new Set([
	'\u0301',
	'\u0300',
	'\u0302',
	'\u0303',
	'\u0308',
	'\u0327',
	'\u0328',
	'\u030C',
	'\u0307',
	'\u0304'
]);
const MARK = /^\p{Mn}$/u;
const LATIN = /^\p{Script=Latin}$/u;
/** The Latin ligatures stripDiacritics writes as two letters (diacritics.go ligatures). */
const LIGATURES: ReadonlyMap<string, string> = new Map([
	['œ', 'oe'],
	['Œ', 'Oe'],
	['æ', 'ae'],
	['Æ', 'Ae']
]);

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
 * stripDiacritics: the acute, grave, circumflex, tilde, diaeresis, cedilla, ogonek, caron, dot above and macron of
 * every Latin letter removed, composed
 * or written after it (café, cafe + U+0301 and ç lose them), the ligatures œ and æ written as two letters (cœur is
 * coeur); case kept, marks on other scripts stay (ё, й). NFC.
 */
export function stripDiacritics(s: string): string {
	let out = '';
	let latin = false;
	for (const ch of s.normalize('NFD')) {
		if (MARK.test(ch)) {
			if (latin && STRIPPED.has(ch)) continue;
		} else {
			latin = LATIN.test(ch);
			const two = LIGATURES.get(ch);
			if (two !== undefined) {
				out += two;
				continue;
			}
		}
		out += ch;
	}
	return out.normalize('NFC');
}

/**
 * formFold: the key a written form is searched by in a language whose profile folds diacritics (Portuguese, Lithuanian): lower
 * case without marks (Café is cafe). Empty in any other language: its forms have no key.
 */
export function formFold(language: string | null | undefined, text: string): string {
	if (!folds(language, 'diacritics')) return '';
	return stripDiacritics(goLower(text));
}

/**
 * formKey: the search key a written form is stored with (the device's form index, the server's forms.fold): formFold,
 * and in Korean (`hangul`, #209) the form's Revised Romanization (hangulSearchKey: 사람 is saram), which only search
 * reads. The other readers of formFold (typed-answer partners) mean the folding of marks, which Korean has none of.
 */
export function formKey(language: string | null | undefined, text: string): string {
	if (folds(language, 'hangul')) return hangulSearchKey(text);
	return formFold(language, text);
}

/**
 * queryFold: the key search looks a query up by among the forms' keys (formKey): the query's formFold, except in
 * Korean, where only a query typed in Latin letters is looked up by its romanization (hangulQueryKey: saram finds 사람);
 * a Hangul query is matched as written.
 */
export function queryFold(language: string | null | undefined, query: string): string {
	if (folds(language, 'hangul')) return hangulQueryKey(query);
	return formFold(language, query);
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

/** The words that link the parts of a compound the 1990 agreement writes without hyphens (fim de semana, dia a dia). */
const LINKERS = new Set([
	'de',
	'da',
	'do',
	'das',
	'dos',
	'a',
	'à',
	'ao',
	'aos',
	'e',
	'em',
	'no',
	'na',
	'com',
	'sem',
	'que'
]);
/** The forms of haver before de (hei de: AO1990 drops the hyphen of hei-de). */
const HAVER = new Set(['hei', 'hás', 'há', 'heis', 'hão']);
/** The prefixes ending in a vowel that the agreement joins to a word beginning with r, s or another vowel. */
const PREFIXES = new Set([
	'ante',
	'anti',
	'arqui',
	'auto',
	'contra',
	'extra',
	'infra',
	'intra',
	'macro',
	'micro',
	'mini',
	'multi',
	'neo',
	'pluri',
	'proto',
	'pseudo',
	'retro',
	'semi',
	'supra',
	'tele',
	'ultra',
	'agro',
	'aero',
	'eletro',
	'hidro',
	'foto',
	'geo',
	'bio',
	'radio',
	'socio',
	'poli',
	'mono',
	'co'
]);

/** Older spellings the rules of hyphenSpelling do not give (teacher review): pára- compounds, manda-chuva, sócio-económico. */
const HYPHEN_WORDS: Readonly<Record<string, string>> = {
	'pára-quedas': 'paraquedas',
	'pára-quedista': 'paraquedista',
	'pára-choques': 'para-choques',
	'pára-brisas': 'para-brisas',
	'pára-raios': 'para-raios',
	'pára-lamas': 'para-lamas',
	'manda-chuva': 'mandachuva',
	'sócio-económico': 'socioeconómico'
};

/**
 * hyphenSpelling: the spelling the 1990 agreement gives a word it no longer hyphenates, '' for none: one of HYPHEN_WORDS
 * (pára-quedas: paraquedas, its first letter's case kept); a compound with a
 * linking word loses its hyphens (fim-de-semana: fim de semana), haver and de too (hei-de: hei de); a prefix ending in
 * a vowel joins a word beginning with another vowel (auto-estrada: autoestrada) or with r or s, doubled (contra-regra:
 * contrarregra), and co any word but one beginning with h (co-autor: coautor; co-herdeiro). The same vowel, an h or
 * another prefix keeps it.
 */
function hyphenSpelling(s: string): string {
	const fixed = HYPHEN_WORDS[goLower(s)];
	if (fixed !== undefined) {
		const first = [...s][0] ?? '';
		return first !== goLower(first) ? first.toUpperCase() + [...fixed].slice(1).join('') : fixed;
	}
	const parts = s.split('-');
	if (parts.length < 2 || parts.some((p) => p === '')) return '';
	const lower = parts.map(goLower);
	if (parts.length === 2 && lower[1] === 'de' && HAVER.has(lower[0])) return parts.join(' ');
	if (parts.length >= 3 && lower.slice(1, -1).some((p) => LINKERS.has(p))) return parts.join(' ');
	if (parts.length !== 2 || !PREFIXES.has(lower[0])) return '';
	const first = [...stripDiacritics(lower[1])][0] ?? '';
	const last = [...lower[0]].at(-1) ?? '';
	if (first === 'r' || first === 's') return parts[0] + [...parts[1]][0] + parts[1];
	if ('aeiou'.includes(first) && (first !== last || lower[0] === 'co')) return parts[0] + parts[1];
	return '';
}

/** silentSpellings: s with its silent c and p dropped (currentSpellings' first rule), more dropped first, at most max. */
function silentSpellings(s: string, max: number): string[] {
	const chars = [...s];
	const silent: number[] = [];
	for (let i = 1; i + 1 < chars.length; i++) {
		if (silentConsonant(chars[i - 1], chars[i], chars[i + 1])) silent.push(i);
	}
	if (silent.length === 0 || max <= 0) return [];
	const n = Math.min(silent.length, MAX_CURRENT_SPELLINGS);
	const out: string[] = [];
	for (let dropped = n; dropped >= 1 && out.length < max; dropped--) {
		for (let mask = 1; mask < 1 << n; mask++) {
			if (bitCount(mask) !== dropped || out.length === max) continue;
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

/**
 * currentSpellings: in a language whose profile folds ao1990 (Portuguese), the current spellings a spelling from
 * before the 1990 agreement may stand for: a c or p after a vowel and before c, ç or t was silent and is no longer
 * written (acção is ação, óptimo ótimo), each such letter dropped or kept on its own, every one dropped first, then
 * more before fewer; then the spelling without the hyphens the agreement dropped (hyphenSpelling: fim-de-semana is fim
 * de semana, auto-estrada autoestrada) and its own silent letters dropped. Never s itself; at most 8. Some are no words
 * (pacto gives pato, cor-de-rosa cor de rosa): callers try them only when s itself is not one.
 */
export function currentSpellings(language: string | null | undefined, s: string): string[] {
	if (!folds(language, 'ao1990') || s === '') return [];
	const out = silentSpellings(s, MAX_CURRENT_SPELLINGS);
	const joined = hyphenSpelling(s);
	if (joined !== '' && joined !== s && out.length < MAX_CURRENT_SPELLINGS) {
		out.push(joined);
		out.push(...silentSpellings(joined, MAX_CURRENT_SPELLINGS - out.length));
	}
	return out;
}
