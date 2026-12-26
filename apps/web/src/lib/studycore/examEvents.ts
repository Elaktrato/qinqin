// The practice exams' events (#659, docs/contracts/exam-packs/README.md, "Exams"): `exam` (a handed-in exam with its
// questions and answers) and `exam.note` (the AI tutor's note on one). The study core only collects them per
// workspace; the Practice area reads them (lib/features/practice/exam).

import type { StudyEvent } from '#lib/events/index.ts';

export const EXAM_EVENT = 'exam';
export const EXAM_NOTE_EVENT = 'exam.note';

/** examEventsOf: the workspace's `exam` and `exam.note` events of an event log, in log order. */
export function examEventsOf(workspaceId: number, events: readonly StudyEvent[]): StudyEvent[] {
	return events.filter(
		(event) => event?.workspaceId === workspaceId && (event.type === EXAM_EVENT || event.type === EXAM_NOTE_EVENT)
	);
}
