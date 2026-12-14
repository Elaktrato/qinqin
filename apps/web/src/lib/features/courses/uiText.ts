// The course's own interface-language text (a note's pages and checks, a lesson title) shown in the learner's
// Chinese script. Its Chinese examples are written in simplified characters and converted like the rest of the
// course; Japanese text is left as written, because its kanji are not simplified Chinese (会, 学, 国 would turn into
// 會, 學, 國).

import type { CourseTitle } from '#lib/api/courses.ts';

/** uiText: the title's text in the interface language (else English), converted unless it is Japanese text. */
export function uiText(title: CourseTitle, ui: string, convert: (text: string) => string): string {
	const own = title[ui];
	if (own !== undefined && ui === 'ja') return own;
	return convert(own ?? title.en);
}
