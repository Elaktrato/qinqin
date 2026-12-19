// Typing a language without its special letters (docs/contracts/cards/README.md, "Typed answers in German"): a
// keyboard without ä, ö, ü and ß (a Croatian one) writes them ae, oe, ue and ss, the way German itself does when the
// letters are missing. A typed answer and the answers it is checked against both take this spelling, so Strasse is
// Straße and schoen is schön. Other languages are unchanged.

const GERMAN_LETTERS: Readonly<Record<string, string>> = { ä: 'ae', ö: 'oe', ü: 'ue', ß: 'ss', ẞ: 'ss' };

const primary = (language: string) => language.trim().toLowerCase().split(/[-_]/)[0] ?? '';

/** typesSpelledOut: the language's special letters may be typed spelled out (German). */
export function typesSpelledOut(language: string | null | undefined): boolean {
	return primary(language ?? '') === 'de';
}

/**
 * spelledOut: an answer (already normalised and lower-cased) with ä ö ü ß written ae oe ue ss in a language that
 * types them so (German); the text unchanged in any other language. A decomposed umlaut (u + U+0308) counts as ü.
 */
export function spelledOut(text: string, language: string | null | undefined): string {
	if (!typesSpelledOut(language)) return text;
	return text.normalize('NFC').replace(/[äöüßẞ]/gu, (c) => GERMAN_LETTERS[c]);
}
