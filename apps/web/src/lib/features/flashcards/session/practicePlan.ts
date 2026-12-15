// What a practice session holds (#303, docs/contracts/study/practice.json
// `plan`): review ahead (cards due in the next N learner days, soonest first)
// or cram (the setup's cards, the cards failed recently, or a list of cards;
// shuffled with the session seed). Only stored cards that are not suspended;
// no companions, no limits. Pure.

import { shuffleTokens } from '#lib/exercises/wordSalad.ts';
import { compareById, instantOf, isValidReview } from '#lib/studycore/reviewOrder.ts';
import type { Schedule } from '#lib/studycore/scheduler.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import type { PracticeEvent, ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import { addDays, type StudyDay } from '#lib/time/studyDay.ts';

/** The cards a setup covers: its decks, or the entries of its level. */
export type PracticeScope = { deckIds: readonly string[] } | { entryIds: readonly number[] };

export type CramSource = 'setup' | 'failed' | 'cards';

export type PracticeRequest =
	| { type: 'ahead'; days: number; scope: PracticeScope; kinds: readonly StudyCardKind[]; size: number | null }
	| { type: 'cram'; source: 'setup'; scope: PracticeScope; kinds: readonly StudyCardKind[]; size: number | null }
	| {
			type: 'cram';
			source: 'failed';
			days: number;
			scope: PracticeScope;
			kinds: readonly StudyCardKind[];
			size: number | null;
	  }
	| { type: 'cram'; source: 'cards'; cardIds: readonly string[]; size: number | null };

/** The day choices of review ahead and "failed recently", and the bounds of a chosen number. */
export const PRACTICE_DAY_CHOICES: readonly number[] = [1, 3, 7];
export const MIN_PRACTICE_DAYS = 1;
export const MAX_PRACTICE_DAYS = 365;

/** The session sizes offered; null is "All". */
export const PRACTICE_SIZES: readonly (number | null)[] = [10, 20, 50, 100, null];
export const DEFAULT_PRACTICE_SIZE = 20;

/** validPracticeDays: a whole number of days in 1..365. */
export function validPracticeDays(value: unknown): value is number {
	return (
		typeof value === 'number' && Number.isInteger(value) && value >= MIN_PRACTICE_DAYS && value <= MAX_PRACTICE_DAYS
	);
}

/** validPracticeSize: null (all) or a whole number 1..999. */
export function validPracticeSize(value: unknown): value is number | null {
	return value === null || (typeof value === 'number' && Number.isInteger(value) && value >= 1 && value <= 999);
}

export interface PracticePlanInput {
	request: PracticeRequest;
	cards: readonly StudyCard[];
	/** Each card's schedule; null: never reviewed. */
	scheduleOf: (cardId: string) => Schedule | null;
	/** The live reviews (replaced ones left out). */
	reviews: readonly ReviewEvent[];
	/** The live practice answers. */
	practice: readonly PracticeEvent[];
	now: Date;
	/** The learner's day rule of the workspace. */
	day: StudyDay;
}

function inScope(card: StudyCard, scope: PracticeScope, kinds: readonly StudyCardKind[]): boolean {
	if (!kinds.includes(card.kind)) return false;
	if ('deckIds' in scope) return card.deckIds.some((id) => scope.deckIds.includes(id));
	return scope.entryIds.includes(card.entryId);
}

/** failedSince: the cards with a valid Again at or after `from` (epoch ms), from reviews and practice answers. */
function failedSince(from: number, reviews: readonly ReviewEvent[], practice: readonly PracticeEvent[]): Set<string> {
	const out = new Set<string>();
	for (const answer of [...reviews, ...practice]) {
		if (!isValidReview(answer) || answer.payload.grade !== 1) continue;
		if (instantOf(answer.ts) >= from) out.add(answer.payload.cardId);
	}
	return out;
}

/**
 * practiceCandidates: every card the request covers, before the session size.
 * Review ahead in its order (soonest due, then id); cram by id (the session
 * shuffles it).
 */
export function practiceCandidates(input: PracticePlanInput): StudyCard[] {
	const { request, now, day } = input;
	const live = input.cards.filter((card) => !isSuspended(card));
	if (request.type === 'ahead') {
		const end = day.dayStart(addDays(day.today(now.getTime()), request.days + 1));
		const due: { card: StudyCard; at: number }[] = [];
		for (const card of live) {
			if (!inScope(card, request.scope, request.kinds)) continue;
			const schedule = input.scheduleOf(card.id);
			if (schedule === null) continue;
			const at = instantOf(schedule.due);
			if (at > now.getTime() && at < end) due.push({ card, at });
		}
		return due.sort((a, b) => a.at - b.at || compareById(a.card, b.card)).map((d) => d.card);
	}
	let picked: StudyCard[];
	if (request.source === 'cards') {
		const wanted = new Set(request.cardIds);
		picked = live.filter((card) => wanted.has(card.id));
	} else if (request.source === 'failed') {
		const from = day.dayStart(addDays(day.today(now.getTime()), 1 - request.days));
		const failed = failedSince(from, input.reviews, input.practice);
		picked = live.filter((card) => failed.has(card.id) && inScope(card, request.scope, request.kinds));
	} else {
		picked = live.filter((card) => inScope(card, request.scope, request.kinds));
	}
	return picked.sort(compareById);
}

/** planPractice: the session's cards: the candidates (cram shuffled with `seed`), cut to the session size. */
export function planPractice(input: PracticePlanInput & { seed: number }): StudyCard[] {
	const candidates = practiceCandidates(input);
	const ordered = input.request.type === 'cram' ? shuffleTokens(candidates, `practice:${input.seed}`) : candidates;
	const size = input.request.size;
	return size === null ? ordered : ordered.slice(0, size);
}
