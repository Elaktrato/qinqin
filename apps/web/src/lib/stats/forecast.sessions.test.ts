// #304: the forecast of a fixture deck matches what sessions would plan on
// those days. Real reviews, the real FSRS replay on the study clock, a zone
// with a DST change inside the horizon (Europe/Berlin, 28 March 2027), a
// vacation ahead, a suspended card, a reverse card buried today and per-deck
// new-card limits. For each day D of the horizon, with nothing reviewed in
// between: the reviews forecast up to D are what a due count at the last
// instant of D finds (a vacation day: nothing on either side); the new cards
// of D are what the daily limits admit on D once the earlier days' new cards
// were studied.

import { describe, expect, it } from 'vitest';
import { dueCounts, leftToday } from '#lib/features/flashcards/session/dueCounts.ts';
import type { DeckSettings } from '#lib/studycore/deckSettings.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { contextFor, type LimitRows } from '#lib/studycore/studyContext.ts';
import type { ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import { vacationRuns, type VacationPeriod } from '#lib/studycore/vacation.ts';
import * as build from '#lib/testing/study.ts';
import { addDays, studyDay, type ZoneChange } from '#lib/time/studyDay.ts';
import { reviewForecast, reviewsOf } from './forecast';

const HISTORY: ZoneChange[] = [{ zone: 'Europe/Berlin', from: null }];
const DAY = studyDay(HISTORY);
const NOW = Date.parse('2027-03-24T10:00:00Z');
const HORIZON = 30;
const KINDS: StudyCardKind[] = ['vocab', 'reverse'];
const DECKS = ['general', 'd1'];

const VACATION: VacationPeriod[] = [
	{
		version: 1,
		id: 'v1',
		start: '2027-04-02',
		end: '2027-04-04',
		scope: 'all',
		createdDay: '2027-03-01',
		createdAt: '2027-03-01T00:00:00Z'
	}
];
const LIMITS: LimitRows = { workspace: { new: 2 }, decks: { d1: { new: 1 } }, existingDecks: new Set(DECKS) };
const SETTINGS: Record<string, DeckSettings> = { general: { deckId: 'general', cardTypes: ['reverse'], extra: {} } };

function card(id: string, entryId: number, over: Partial<StudyCard> = {}): StudyCard {
	return build.card({ id, entryId, createdAt: `2027-01-${String(entryId).padStart(2, '0')}T00:00:00.000Z`, ...over });
}

const CARDS: StudyCard[] = [
	card('c1', 1),
	card('r1', 1, { kind: 'reverse' }),
	card('c2', 2),
	card('c3', 3, { deckIds: ['d1'] }),
	card('c4', 4),
	card('c5', 5, { deckIds: ['d1'] }),
	card('c6', 6),
	card('c7', 7, { deckIds: ['general', 'd1'] }),
	card('c8', 8, { suspended: { at: '2027-03-02T00:00:00Z', reason: 'manual' } }),
	card('c9', 9),
	card('c10', 10, { deckIds: ['d1'] }),
	card('n1', 11),
	card('n2', 12, { deckIds: ['d1'] }),
	card('n3', 13),
	card('n4', 14, { deckIds: ['d1'] }),
	card('n5', 15),
	card('n6', 16, { deckIds: ['general', 'd1'] }),
	card('n7', 17)
];

const r = (cardId: string, ts: string, grade: 1 | 2 | 3 | 4 = 3): ReviewEvent => build.review({ cardId, ts, grade });

const REVIEWS: ReviewEvent[] = [
	r('c1', '2027-03-01T09:00:00Z'),
	r('c1', '2027-03-05T09:00:00Z'),
	// Today: buries its reverse card r1 until tomorrow.
	r('c1', '2027-03-24T07:00:00Z'),
	r('r1', '2027-03-10T09:00:00Z'),
	r('r1', '2027-03-14T09:00:00Z', 2),
	r('c2', '2027-03-20T18:00:00Z', 1),
	r('c3', '2027-02-01T09:00:00Z'),
	r('c3', '2027-02-10T09:00:00Z'),
	r('c3', '2027-03-01T09:00:00Z'),
	r('c4', '2027-03-23T21:30:00Z'),
	r('c5', '2027-01-05T09:00:00Z', 4),
	r('c5', '2027-02-15T09:00:00Z', 4),
	r('c6', '2027-03-10T09:00:00Z', 2),
	r('c7', '2027-03-12T09:00:00Z'),
	r('c7', '2027-03-15T22:45:00Z'),
	r('c8', '2027-03-01T09:00:00Z'),
	r('c9', '2027-03-18T06:00:00Z'),
	r('c9', '2027-03-19T06:00:00Z'),
	r('c10', '2027-02-20T09:00:00Z', 1),
	r('c10', '2027-02-20T09:10:00Z'),
	r('c10', '2027-02-21T09:00:00Z'),
	// A first review today: one of today's new cards in the general deck is used.
	r('n7', '2027-03-24T08:00:00Z')
];

/** The context a session at `ms` builds: the runs as known on that day. */
function ctxAt(ms: number) {
	return contextFor(DAY, vacationRuns(VACATION, 1, DAY.today(ms)), ms, HISTORY, LIMITS);
}

/** The last instant of a learner day. */
function endOf(day: string): number {
	return DAY.dayStart(addDays(day, 1)) - 1;
}

describe('the review forecast matches what sessions plan (#304)', () => {
	const ctx = ctxAt(NOW);
	const forecast = reviewForecast({
		cards: CARDS,
		reviews: REVIEWS,
		deckIds: DECKS,
		kinds: KINDS,
		deckSettings: SETTINGS,
		now: new Date(NOW),
		w: DEFAULT_W,
		ctx,
		days: HORIZON
	});

	it('covers 30 learner days across the DST change, with the vacation days', () => {
		expect(forecast.days.map((d) => d.day)[0]).toBe('2027-03-24');
		expect(forecast.days.at(-1)?.day).toBe('2027-04-22');
		expect(forecast.days.filter((d) => d.vacation).map((d) => d.day)).toEqual([
			'2027-04-02',
			'2027-04-03',
			'2027-04-04'
		]);
		expect(forecast.days.reduce((n, d) => n + reviewsOf(d), 0)).toBeGreaterThan(3);
		expect(forecast.overdue).toBeGreaterThan(0);
	});

	it('the reviews up to each day are what a session at the end of that day finds due', () => {
		let cumulative = 0;
		for (const day of forecast.days) {
			cumulative += reviewsOf(day);
			const at = endOf(day.day);
			// Nothing is reviewed after now: the log a later session reads is the same.
			const due = dueCounts({
				cards: CARDS,
				reviews: REVIEWS,
				deckIds: DECKS,
				kinds: KINDS,
				deckSettings: SETTINGS,
				now: new Date(at),
				w: DEFAULT_W,
				ctx: ctxAt(at)
			}).due;
			if (day.vacation) {
				expect(reviewsOf(day), day.day).toBe(0);
				expect(due, day.day).toBe(0);
			} else {
				expect(cumulative, day.day).toBe(due);
			}
		}
	});

	it('a card buried today counts on tomorrow, as the session leaves it out today', () => {
		const at = endOf('2027-03-24');
		const today = dueCounts({
			cards: CARDS,
			reviews: REVIEWS,
			deckIds: DECKS,
			kinds: KINDS,
			deckSettings: SETTINGS,
			now: new Date(at),
			w: DEFAULT_W,
			ctx: ctxAt(at)
		}).due;
		const unburied = dueCounts({
			cards: CARDS,
			reviews: REVIEWS,
			deckIds: DECKS,
			kinds: ['vocab'],
			deckSettings: SETTINGS,
			now: new Date(at),
			w: DEFAULT_W,
			ctx: ctxAt(at)
		}).due;
		// r1 is due by today's end but buried; it is the only reverse card.
		expect(reviewsOf(forecast.days[0])).toBe(today);
		expect(today).toBe(unburied);
		const vocabOnly = reviewForecast({
			cards: CARDS,
			reviews: REVIEWS,
			deckIds: DECKS,
			kinds: ['vocab'],
			deckSettings: SETTINGS,
			now: new Date(NOW),
			w: DEFAULT_W,
			ctx,
			days: HORIZON
		});
		expect(reviewsOf(forecast.days[1]) - reviewsOf(vocabOnly.days[1])).toBe(1);
		expect(reviewsOf(forecast.days[0])).toBe(reviewsOf(vocabOnly.days[0]));
	});

	it('a leech rescue’s rest moves a card past its last day, as sessions leave it out until then', () => {
		const rested = CARDS.map((card) => ({ ...card, buried: { day: '2027-03-24', until: '2027-03-30' } }));
		const withRest = reviewForecast({
			cards: rested,
			reviews: REVIEWS,
			deckIds: DECKS,
			kinds: KINDS,
			deckSettings: SETTINGS,
			now: new Date(NOW),
			w: DEFAULT_W,
			ctx,
			days: HORIZON
		});
		let cumulative = 0;
		for (const day of withRest.days) {
			cumulative += reviewsOf(day);
			const at = endOf(day.day);
			const due = dueCounts({
				cards: rested,
				reviews: REVIEWS,
				deckIds: DECKS,
				kinds: KINDS,
				deckSettings: SETTINGS,
				now: new Date(at),
				w: DEFAULT_W,
				ctx: ctxAt(at)
			}).due;
			if (!day.vacation) expect(cumulative, day.day).toBe(due);
		}
		// Every card rests: nothing is due through the last day, and the day after takes it all.
		const until = withRest.days.findIndex((d) => d.day === '2027-03-30');
		expect(withRest.days.slice(0, until + 1).reduce((n, d) => n + reviewsOf(d), 0)).toBe(0);
		expect(reviewsOf(withRest.days[until + 1])).toBeGreaterThan(0);
	});

	it('the new cards of each day are what the daily limits admit then', () => {
		const studied = new Set<string>();
		for (const day of forecast.days) {
			// Today now; a later day an hour into it, the earlier days' new cards studied (out of the pool).
			const at = day.today ? NOW : DAY.dayStart(day.day) + 3_600_000;
			const left = leftToday({
				cards: CARDS.filter((c) => !studied.has(c.id)),
				reviews: REVIEWS,
				deckIds: DECKS,
				kinds: KINDS,
				deckSettings: SETTINGS,
				now: new Date(at),
				w: DEFAULT_W,
				ctx: ctxAt(at)
			});
			expect(day.fresh, day.day).toBe(left.new);
			if (!day.vacation) for (const id of admittedOn(day.day, studied)) studied.add(id);
		}
		// Six never-reviewed cards (n7 was reviewed today), all offered within the horizon.
		expect(forecast.days.reduce((n, d) => n + d.fresh, 0)).toBe(6);
		// Today: n1 fills the general deck (one used by n7), n2 the d1 deck.
		expect(forecast.days[0].fresh).toBe(2);
	});

	/** The cards the session order admits on a day: the first in added order that fit each deck's limit. */
	function admittedOn(day: string, studied: Set<string>): string[] {
		const pool = CARDS.filter((c) => c.id.startsWith('n') && c.id !== 'n7' && !studied.has(c.id));
		const usedGeneral = day === '2027-03-24' ? 1 : 0;
		const room = new Map([
			['general', 2 - usedGeneral],
			['d1', 1]
		]);
		const out: string[] = [];
		for (const c of pool) {
			if (!c.deckIds.every((id) => (room.get(id) ?? 0) > 0)) continue;
			for (const id of c.deckIds) room.set(id, (room.get(id) ?? 0) - 1);
			out.push(c.id);
		}
		return out;
	}
});
