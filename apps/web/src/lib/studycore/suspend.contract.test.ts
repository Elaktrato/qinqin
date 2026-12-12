// docs/contracts/study/suspend.json (#302): reading and writing
// extra.suspended, what the planners leave out, and resuming.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/study/suspend.json';
import { planCompanions } from '#lib/features/flashcards/session/companions.ts';
import { buildLevelPlan, type LevelUnit } from '#lib/features/flashcards/session/levelQueue.ts';
import { queueCandidates } from '#lib/features/flashcards/session/queue.ts';
import { DEFAULT_W } from './fsrsParams';
import { NO_LIMIT } from './limits';
import { cardOf, cardRow, type CardBody } from './rows';
import type { Schedule } from './scheduler';
import { UTC_CONTEXT } from './studyContext';
import { isSuspended, parseSuspension, SUSPEND_REASONS, type Suspension } from './suspend';
import type { ReviewEvent, StudyCard, StudyCardKind } from './types';
import * as build from '#lib/testing/study.ts';

type FixtureCard = StudyCard & { schedule?: Schedule | null; reviews?: { ts: string; grade: number }[] };

function studyCard(raw: FixtureCard): StudyCard {
	const { schedule: _s, reviews: _r, ...card } = raw;
	void _s;
	void _r;
	return card;
}

function reviewsOf(cards: FixtureCard[]): ReviewEvent[] {
	return cards.flatMap((card) =>
		(card.reviews ?? []).map((r, i) =>
			build.review({ cardId: card.id, ts: r.ts, grade: r.grade, id: `${card.id}-${i}`, mode: card.kind })
		)
	);
}

describe('suspend contract: header', () => {
	it('names the member and the reasons', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('study/suspend');
		expect(fixture.member).toBe('extra.suspended');
		expect([...SUSPEND_REASONS]).toEqual(fixture.reasons);
	});
});

describe('suspend contract: parse', () => {
	for (const c of fixture.parse) {
		it(c.name, () => {
			expect(parseSuspension(c.value)).toEqual(c.expect);
		});
	}
});

describe('suspend contract: write', () => {
	for (const c of fixture.write) {
		it(c.name, () => {
			const body = cardRow(c.card as unknown as StudyCard, c.stored as Record<string, unknown>);
			expect(body).toEqual(c.expect);
			// What was written reads back as the card's state.
			const read = cardOf(body as CardBody);
			const wanted = (c.card as { suspended?: Suspension }).suspended;
			expect(read.suspended).toEqual(wanted);
		});
	}
});

describe('suspend contract: plan', () => {
	for (const c of fixture.plan) {
		it(c.name, () => {
			const raw = c.cards as unknown as FixtureCard[];
			const cards = raw.map(studyCard);
			const schedules = new Map(raw.map((card) => [card.id, card.schedule ?? null]));
			const { candidates } = queueCandidates({
				cards,
				reviews: [],
				deckIds: c.deckIds,
				newLimit: NO_LIMIT,
				reviewLimit: NO_LIMIT,
				now: new Date(c.now),
				ctx: UTC_CONTEXT,
				kinds: c.kinds as StudyCardKind[],
				w: DEFAULT_W,
				scheduleOf: (id) => schedules.get(id) ?? null
			});
			expect(candidates.filter((x) => x.bucket !== 'new').map((x) => x.cardId)).toEqual(c.expect.due);
			expect(candidates.filter((x) => x.bucket === 'new').map((x) => x.cardId)).toEqual(c.expect.fresh);
			const companions = planCompanions({
				cards,
				kinds: c.kinds as StudyCardKind[],
				deckIds: c.deckIds,
				newBudget: 100,
				now: Date.parse(c.now)
			});
			expect(companions.map((item) => `${item.kind}:${item.entryId}`)).toEqual(c.expect.companions);
		});
	}
});

describe('suspend contract: level', () => {
	for (const c of fixture.level) {
		it(c.name, () => {
			const raw = c.cards as unknown as FixtureCard[];
			const plan = buildLevelPlan({
				entries: c.entries,
				cards: raw.map(studyCard),
				reviews: reviewsOf(raw),
				newLimit: NO_LIMIT,
				reviewLimit: NO_LIMIT,
				now: new Date(c.now),
				w: DEFAULT_W,
				unit: c.unit as LevelUnit,
				kinds: (c as { kinds?: StudyCardKind[] }).kinds,
				ctx: UTC_CONTEXT,
				studyAll: true
			});
			expect(plan.queue.map((item) => item.cardId)).toEqual(c.expect);
		});
	}
});

describe('suspend contract: resume', () => {
	for (const c of fixture.resume) {
		it(c.name, () => {
			const plain = c.card as unknown as StudyCard;
			const reviews = c.reviews.map((r, i) =>
				build.review({ cardId: plain.id, ts: r.ts, grade: r.grade, id: `r${i}` })
			);
			const plan = (card: StudyCard) => {
				const { candidates } = queueCandidates({
					cards: [card],
					reviews,
					deckIds: ['general'],
					newLimit: NO_LIMIT,
					reviewLimit: NO_LIMIT,
					now: new Date(c.now),
					ctx: UTC_CONTEXT,
					w: DEFAULT_W
				});
				return {
					due: candidates.filter((x) => x.bucket !== 'new').map((x) => x.cardId),
					fresh: candidates.filter((x) => x.bucket === 'new').map((x) => x.cardId)
				};
			};
			const suspended = { ...plain, suspended: c.suspended };
			expect(isSuspended(suspended)).toBe(true);
			expect(plan(suspended)).toEqual(c.expect.suspended);
			expect(plan(plain)).toEqual(c.expect.unsuspended);
		});
	}
});
