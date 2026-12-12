// Translation exercises (#307, docs/contracts/translation/): the prompt keys, the lenient read of a stored exercise,
// its grade and its drill event, and the translation drill's candidates. The server reviews and stores; the client
// records the event and derives the rest.

import type { StudyEventBody } from '#lib/api/types.ts';
import { drillPayload } from '#lib/events/eventPayloads.ts';
import { drillEventType } from '#lib/studycore/drills.ts';
import type { ReviewGrade } from '#lib/studycore/types.ts';
import { parseAnnotation } from '#lib/features/journal/review.ts';
import type { Annotation } from '#lib/features/journal/types.ts';

export const TRANSLATION_DRILL = 'translation';
/** The modes of a drill answer: an AI-reviewed exercise, or the drill's own self-graded question. */
export const TRANSLATION_MODES = ['exercise', 'recall'] as const;
export const ANSWER_RUNES = 500;
export const PROMPT_CANDIDATES = 10;

export type PromptSource = 'tatoeba' | 'course' | 'ai';

export interface PromptCredit {
	id: number;
	owner: string;
	translationId: number;
	translationOwner: string;
}

export interface PromptCourse {
	id: string;
	unit: string;
	title: string;
}

export interface PromptAI {
	provider: string;
	model: string;
	level: string;
}

export interface ExercisePrompt {
	source: PromptSource;
	text: string;
	language: string;
	original?: string;
	credit?: PromptCredit;
	course?: PromptCourse;
	ai?: PromptAI;
}

/** A candidate prompt (never with its original). */
export interface Prompt extends ExercisePrompt {
	key: string;
}

export interface Draft {
	id: string;
	key: string;
	text: string;
	language: string;
	level: string;
	provider: string;
	model: string;
	createdAt: string;
}

export interface Exercise {
	id: string;
	promptKey: string;
	prompt: ExercisePrompt;
	answer: string;
	annotations: Annotation[];
	summary: string;
	translations: string[];
	model: string;
	provider: string;
	createdAt: string;
}

const TATOEBA = /^tatoeba:[1-9][0-9]{0,11}$/;
const COURSE = /^course:[a-z0-9]+(?:-[a-z0-9]+)*:[a-z0-9]+(?:-[a-z0-9]+)*:[1-9][0-9]{0,3}$/;
const AI = /^ai:d[0-9a-f]{16}$/;

/** promptSource: the source a prompt key names, or '' when it is no key (contract `keys`). */
export function promptSource(key: unknown): PromptSource | '' {
	if (typeof key !== 'string') return '';
	if (TATOEBA.test(key)) return 'tatoeba';
	if (key.length <= 200 && COURSE.test(key)) return 'course';
	if (AI.test(key)) return 'ai';
	return '';
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function str(value: unknown): string {
	return typeof value === 'string' ? value : '';
}

function num(value: unknown): number | null {
	return typeof value === 'number' && Number.isFinite(value) ? value : null;
}

function credit(value: unknown): PromptCredit | undefined {
	if (!isRecord(value)) return undefined;
	const id = num(value.id);
	const tid = num(value.translationId);
	if (id === null || tid === null || typeof value.owner !== 'string' || typeof value.translationOwner !== 'string')
		return undefined;
	return { id, owner: value.owner, translationId: tid, translationOwner: value.translationOwner };
}

function course(value: unknown): PromptCourse | undefined {
	if (!isRecord(value) || typeof value.id !== 'string' || typeof value.unit !== 'string') return undefined;
	return { id: value.id, unit: value.unit, title: str(value.title) };
}

function aiMark(value: unknown): PromptAI | undefined {
	if (!isRecord(value) || typeof value.provider !== 'string' || typeof value.model !== 'string') return undefined;
	return { provider: value.provider, model: value.model, level: str(value.level) };
}

/** parsePrompt: a prompt as a client shows it; its source is the key's (contract `reads`). */
export function parsePrompt(value: unknown, source: PromptSource): ExercisePrompt {
	const v = isRecord(value) ? value : {};
	const out: ExercisePrompt = { source, text: str(v.text), language: str(v.language) };
	if (typeof v.original === 'string') out.original = v.original;
	const c = credit(v.credit);
	if (c) out.credit = c;
	const k = course(v.course);
	if (k) out.course = k;
	const a = aiMark(v.ai);
	if (a) out.ai = a;
	return out;
}

/** parseExercise: a stored exercise read leniently; null when it is none (contract `reads`). */
export function parseExercise(value: unknown): Exercise | null {
	if (!isRecord(value) || typeof value.id !== 'string' || typeof value.promptKey !== 'string') return null;
	const source = promptSource(value.promptKey);
	return {
		id: value.id,
		promptKey: value.promptKey,
		prompt: parsePrompt(value.prompt, source === '' ? 'ai' : source),
		answer: str(value.answer),
		annotations: Array.isArray(value.annotations)
			? value.annotations.map(parseAnnotation).filter((a): a is Annotation => a !== null)
			: [],
		summary: str(value.summary),
		translations: Array.isArray(value.translations)
			? value.translations.filter((t): t is string => typeof t === 'string')
			: [],
		model: str(value.model),
		provider: str(value.provider),
		createdAt: str(value.createdAt)
	};
}

/** parseCandidate: one prompt of `GET /api/translation/prompts`; null without a valid key. */
export function parseCandidate(value: unknown): Prompt | null {
	if (!isRecord(value)) return null;
	const source = promptSource(value.key);
	if (source === '') return null;
	const p = parsePrompt(value, source);
	delete p.original;
	return p.text === '' ? null : { key: value.key as string, ...p };
}

/** parseDraft: one AI prompt draft; null without a valid key or a text. */
export function parseDraft(value: unknown): Draft | null {
	if (!isRecord(value) || promptSource(value.key) !== 'ai' || typeof value.text !== 'string' || value.text === '')
		return null;
	return {
		id: str(value.id),
		key: value.key as string,
		text: value.text,
		language: str(value.language),
		level: str(value.level),
		provider: str(value.provider),
		model: str(value.model),
		createdAt: str(value.createdAt)
	};
}

/** mistakes: the annotations of the exercise that are mistakes. */
export function mistakes(ex: Exercise): number {
	return ex.annotations.filter((a) => a.kind === 'mistake').length;
}

/** exerciseGrade: Again with a mistake, else Good (contract `grade`). */
export function exerciseGrade(ex: Exercise): ReviewGrade {
	return mistakes(ex) > 0 ? 1 : 3;
}

/** exerciseEvent: the drill answer of an exercise; its id is the exercise's (contract `event`). */
export function exerciseEvent(workspaceId: number, ex: Exercise, now: number = Date.now()): StudyEventBody {
	return {
		id: ex.id,
		workspaceId,
		device: 'web',
		ts: new Date(now).toISOString(),
		type: drillEventType(TRANSLATION_DRILL),
		payload: drillPayload(ex.promptKey, 'exercise', exerciseGrade(ex), { exercise: ex.id })
	};
}

const byAge = (a: Exercise, b: Exercise): number => {
	const ta = Date.parse(a.createdAt);
	const tb = Date.parse(b.createdAt);
	if (ta !== tb) return (Number.isNaN(ta) ? 0 : ta) - (Number.isNaN(tb) ? 0 : tb);
	return a.id < b.id ? -1 : a.id > b.id ? 1 : 0;
};

/** translationCandidates: the prompt keys of the exercises with a mistake, oldest first, once each (contract `candidates`). */
export function translationCandidates(exercises: readonly Exercise[]): string[] {
	const out: string[] = [];
	for (const ex of [...exercises].sort(byAge)) {
		if (promptSource(ex.promptKey) === '' || mistakes(ex) === 0 || out.includes(ex.promptKey)) continue;
		out.push(ex.promptKey);
	}
	return out;
}

/** latestByKey: the newest exercise of every prompt key (the drill shows its translations). */
export function latestByKey(exercises: readonly Exercise[]): Map<string, Exercise> {
	const out = new Map<string, Exercise>();
	for (const ex of [...exercises].sort(byAge)) out.set(ex.promptKey, ex);
	return out;
}
