import { describe, expect, it } from 'vitest';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import { cardScore } from '#lib/studycore/mastery.ts';
import { scheduleFor } from '#lib/studycore/scheduler.ts';
import { charStage, wordStage } from '#lib/stages/stages.ts';
import * as build from '#lib/testing/study.ts';
import type { StudyDaysView } from '#lib/studycore/currentContext.ts';
import { studyDay } from '#lib/time/studyDay.ts';
import { entryRing, masteryIndex, NOT_STUDIED } from './entryMastery';

const NOW = new Date('2026-06-01T00:00:00Z');

describe('masteryIndex', () => {
	const cards = [
		build.card({ id: 'w1', entryId: 10, written: '故乡' }),
		build.card({ id: 'w2', entryId: 11, written: '故事' }),
		build.card({ id: 'c1', entryId: 20, written: '故', entryKind: 'character' })
	];
	const reviews = [...build.strongReviews('w1'), build.review({ cardId: 'c1', ts: '2026-05-01T00:00:00Z' })];
	const index = masteryIndex({ cards, reviews }, NOW, DEFAULT_W, IDENTITY_CLOCK, [
		{ id: 10, kind: 'word', written: '故乡' },
		{ id: 11, kind: 'word', written: '故事' },
		{ id: 12, kind: 'word', written: '古巷' },
		{ id: 20, kind: 'character', written: '故' },
		{ id: 21, kind: 'character', written: '乡' },
		{ id: 22, kind: 'character', written: '古' }
	]);

	it('a word: its vocab card through the stage module (wordStage) and its card score', () => {
		const schedule = scheduleFor('w1', reviews, NOW, DEFAULT_W, IDENTITY_CLOCK)!;
		expect(index.get(10)).toEqual({ value: cardScore(schedule.stability), stage: wordStage(schedule) });
	});

	it('a word with a card never reviewed is New at 0; a word without a card is not studied', () => {
		expect(index.get(11)).toEqual({ value: 0, stage: 'new' });
		expect(index.get(12)).toEqual({ value: 0, stage: 'none' });
	});

	it('a character: the mastery score of every card containing it, as on the character map', () => {
		const gu = index.get(20)!;
		expect(gu.value).toBeGreaterThan(0);
		expect(gu.stage).toBe(charStage(gu.value));
		// 乡 is only in 故乡 (strong): it is scored too.
		expect(index.get(21)!.value).toBeGreaterThan(gu.value);
		expect(index.get(22)).toEqual({ value: 0, stage: 'none' });
	});
});

describe('entryRing', () => {
	const days: StudyDaysView = {
		day: () => studyDay([{ zone: 'UTC', from: null }]),
		effectiveHistory: () => [{ zone: 'UTC', from: null }],
		onChange: () => () => {}
	};
	const cards = [build.card({ id: 'w1', entryId: 10, written: '故乡' })];
	const reviews = build.strongReviews('w1');

	it('is the ring masteryIndex gives the entry at the given time', () => {
		const ring = entryRing(build.history({ cards, reviews }), days, 1, NOW.getTime(), {
			id: 10,
			kind: 'word',
			written: '故乡'
		});
		const schedule = scheduleFor('w1', reviews, NOW, DEFAULT_W, IDENTITY_CLOCK)!;
		expect(ring).toEqual({ value: cardScore(schedule.stability), stage: wordStage(schedule) });
	});

	it('an entry without a card is not studied', () => {
		expect(
			entryRing(build.history({ cards }), days, 1, NOW.getTime(), { id: 11, kind: 'word', written: '故事' })
		).toBe(NOT_STUDIED);
	});
});
