// What a focus session holds (#76, docs/contracts/study/focus.json): the
// weakest characters of the mastery map and, for each, the weakest card of
// every word that contains it (one card per word), or the leeches (#66).
// Only reviewed, stored cards that are not suspended (#302) and not buried
// now, of the chosen card types, from every deck. The answers are ordinary
// reviews (the session page records them as such). Pure.

import { shuffleTokens } from '#lib/exercises/wordSalad.ts';
import { isLeech } from '#lib/studycore/leech.ts';
import { MASTERY_KINDS, MASTERY_THRESHOLD, masteryFromSchedules } from '#lib/studycore/mastery.ts';
import { compareById } from '#lib/studycore/reviewOrder.ts';
import type { Schedule } from '#lib/studycore/scheduler.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import type { ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import type { StudyDay } from '#lib/time/studyDay.ts';
import { buriedNow } from './siblings';

export const FOCUS_SOURCES = ['weak', 'leeches'] as const;
export type FocusSource = (typeof FOCUS_SOURCES)[number];

/** The session sizes offered (the owner: 20 by default); leeches also offer All (null). */
export const FOCUS_SIZES: readonly number[] = [10, 20, 50, 100];
export const DEFAULT_FOCUS_SIZE = 20;

export interface FocusRequest {
	source: FocusSource;
	kinds: readonly StudyCardKind[];
	/** null: all (leeches only). */
	size: number | null;
}

export interface FocusPlanInput {
	request: FocusRequest;
	cards: readonly StudyCard[];
	/** Each card's schedule; null: never reviewed. */
	scheduleOf: (cardId: string) => Schedule | null;
	/** The live reviews (the bury rule reads today's). */
	reviews: readonly ReviewEvent[];
	now: Date;
	/** The learner's day rule of the workspace. */
	day: Pick<StudyDay, 'dayOf'>;
}

export interface WeakCharacter {
	char: string;
	/** The map's score, 0–100 (below MASTERY_THRESHOLD). */
	score: number;
}

const HAN = /\p{Script=Han}/u;

function hanOf(written: string | undefined): string[] {
	if (written === undefined) return [];
	return Array.from(written).filter((char) => HAN.test(char));
}

function compareChars(a: string, b: string): number {
	return (a.codePointAt(0) ?? 0) - (b.codePointAt(0) ?? 0);
}

/**
 * weakCharacters: the characters of reviewed mastery-kind cards whose map
 * score is below the learned edge, weakest first (then by code point).
 */
export function weakCharacters(
	cards: readonly StudyCard[],
	scheduleOf: (cardId: string) => Schedule | null
): WeakCharacter[] {
	const chars = new Set<string>();
	for (const card of cards) {
		if (!MASTERY_KINDS.includes(card.kind) || scheduleOf(card.id) === null) continue;
		for (const char of hanOf(card.written)) chars.add(char);
	}
	const mastery = masteryFromSchedules([...chars], cards, scheduleOf);
	const out: WeakCharacter[] = [];
	for (const [char, m] of mastery) {
		if (m.reviewedCards > 0 && m.score < MASTERY_THRESHOLD) out.push({ char, score: m.score });
	}
	return out.sort((a, b) => a.score - b.score || compareChars(a.char, b.char));
}

interface Eligible {
	card: StudyCard;
	stability: number;
}

function byStrength(a: Eligible, b: Eligible): number {
	return a.stability - b.stability || compareById(a.card, b.card);
}

/** The cards a focus session may plan: reviewed, not suspended, not buried now, of the chosen kinds. */
function eligible(input: FocusPlanInput): Eligible[] {
	const buried = buriedNow({
		cards: input.cards,
		reviews: input.reviews,
		now: input.now,
		studyDay: input.day
	}).cardIds;
	const out: Eligible[] = [];
	for (const card of input.cards) {
		if (isSuspended(card) || !input.request.kinds.includes(card.kind) || buried.has(card.id)) continue;
		const schedule = input.scheduleOf(card.id);
		if (schedule === null) continue;
		out.push({ card, stability: Number.isFinite(schedule.stability) ? schedule.stability : 0 });
	}
	return out;
}

/**
 * focusCandidates: every card the request covers, in the order the session
 * size cuts: weak characters weakest first, each word's weakest card once;
 * leeches weakest first.
 */
export function focusCandidates(input: FocusPlanInput): StudyCard[] {
	const pool = eligible(input);
	if (input.request.source === 'leeches') {
		return pool
			.filter((e) => isLeech(e.card))
			.sort(byStrength)
			.map((e) => e.card);
	}
	const byChar = new Map<string, Eligible[]>();
	for (const e of pool) {
		for (const char of new Set(hanOf(e.card.written))) {
			const list = byChar.get(char);
			if (list === undefined) byChar.set(char, [e]);
			else list.push(e);
		}
	}
	const words = new Set<number>();
	const out: StudyCard[] = [];
	for (const { char } of weakCharacters(input.cards, input.scheduleOf)) {
		for (const e of (byChar.get(char) ?? []).sort(byStrength)) {
			if (words.has(e.card.entryId)) continue;
			words.add(e.card.entryId);
			out.push(e.card);
		}
	}
	return out;
}

/** planFocus: the first `size` candidates, shuffled with the session seed (a reload keeps the order). */
export function planFocus(input: FocusPlanInput & { seed: number }): StudyCard[] {
	const candidates = focusCandidates(input);
	const size = input.request.size;
	return shuffleTokens(size === null ? candidates : candidates.slice(0, size), `focus:${input.seed}`);
}

/** suspendedLeeches: the leeches of the chosen kinds that are suspended (the focus view names them; never planned). */
export function suspendedLeeches(cards: readonly StudyCard[], kinds: readonly StudyCardKind[]): number {
	return cards.filter((card) => isSuspended(card) && kinds.includes(card.kind) && isLeech(card)).length;
}

/** validFocusSize: one of the offered sizes, or null (all) for leeches. */
export function validFocusSize(source: FocusSource, value: unknown): value is number | null {
	if (value === null) return source === 'leeches';
	return typeof value === 'number' && FOCUS_SIZES.includes(value);
}
