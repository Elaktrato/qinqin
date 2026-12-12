// Practice answers (#303, docs/contracts/study/practice.json): an answer in a
// review-ahead or cram session is a `practice` study event, never a review.
// No scheduler reads it (replay, limits, burying and deck numbers read
// `reviews` only); EXP, the streak and the activity cell `practice` count it.
// Pure.

import type { StudyEvent } from '#lib/events/index.ts';
import { compareById, instantOf } from './reviewOrder';
import { liveReviews } from './replaced';
import { parseReviewPayload } from './reviewParse';
import type { PracticeEvent, PracticePayload, PracticeSession, ReviewGrade, ReviewMeta, StudyCardKind } from './types';

/** The event type of a practice answer. */
export const PRACTICE_EVENT = 'practice';

/** The practice session kinds, in the contract's order. */
export const PRACTICE_SESSIONS: readonly PracticeSession[] = ['ahead', 'cram'];

/** parsePracticeSession: `ahead` or `cram`; anything else reads as `cram`. */
export function parsePracticeSession(value: unknown): PracticeSession {
	return value === 'ahead' ? 'ahead' : 'cram';
}

/**
 * parsePractice reads a stored event as a practice answer: `type:
 * "practice"`, the review payload rule (review-parse.json) and `session`;
 * null when it is not one (it then counts nowhere).
 */
export function parsePractice(event: StudyEvent): PracticeEvent | null {
	if (event === null || typeof event !== 'object' || event.type !== PRACTICE_EVENT) return null;
	const review = parseReviewPayload(event.payload);
	if (review === null) return null;
	const session = parsePracticeSession((event.payload as Record<string, unknown>).session);
	const payload: PracticePayload = { cardId: review.cardId, mode: review.mode, grade: review.grade, session };
	if (review.meta !== undefined) payload.meta = review.meta;
	if (review.replaces !== undefined) payload.replaces = review.replaces;
	return { ...event, type: 'practice', payload };
}

/**
 * practiceOf: the workspace's practice answers in replay order (instant,
 * then id), replaced ones left out (a changed grade in a practice session,
 * the replaced-review rule within the type).
 */
export function practiceOf(workspaceId: number, events: readonly StudyEvent[]): PracticeEvent[] {
	const parsed: PracticeEvent[] = [];
	for (const event of events) {
		if (event?.workspaceId !== workspaceId) continue;
		const answer = parsePractice(event);
		if (answer !== null) parsed.push(answer);
	}
	return liveReviews(parsed).sort((a, b) => instantOf(a.ts) - instantOf(b.ts) || compareById(a, b));
}

export interface PracticeInput {
	cardId: string;
	mode: StudyCardKind;
	grade: ReviewGrade;
	session: PracticeSession;
	meta?: ReviewMeta;
	replaces?: string;
}

/** practicePayload: the payload a client writes, members in the contract's order. */
export function practicePayload(input: PracticeInput): PracticePayload {
	const payload: PracticePayload = {
		cardId: input.cardId,
		mode: input.mode,
		grade: input.grade,
		session: input.session
	};
	if (input.meta !== undefined) payload.meta = input.meta;
	if (input.replaces !== undefined) payload.replaces = input.replaces;
	return payload;
}
