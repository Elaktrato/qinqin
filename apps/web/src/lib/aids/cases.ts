// Case colours (#429): the rows of a German or Russian (#721) declension table are drawn in the colour of their case.
// Colour is never the only cue: every row starts with the case's name. German's four colours start from the Okabe-Ito
// set, as the tone and gender colours do; Russian's instrumental and prepositional, which that set has no hue left
// for, from Dark2's blue-violet and tab10's brown (of the candidates that are no gender's hue, the two furthest from the
// other cases, the gender hues and the text on qinqin's themes; R8.5). All are made readable on the theme's panel (aids/tones.ts readableOn); they avoid
// the three gender hues. Contract: docs/contracts/aids/README.md, "Case colours".

import type { ThemeColors } from '#lib/theme/types.ts';
import type { Case } from '#lib/entry/inflection.ts';
import { readableOn } from './tones';

/**
 * The cases with a colour: the six (German has the first four); a Russian adjective's short-form row has none. A
 * Lithuanian locative (#206) takes the prepositional's colour (colourOfCase); its vocative, a form of address, has none.
 */
export type ColouredCase = Exclude<Case, 'short' | 'locative' | 'vocative'>;

/** colourOfCase: the colour a case's row is drawn in, if it has one. */
export function colourOfCase(
	colors: Readonly<Partial<Record<Case, string>>> | null | undefined,
	c: Case
): string | undefined {
	if (c === 'short' || c === 'vocative') return undefined;
	return colors?.[c === 'locative' ? 'prepositional' : c];
}

/**
 * The starting hues: nominative sky blue, genitive reddish purple, dative orange, accusative yellow, instrumental
 * blue-violet, prepositional brown.
 */
export const CASE_SPECTRUM: Readonly<Record<ColouredCase, string>> = {
	nominative: '#56b4e9',
	genitive: '#cc79a7',
	dative: '#e69f00',
	accusative: '#f0e442',
	instrumental: '#7570b3',
	prepositional: '#8c564b'
};

/** caseColors: the six case colours made readable on a theme's panel. */
export function caseColors(colors: Pick<ThemeColors, 'panel' | 'text'>): Record<ColouredCase, string> {
	const out = {} as Record<ColouredCase, string>;
	for (const c of Object.keys(CASE_SPECTRUM) as ColouredCase[]) out[c] = readableOn(CASE_SPECTRUM[c], colors);
	return out;
}
