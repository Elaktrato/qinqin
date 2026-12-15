// The class assignment rules the web shares with the server (#187, docs/contracts/classes/rules.json): the
// target's shape per kind, the due date, where a student opens each kind, and the order of Assigned to me.
import type { Assignment, AssignmentKind } from '#lib/api/classes.ts';

export const KINDS: readonly AssignmentKind[] = ['deck', 'text', 'grammarLesson', 'courseUnit'];
export const LIMITS = { maxPerGroup: 200, maxNote: 500 } as const;

const NUMERIC = /^[1-9][0-9]{0,17}$/;
const PACK = /^[A-Za-z0-9._-]{1,128}$/;
const ID = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const DATE = /^(\d{4})-(\d{2})-(\d{2})$/;

const separator = (kind: AssignmentKind) => (kind === 'courseUnit' ? '/' : ':');

/** validTarget: the target's shape for its kind (not whether it exists). */
export function validTarget(kind: string, target: string): boolean {
	switch (kind) {
		case 'deck':
		case 'text':
			return NUMERIC.test(target);
		case 'grammarLesson':
		case 'courseUnit': {
			const parts = target.split(separator(kind));
			return parts.length === 2 && PACK.test(parts[0]) && parts[1].length <= 128 && ID.test(parts[1]);
		}
		default:
			return false;
	}
}

/** validDueDate: a real calendar day YYYY-MM-DD. */
export function validDueDate(value: string): boolean {
	const m = DATE.exec(value);
	if (!m) return false;
	const [y, mo, d] = [Number(m[1]), Number(m[2]), Number(m[3])];
	const day = new Date(y, mo - 1, d, 12);
	return day.getFullYear() === y && day.getMonth() === mo - 1 && day.getDate() === d;
}

/** assignmentHref: where a student opens the assignment. */
export function assignmentHref(kind: AssignmentKind, target: string): string {
	switch (kind) {
		case 'deck':
			return `/flashcards/shared/${target}`;
		case 'text':
			return '/reader';
		case 'grammarLesson': {
			const [pack, lesson] = target.split(':');
			return `/grammar/${pack}/${lesson}`;
		}
		case 'courseUnit':
			return `/courses/${encodeURIComponent(target.split('/')[0])}`;
	}
}

/** sortMine: not done first, then by due date (none last), then by id. */
export function sortMine<T extends Pick<Assignment, 'id' | 'dueDate' | 'done'>>(list: readonly T[]): T[] {
	return [...list].sort((a, b) => {
		if ((a.done === null) !== (b.done === null)) return a.done === null ? -1 : 1;
		if ((a.dueDate === null) !== (b.dueDate === null)) return a.dueDate === null ? 1 : -1;
		if (a.dueDate !== null && b.dueDate !== null && a.dueDate !== b.dueDate) return a.dueDate < b.dueDate ? -1 : 1;
		return a.id - b.id;
	});
}

/** displayTitle: a course unit's title in the interface language, else English, else the title. */
export function displayTitle(a: Pick<Assignment, 'title' | 'titles'>, language: string): string {
	return a.titles?.[language] ?? a.titles?.en ?? a.title;
}

/** today: the device's calendar day as YYYY-MM-DD. */
export function today(now: Date = new Date()): string {
	const p = (n: number) => String(n).padStart(2, '0');
	return `${now.getFullYear()}-${p(now.getMonth() + 1)}-${p(now.getDate())}`;
}

/** dueState: overdue (before today, not done), today, or null. */
export function dueState(a: Pick<Assignment, 'dueDate' | 'done'>, day: string): 'overdue' | 'today' | null {
	if (a.dueDate === null || a.done !== null) return null;
	if (a.dueDate < day) return 'overdue';
	return a.dueDate === day ? 'today' : null;
}

/** splitDone: Assigned to me in two sections (#364 part 2): still to do and done, each in sortMine's order. */
export function splitDone<T extends Pick<Assignment, 'id' | 'dueDate' | 'done'>>(
	list: readonly T[]
): { todo: T[]; done: T[] } {
	const sorted = sortMine(list);
	return { todo: sorted.filter((a) => a.done === null), done: sorted.filter((a) => a.done !== null) };
}
