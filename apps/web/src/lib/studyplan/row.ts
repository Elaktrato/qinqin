// The exam target (#226): the workspace keyed row `study-plan`, its parse and its edit plan. Pure. Rule and fixture:
// docs/contracts/studyplan/ (row.json). The level is stored by the list's pack id and the level's `ord` (as the mastery
// map's grading, #163), so the row means the same on every server and after a restore.

import { isDay } from '#lib/time/studyDay.ts';

export const STUDY_PLAN_KEY = 'study-plan';
const VERSION = 1;
const PACK_ID = /^[A-Za-z0-9._-]{1,128}$/;

export interface StudyPlanRow {
	scheme: string;
	level: number;
	date: string;
	setOn: string;
	/** The stored object as read: its unknown members are written back unchanged. */
	raw: Record<string, unknown>;
}

export type ParsedStudyPlan = StudyPlanRow | 'newer' | null;

/** The target a learner sets: a level of a list and a date. */
export interface TargetEdit {
	scheme: string;
	level: number;
	date: string;
}

export type TargetWrite =
	| { put: Record<string, unknown> }
	| { delete: true }
	| { error: 'date-before-today' | 'invalid' | 'newer' | 'unreadable' };

function isRecord(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function isLevel(v: unknown): v is number {
	return typeof v === 'number' && Number.isInteger(v) && v >= 0;
}

/** parseStudyPlanRow: the target, 'newer' (a newer client's row: never read or overwritten) or null (unreadable). */
export function parseStudyPlanRow(data: unknown): ParsedStudyPlan {
	if (!isRecord(data) || typeof data.version !== 'number' || !Number.isInteger(data.version)) return null;
	if (data.version > VERSION) return 'newer';
	if (data.version < VERSION) return null;
	const { scheme, level, date, setOn } = data;
	if (typeof scheme !== 'string' || !PACK_ID.test(scheme) || !isLevel(level) || !isDay(date) || !isDay(setOn))
		return null;
	return { scheme, level, date, setOn, raw: data };
}

/**
 * planTargetEdit: what to write for an edit on the learner's `today`. `row` is the stored data (null: no row); `edit`
 * null removes the target. null = nothing to write.
 */
export function planTargetEdit(row: unknown, edit: TargetEdit | null, today: string): TargetWrite | null {
	const parsed = row === null || row === undefined ? null : parseStudyPlanRow(row);
	if (parsed === 'newer') return { error: 'newer' };
	if (parsed === null && row !== null && row !== undefined) return { error: 'unreadable' };
	if (edit === null) return parsed === null ? null : { delete: true };
	if (typeof edit.scheme !== 'string' || !PACK_ID.test(edit.scheme) || !isLevel(edit.level) || !isDay(edit.date))
		return { error: 'invalid' };
	if (edit.date < today) return { error: 'date-before-today' };
	if (parsed !== null && parsed.scheme === edit.scheme && parsed.level === edit.level && parsed.date === edit.date)
		return null;
	const sameTarget = parsed !== null && parsed.scheme === edit.scheme && parsed.level === edit.level;
	return {
		put: {
			...(parsed?.raw ?? {}),
			version: VERSION,
			scheme: edit.scheme,
			level: edit.level,
			date: edit.date,
			setOn: sameTarget ? parsed.setOn : today
		}
	};
}
