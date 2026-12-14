// Taiwan's Mandarin in the course (#567, #568): a learner who reads traditional characters, or who chose bopomofo
// alone, learns Taiwan's standard. They see a line's Taiwan reading (星期 is xīngqí in Taiwan, xīngqī on the
// mainland) and hear a Taiwan voice. Bopomofo is always worked out from the Taiwan reading (the server does that);
// the pinyin line follows this rule.

import type { Romanisation } from '#lib/languages/romanisation.ts';

/** taiwanFirst: the learner learns Taiwan's readings: Chinese, and traditional characters or bopomofo alone. */
export function taiwanFirst(
	language: string,
	variant: string | undefined,
	prefs: Readonly<Pick<Romanisation, 'pinyin' | 'bopomofo'>>
): boolean {
	if (language !== 'zh') return false;
	return variant === 'traditional' || (prefs.pinyin === 'never' && prefs.bopomofo !== 'never');
}

/** pinyinOf: the pinyin a line shows: its Taiwan reading for a Taiwan learner when it has one, else its reading. */
export function pinyinOf(line: { reading: string; taiwan?: string }, taiwan: boolean): string {
	return taiwan && line.taiwan ? line.taiwan : line.reading;
}

/**
 * wordReadings: a word's readings as one line (a summary row): its pinyin by pinyinOf and its bopomofo, each only
 * where `shown` (the learner's romanisation, useRomanisation().text) lets it show.
 */
export function wordReadings(
	word: { reading: string; taiwan?: string; bopomofo?: string },
	taiwan: boolean,
	shown: (text: string) => string
): string {
	return [shown(pinyinOf(word, taiwan)), shown(word.bopomofo ?? '')].filter((r) => r !== '').join(' ');
}

/** voiceLangOf: the language a voice speaks the course in: zh-TW for a Taiwan learner, else the course's language. */
export function voiceLangOf(language: string, taiwan: boolean): string {
	return taiwan && language === 'zh' ? 'zh-TW' : language;
}
