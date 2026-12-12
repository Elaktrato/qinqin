import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import { describe, expect, it } from 'vitest';

import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import type { CharRow } from '#lib/api/types.ts';
import type { ReviewEvent, ReviewGrade, StudyCard } from '#lib/studycore/types.ts';
import { characterSummary } from './characterMap';
import * as build from '#lib/testing/study.ts';

const NOW = new Date('2026-11-14T12:00:00.000Z');

function row(i: number, c: string, v?: string[]): CharRow {
	return v === undefined ? { i, c } : { i, c, v };
}

function card(id: string, written?: string): StudyCard {
	return build.card({ id, written });
}

let seq = 0;
function review(cardId: string, grade: ReviewGrade, ts: string): ReviewEvent {
	seq += 1;
	return build.review({ id: build.eventId(seq), cardId, grade, ts });
}

// A long run of Easy reviews: a year-class stability, so the score is learned.
function strongHistory(cardId: string): ReviewEvent[] {
	const days = ['2025-01-01', '2025-01-05', '2025-02-01', '2025-05-01', '2025-11-01', '2026-10-01'];
	return days.map((day) => review(cardId, 4, `${day}T00:00:00.000Z`));
}

describe('characterSummary', () => {
	it('is all not studied and empty without characters or reviews', () => {
		expect(characterSummary([], [], [], NOW, DEFAULT_W, IDENTITY_CLOCK)).toEqual({
			total: 0,
			learned: 0,
			byStage: { none: 0, new: 0, learning: 0, young: 0, mature: 0, mastered: 0 }
		});
		const stats = characterSummary(
			[row(1, '好'), row(2, '人')],
			[card('a', '好人')],
			[],
			NOW,
			DEFAULT_W,
			IDENTITY_CLOCK
		);
		expect(stats.total).toBe(2);
		expect(stats.byStage.none).toBe(2);
		expect(stats.learned).toBe(0);
	});

	it('scores the characters a reviewed card contains', () => {
		const chars = [row(1, '好'), row(2, '人'), row(3, '大')];
		const cards = [card('strong', '好人'), card('weak', '大')];
		const reviews = [...strongHistory('strong'), review('weak', 1, '2026-11-14T10:00:00.000Z')];
		const stats = characterSummary(chars, cards, reviews, NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(stats.total).toBe(3);
		expect(stats.learned).toBe(2);
		expect(stats.byStage.mastered).toBe(2);
		expect(stats.byStage.none + stats.byStage.new).toBe(1);
	});

	it('lets a variant form light its cell (the map rule)', () => {
		const chars = [row(1, '爱', ['愛'])];
		const stats = characterSummary(chars, [card('t', '愛')], strongHistory('t'), NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(stats.learned).toBe(1);
	});

	it('ignores cards without a written snapshot', () => {
		const stats = characterSummary(
			[row(1, '好')],
			[card('legacy')],
			strongHistory('legacy'),
			NOW,
			DEFAULT_W,
			IDENTITY_CLOCK
		);
		expect(stats.byStage.none).toBe(1);
	});
});
