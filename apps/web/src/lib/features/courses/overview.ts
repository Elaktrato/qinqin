// The courses overview (/courses): the workspace language's base course first, then its specialised courses, one
// card each (docs/wiki/Courses.md "The overview"). Pure: the page loads the courses and their progress.

import type { CourseInfo, CourseTitle } from '#lib/api/courses.ts';
import type { CourseHomeModel } from './home';
import { courseHref } from './route';
import { titleText } from './roadmap';

/**
 * COURSE_PICTURES names the courses that have a picture: `static/course-art/<course id>.webp`, 16:9, shown at the top
 * of the course's card. A course without one shows its mark on a tinted band instead.
 */
export const COURSE_PICTURES: ReadonlySet<string> = new Set<string>();

/** The path a course's picture is served at. */
export function picturePath(id: string): string {
	return `/course-art/${encodeURIComponent(id)}.webp`;
}

export interface CourseCardModel {
	id: string;
	kind: 'base' | 'special';
	title: string;
	/** The course's one line; '' when it has none. */
	about: string;
	/** The picture's path, or null: the card shows `mark` instead. */
	picture: string | null;
	/** The course's short word (敬語), else the name of its language in that language (日本語). */
	mark: string;
	/** The language `mark` is written in (for `lang` and the font). */
	markLang: string;
	href: string;
	/** Where the learner is: start, continue or done; null while the course's progress is not known. */
	status: CourseHomeModel['status'] | null;
	units: CourseHomeModel['units'] | null;
}

export interface CourseOverview {
	base: CourseCardModel[];
	special: CourseCardModel[];
}

/** languageName: a language's own name for itself (ja → 日本語); the code when the runtime has no name for it. */
export function languageName(code: string): string {
	try {
		return new Intl.DisplayNames([code], { type: 'language' }).of(code) ?? code;
	} catch {
		return code;
	}
}

function text(title: CourseTitle, language: string): string {
	return title.en === undefined ? '' : titleText(title, language);
}

/**
 * courseOverview: a card per course, base courses before specialised ones, each group by id; `progress` holds what
 * is known of each course's path by course id.
 */
export function courseOverview(
	list: readonly CourseInfo[],
	progress: ReadonlyMap<string, CourseHomeModel>,
	language: string,
	pictures: ReadonlySet<string> = COURSE_PICTURES
): CourseOverview {
	const out: CourseOverview = { base: [], special: [] };
	for (const c of [...list].sort((a, b) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0))) {
		const p = progress.get(c.id) ?? null;
		out[c.kind].push({
			id: c.id,
			kind: c.kind,
			title: titleText(c.title, language),
			about: text(c.about, language),
			picture: pictures.has(c.id) ? picturePath(c.id) : null,
			mark: c.mark || languageName(c.language),
			markLang: c.language,
			href: courseHref({ view: 'roadmap', course: c.id }),
			status: p?.status ?? null,
			units: p?.units ?? null
		});
	}
	return out;
}
