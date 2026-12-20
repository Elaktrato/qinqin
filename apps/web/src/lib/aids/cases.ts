// Case colours (#429): the rows of a German noun's declension table are drawn in the colour of their case. Colour is
// never the only cue: every row starts with the case's name. The colours start from the Okabe-Ito set, as the tone
// and gender colours do, made readable on the theme's panel (aids/tones.ts readableOn); they avoid the three gender
// hues. Contract: docs/contracts/aids/README.md, "Case colours".

import type { ThemeColors } from '#lib/theme/types.ts';
import type { Case } from '#lib/entry/inflection.ts';
import { readableOn } from './tones';

/** The cases with a colour: German's four (the Russian instrumental, prepositional and short-form rows have none yet). */
export type ColouredCase = Extract<Case, 'nominative' | 'genitive' | 'dative' | 'accusative'>;

/** The starting hues: nominative sky blue, genitive reddish purple, dative orange, accusative yellow. */
export const CASE_SPECTRUM: Readonly<Record<ColouredCase, string>> = {
	nominative: '#56b4e9',
	genitive: '#cc79a7',
	dative: '#e69f00',
	accusative: '#f0e442'
};

/** caseColors: the four case colours made readable on a theme's panel. */
export function caseColors(colors: Pick<ThemeColors, 'panel' | 'text'>): Record<ColouredCase, string> {
	return {
		nominative: readableOn(CASE_SPECTRUM.nominative, colors),
		genitive: readableOn(CASE_SPECTRUM.genitive, colors),
		dative: readableOn(CASE_SPECTRUM.dative, colors),
		accusative: readableOn(CASE_SPECTRUM.accusative, colors)
	};
}
