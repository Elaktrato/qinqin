import { describe, expect, it } from 'vitest';

import { historyOf } from './readModel';
import { detachedFrom, resetReviewId } from './reset';
import { scheduleFor } from './scheduler';
import { DEFAULT_W } from './fsrsParams';
import { IDENTITY_CLOCK } from './studyClock';
import { xpFromReviews } from './exp';
import * as build from '#lib/testing/study.ts';
import type { StudyEvent } from '#lib/events/index.ts';
import type { StudyCard } from './types';

const card = (over: Partial<StudyCard> = {}): StudyCard => ({
	id: 'c-vocab-1',
	kind: 'vocab',
	entryId: 1,
	deckIds: ['general'],
	createdAt: '2026-11-01T00:00:00Z',
	...over
});

const events = [
	build.review({ id: 'r1', cardId: 'c-vocab-1', ts: '2026-11-10T09:00:00Z', grade: 3 }),
	build.review({ id: 'r2', cardId: 'c-vocab-1', ts: '2026-11-12T09:00:00Z', grade: 3 })
] as unknown as StudyEvent[];

describe('historyOf with a reset card (#305)', () => {
	it('detaches the reviews up to the reset: the card is new again, EXP keeps them', () => {
		const before = historyOf(1, { decks: [], cards: [card()] }, events);
		const after = historyOf(1, { decks: [], cards: [card({ reset: { at: '2026-11-20T00:00:00Z' } })] }, events);
		expect(scheduleFor('c-vocab-1', before.reviews, new Date(), DEFAULT_W, IDENTITY_CLOCK)).not.toBeNull();
		expect(scheduleFor('c-vocab-1', after.reviews, new Date(), DEFAULT_W, IDENTITY_CLOCK)).toBeNull();
		expect(after.reviews.map((r) => r.payload.cardId)).toEqual([
			resetReviewId('c-vocab-1'),
			resetReviewId('c-vocab-1')
		]);
		const dayOf = (ms: number) => new Date(ms).toISOString().slice(0, 10);
		expect(xpFromReviews(after.reviews, dayOf)).toBe(xpFromReviews(before.reviews, dayOf));
		expect(xpFromReviews(after.reviews, dayOf)).toBeGreaterThan(0);
	});

	it('names the card a detached review came from', () => {
		expect(detachedFrom(resetReviewId('c-vocab-1'))).toBe('c-vocab-1');
		expect(detachedFrom('c-vocab-1')).toBeNull();
	});
});
