// The review forecast (#304): how many reviews fall due on each learner day
// of the next 7, 30 or 90 days, by word state, plus the new cards the daily
// limits would admit. Derived every time from the same schedule the sessions
// use (FSRS replayed from the events on the study clock), never stored.
// Rule and fixtures: docs/contracts/stats/ ("The review forecast",
// forecast.json). `forecastDays` is the rule on given schedules (pure);
// `reviewForecast` adds the card filters and the replay a due count uses.

import { soonerSchedule } from '#lib/studycore/sooner.ts';
import { allowedReal, vocabEntryIds } from '#lib/features/flashcards/session/cardFlow.ts';
import { buriedNow } from '#lib/features/flashcards/session/siblings.ts';
import { skipKindsByEntry } from '#lib/features/flashcards/session/sessionQueue.ts';
import type { DeckSettings } from '#lib/studycore/deckSettings.ts';
import {
	admit,
	dayCountsCached,
	existingDecksOf,
	limitsOf,
	type Candidate,
	type DayCounts
} from '#lib/studycore/limits.ts';
import { compareById, instantOf, isValidReview } from '#lib/studycore/reviewOrder.ts';
import { scheduleFor, type Schedule } from '#lib/studycore/scheduler.ts';
import type { LimitRows, StudyContext } from '#lib/studycore/studyContext.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import type { ReviewEvent, StudyCard, StudyCardKind, Suspension } from '#lib/studycore/types.ts';
import { isVacationDay, type Run } from '#lib/studycore/vacation.ts';
import { addDays, type StudyDay } from '#lib/time/studyDay.ts';
import { wordStage } from '#lib/stages/stages.ts';

/** The ranges the Stats widget offers, in days from today (today included). */
export const FORECAST_RANGES = [7, 30, 90] as const;
export type ForecastRange = (typeof FORECAST_RANGES)[number];
export const DEFAULT_FORECAST_RANGE: ForecastRange = 30;
/** The Home strip: this week, today and the six days after it. */
export const HOME_FORECAST_DAYS = 7;

/** One card as the rule reads it: its decks, its new-card order and its derived schedule (null: never reviewed). */
export interface ForecastCard {
	id: string;
	deckIds: readonly string[];
	createdAt: string;
	suspended?: Suspension;
	/** The last learner day of a leech rescue's rest (bury `until`): the card is due the day after at the earliest. */
	restUntil?: string;
	schedule: Pick<Schedule, 'due' | 'state' | 'stability'> | null;
}

export interface ForecastInput {
	cards: readonly ForecastCard[];
	/** Epoch ms: today is the learner day of this instant. */
	now: number;
	day: StudyDay;
	/** The workspace's vacation runs as known today (StudyContext.vacation). */
	vacation: readonly Run[];
	limits: LimitRows;
	/** New cards today already used, per deck (DayCounts.newDone). */
	newDone: ReadonlyMap<string, number>;
	/** Cards a sibling answered today buried until tomorrow. */
	buried?: ReadonlySet<string>;
	/** How many learner days, today included. */
	days: number;
}

export interface ForecastDay {
	/** The learner date, YYYY-MM-DD. */
	day: string;
	today: boolean;
	/** A vacation date: nothing is due and no new card is offered. */
	vacation: boolean;
	learning: number;
	young: number;
	mature: number;
	/** New cards the daily limits admit on this day. */
	fresh: number;
}

export interface Forecast {
	days: ForecastDay[];
	/** Reviews whose due day is before today (they count on today, or the first day after a vacation). */
	overdue: number;
}

/** The reviews of a day, every word state. */
export function reviewsOf(day: Pick<ForecastDay, 'learning' | 'young' | 'mature'>): number {
	return day.learning + day.young + day.mature;
}

/** Everything a day holds: its reviews and its new cards. */
export function totalOf(day: ForecastDay): number {
	return reviewsOf(day) + day.fresh;
}

/**
 * joinSentences puts whole sentences into one line: a space between them,
 * none after a full-width full stop (Japanese and Chinese write none); empty
 * parts are left out.
 */
export function joinSentences(parts: readonly string[]): string {
	let out = '';
	for (const part of parts) {
		if (part === '') continue;
		out += out === '' || /[。！？]$/.test(out) ? part : ` ${part}`;
	}
	return out;
}

const NO_COUNTS: DayCounts = {
	newDone: new Map(),
	reviewDone: new Map(),
	reviewedToday: new Set(),
	firstDay: new Map()
};

/**
 * forecastDays is the rule of docs/contracts/stats/forecast.json: one entry
 * per learner day from today. A reviewed card counts on the day of its due
 * instant (an earlier day: today, and it is overdue; buried today: tomorrow),
 * moved past vacation dates, in its word state now. New cards in the
 * session's new order are admitted day by day by the daily limits (admit()),
 * today from what today has left, later days from what earlier days left.
 */
export function forecastDays(input: ForecastInput): Forecast {
	const { day, vacation } = input;
	const count = Math.max(0, Math.floor(input.days));
	const today = day.today(input.now);
	const days: ForecastDay[] = [];
	const index = new Map<string, number>();
	for (let i = 0; i < count; i++) {
		const date = addDays(today, i);
		index.set(date, i);
		days.push({
			day: date,
			today: i === 0,
			vacation: isVacationDay(vacation, date),
			learning: 0,
			young: 0,
			mature: 0,
			fresh: 0
		});
	}
	if (count === 0) return { days, overdue: 0 };
	const last = days[count - 1].day;

	let overdue = 0;
	const fresh: ForecastCard[] = [];
	for (const card of input.cards) {
		if (isSuspended(card)) continue;
		if (card.schedule === null) {
			fresh.push(card);
			continue;
		}
		// An unreadable due is due now, as the session's isDueNow reads it.
		let date = day.dayOf(instantOf(card.schedule.due));
		// A card resting today (a leech rescue's rest) is not studied before the day after its last day, so it is not
		// overdue now either.
		const resting = card.restUntil !== undefined && card.restUntil >= today;
		if (date < today) {
			if (!resting) overdue += 1;
			date = today;
		}
		if (date === today && input.buried?.has(card.id) === true) date = addDays(today, 1);
		if (resting && date <= card.restUntil!) date = addDays(card.restUntil!, 1);
		while (date <= last && isVacationDay(vacation, date)) date = addDays(date, 1);
		const at = index.get(date);
		if (at === undefined) continue;
		// The forecast's series stay Learning, Young and Mature: a Mastered card is drawn as Mature (stages/README.md).
		const state = wordStage(card.schedule);
		const target = days[at];
		if (state === 'mature' || state === 'mastered') target.mature += 1;
		else if (state === 'young') target.young += 1;
		else target.learning += 1;
	}

	// The session's new order without a frequency key (queueCandidates): added first, then id.
	fresh.sort((a, b) => instantOf(a.createdAt) - instantOf(b.createdAt) || compareById(a, b));
	let pool: Candidate[] = fresh.map((card) => ({ cardId: card.id, deckIds: card.deckIds, bucket: 'new' }));
	const ctx = { limits: input.limits };
	const existing = existingDecksOf(ctx, pool);
	const limitsFor = (deckId: string) => limitsOf(ctx, deckId);
	const unlimited = { newLimit: Infinity, reviewLimit: Infinity };
	for (const entry of days) {
		if (pool.length === 0) break;
		if (entry.vacation) continue;
		const counts: DayCounts = entry.today ? { ...NO_COUNTS, newDone: new Map(input.newDone) } : NO_COUNTS;
		const admitted = new Set(admit(pool, limitsFor, counts, unlimited, existing).admitted);
		entry.fresh = admitted.size;
		// A later day starts from nothing used: one that admits nothing means no later day will.
		if (admitted.size === 0 && !entry.today) break;
		pool = pool.filter((candidate) => !admitted.has(candidate.cardId));
	}
	return { days, overdue };
}

export interface ReviewForecastInput {
	cards: readonly StudyCard[];
	reviews: readonly ReviewEvent[];
	/** The scope: every existing deck, or the one deck of the filter. */
	deckIds: readonly string[];
	/** The kinds a session over the scope studies (sessionKinds). */
	kinds: readonly StudyCardKind[];
	deckSettings?: Record<string, DeckSettings>;
	now: Date;
	/** The workspace's active FSRS weights. */
	w: readonly number[];
	ctx: StudyContext;
	days: number;
	/** A ready schedule lookup (null: never reviewed); absent: each card is replayed. */
	scheduleOf?: (cardId: string) => Schedule | null;
}

/**
 * reviewForecast: the forecast of one scope. The cards are the ones a due
 * count of that scope considers (dueCounts: the scope's decks and kinds,
 * reverse and cloze only where a deck switches them on, kinds a word skips
 * left out, suspended cards out), each schedule replayed on the context's
 * study clock, today's used new cards and burying from the review log.
 */
export function reviewForecast(input: ReviewForecastInput): Forecast {
	const { cards, reviews, deckIds, kinds, deckSettings, now, w, ctx } = input;
	const wanted = new Set(deckIds);
	const skipByEntry = skipKindsByEntry(cards);
	const vocabEntries = vocabEntryIds(cards);
	const scoped = cards.filter(
		(card) =>
			card.deckIds.some((id) => wanted.has(id)) &&
			kinds.includes(card.kind) &&
			allowedReal(card, { sessionDecks: deckIds, deckSettings, skipByEntry, vocabEntries })
	);

	let scheduleOf = input.scheduleOf;
	if (scheduleOf === undefined) {
		const history = new Map<string, ReviewEvent[]>();
		for (const review of reviews) {
			if (!isValidReview(review)) continue;
			const list = history.get(review.payload.cardId);
			if (list === undefined) history.set(review.payload.cardId, [review]);
			else list.push(review);
		}
		const byId = new Map(cards.map((card) => [card.id, card]));
		scheduleOf = (id) => {
			const list = history.get(id);
			if (list === undefined) return null;
			const card = byId.get(id);
			const replayed = scheduleFor(id, list, now, w, ctx.clock);
			return card === undefined ? replayed : soonerSchedule(card, replayed, list);
		};
	}

	const buried = buriedNow({ cards, reviews, now, studyDay: ctx.day }).cardIds;
	const counts = dayCountsCached(cards, reviews, ctx, now);
	const lookup = scheduleOf;
	return forecastDays({
		cards: scoped.map((card) => ({
			id: card.id,
			deckIds: card.deckIds,
			createdAt: card.createdAt,
			...(card.suspended === undefined ? {} : { suspended: card.suspended }),
			...(card.buried?.until === undefined ? {} : { restUntil: card.buried.until }),
			schedule: lookup(card.id)
		})),
		now: now.getTime(),
		day: ctx.day,
		vacation: ctx.vacation,
		limits: ctx.limits,
		newDone: counts.newDone,
		buried,
		days: input.days
	});
}
