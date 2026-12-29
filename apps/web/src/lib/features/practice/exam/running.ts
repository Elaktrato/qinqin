// The exam being taken (#659): kept on the device while it runs, so leaving the page or closing the app does not lose
// it ("the exam waits for you, the clock keeps going"). One per workspace; cleared when handed in or dropped. An exam
// whose time is up is handed in the next time the practice exams open (ExamArea); one never opened again is dropped
// RUNNING_TTL_MS after its time ended.

import {
	isAnswer,
	parseItem,
	isSection,
	scoringOf,
	type ExamAnswer,
	type ExamItem,
	type Scoring,
	type Section
} from './pack';
import type { StudyEventBody } from '#lib/api/types.ts';
import type { ExamMode } from './exam';

export interface RunningExam {
	pack: string;
	version: string;
	level: string;
	scoring: Scoring;
	mode: ExamMode;
	part?: Section;
	minutes: number;
	/** When it started, ms. */
	startedAt: number;
	items: ExamItem[];
	answers: Record<string, ExamAnswer>;
	flagged: string[];
	/** Show the instructions in the interface language where the pack has them. */
	translated: boolean;
	/** The paper's instruction per question type, per language. */
	instructions: Record<string, Record<string, string>>;
	/**
	 * The exam's event once a hand-in began: kept before it is sent, so a hand-in cut off (the app closed, the page
	 * reloaded) is sent again with the same id, which the outbox and the server keep once.
	 */
	handIn?: StudyEventBody;
}

/** A running exam is dropped this long after its time ended, unless handed in before. */
export const RUNNING_TTL_MS = 30 * 24 * 60 * 60 * 1000;

const PREFIX = 'qinqin.exam.running.';
const key = (workspaceId: number) => `${PREFIX}${workspaceId}`;

/** The storage the running exam lives in: localStorage, or nothing where it cannot be used. */
export function examStorage(): Pick<Storage, 'getItem' | 'setItem' | 'removeItem'> | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}

function isRecord(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function instructionsOf(v: unknown): Record<string, Record<string, string>> {
	const out: Record<string, Record<string, string>> = {};
	if (!isRecord(v)) return out;
	for (const [type, m] of Object.entries(v)) {
		if (!isRecord(m)) continue;
		out[type] = Object.fromEntries(
			Object.entries(m).filter((e): e is [string, string] => typeof e[1] === 'string')
		);
	}
	return out;
}

/** parseRunning reads a kept exam; null when it is unreadable or its time ended more than RUNNING_TTL_MS before `now`. */
export function parseRunning(raw: string | null, now: number): RunningExam | null {
	if (raw === null) return null;
	let v: unknown;
	try {
		v = JSON.parse(raw);
	} catch {
		return null;
	}
	if (!isRecord(v) || typeof v.pack !== 'string' || !Array.isArray(v.items)) return null;
	const startedAt = typeof v.startedAt === 'number' ? v.startedAt : NaN;
	const items = v.items.map(parseItem).filter((it): it is ExamItem => it !== null);
	const minutes = typeof v.minutes === 'number' && v.minutes > 0 ? v.minutes : 0;
	if (!Number.isFinite(startedAt) || items.length === 0 || minutes === 0) return null;
	if (now - (startedAt + minutes * 60_000) > RUNNING_TTL_MS) return null;
	const byId = new Map(items.flatMap((it) => it.questions.map((q) => [q.id, q] as const)));
	const answers: Record<string, ExamAnswer> = {};
	if (isRecord(v.answers)) {
		for (const [id, a] of Object.entries(v.answers)) {
			const q = byId.get(id);
			if (q !== undefined && isAnswer(q, a)) answers[id] = a;
		}
	}
	const mode: ExamMode = v.mode === 'short' || v.mode === 'part' ? v.mode : 'full';
	const out: RunningExam = {
		pack: v.pack,
		version: typeof v.version === 'string' ? v.version : '',
		level: typeof v.level === 'string' ? v.level : '',
		scoring: scoringOf(v.scoring),
		mode,
		minutes,
		startedAt,
		items,
		answers,
		flagged: Array.isArray(v.flagged) ? v.flagged.filter((f): f is string => typeof f === 'string') : [],
		translated: v.translated === true,
		instructions: instructionsOf(v.instructions)
	};
	if (mode === 'part' && isSection(v.part)) out.part = v.part;
	const h = v.handIn;
	if (
		isRecord(h) &&
		typeof h.id === 'string' &&
		typeof h.workspaceId === 'number' &&
		typeof h.ts === 'string' &&
		typeof h.type === 'string' &&
		typeof h.device === 'string' &&
		isRecord(h.payload)
	)
		out.handIn = h as unknown as StudyEventBody;
	return out;
}

export function loadRunning(
	storage: Pick<Storage, 'getItem'> | null,
	workspaceId: number,
	now: number = Date.now()
): RunningExam | null {
	return parseRunning(storage?.getItem(key(workspaceId)) ?? null, now);
}

/** saveRunning keeps the exam; false when it could not (no, full or blocked storage: it runs, but not past a reload). */
export function saveRunning(storage: Pick<Storage, 'setItem'> | null, workspaceId: number, exam: RunningExam): boolean {
	if (storage === null) return false;
	try {
		storage.setItem(key(workspaceId), JSON.stringify(exam));
		return true;
	} catch {
		return false;
	}
}

/**
 * forgetRunningExams removes every running exam on the device, with its answers and an unsent hand-in (the sign-out:
 * queued personal writes go with it, owner ruling 1, #455).
 */
export function forgetRunningExams(storage: Pick<Storage, 'key' | 'length' | 'removeItem'> | null): void {
	if (storage === null) return;
	try {
		const keys: string[] = [];
		for (let i = 0; i < storage.length; i++) {
			const k = storage.key(i);
			if (k?.startsWith(PREFIX)) keys.push(k);
		}
		for (const k of keys) storage.removeItem(k);
	} catch {
		// Nothing to remove.
	}
}

export function clearRunning(storage: Pick<Storage, 'removeItem'> | null, workspaceId: number): void {
	try {
		storage?.removeItem(key(workspaceId));
	} catch {
		// Nothing to keep.
	}
}

/** The seconds left of a running exam at `now`, never below 0. */
export function secondsLeft(exam: Pick<RunningExam, 'minutes' | 'startedAt'>, now: number): number {
	return Math.max(0, exam.minutes * 60 - Math.floor((now - exam.startedAt) / 1000));
}

/** h:mm:ss */
export function clockText(seconds: number): string {
	const s = Math.max(0, Math.floor(seconds));
	return `${Math.floor(s / 3600)}:${String(Math.floor((s % 3600) / 60)).padStart(2, '0')}:${String(s % 60).padStart(2, '0')}`;
}

/**
 * The screens of an exam: one per single question, one per text with all its questions (#659: a text is never shown
 * twice). Each screen lists the indexes of its questions in the exam.
 */
export function screensOf(items: readonly ExamItem[]): { item: ExamItem; first: number; count: number }[] {
	let n = 0;
	return items.map((item) => {
		const screen = { item, first: n, count: item.questions.length };
		n += item.questions.length;
		return screen;
	});
}
