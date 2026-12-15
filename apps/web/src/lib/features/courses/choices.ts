// The reading-notation choice of the Chinese start section, over the workspace's romanisation setting
// (lib/languages/romanisation.ts): pinyin alone, bopomofo alone, or both. Choosing one sets both switches.

import { ROMANISATION_KEY, type Romanisation } from '#lib/languages/romanisation.ts';

export const READING_CHOICES = ['pinyin', 'bopomofo', 'both'] as const;
export type ReadingChoice = (typeof READING_CHOICES)[number];

/** readingChoiceOf: the choice the switches amount to; null when both are hidden. */
export function readingChoiceOf(prefs: Readonly<Romanisation>): ReadingChoice | null {
	const pinyin = prefs.pinyin !== 'never';
	const bopomofo = prefs.bopomofo !== 'never';
	if (pinyin && bopomofo) return 'both';
	if (pinyin) return 'pinyin';
	if (bopomofo) return 'bopomofo';
	return null;
}

/** readingChoicePatch: the merge patch that sets both Chinese switches for a choice. */
export function readingChoicePatch(choice: ReadingChoice): Record<string, unknown> {
	return {
		[ROMANISATION_KEY]: {
			pinyin: choice === 'bopomofo' ? 'never' : 'always',
			bopomofo: choice === 'pinyin' ? 'never' : 'always'
		}
	};
}
