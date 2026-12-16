// The one read of the study plan (#226): the workspace's study history (the target row, cards, reviews, known marks,
// grammar runs, course events, vacations, the goal and the limits), the target's level list and its members up to the
// target level (one request per level, held for the session), and the workspace's course while Courses is on. The
// rules are progress.ts and pace.ts (docs/contracts/studyplan/); this module only gathers their input.

import type { Course } from '#lib/api/courses.ts';
import { getSchemes } from '#lib/api/schemes.ts';
import type { Scheme, Workspace } from '#lib/api/types.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { COURSES_ID, FLASHCARDS_ID, featureEnabled } from '#lib/features/index.ts';
import type { FeatureSwitch } from '#lib/features/switches.svelte.ts';
import { shownWorkspaceCourse } from '#lib/features/courses/shown.ts';
import { knownKeys } from '#lib/features/courses/progress.ts';
import { loadLevelItems } from '#lib/features/flashcards/decks/systemDeckItems.ts';
import { levelDecks } from '#lib/features/flashcards/decks/systemDecks.ts';
import { goalOn, type Goal } from '#lib/goals/goals.ts';
import { declarableSchemes } from '#lib/placement/levels.ts';
import { deriveCourseState, type CourseState } from '#lib/studycore/courseProgress.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { effectiveLimits } from '#lib/studycore/limits.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { vacationRuns } from '#lib/studycore/vacation.ts';
import { planPace, type PlanPace } from './pace';
import { planProgress, type PlanProgress, type ProgressCourse } from './progress';
import type { StudyPlanRow } from './row';

export interface PlanTarget {
	row: StudyPlanRow;
	scheme: Scheme;
	/** The target level's name ("HSK 4"). */
	levelName: string;
}

export type PlanView =
	/** No target set. */
	| { kind: 'none' }
	/** A newer version wrote the row: shown, never edited. */
	| { kind: 'newer' }
	/** The target's list or level is not installed. */
	| { kind: 'unavailable'; row: StudyPlanRow }
	| {
			kind: 'ready';
			target: PlanTarget;
			progress: PlanProgress;
			pace: PlanPace;
			/** The course whose units and grammar the plan counts; null without one (words only). */
			course: Course | null;
			/** The daily goal in effect today ('newer': a newer client's goal row). */
			goal: Goal | null | 'newer';
			/** The workspace's effective daily new-card limit; null = unlimited. */
			limitNew: number | null;
			flashcards: boolean;
	  };

/** The course units done now, and done by the events before today's start. */
function unitsDone(course: Course, history: StudyHistory, todayStart: number): Record<string, 'before' | 'today'> {
	const known = knownKeys(course, history.known ?? []);
	const events = history.courseEvents as readonly StudyEvent[];
	const before = deriveCourseState(
		course,
		course.id,
		events.filter((event) => Date.parse(event.ts) < todayStart),
		known
	);
	const now = deriveCourseState(course, course.id, events, known);
	const doneIn = (state: CourseState): Set<string> =>
		new Set(
			state.sections.flatMap((section) =>
				section.units.filter((unit) => unit.status === 'done').map((unit) => unit.id)
			)
		);
	const earlier = doneIn(before);
	const out: Record<string, 'before' | 'today'> = {};
	for (const id of doneIn(now)) out[id] = earlier.has(id) ? 'before' : 'today';
	return out;
}

function courseShape(course: Course): ProgressCourse {
	return {
		sections: course.sections.map((section) => ({
			level: section.level,
			units: section.units.map((unit) => ({ id: unit.id, grammar: unit.grammar }))
		}))
	};
}

/** targetScheme: the installed list a target names, among the workspace language's real lists. */
export function targetScheme(schemes: readonly Scheme[], language: string, packId: string): Scheme | null {
	return declarableSchemes(language, schemes).find((scheme) => scheme.packId === packId) ?? null;
}

/**
 * loadStudyPlan reads everything the plan needs once. `features` are the user's switches (Courses adds the course's
 * units and grammar; Flashcards allows the goal offer). Rejects only when the study history cannot be read.
 */
export async function loadStudyPlan(
	session: Session,
	workspace: Pick<Workspace, 'id' | 'language'>,
	features: readonly FeatureSwitch[],
	now: number = Date.now()
): Promise<PlanView> {
	const history = await loadStudyHistory(session.study, workspace.id);
	const row = history.studyPlan;
	if (row === undefined) return { kind: 'none' };
	if (row === 'newer') return { kind: 'newer' };

	const scheme = targetScheme(await getSchemes(session.caches.schemeList), workspace.language, row.scheme);
	const decks = scheme === null ? [] : levelDecks([scheme], workspace.language);
	const targetDeck = decks.find((deck) => deck.ord === row.level);
	if (scheme === null || targetDeck === undefined) return { kind: 'unavailable', row };
	const wanted = decks.filter((deck) => deck.ord <= row.level);
	const lists = await Promise.all(wanted.map((deck) => loadLevelItems(session.caches.levelItems, deck)));

	const course = featureEnabled(COURSES_ID, features) ? await shownWorkspaceCourse(session, workspace) : null;
	const day = session.zone.day();
	const today = day.today(now);
	const progress = planProgress({
		today,
		dayOf: (ms) => day.dayOf(ms),
		levels: wanted.map((deck, i) => ({ ord: deck.ord, entries: lists[i].map((entry) => entry.id) })),
		target: row.level,
		cards: history.cards,
		reviews: history.reviews
			.filter((review) => review.workspaceId === workspace.id)
			.map((review) => ({ cardId: review.payload.cardId, grade: review.payload.grade, ts: review.ts })),
		marks: history.known ?? [],
		course: course === null ? null : courseShape(course),
		unitsDone: course === null ? {} : unitsDone(course, history, day.dayStart(today)),
		grammarRuns: history.grammarRuns.filter((run) => run.workspaceId === workspace.id)
	});
	if (progress === null) return { kind: 'unavailable', row };
	const pace = planPace({
		today,
		date: row.date,
		vacation: vacationRuns(history.vacations ?? [], workspace.id, today),
		words: progress.words,
		grammar: progress.grammar,
		units: progress.units,
		reviews: progress.reviews
	});
	const goals = history.goals ?? null;
	return {
		kind: 'ready',
		target: { row, scheme, levelName: targetDeck.level },
		progress,
		pace,
		course,
		goal: goals === 'newer' ? 'newer' : goalOn(goals, today),
		limitNew: effectiveLimits(history.limits?.workspace ?? null, null).new,
		flashcards: featureEnabled(FLASHCARDS_ID, features)
	};
}
