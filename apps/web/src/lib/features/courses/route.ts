// Routing inside /courses (#222): `rest` is what follows the slug. The player lives under /courses/play, where the
// frame hides the bottom bar (lib/frame/barItems.ts).

export type CourseRoute =
	/** The overview: the base course and the specialised courses of the workspace's language, as cards. */
	| { view: 'overview' }
	/** The roadmap of a course. */
	| { view: 'roadmap'; course: string }
	| { view: 'lesson'; course: string; unit: string; lesson: string }
	| { view: 'test'; course: string; unit: string }
	| { view: 'exam'; course: string; section: string }
	/** A placement exam (#224): the section exam of `section`, as a step of placement. */
	| { view: 'placement'; course: string; section: string }
	/** The phrasebook of the workspace's language (docs/contracts/phrasebooks/): its situations, or one of them. */
	| { view: 'phrasebook'; situation: string | null };

/** The path segment the player lives under. */
export const PLAY = 'play';
/** The path segment of the phrasebook (no course id is a bare word: they start with their language, `ja-keigo`). */
export const PHRASEBOOK = 'phrasebook';

function decode(part: string): string | null {
	try {
		return decodeURIComponent(part);
	} catch {
		return null;
	}
}

/** Reads the courses view from the URL part after /courses; anything unknown or undecodable is the overview. */
export function parseCourseRoute(rest: string): CourseRoute {
	const raw = rest.split('/').filter((s) => s !== '');
	const parts = raw.map(decode);
	if (parts.some((p) => p === null)) return { view: 'overview' };
	const p = parts as string[];
	if (p[0] === PHRASEBOOK && p.length <= 2) return { view: 'phrasebook', situation: p[1] ?? null };
	if (p.length === 1 && p[0] !== PLAY) return { view: 'roadmap', course: p[0] };
	if (p[0] === PLAY && p.length === 4) {
		if (p[3] === 'test') return { view: 'test', course: p[1], unit: p[2] };
		return { view: 'lesson', course: p[1], unit: p[2], lesson: p[3] };
	}
	if (p[0] === PLAY && p.length === 5 && p[2] === 'section' && (p[4] === 'exam' || p[4] === 'placement')) {
		return { view: p[4], course: p[1], section: p[3] };
	}
	return { view: 'overview' };
}

const enc = encodeURIComponent;

/** The URL of a courses view. */
export function courseHref(route: CourseRoute): string {
	switch (route.view) {
		case 'overview':
			return '/courses';
		case 'roadmap':
			return `/courses/${enc(route.course)}`;
		case 'lesson':
			return `/courses/${PLAY}/${enc(route.course)}/${enc(route.unit)}/${enc(route.lesson)}`;
		case 'test':
			return `/courses/${PLAY}/${enc(route.course)}/${enc(route.unit)}/test`;
		case 'exam':
			return `/courses/${PLAY}/${enc(route.course)}/section/${enc(route.section)}/exam`;
		case 'placement':
			return `/courses/${PLAY}/${enc(route.course)}/section/${enc(route.section)}/placement`;
		case 'phrasebook':
			return route.situation === null
				? `/courses/${PHRASEBOOK}`
				: `/courses/${PHRASEBOOK}/${enc(route.situation)}`;
	}
}
