// Drawing a practice exam and its record (#659, docs/contracts/exam-packs/README.md, "Exams"). An exam draws, per
// question type of the pack's paper, as many items as the full or short exam asks (a part exam: the full count of its
// section's types), items the learner has not had first; a text item brings all its questions. A handed-in exam is an
// `exam` event that keeps a copy of every drawn item, so a report reads the same after the pack changes.

import type { StudyEventBody } from '#lib/api/types.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import { newUlid } from '#lib/events/ulid.ts';
import { EXAM_EVENT, EXAM_NOTE_EVENT } from '#lib/studycore/examEvents.ts';
import {
	isAnswer,
	isSection,
	isTyped,
	parseItem,
	type ExamAnswer,
	type ExamItem,
	type ExamPack,
	type Scoring,
	type Section
} from './pack';
import { plainText } from './stem';

export type ExamMode = 'full' | 'short' | 'part';

/** Which exam: full, short, or one section's part. */
export interface ExamPlan {
	mode: ExamMode;
	part?: Section;
}

/** A handed-in exam as its event keeps it. */
export interface ExamRecord {
	/** The event's id: the report's address. */
	id: string;
	ts: string;
	pack: string;
	version: string;
	level: string;
	/** How the report scores it: the pack's paper's scoring when it was taken. */
	scoring: Scoring;
	mode: ExamMode;
	part?: Section;
	/** The time the exam allowed, and the seconds taken. */
	minutes: number;
	seconds: number;
	items: ExamItem[];
	/** The chosen choice (or the typed answer) per question id; an unanswered question is absent. */
	answers: Record<string, ExamAnswer>;
}

/** The AI tutor's note on one exam (an `exam.note` event). */
export interface ExamNote {
	exam: string;
	ts: string;
	text: string;
	words: { form: string; reading?: string }[];
	grammar: string[];
	provider: string;
	model: string;
}

/** How many items of each type of the paper an exam of the plan draws. */
export function planCounts(pack: Pick<ExamPack, 'types'>, plan: ExamPlan): { type: string; count: number }[] {
	return pack.types
		.filter((t) => plan.mode !== 'part' || t.section === plan.part)
		.map((t) => ({ type: t.type, count: plan.mode === 'short' ? t.short : t.items }))
		.filter((t) => t.count > 0);
}

function averageQuestions(pack: ExamPack, type: string): number {
	const items = pack.items.filter((it) => it.type === type);
	return items.length === 0 ? 1 : items.reduce((n, it) => n + it.questions.length, 0) / items.length;
}

/** About how many questions an exam of the plan holds (texts count their average number of questions). */
export function planQuestions(pack: ExamPack, plan: ExamPlan): number {
	return Math.round(planCounts(pack, plan).reduce((n, c) => n + c.count * averageQuestions(pack, c.type), 0));
}

/** About how many questions of a section an exam of the plan holds. */
export function planSectionQuestions(pack: ExamPack, plan: ExamPlan, section: Section): number {
	const types = new Set(pack.types.filter((t) => t.section === section).map((t) => t.type));
	return Math.round(
		planCounts(pack, plan)
			.filter((c) => types.has(c.type))
			.reduce((n, c) => n + c.count * averageQuestions(pack, c.type), 0)
	);
}

/**
 * The minutes an exam of the plan allows: the paper's full or short time; a part gets its share of the full time by
 * questions, at least 5 minutes.
 */
export function planMinutes(pack: ExamPack, plan: ExamPlan): number {
	if (plan.mode === 'full') return pack.minutes;
	if (plan.mode === 'short') return pack.shortMinutes;
	const all = planQuestions(pack, { mode: 'full' });
	return all === 0 ? pack.minutes : Math.max(5, Math.round((pack.minutes * planQuestions(pack, plan)) / all));
}

/**
 * drawExam draws the items of an exam of the plan, type by type in paper order: per type, items never drawn before
 * (`seen`: item id to the last time it was drawn, ms) in random order, then the ones drawn longest ago. `random`
 * returns [0, 1).
 */
export function drawExam(
	pack: ExamPack,
	plan: ExamPlan,
	seen: ReadonlyMap<string, number>,
	random: () => number = Math.random
): ExamItem[] {
	const out: ExamItem[] = [];
	for (const { type, count } of planCounts(pack, plan)) {
		const pool = pack.items.filter((it) => it.type === type);
		const keyed = pool.map((it) => ({ it, last: seen.get(it.id) ?? -1, r: random() }));
		keyed.sort((a, b) => a.last - b.last || a.r - b.r);
		out.push(...keyed.slice(0, count).map((k) => k.it));
	}
	return out;
}

/** seenItems: the last time (ms) each item of the pack was drawn in the learner's exams. */
export function seenItems(records: readonly ExamRecord[], pack: string): Map<string, number> {
	const seen = new Map<string, number>();
	for (const r of records) {
		if (r.pack !== pack) continue;
		const at = Date.parse(r.ts);
		for (const it of r.items) if ((seen.get(it.id) ?? -Infinity) < at) seen.set(it.id, at);
	}
	return seen;
}

/** The questions of an exam's items, in order. */
export function questionsOf(items: readonly ExamItem[]) {
	return items.flatMap((item) => item.questions.map((q) => ({ item, q })));
}

/**
 * An `exam` event's payload stays at or under this many bytes of JSON, below a backup's 64 KiB limit for one event
 * (docs/contracts/exam-packs/README.md, Exams).
 */
export const MAX_EXAM_PAYLOAD = 60 * 1024;

/** cutItems: the items with their texts left out and their stems, choices and bank options cut by `cut`. */
function cutItems(items: readonly ExamItem[], cut: (t: string) => string): ExamItem[] {
	return items.map((it) => ({
		...it,
		texts: [],
		...(it.bank !== undefined ? { bank: it.bank.map(cut) } : {}),
		questions: it.questions.map((q) => ({ ...q, stem: cut(q.stem), choices: q.choices.map(cut) }))
	}));
}

function withExplanations(items: readonly ExamItem[], keep: (lang: string) => boolean): ExamItem[] {
	return items.map((it) => ({
		...it,
		questions: it.questions.map((q) => ({
			...q,
			explanation: Object.fromEntries(Object.entries(q.explanation).filter(([lang]) => keep(lang)))
		}))
	}));
}

const jsonBytes = (v: unknown) => new TextEncoder().encode(JSON.stringify(v)).length;

/**
 * examPayload is an `exam` event's payload, members in this order (docs/contracts/exam-packs/README.md, Exams), at or
 * under MAX_EXAM_PAYLOAD. The copied questions keep their explanation in `languages` (English and the interface
 * language); while the payload is over the cap, it keeps English only, then no explanations, then no texts, then
 * stems, choices and bank options cut to 100 characters, and last none of them (the ids and answers still score the
 * exam; a bank keeps its number of options).
 */
export function examPayload(
	r: Omit<ExamRecord, 'id' | 'ts'>,
	languages: readonly string[] = ['en']
): Record<string, unknown> {
	// A cut text drops the pinyin of its words, so no {word|reading} group is cut in half.
	const cutText = (t: string) => {
		const p = plainText(t);
		return p.length > 100 ? `${p.slice(0, 99)}…` : p;
	};
	const stages: ((items: ExamItem[]) => ExamItem[])[] = [
		(items) => withExplanations(items, (l) => languages.includes(l)),
		(items) => withExplanations(items, (l) => l === 'en'),
		(items) => withExplanations(items, () => false),
		(items) => withExplanations(items, () => false).map((it) => ({ ...it, texts: [] })),
		(items) =>
			cutItems(
				withExplanations(items, () => false),
				cutText
			),
		(items) =>
			cutItems(
				withExplanations(items, () => false),
				() => ''
			)
	];
	let payload: Record<string, unknown> = {};
	for (const stage of stages) {
		payload = payloadOf({ ...r, items: stage(r.items) });
		if (jsonBytes(payload) <= MAX_EXAM_PAYLOAD) break;
	}
	return payload;
}

/** A copied question as the event keeps it: a bank item's without its choices (the bank), a typed one's with accept. */
function questionPayload(q: ExamItem['questions'][number], inBank: boolean): Record<string, unknown> {
	const { choices, answer, accept, ...rest } = q;
	if (isTyped(q)) return { ...rest, accept };
	return inBank ? { ...rest, answer } : { ...rest, choices, answer };
}

function payloadOf(r: Omit<ExamRecord, 'id' | 'ts'>): Record<string, unknown> {
	const answers: Record<string, ExamAnswer> = {};
	for (const { q } of questionsOf(r.items)) if (Object.hasOwn(r.answers, q.id)) answers[q.id] = r.answers[q.id];
	return {
		pack: r.pack,
		version: r.version,
		level: r.level,
		...(r.scoring === 'hsk' ? { scoring: r.scoring } : {}),
		mode: r.mode,
		...(r.mode === 'part' && r.part !== undefined ? { part: r.part } : {}),
		minutes: r.minutes,
		seconds: r.seconds,
		items: r.items.map((it) => ({
			id: it.id,
			section: it.section,
			type: it.type,
			...(it.texts.length > 0 ? { texts: it.texts } : {}),
			...(it.bank !== undefined ? { bank: it.bank } : {}),
			questions: it.questions.map((q) => questionPayload(q, it.bank !== undefined))
		})),
		answers
	};
}

/** examEvent is the event of a handed-in exam, written through the outbox. */
export function examEvent(
	workspaceId: number,
	r: Omit<ExamRecord, 'id' | 'ts'>,
	now: number = Date.now(),
	languages: readonly string[] = ['en']
): StudyEventBody {
	return {
		id: newUlid(now),
		workspaceId,
		device: 'web',
		ts: new Date(now).toISOString(),
		type: EXAM_EVENT,
		payload: examPayload(r, languages)
	};
}

/** examNoteEvent is the event of the AI tutor's note on the exam `exam`. */
export function examNoteEvent(
	workspaceId: number,
	note: Omit<ExamNote, 'ts'>,
	now: number = Date.now()
): StudyEventBody {
	return {
		id: newUlid(now),
		workspaceId,
		device: 'web',
		ts: new Date(now).toISOString(),
		type: EXAM_NOTE_EVENT,
		payload: {
			exam: note.exam,
			text: note.text,
			words: note.words,
			grammar: note.grammar,
			provider: note.provider,
			model: note.model
		}
	};
}

function isRecord(v: unknown): v is Record<string, unknown> {
	return typeof v === 'object' && v !== null && !Array.isArray(v);
}
const str = (v: unknown): string => (typeof v === 'string' ? v : '');
const count = (v: unknown): number => (typeof v === 'number' && Number.isFinite(v) && v >= 0 ? Math.round(v) : 0);

/** parseExamEvent reads an `exam` event; null when it is not one or holds no readable item. */
export function parseExamEvent(event: Pick<StudyEvent, 'id' | 'ts' | 'type' | 'payload'>): ExamRecord | null {
	const p = event.payload;
	if (event.type !== EXAM_EVENT || !isRecord(p) || str(p.pack) === '' || !Array.isArray(p.items)) return null;
	const items = p.items.map(parseItem).filter((it): it is ExamItem => it !== null);
	if (items.length === 0) return null;
	const mode: ExamMode = p.mode === 'short' || p.mode === 'part' ? p.mode : 'full';
	const byId = new Map(questionsOf(items).map(({ q }) => [q.id, q]));
	const answers: Record<string, ExamAnswer> = {};
	if (isRecord(p.answers)) {
		for (const [id, a] of Object.entries(p.answers)) {
			const q = byId.get(id);
			if (q !== undefined && isAnswer(q, a)) answers[id] = a;
		}
	}
	const record: ExamRecord = {
		id: event.id,
		ts: event.ts,
		pack: str(p.pack),
		version: str(p.version),
		level: str(p.level),
		scoring: p.scoring === 'hsk' ? 'hsk' : 'jlpt',
		mode,
		minutes: count(p.minutes),
		seconds: count(p.seconds),
		items,
		answers
	};
	if (mode === 'part' && isSection(p.part)) record.part = p.part;
	return record;
}

/** parseExamNote reads an `exam.note` event; null when it is not one or has no text. */
export function parseExamNote(event: Pick<StudyEvent, 'ts' | 'type' | 'payload'>): ExamNote | null {
	const p = event.payload;
	if (event.type !== EXAM_NOTE_EVENT || !isRecord(p) || str(p.exam) === '' || str(p.text) === '') return null;
	const words = Array.isArray(p.words)
		? p.words
				.filter(isRecord)
				.flatMap((w) =>
					str(w.form) === ''
						? []
						: [
								str(w.reading) === ''
									? { form: str(w.form) }
									: { form: str(w.form), reading: str(w.reading) }
							]
				)
		: [];
	const grammar = Array.isArray(p.grammar)
		? p.grammar.filter((g): g is string => typeof g === 'string' && g !== '')
		: [];
	return {
		exam: str(p.exam),
		ts: event.ts,
		text: str(p.text),
		words,
		grammar,
		provider: str(p.provider),
		model: str(p.model)
	};
}

/** The learner's exams, newest first, and the latest note of each. */
export interface ExamHistory {
	exams: ExamRecord[];
	notes: Map<string, ExamNote>;
}

/** examHistory reads a workspace's exam events (studycore examEvents) in any order. */
export function examHistory(events: readonly StudyEvent[]): ExamHistory {
	const exams: ExamRecord[] = [];
	const notes = new Map<string, ExamNote>();
	const order = (a: { ts: string; id: string }, b: { ts: string; id: string }) =>
		a.ts < b.ts ? -1 : a.ts > b.ts ? 1 : a.id < b.id ? -1 : a.id > b.id ? 1 : 0;
	for (const event of [...events].sort(order)) {
		const exam = parseExamEvent(event);
		if (exam !== null) {
			if (!exams.some((e) => e.id === exam.id)) exams.push(exam);
			continue;
		}
		const note = parseExamNote(event);
		if (note !== null) notes.set(note.exam, note);
	}
	return { exams: exams.reverse(), notes };
}
