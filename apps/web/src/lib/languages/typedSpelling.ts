// Typing a language the way its keyboards and writers do (docs/contracts/cards/README.md, "Typed answers in German"
// and "Typed answers in Russian"; the profile's `folding`, #709). A keyboard without ä, ö, ü and ß (a Croatian one)
// writes them ae, oe, ue and ss, the way German itself does when the letters are missing, so Strasse is Straße and
// schoen is schön. Russian stress marks are never typed (молоко is молоко́) and Russians write е for ё (еще is ещё;
// ёлка typed for елка is right too). A typed answer and the answers it is checked against both take this spelling.
// Portuguese (#735, "Typed answers in Portuguese") keeps its marks in the key, and typedSlip says when a typed answer
// that differs only in them, or is spelled as before 1990, is right all the same. Other languages are unchanged;
// nothing is ever transliterated (moloko is not молоко).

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
 * written е. The text unchanged in any other language.
 */
export function spelledOut(text: string, language: string | null | undefined): string {
	let out = text;
	if (typesSpelledOut(language)) out = out.normalize('NFC').replace(/[äöüßẞ]/gu, (c) => GERMAN_LETTERS[c]);
	if (folds(language, 'stress')) out = stripStress(out);
	if (folds(language, 'yo')) out = foldYo(out.normalize('NFC'));
	return out;
}

/** How a typed answer that is right with a correction differs: in its marks (cafe for café), or spelled as before 1990. */
export type Slip = 'marks' | 'older';

/**
 * typedSlip: whether a typed answer that is not the answer is right with a correction, in a language whose profile
 * folds diacritics or ao1990 (Portuguese, #735; Portuguese plan ruling 8.6). Both are answer keys (normalised, lower
 * case). `marks`: it differs from the answer only in accents, tilde or cedilla (cafe for café, Brazilian econômico for
 * económico, bebê for bebé). `older`: a current spelling of it as one from before the 1990 agreement is the answer,
 * its marks aside (acção for ação). `others` holds the answer keys of the other words such a slip could hit (the
 * dictionary's words that differ from the answer only in their marks, the curated pairs of minimalPairs.ts, and the
 * dictionary's words whose current spelling is the answer; lib/features/flashcards/cards/slips.ts reads them). Wrong
 * when the typed form is one of them (avô or avó for the other, e for é, facto for fato), or when it carries no marks
 * at all and the answer has such a partner (avo for avó says neither). Portugal writes the past tense's -ámos
 * (AO1990 leaves it optional): falamos for falámos is right with a correction, falámos for the present falamos wrong;
 * so do the other optional accents of minimalPairs.ts (forma for fôrma right, demos for dêmos right; #741). A spelling
 * with the hyphens the agreement dropped is an older spelling (fim-de-semana for fim de semana, auto-estrada for
 * autoestrada; the answer key has no spaces). Null: not a slip (wrong, or another language).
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
	if (older && answer.endsWith('ámos') && typed === `${answer.slice(0, -4)}amos`) return 'marks';
	if (older && answer.endsWith('amos') && typed === `${answer.slice(0, -4)}ámos`) return null;
	const optional = marks ? optionalAccent(language ?? '', typed, answer) : null;
	if (optional !== null) return optional === 'dropped' ? 'marks' : null;
	if (others.has(typed)) return null;
	const key = (s: string) => (marks ? stripDiacritics(s) : s);
	const answerKey = key(answer);
	// A partner that differs from the answer only in its marks: then a form without any says neither word.
	const ambiguous = key(typed) === typed && [...others].some((o) => key(o) === answerKey);
	if (marks && key(typed) === answerKey) return ambiguous ? null : 'marks';
	// An answer key has no spaces (normalizeAnswer): fim-de-semana's current spelling fim de semana is fimdesemana.
	if (currentSpellings(language, typed).some((s) => key(s.replace(/\s+/gu, '')) === answerKey))
		return ambiguous ? null : 'older';
	return null;
}
