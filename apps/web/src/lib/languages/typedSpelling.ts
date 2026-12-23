// Typing a language the way its keyboards and writers do (docs/contracts/cards/README.md, "Typed answers in German"
// and "Typed answers in Russian"; the profile's `folding`, #709). A keyboard without ä, ö, ü and ß (a Croatian one)
// writes them ae, oe, ue and ss, the way German itself does when the letters are missing, so Strasse is Straße and
// schoen is schön. Russian stress marks are never typed (молоко is молоко́) and Russians write е for ё (еще is ещё;
// ёлка typed for елка is right too). A typed answer and the answers it is checked against both take this spelling.
// Portuguese (#735, "Typed answers in Portuguese") keeps its marks in the key, and typedSlip says when a typed answer
// that differs only in them, or is spelled as before 1990, is right all the same. Other languages are unchanged;
// nothing is ever transliterated (moloko is not молоко).

import { stripAccents } from './accents';
import { currentSpellings, stripDiacritics } from './diacritics';
import { optionalAccent } from './minimalPairs';
import { folds } from './profiles';
import { foldYo, stripStress } from './stress';

const GERMAN_LETTERS: Readonly<Record<string, string>> = { ä: 'ae', ö: 'oe', ü: 'ue', ß: 'ss', ẞ: 'ss' };

/** typesSpelledOut: the language's special letters may be typed spelled out (German: the profile folds umlauts). */
export function typesSpelledOut(language: string | null | undefined): boolean {
	return folds(language, 'umlauts');
}

/**
 * spelledOut: an answer (already normalised and lower-cased) as the language's folding compares it: in German ä ö ü
 * ß written ae oe ue ss (a decomposed umlaut, u + U+0308, counts as ü); in Russian without stress marks and with ё
 * written е; in Lithuanian without accent marks (vaĩkas is vaikas, #206). The text unchanged in any other language.
 */
export function spelledOut(text: string, language: string | null | undefined): string {
	let out = text;
	if (typesSpelledOut(language)) out = out.normalize('NFC').replace(/[äöüßẞ]/gu, (c) => GERMAN_LETTERS[c]);
	if (folds(language, 'stress')) out = stripStress(out);
	if (folds(language, 'accents')) out = stripAccents(out);
	if (folds(language, 'yo')) out = foldYo(out.normalize('NFC'));
	return out;
}

/**
 * How a typed answer that is right with a correction differs: in its marks (cafe for café), spelled as before 1990, or
 * in its hyphens and spaces (cor de rosa for cor-de-rosa, #741).
 */
export type Slip = 'marks' | 'older' | 'hyphen';

/**
 * optionalSlip: how typed relates to answer through an accent the 1990 agreement leaves optional, compared on the verb
 * part before the first hyphen when the rest is the same (sentamo-nos for sentámo-nos, #741): 'marks' for the form
 * without it typed for the one with it (falamos for falámos, forma for fôrma, demos for dêmos), 'wrong' for the
 * reverse, null when no optional accent is involved.
 */
function optionalSlip(language: string, typed: string, answer: string): 'marks' | 'wrong' | null {
	const at = (s: string) => (s.includes('-') ? s.indexOf('-') : s.length);
	const [t, a] = [typed.slice(0, at(typed)), answer.slice(0, at(answer))];
	if (typed.slice(t.length) !== answer.slice(a.length)) return null;
	// -ámos, and -ámo before a pronoun that took its s (sentámo-nos).
	for (const [past, present] of a.length < answer.length
		? [
				['ámos', 'amos'],
				['ámo', 'amo']
			]
		: [['ámos', 'amos']]) {
		const n = past.length;
		if (a.endsWith(past) && t === `${a.slice(0, -n)}${present}`) return 'marks';
		if (a.endsWith(present) && t === `${a.slice(0, -n)}${past}`) return 'wrong';
	}
	const optional = optionalAccent(language, t, a);
	if (optional !== null) return optional === 'dropped' ? 'marks' : 'wrong';
	return null;
}

/**
 * typedSlip: whether a typed answer that is not the answer is right with a correction, in a language whose profile
 * folds diacritics or ao1990 (Portuguese, #735; Portuguese plan ruling 8.6). Both are answer keys (normalised, lower
 * case, no spaces). `marks`: it differs from the answer only in accents, tilde or cedilla (cafe for café, Brazilian
 * econômico for económico, bebê for bebé). `older`: a current spelling of it as one from before the 1990 agreement is
 * the answer, its marks aside (acção for ação, fim-de-semana for fim de semana). `hyphen`: it is the answer with its
 * hyphens and spaces ignored (cor de rosa for cor-de-rosa, chamase for chama-se; #741). `others` holds the answer keys
 * of the other words such a slip could hit (the dictionary's words that differ from the answer only in their marks,
 * the curated pairs of minimalPairs.ts, the dictionary's words whose current spelling is the answer, the form index's
 * forms and the answer written as one word when that is a word; lib/features/flashcards/cards/slips.ts reads them).
 * Wrong when the typed form is one of them (avô or avó for the other, e for é, facto for fato, pedia for pedi-a), or
 * when it carries no marks at all and the answer has such a partner (avo for avó says neither). Portugal writes the
 * past tense's -ámos (AO1990 leaves it optional): falamos for falámos is right with a correction, falámos for the
 * present falamos wrong; so do the other optional accents of minimalPairs.ts (forma for fôrma, demos for dêmos), also
 * before a hyphen (sentamo-nos for sentámo-nos; #741). Null: not a slip (wrong, or another language).
 */
export function typedSlip(
	typed: string,
	answer: string,
	language: string | null | undefined,
	others: ReadonlySet<string> = new Set()
): Slip | null {
	const marks = folds(language, 'diacritics');
	const older = folds(language, 'ao1990');
	if ((!marks && !older) || typed === answer || typed === '') return null;
	const optional = older ? optionalSlip(language ?? '', typed, answer) : null;
	if (optional !== null) return optional === 'marks' ? 'marks' : null;
	if (others.has(typed)) return null;
	const key = (s: string) => (marks ? stripDiacritics(s) : s);
	const answerKey = key(answer);
	// A partner that differs from the answer only in its marks: then a form without any says neither word.
	const ambiguous = key(typed) === typed && [...others].some((o) => key(o) === answerKey);
	if (marks && key(typed) === answerKey) return ambiguous ? null : 'marks';
	// An answer key has no spaces (normalizeAnswer): fim-de-semana's current spelling fim de semana is fimdesemana.
	if (currentSpellings(language, typed).some((s) => key(s.replace(/\s+/gu, '')) === answerKey))
		return ambiguous ? null : 'older';
	// The hyphens: the typed key and the answer's without them (the keys have no spaces).
	if (typed.replaceAll('-', '') === answer.replaceAll('-', '')) return 'hyphen';
	return null;
}
