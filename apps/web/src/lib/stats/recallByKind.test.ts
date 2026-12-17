import { describe, expect, it } from 'vitest';
import { recallByKind, RETENTION_MIN_REVIEWS } from '#lib/features/flashcards/decks/deckStats.ts';
import { UTC_CONTEXT } from '#lib/studycore/studyContext.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';
import { card, review } from '#lib/testing/study.ts';
import { addDays } from '#lib/time/studyDay.ts';

const NOW = new Date('2026-12-17T12:00:00Z');

/** n repeat reviews of a card on the given day: the first review of the card is a day before the window starts. */
function repeats(cardId: string, grades: number[], day = '2026-12-10'): ReviewEvent[] {
	return [
		review({ cardId, ts: '2026-10-01T08:00:00Z', grade: 3 }),
		...grades.map((grade, i) => review({ cardId, ts: `${day}T08:${String(i).padStart(2, '0')}:00Z`, grade }))
	];
}

const input = (cards: ReturnType<typeof card>[], reviews: ReviewEvent[]) => ({
	cards,
	decks: [],
	reviews,
	now: NOW,
	ctx: UTC_CONTEXT,
	addDays
});

describe('recallByKind', () => {
	it('splits the overall recall by kind, in card-kind order; Again is forgotten, Hard and better kept', () => {
		const cards = [card({ id: 'l', kind: 'listening', entryId: 2 }), card({ id: 'v', kind: 'vocab', entryId: 1 })];
		const reviews = [
			...repeats('l', [1, 1, 3, 3, 3, 3, 3, 3, 3, 3]),
			...repeats('v', [2, 3, 4, 3, 3, 3, 3, 3, 3, 1])
		];
		expect(recallByKind(input(cards, reviews))).toEqual([
			{ kind: 'vocab', share: 0.9, base: 10 },
			{ kind: 'listening', share: 0.8, base: 10 }
		]);
	});

	it('below the floor the share is null; a first review, a suspended card and a card in no deck are not counted', () => {
		const cards = [
			card({ id: 'v', kind: 'vocab' }),
			card({ id: 's', kind: 'sentence', suspended: { at: '2026-12-01T00:00:00Z', reason: 'manual' } }),
			card({ id: 'x', kind: 'tone', deckIds: ['gone'] }),
			card({ id: 'n', kind: 'writing' })
		];
		const reviews = [
			...repeats('v', [3, 3, 3]),
			...repeats('s', Array(RETENTION_MIN_REVIEWS).fill(3)),
			...repeats('x', Array(RETENTION_MIN_REVIEWS).fill(3)),
			review({ cardId: 'n', ts: '2026-12-10T08:00:00Z' })
		];
		expect(recallByKind(input(cards, reviews))).toEqual([{ kind: 'vocab', share: null, base: 3 }]);
	});

	it('the window is the 30 learner days ending today', () => {
		const cards = [card({ id: 'v' })];
		const inside = repeats('v', [3], '2026-11-18');
		const outside = [review({ cardId: 'v', ts: '2026-11-17T23:59:00Z', grade: 1 })];
		expect(recallByKind(input(cards, [...inside, ...outside]))).toEqual([{ kind: 'vocab', share: null, base: 1 }]);
	});
});
