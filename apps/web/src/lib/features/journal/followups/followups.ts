// Follow-up questions about corrections (#298, docs/contracts/journal/followups.json):
// the document as a client reads it (leniently), the limits, when Ask may be
// pressed, which answers are about an older version, and the mistake counts
// with the "not a mistake" marks. Pure.

import { t } from '#lib/i18n/index.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import { annotationKind } from '../review';
import type { AiGate } from '../editorLogic';
import { plainText } from '../editorLogic';
import { textHash } from '../textHash';
import type { Annotation } from '../types';
import type { FollowupMessage, Followups, FollowupSource, Thread } from './types';

/** The server's limits (followups.json `limits`). */
export const FOLLOWUP_LIMITS = {
	questionRunes: 500,
	answerRunes: 1500,
	questionsPerThread: 5,
	questionsPerDocument: 30
} as const;

/** The thread about the whole review (entries only). */
export const WHOLE_REVIEW = '';

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function str(value: unknown): string {
	return typeof value === 'string' ? value : '';
}

function parseMessage(value: unknown): FollowupMessage | null {
	if (!isRecord(value) || (value.role !== 'learner' && value.role !== 'tutor') || typeof value.text !== 'string')
		return null;
	const m: FollowupMessage = {
		seq: typeof value.seq === 'number' ? value.seq : 0,
		role: value.role,
		text: value.text,
		textHash: str(value.textHash),
		turnId: str(value.turnId),
		createdAt: str(value.createdAt)
	};
	if (typeof value.originalOk === 'boolean') m.originalOk = value.originalOk;
	if (typeof value.model === 'string' && value.model !== '') m.model = value.model;
	if (typeof value.provider === 'string' && value.provider !== '') m.provider = value.provider;
	return m;
}

function parseThread(value: unknown): Thread | null {
	if (!isRecord(value) || typeof value.annotationId !== 'string') return null;
	const messages: FollowupMessage[] = [];
	for (const raw of Array.isArray(value.messages) ? value.messages : []) {
		const m = parseMessage(raw);
		if (m) messages.push(m);
	}
	return { annotationId: value.annotationId, messages };
}

/** parseFollowups decodes a follow-ups document of the server; null when it is not one (followups.json `reads`). */
export function parseFollowups(value: unknown): Followups | null {
	if (!isRecord(value)) return null;
	const threads: Thread[] = [];
	for (const raw of Array.isArray(value.threads) ? value.threads : []) {
		const th = parseThread(raw);
		if (th) threads.push(th);
	}
	const marks = Array.isArray(value.notMistakes)
		? value.notMistakes.filter((v): v is string => typeof v === 'string')
		: [];
	const source: FollowupSource =
		value.source === 'conversation' || value.source === 'exercise' ? value.source : 'entry';
	return {
		source,
		sourceId: str(value.sourceId),
		reviewAt: str(value.reviewAt),
		threads,
		notMistakes: marks,
		updatedAt: str(value.updatedAt)
	};
}

/** An empty document of a source (nothing asked, nothing marked). */
export function emptyFollowups(source: FollowupSource, sourceId: string): Followups {
	return { source, sourceId, reviewAt: '', threads: [], notMistakes: [], updatedAt: '' };
}

/** threadFor: the thread about an annotation ('' the whole review); an empty one when nothing was asked. */
export function threadFor(doc: Followups, annotationId: string): Thread {
	return doc.threads.find((th) => th.annotationId === annotationId) ?? { annotationId, messages: [] };
}

/** questionsIn: the learner's questions in a thread. */
export function questionsIn(thread: Thread): number {
	return thread.messages.filter((m) => m.role === 'learner').length;
}

/** questionCount: every question of the document. */
export function questionCount(doc: Followups): number {
	return doc.threads.reduce((n, th) => n + questionsIn(th), 0);
}

/** askableText: a question as the server takes it (no control characters but line breaks and tabs), trimmed. */
export function askableText(text: string): string {
	return plainText(text).trim();
}

/**
 * askGate: whether Ask may be pressed, and why not. `available` is null while
 * the capabilities load.
 */
export function askGate(input: {
	available: boolean | null;
	banner: string | null;
	text: string;
	threadQuestions: number;
	documentQuestions: number;
	busy: boolean;
}): AiGate {
	if (input.available === null) return { enabled: false, hint: null, settingsLink: false };
	if (!input.available) return { enabled: false, hint: input.banner ?? t('journal.gate.noKey'), settingsLink: true };
	if (input.threadQuestions >= FOLLOWUP_LIMITS.questionsPerThread) {
		return {
			enabled: false,
			hint: t('journal.followup.threadFull', { max: FOLLOWUP_LIMITS.questionsPerThread }),
			settingsLink: false
		};
	}
	if (input.documentQuestions >= FOLLOWUP_LIMITS.questionsPerDocument) {
		return {
			enabled: false,
			hint: t('journal.followup.documentFull', { max: FOLLOWUP_LIMITS.questionsPerDocument }),
			settingsLink: false
		};
	}
	const text = askableText(input.text);
	if ([...text].length > FOLLOWUP_LIMITS.questionRunes) {
		return {
			enabled: false,
			hint: t('journal.followup.tooLong', { max: formatNumber(FOLLOWUP_LIMITS.questionRunes) }),
			settingsLink: false
		};
	}
	if (input.busy || text === '') return { enabled: false, hint: null, settingsLink: false };
	return { enabled: true, hint: null, settingsLink: false };
}

/** isOlder: the message was about another version of the text (followups.json `older`). */
export function isOlder(message: Pick<FollowupMessage, 'textHash'>, currentText: string): boolean {
	return message.textHash !== '' && message.textHash !== textHash(currentText);
}

/** threadIsOlder: some answer of the thread was about another version of the text. */
export function threadIsOlder(thread: Thread, currentText: string): boolean {
	const hash = textHash(currentText);
	return thread.messages.some((m) => m.textHash !== '' && m.textHash !== hash);
}

/** lastAnswer: the latest answer of a thread, or null. */
export function lastAnswer(thread: Thread): FollowupMessage | null {
	for (let i = thread.messages.length - 1; i >= 0; i--)
		if (thread.messages[i].role === 'tutor') return thread.messages[i];
	return null;
}

/**
 * notMistakeIds: the marks that name a mistake of the list; a mark on a
 * suggestion or an unknown id counts nowhere.
 */
export function notMistakeIds(annotations: readonly Annotation[], marks: readonly string[]): Set<string> {
	const marked = new Set(marks);
	return new Set(annotations.filter((a) => marked.has(a.id) && annotationKind(a) === 'mistake').map((a) => a.id));
}

/** followupCounts: mistakes (without the marked ones), suggestions and marked mistakes (followups.json `counts`). */
export function followupCounts(
	annotations: readonly Annotation[],
	marks: readonly string[]
): { mistakes: number; suggestions: number; notMistakes: number } {
	const off = notMistakeIds(annotations, marks);
	let mistakes = 0;
	let suggestions = 0;
	for (const a of annotations) {
		if (annotationKind(a) === 'suggestion') suggestions += 1;
		else if (!off.has(a.id)) mistakes += 1;
	}
	return { mistakes, suggestions, notMistakes: off.size };
}

/** followupErrorText: a failed question in the thread's words, else null (the caller falls back to the journal's AI text). */
export function followupErrorText(code: string | undefined): string | null {
	switch (code) {
		case 'too_long':
			return t('journal.followup.tooLong', { max: formatNumber(FOLLOWUP_LIMITS.questionRunes) });
		case 'empty':
			return t('journal.followup.empty');
		case 'thread_full':
			return t('journal.followup.threadFull', { max: FOLLOWUP_LIMITS.questionsPerThread });
		case 'followups_full':
			return t('journal.followup.documentFull', { max: FOLLOWUP_LIMITS.questionsPerDocument });
		case 'review_changed':
			return t('journal.followup.reviewChanged');
		case 'no_review':
		case 'annotation_not_found':
			return t('journal.followup.gone');
	}
	return null;
}

/** hidesRomanisation: the learner hides a romanisation of the language (the answer is asked to write none). */
export function hidesRomanisation(types: readonly string[], shows: (type: string) => boolean): boolean {
	return types.some((type) => !shows(type));
}
