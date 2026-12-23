// The routes of /practice: the list of drills (`/practice`), a drill's round (`/practice/<drill>`), a drill's own
// weakest round (`/practice/<drill>/weakest`) and the round across drills (`/practice/weakest`). The translation drill
// (#307) also has its exercise page (`/practice/translation/new`) and its past exercises (`/practice/translation/<id>`,
// a ULID). The practice exams (#659) live under `/practice/exam`: their home, `start/<pack>/<plan>` (plan: full, short
// or a section), `run` (the exam being taken), `reports`, and a report `<ULID>` with its print view `<ULID>/print`. A
// drill that does not apply to the workspace, or any other path, is the list.

import { isSection, type Section } from './exam/pack';

export type PracticeRoute =
	| { view: 'list' }
	| { view: 'drill'; drill: string }
	| { view: 'drillWeakest'; drill: string }
	| { view: 'weakest' }
	| { view: 'translate' }
	| { view: 'exercise'; id: string }
	| { view: 'exam' }
	| { view: 'examStart'; pack: string; plan: ExamPlanId }
	| { view: 'examRun' }
	| { view: 'examReports' }
	| { view: 'examReport'; id: string }
	| { view: 'examPrint'; id: string };

/** An exam's plan in its address: a full or short exam, or one section's part. */
export type ExamPlanId = 'full' | 'short' | Section;

export const EXAM = 'exam';

export const WEAKEST = 'weakest';
const TRANSLATION = 'translation';
const ULID = /^[0-9A-HJKMNP-TV-Z]{26}$/;

/** parsePracticeRoute reads the path after `/practice/`; `available` are the ids of the drills that apply. */
export function parsePracticeRoute(rest: string, available: readonly string[]): PracticeRoute {
	const parts = rest.split('/').filter((p) => p !== '');
	if (parts[0] === EXAM) return parseExamRoute(parts.slice(1));
	if (parts.length === 1 && parts[0] === WEAKEST) return { view: 'weakest' };
	if (parts.length === 0 || parts.length > 2 || !available.includes(parts[0])) return { view: 'list' };
	if (parts.length === 1) return { view: 'drill', drill: parts[0] };
	if (parts[0] === TRANSLATION && parts[1] === 'new') return { view: 'translate' };
	if (parts[0] === TRANSLATION && ULID.test(parts[1])) return { view: 'exercise', id: parts[1] };
	return parts[1] === WEAKEST ? { view: 'drillWeakest', drill: parts[0] } : { view: 'list' };
}

function parseExamRoute(parts: string[]): PracticeRoute {
	if (parts.length === 1 && parts[0] === 'run') return { view: 'examRun' };
	if (parts.length === 1 && parts[0] === 'reports') return { view: 'examReports' };
	if (parts.length === 1 && ULID.test(parts[0])) return { view: 'examReport', id: parts[0] };
	if (parts.length === 2 && ULID.test(parts[0]) && parts[1] === 'print') return { view: 'examPrint', id: parts[0] };
	const plan = parts[2];
	if (parts.length === 3 && parts[0] === 'start' && (plan === 'full' || plan === 'short' || isSection(plan))) {
		return { view: 'examStart', pack: parts[1], plan };
	}
	return { view: 'exam' };
}

/** The URL of a practice view. */
export function practiceHref(route: PracticeRoute): string {
	if (route.view === 'weakest') return `/practice/${WEAKEST}`;
	if (route.view === 'drill') return `/practice/${route.drill}`;
	if (route.view === 'drillWeakest') return `/practice/${route.drill}/${WEAKEST}`;
	if (route.view === 'translate') return `/practice/${TRANSLATION}/new`;
	if (route.view === 'exercise') return `/practice/${TRANSLATION}/${route.id}`;
	if (route.view === 'exam') return `/practice/${EXAM}`;
	if (route.view === 'examStart') return `/practice/${EXAM}/start/${encodeURIComponent(route.pack)}/${route.plan}`;
	if (route.view === 'examRun') return `/practice/${EXAM}/run`;
	if (route.view === 'examReports') return `/practice/${EXAM}/reports`;
	if (route.view === 'examReport') return `/practice/${EXAM}/${route.id}`;
	if (route.view === 'examPrint') return `/practice/${EXAM}/${route.id}/print`;
	return '/practice';
}
