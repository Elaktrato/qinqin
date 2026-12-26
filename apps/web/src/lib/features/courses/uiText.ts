// The course's own interface-language text (a note's pages and checks, a lesson title) shown in the learner's
// Chinese script. Its Chinese examples are written in simplified characters and converted like the rest of the
// course; Japanese text is left as written, because its kanji are not simplified Chinese (会, 学, 国 would turn into
// 會, 學, 國).

import type { CourseTitle } from '#lib/api/courses.ts';
import { readingLang } from '#lib/i18n/lang.ts';
import { readingTypeOfText } from '#lib/languages/romanisation.ts';

/** uiText: the title's text in the interface language (else English), converted unless it is Japanese text. */
export function uiText(title: CourseTitle, ui: string, convert: (text: string) => string): string {
	const own = title[ui];
	if (own !== undefined && ui === 'ja') return own;
	return convert(own ?? title.en);
}

/** readingTag: the lang of an example's reading line: pinyin or romaji by its letters, Japanese kana otherwise. */
export function readingTag(reading: string, language: string): string | undefined {
	return readingLang(readingTypeOfText(reading, language) ?? (language === 'ja' ? 'kana' : ''), language);
}

/**
 * translationText: a translation of a line or a text in the interface language, else in English; null when it has
 * neither (an English course translates only into other languages, contract 322: an English interface, or one the
 * course is not translated into, shows the English alone).
 */
export function translationText(translation: CourseTitle, ui: string): string | null {
	return translation[ui] ?? translation.en ?? null;
}

/** uiTranslation: translationText shown as uiText shows a title (converted unless it is Japanese text); null for none. */
export function uiTranslation(translation: CourseTitle, ui: string, convert: (text: string) => string): string | null {
	return translationText(translation, ui) === null ? null : uiText(translation, ui, convert);
}
