import { describe, expect, it } from 'vitest';

import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { resetReviewId } from '#lib/studycore/reset.ts';
import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import * as build from '#lib/testing/study.ts';
import { cardHistory } from './cardHistory';

describe('cardHistory (#305)', () => {
	it('lists the reviews newest first, with the interval each gave, the ones before a reset marked', () => {
		const reviews = [
			build.review({ id: 'r1', cardId: resetReviewId('c-vocab-1'), ts: '2026-11-01T09:00:00Z', grade: 3 }),
			build.review({ id: 'r2', cardId: 'c-vocab-1', ts: '2026-11-21T09:00:00Z', grade: 1 }),
			build.review({ id: 'r3', cardId: 'c-vocab-1', ts: '2026-11-22T09:00:00Z', grade: 4 }),
			build.review({ id: 'x', cardId: 'c-vocab-2', ts: '2026-11-22T09:00:00Z', grade: 4 })
		];
		const lines = cardHistory('c-vocab-1', reviews, DEFAULT_W, IDENTITY_CLOCK);
		expect(lines.map((l) => [l.id, l.grade, l.beforeReset])).toEqual([
			['r3', 4, false],
			['r2', 1, false],
			['r1', 3, true]
		]);
		expect(lines[0].intervalDays).toBeGreaterThan(lines[1].intervalDays);
	});

	it('is empty for a card never reviewed', () => {
		expect(cardHistory('c-vocab-9', [], DEFAULT_W, IDENTITY_CLOCK)).toEqual([]);
	});
});
