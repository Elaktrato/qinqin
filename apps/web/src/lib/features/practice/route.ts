// The routes of /practice: the list of drills (`/practice`), a drill's round (`/practice/<drill>`), a drill's own
// weakest round (`/practice/<drill>/weakest`) and the round across drills (`/practice/weakest`). The translation drill
// (#307) also has its exercise page (`/practice/translation/new`) and its past exercises (`/practice/translation/<id>`,
// a ULID). A drill that does not apply to the workspace, or any other path, is the list.

export type PracticeRoute =
	| { view: 'list' }
	| { view: 'drill'; drill: string }
	| { view: 'drillWeakest'; drill: string }
	| { view: 'weakest' }
	| { view: 'translate' }
	| { view: 'exercise'; id: string };

export const WEAKEST = 'weakest';
const TRANSLATION = 'translation';
const ULID = /^[0-9A-HJKMNP-TV-Z]{26}$/;

/** parsePracticeRoute reads the path after `/practice/`; `available` are the ids of the drills that apply. */
export function parsePracticeRoute(rest: string, available: readonly string[]): PracticeRoute {
	const parts = rest.split('/').filter((p) => p !== '');
	if (parts.length === 1 && parts[0] === WEAKEST) return { view: 'weakest' };
	if (parts.length === 0 || parts.length > 2 || !available.includes(parts[0])) return { view: 'list' };
	if (parts.length === 1) return { view: 'drill', drill: parts[0] };
	if (parts[0] === TRANSLATION && parts[1] === 'new') return { view: 'translate' };
	if (parts[0] === TRANSLATION && ULID.test(parts[1])) return { view: 'exercise', id: parts[1] };
	return parts[1] === WEAKEST ? { view: 'drillWeakest', drill: parts[0] } : { view: 'list' };
}

/** The URL of a practice view. */
export function practiceHref(route: PracticeRoute): string {
	if (route.view === 'weakest') return `/practice/${WEAKEST}`;
	if (route.view === 'drill') return `/practice/${route.drill}`;
	if (route.view === 'drillWeakest') return `/practice/${route.drill}/${WEAKEST}`;
	if (route.view === 'translate') return `/practice/${TRANSLATION}/new`;
	if (route.view === 'exercise') return `/practice/${TRANSLATION}/${route.id}`;
	return '/practice';
}
