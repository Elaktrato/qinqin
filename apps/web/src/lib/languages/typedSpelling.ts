// Typing a language the way its keyboards and writers do (docs/contracts/cards/README.md, "Typed answers in German"
// and "Typed answers in Russian"; the profile's `folding`, #709). A keyboard without ä, ö, ü and ß (a Croatian one)
// writes them ae, oe, ue and ss, the way German itself does when the letters are missing, so Strasse is Straße and
// schoen is schön. Russian stress marks are never typed (молоко is молоко́) and Russians write е for ё (еще is ещё;
// ёлка typed for елка is right too). A typed answer and the answers it is checked against both take this spelling.
// Other languages are unchanged; nothing is ever transliterated (moloko is not молоко).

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
