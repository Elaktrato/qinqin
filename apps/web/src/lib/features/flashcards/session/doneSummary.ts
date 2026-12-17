// The session-done summary (#359, v0.11.0 SessionDone board): how the grades split, the cards that gave trouble,
// the minutes, what comes next and the two follow-up sessions. Every number comes from the session's own log (the
// answers it recorded, regrades included: Back replaces an answer in the log) and the workspace's schedule. Pure.

import { isBuriedOn, lastBuriedDay } from '#lib/studycore/bury.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import type { StudyDay } from '#lib/time/studyDay.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { newSessionSeed, type StudySessionConfig } from './session';
import { practiceSessionConfig } from './practiceSession';

/** A recorded answer of the session (a review or a practice answer). */
export interface Answered {
	payload: { cardId: string; grade: number };
}

export type GradeCounts = Record<1 | 2 | 3 | 4, number>;

/** gradeSplit: how many answers got each grade. */
export function gradeSplit(events: readonly Answered[]): GradeCounts {
	const out: GradeCounts = { 1: 0, 2: 0, 3: 0, 4: 0 };
	for (const { payload } of events) {
		if (payload.grade === 1 || payload.grade === 2 || payload.grade === 3 || payload.grade === 4)
			out[payload.grade] += 1;
	}
	return out;
}

export interface Trouble {
	cardId: string;
	again: number;
	hard: number;
}

/** One trouble row as SessionDone draws it: the word, its first meaning and its grades in words, to its entry. */
export interface TroubleRow {
	cardId: string;
	word: string;
	lang?: string;
	gloss: string;
	grade: string;
	href: string;
}

/** The trouble rows shown at most. */
export const TROUBLE_MAX = 5;

/**
 * troubleCards: the cards graded Again or Hard in the session, the most Agains first, then the most Hards, then in
 * the order they were met; at most `max`.
 */
export function troubleCards(events: readonly Answered[], max = TROUBLE_MAX): Trouble[] {
	const byCard = new Map<string, Trouble>();
	for (const { payload } of events) {
		if (payload.grade !== 1 && payload.grade !== 2) continue;
		let row = byCard.get(payload.cardId);
		if (row === undefined) byCard.set(payload.cardId, (row = { cardId: payload.cardId, again: 0, hard: 0 }));
		if (payload.grade === 1) row.again += 1;
		else row.hard += 1;
	}
	const met = [...byCard.values()];
	return met
		.map((row, i) => ({ row, i }))
		.sort((a, b) => b.row.again - a.row.again || b.row.hard - a.row.hard || a.i - b.i)
		.slice(0, max)
		.map(({ row }) => row);
}

/** minutesOf: the session's length in whole minutes (at least one once it started); 0 without a start. */
export function minutesOf(startedAt: number | null, endedAt: number): number {
	if (startedAt === null) return 0;
	return Math.max(1, Math.round((endedAt - startedAt) / 60_000));
}

export interface NextDue {
	/** Cards due now that the session did not take (limits, another deck). */
	now: number;
	/** Cards that come due later today. */
	later: number;
	/** How long until the first of them, in ms; null without one. */
	laterIn: number | null;
	/** Cards due on the learner's next day. */
	tomorrow: number;
}

/**
 * nextDue: what comes next across the workspace's cards — due now, later today (and when the first one is) and on
 * the next learner day. Suspended cards and cards buried for today are left out; a card without a schedule (never
 * reviewed) is new, not due.
 */
export function nextDue(input: {
	cards: readonly StudyCard[];
	dueOf: (cardId: string) => string | null;
	now: Date;
	studyDay: Pick<StudyDay, 'dayOf'>;
}): NextDue {
	const nowMs = input.now.getTime();
	const today = input.studyDay.dayOf(nowMs);
	const tomorrow = addDays(today, 1);
	const out: NextDue = { now: 0, later: 0, laterIn: null, tomorrow: 0 };
	for (const card of input.cards) {
		if (card.suspended !== undefined) continue;
		// A card buried today is not due now or later today; one whose bury ends today (a rest's last day, "Not today")
		// is back tomorrow, so it can still count there.
		const buriedToday = isBuriedOn(card, today);
		if (buriedToday && card.buried !== undefined && lastBuriedDay(card.buried) > today) continue;
		const due = input.dueOf(card.id);
		const at = due === null ? NaN : Date.parse(due);
		if (Number.isNaN(at)) continue;
		const day = at <= nowMs ? today : input.studyDay.dayOf(at);
		if (buriedToday) {
			if (day <= tomorrow) out.tomorrow += 1;
			continue;
		}
		if (at <= nowMs) {
			out.now += 1;
			continue;
		}
		if (day === today) {
			out.later += 1;
			out.laterIn = out.laterIn === null ? at - nowMs : Math.min(out.laterIn, at - nowMs);
		} else if (day === tomorrow) {
			out.tomorrow += 1;
		}
	}
	return out;
}

/** How many cards "10 more cards" studies. */
export const MORE_CARDS = 10;

/**
 * moreCardsConfig: "10 more cards" (#359 Ruling) — a cram session (#303, practice only) of ten cards from the same
 * decks or level and card types, with a fresh seed and without the grammar round.
 */
export function moreCardsConfig(config: StudySessionConfig, seed: number = newSessionSeed()): StudySessionConfig {
	const { grammar: _grammar, practice: _practice, cardIds: _cardIds, ...rest } = config;
	void _grammar;
	void _practice;
	void _cardIds;
	return { ...rest, seed, practice: { type: 'cram', source: 'setup', size: MORE_CARDS } };
}

/** hardOnesConfig: "Practise the hard ones" — a cram session (#303) over exactly the cards that gave trouble. */
export function hardOnesConfig(
	cardIds: readonly string[],
	config: StudySessionConfig,
	seed: number = newSessionSeed()
): StudySessionConfig {
	return practiceSessionConfig(cardIds, config.from ?? '/', seed);
}
