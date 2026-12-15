// Loading "read next" for a workspace (#183): the known entries (the reader's own predicate at the workspace's reader
// threshold, so the figures are the Words panel's), the server's counted candidates, and — for course texts — only
// the units of the workspace's course whose reading lesson is open and not done (docs/contracts/readnext/README.md).
import type { Session } from '#lib/context/session.svelte.ts';
import type { Workspace } from '#lib/api/types.ts';
import { scheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
import { workspaceCourse } from '#lib/features/courses/courseData.ts';
import { courseState } from '#lib/features/courses/progress.ts';
import type { CourseState } from '#lib/studycore/courseProgress.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { familiarity, knownIndex, type KnownIndex } from '#lib/studycore/known.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { parseDisplay } from '../displaySettings';
import { ApiError } from '#lib/api/client.ts';
import { importFromSource, listBooks } from '#lib/api/library.ts';
import { fetchReadNext, type ReadNextAnswer, type ReadNextCandidate } from './api';

/** The lesson id of a unit's reading text (docs/contracts/courses/README.md, Lessons). */
export const READING_LESSON = 'reading';

/** knownIds: the entries the index calls known at the threshold (marks, and cards scoring at least it), ascending. */
export function knownIds(index: KnownIndex, threshold: number): number[] {
	const ids = new Set<number>(index.marks);
	for (const id of index.scores.keys()) if (familiarity(id, index, threshold) === 'known') ids.add(id);
	return [...ids].sort((a, b) => a - b);
}

/** openReadingUnits: the units whose reading lesson is open and not done (`next` or `unlocked`). */
export function openReadingUnits(state: CourseState): Set<string> {
	const out = new Set<string>();
	for (const s of state.sections) {
		for (const u of s.units) {
			const reading = u.lessons.find((l) => l.id === READING_LESSON);
			if (reading && (reading.status === 'next' || reading.status === 'unlocked')) out.add(u.id);
		}
	}
	return out;
}

/**
 * keepCourseTexts: the answer with only the course candidates of `course` whose unit is in `open`; with no course
 * (none for the language, or the feature off) no course candidate stays.
 */
export function keepCourseTexts(
	answer: ReadNextAnswer,
	course: string | null,
	open: ReadonlySet<string>
): ReadNextAnswer {
	return {
		...answer,
		candidates: answer.candidates.filter(
			(c) => c.kind !== 'course' || (c.course.id === course && open.has(c.course.unit))
		)
	};
}

/** What the learner knows, read from the study history once per change of it (not once per poll). */
export interface Learner {
	known: number[];
	history: StudyHistory;
}

/** A load's memo of the learner: a view keeps one and empties it when the study data changes. */
export interface LearnerMemo {
	learner?: Promise<Learner>;
}

async function readLearner(session: Session, ws: Workspace): Promise<Learner> {
	const history = await loadStudyHistory(session.study, ws.id);
	const schedules = scheduleIndex(
		history.cards,
		history.reviews,
		activeWeights(history),
		contextForData(session.zone, history, ws.id).clock
	);
	const index = knownIndex(history.cards, (id) => schedules.get(id) ?? null, history.known);
	return { known: knownIds(index, parseDisplay(ws.settings, null).smartThreshold), history };
}

/**
 * loadReadNext: the workspace's candidates against what the learner knows. With a memo, the known set is replayed
 * from the review log once and reused by the polls while texts are counted; empty the memo when the study data
 * changes.
 */
export async function loadReadNext(session: Session, ws: Workspace, memo: LearnerMemo = {}): Promise<ReadNextAnswer> {
	if (memo.learner === undefined) {
		const pending = readLearner(session, ws);
		memo.learner = pending;
		pending.catch(() => {
			if (memo.learner === pending) memo.learner = undefined;
		});
	}
	const { known, history } = await memo.learner;
	const answer = await fetchReadNext(ws.id, known);
	if (!answer.candidates.some((c) => c.kind === 'course')) return answer;
	// featureEnabled (lib/features) without importing the feature registry, which imports this module: no row is on.
	const coursesOn = session.features.list.find((f) => f.id === 'courses')?.enabled ?? true;
	const course = coursesOn ? await workspaceCourse(session, ws) : null;
	if (course === null) return keepCourseTexts(answer, null, new Set());
	return keepCourseTexts(answer, course.id, openReadingUnits(courseState(course, history)));
}

/** The library source of the graded readers (docs/contracts/graded/). */
export const GRADED_SOURCE = 'graded';

/**
 * addGraded adds a graded reader to the workspace's library and answers its book id; one already there (409, added
 * since the count) is looked up instead. null when the library does not list it after all.
 */
export async function addGraded(
	workspaceId: number,
	candidate: Extract<ReadNextCandidate, { kind: 'graded' }>
): Promise<number | null> {
	try {
		return (await importFromSource(GRADED_SOURCE, candidate.graded.id, workspaceId)).id;
	} catch (err) {
		if (!(err instanceof ApiError && err.status === 409)) throw err;
		const books = await listBooks(workspaceId);
		return books.find((b) => b.source === GRADED_SOURCE && b.sourceId === candidate.graded.id)?.id ?? null;
	}
}
