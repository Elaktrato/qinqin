// A learner's progress in a course (#222, docs/contracts/courses/README.md): the workspace's `course` events,
// recorded through the session's outbox like grammar runs, replayed over the filled course by the study core's
// derivation (lib/studycore/courseProgress.ts). The known marks are by entry; the derivation takes word keys.

import type { Course, CourseWord } from '#lib/api/courses.ts';
import type { StudyEventBody } from '#lib/api/types.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { coursePayload, type CoursePayload } from '#lib/events/eventPayloads.ts';
import { newUlid } from '#lib/events/ulid.ts';
import {
	COURSE_EVENT,
	NEXT_TEST,
	deriveCourseState,
	type CourseState,
	type UnitState
} from '#lib/studycore/courseProgress.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';

/** wordsByKey: every word of the course by its key (the first unit that has it). */
export function wordsByKey(course: Course): Map<string, CourseWord> {
	const out = new Map<string, CourseWord>();
	for (const section of course.sections) {
		for (const unit of section.units) {
			for (const word of unit.words) if (!out.has(word.key)) out.set(word.key, word);
		}
	}
	return out;
}

/** knownKeys: the keys of the course words whose entry the learner marked known (Ruling 11). */
export function knownKeys(course: Course, knownEntryIds: readonly number[]): string[] {
	const known = new Set(knownEntryIds);
	return [...wordsByKey(course).values()].filter((w) => known.has(w.entryId)).map((w) => w.key);
}

/**
 * courseState: the path state of the course from a workspace's study history. A specialised course (usability run
 * 2026-12-24) opens every unit: a traveller goes straight to the pharmacy unit (openUnits); the base course keeps the
 * derivation's path.
 */
export function courseState(course: Course, history: Pick<StudyHistory, 'courseEvents' | 'known'>): CourseState {
	const state = deriveCourseState(
		course,
		course.id,
		history.courseEvents as readonly StudyEvent[],
		knownKeys(course, history.known ?? [])
	);
	// A specialised course's fill lists its own words (source `listed`, README "Source"); the fill names no kind.
	return course.source.kind === 'listed' ? openUnits(course, state) : state;
}

/**
 * openUnits: the path state with every locked unit unlocked, as the derivation opens a unit before the learner's
 * position (README "Inside a unit"): its first unfinished lesson is next, the ones after it stay locked, and with
 * every lesson finished its test is next. A section with an opened unit is unlocked. The current unit stays.
 */
export function openUnits(course: Pick<Course, 'sections'>, state: CourseState): CourseState {
	const sections = state.sections.map((ss) => {
		const spec = course.sections.find((s) => s.id === ss.id);
		let opened = false;
		const units = ss.units.map((us): UnitState => {
			if (us.status !== 'locked') return us;
			const unit = spec?.units.find((u) => u.id === us.id);
			const first = us.lessons.findIndex((l) => l.status !== 'done');
			const lessons = us.lessons.map((l, i) =>
				l.status === 'done' ? l : { ...l, status: i === first ? ('next' as const) : ('locked' as const) }
			);
			const next = first >= 0 ? us.lessons[first].id : unit?.test ? NEXT_TEST : null;
			opened = true;
			return { ...us, status: 'unlocked', lessons, next };
		});
		return { ...ss, status: opened && ss.status === 'locked' ? ('unlocked' as const) : ss.status, units };
	});
	return { ...state, sections };
}

/** courseEvent builds one course event of a workspace, stamped `now`. */
export function courseEvent(workspaceId: number, payload: CoursePayload, now: number = Date.now()): StudyEventBody {
	return {
		id: newUlid(now),
		workspaceId,
		device: 'web',
		ts: new Date(now).toISOString(),
		type: COURSE_EVENT,
		payload: coursePayload(payload)
	};
}

/**
 * recordCourseEvent records an event write-ahead in the outbox (one that cannot be sent now is sent later). Throws
 * when it was not kept: its workspace was deleted.
 */
export async function recordCourseEvent(
	session: { outbox: Pick<Session['outbox'], 'recordEvent'> },
	event: StudyEventBody
): Promise<StudyEventBody> {
	const kept = await session.outbox.recordEvent(event);
	if (kept === null) throw new Error('courses: the event was not saved, its workspace is gone');
	return kept;
}
