// docs/contracts/study/practice.json (#303): practice answers (review ahead
// and cram) are `practice` events no scheduler reads; what a practice
// session plans; EXP and the streak.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/study/practice.json';
import type { StudyEvent } from '#lib/events/index.ts';
import {
	planPractice,
	practiceCandidates,
	type PracticeRequest
} from '#lib/features/flashcards/session/practicePlan.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import { dailyStreak, GRADE_BONUS, PRACTICE_ANSWER_XP, xpFromReviews } from './exp';
import { DEFAULT_W } from './fsrsParams';
import {
	parsePractice,
	practiceOf,
	practicePayload,
	PRACTICE_EVENT,
	PRACTICE_SESSIONS,
	type PracticeInput
} from './practice';
import { historyOf, reviewsOf } from './readModel';
import { parseReview } from './reviewParse';
import { scheduleFor, type Schedule } from './scheduler';
import { IDENTITY_CLOCK } from './studyClock';
import type { StudyCard, StudyData } from './types';

const events = (list: unknown): StudyEvent[] => list as StudyEvent[];

describe('practice contract: header', () => {
	it('names the rule, the event type, the sessions and the EXP', () => {
		expect(fixture.rule).toBe('study/practice');
		expect(fixture.event).toBe(PRACTICE_EVENT);
		expect(fixture.sessions).toEqual(PRACTICE_SESSIONS);
		expect(fixture.practiceAnswerXp).toBe(PRACTICE_ANSWER_XP);
	});
});

describe('practice contract: parse', () => {
	for (const c of fixture.parse) {
		it(c.name, () => {
			const event = c.event as unknown as StudyEvent;
			const parsed = parsePractice(event);
			expect(parsed === null ? null : parsed.payload).toEqual(c.expect);
			if (parsed !== null) expect(parsed.type).toBe('practice');
			// A client that knows only reviews reads none of the practice events.
			if (event.type === 'practice') expect(parseReview(event)).toBeNull();
		});
	}
});

describe('practice contract: write', () => {
	for (const c of fixture.write) {
		it(c.name, () => {
			expect(JSON.stringify(practicePayload(c.input as PracticeInput))).toBe(c.expect);
		});
	}
});

describe('practice contract: history', () => {
	const data: StudyData = { decks: [], cards: [] } as unknown as StudyData;
	for (const c of fixture.history) {
		it(c.name, () => {
			const log = events(c.events);
			const history = historyOf(c.workspaceId, data, log);
			expect(history.reviews.map((r) => r.id)).toEqual(c.expect.reviews);
			expect((history.practice ?? []).map((p) => p.id)).toEqual(c.expect.practice);
			expect(practiceOf(c.workspaceId, log).map((p) => p.id)).toEqual(c.expect.practice);
			// The schedule replays the reviews alone: the practice answers change nothing.
			const onlyReviews = reviewsOf(
				c.workspaceId,
				log.filter((e) => e.type === 'review')
			);
			const now = new Date('2026-03-20T12:00:00Z');
			for (const cardId of new Set(history.reviews.map((r) => r.payload.cardId))) {
				expect(scheduleFor(cardId, history.reviews, now, DEFAULT_W, IDENTITY_CLOCK)).toEqual(
					scheduleFor(cardId, onlyReviews, now, DEFAULT_W, IDENTITY_CLOCK)
				);
			}
		});
	}
});

describe('practice contract: plan', () => {
	const cards = fixture.planCards as unknown as StudyCard[];
	const dues = fixture.schedules as Record<string, string | null>;
	const scheduleOf = (id: string): Schedule | null => {
		const due = dues[id] ?? null;
		return due === null ? null : { due, stability: 1, difficulty: 5, state: 2 };
	};
	for (const c of fixture.plan) {
		it(c.name, () => {
			const log = events(c.events);
			const input = {
				request: c.request as unknown as PracticeRequest,
				cards,
				scheduleOf,
				reviews: reviewsOf(7, log),
				practice: practiceOf(7, log),
				now: new Date(c.now),
				day: studyDay(c.zone === 'UTC' ? [] : [{ zone: c.zone, from: null }])
			};
			const candidates = practiceCandidates(input).map((card) => card.id);
			if (c.ordered) {
				expect(candidates).toEqual(c.expect);
			} else {
				expect([...candidates].sort()).toEqual([...c.expect].sort());
			}
			const planned = planPractice({ ...input, seed: 303 }).map((card) => card.id);
			const count = (c as { count?: number }).count ?? c.expect.length;
			expect(planned).toHaveLength(count);
			expect(planned.every((id) => c.expect.includes(id))).toBe(true);
			if (c.ordered) expect(planned).toEqual(c.expect.slice(0, count));
			// The same seed plans the same order (a reload keeps it).
			expect(planPractice({ ...input, seed: 303 }).map((card) => card.id)).toEqual(planned);
		});
	}
});

describe('practice contract: xp', () => {
	const day = studyDay([]);
	for (const c of fixture.xp) {
		it(c.name, () => {
			const log = events(c.events);
			expect(xpFromReviews(reviewsOf(7, log), day.dayOf, [], [], [], practiceOf(7, log))).toBe(c.expect);
		});
	}
	it('a practice answer earns what a drill answer earns', () => {
		expect(PRACTICE_ANSWER_XP + GRADE_BONUS[3]).toBe(10);
	});
});

describe('practice contract: streak', () => {
	const day = studyDay([]);
	for (const c of fixture.streak) {
		it(c.name, () => {
			const log = events(c.events);
			expect(dailyStreak(reviewsOf(7, log), Date.parse(c.now), day, [], [], [], [], practiceOf(7, log))).toEqual(
				c.expect
			);
		});
	}
});
