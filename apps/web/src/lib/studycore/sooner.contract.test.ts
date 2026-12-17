// docs/contracts/study/sooner.json: a word missed in a sentence dictation brings its cards forward, stored as
// extra.sooner; every planner reads the due through soonerSchedule.
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/study/sooner.json';
import { cardOf, cardRow, type CardBody } from './rows';
import { parseSooner, SOONER_MEMBER, soonerSchedule, soonerWanted, withSooner } from './sooner';
import type { ReviewEvent, StudyCard } from './types';

const review = (ts: string, i: number): ReviewEvent =>
	({
		id: `r${i}`,
		type: 'review',
		ts,
		payload: { cardId: 'c', grade: 3 }
	}) as unknown as ReviewEvent;

describe('sooner contract: header', () => {
	it('names the member', () => {
		expect(fixture.version).toBe(1);
		expect(fixture.rule).toBe('study/sooner');
		expect(fixture.member).toBe(`extra.${SOONER_MEMBER}`);
	});
});

describe('sooner contract: parse', () => {
	for (const c of fixture.parse) {
		it(c.name, () => {
			expect(parseSooner(c.value)).toEqual(c.expect);
		});
	}
});

describe('sooner contract: write', () => {
	for (const c of fixture.write) {
		it(c.name, () => {
			const body = cardRow(c.card as unknown as StudyCard, c.stored as Record<string, unknown>);
			expect(body).toEqual(c.expect);
			expect(cardOf(body as CardBody).sooner).toEqual((c.card as Partial<StudyCard>).sooner);
		});
	}
});

describe('sooner contract: schedule', () => {
	for (const c of fixture.schedule) {
		it(c.name, () => {
			const card = c.sooner === null ? { id: 'c' } : { id: 'c', sooner: { at: c.sooner } };
			const schedule = c.due === null ? null : { due: c.due, stability: 3, difficulty: 5, state: 2 };
			const reviews = c.reviews.map(review);
			expect(soonerSchedule(card, schedule, reviews)?.due ?? null).toBe(c.expect);
		});
	}
});

describe('soonerWanted', () => {
	const schedule = { due: '2026-12-30T09:00:00Z', stability: 3, difficulty: 5, state: 2 };
	const reviews = [review('2026-12-10T09:00:00Z', 1)];
	it('wants a reviewed card whose due is later', () => {
		expect(soonerWanted({ id: 'c' }, schedule, reviews, '2026-12-17T06:00:00Z')).toBe(true);
	});
	it('not a card already brought forward, a suspended or a new one', () => {
		expect(
			soonerWanted({ id: 'c', sooner: { at: '2026-12-16T06:00:00Z' } }, schedule, reviews, '2026-12-17T06:00:00Z')
		).toBe(false);
		expect(
			soonerWanted(
				{ id: 'c', suspended: { at: '2026-12-01T00:00:00Z', reason: 'manual' } },
				schedule,
				reviews,
				'2026-12-17T06:00:00Z'
			)
		).toBe(false);
		expect(soonerWanted({ id: 'c' }, null, [], '2026-12-17T06:00:00Z')).toBe(false);
	});
	it('withSooner sets and clears the ask', () => {
		const card: StudyCard = {
			id: 'c',
			kind: 'vocab',
			entryId: 1,
			deckIds: ['general'],
			createdAt: '2026-11-01T00:00:00Z'
		};
		expect(withSooner(card, '2026-12-17T06:00:00Z').sooner).toEqual({ at: '2026-12-17T06:00:00Z' });
		expect(withSooner(withSooner(card, '2026-12-17T06:00:00Z'), null)).toEqual(card);
	});
});
