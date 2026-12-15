import { IDENTITY_CLOCK } from '#lib/studycore/studyClock.ts';
import { describe, expect, it } from 'vitest';

import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import type { Schedule } from '#lib/studycore/scheduler.ts';
import type { Deck, ReviewEvent, ReviewGrade, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import { WORD_STATES, emptyCounts, wordStateCounts, wordStateShares, wordStateSummary } from './wordStates';
import * as build from '#lib/testing/study.ts';

const NOW = new Date('2026-11-14T12:00:00.000Z');

let seq = 0;
function review(cardId: string, grade: ReviewGrade, ts: string): ReviewEvent {
	seq += 1;
	return build.review({ id: build.eventId(seq), cardId, grade, ts, workspaceId: 7 });
}

function card(id: string, deckIds: string[] = ['general'], kind: StudyCardKind = 'vocab'): StudyCard {
	return build.card({ id, kind, deckIds });
}

function deck(id: string, name: string): Deck {
	return { id, name, createdAt: '2026-01-01T00:00:00.000Z' };
}

function schedule(state: number, stability: number): Schedule {
	return { due: NOW.toISOString(), stability, difficulty: 5, state };
}

describe('wordStateCounts', () => {
	it('is all zero for no cards', () => {
		const result = wordStateCounts([], [], [], NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(result.overall).toEqual(emptyCounts());
		expect(result.decks).toEqual([]);
	});

	it('counts never-reviewed cards as new', () => {
		const result = wordStateCounts([card('a'), card('b')], [], [], NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(result.overall).toEqual({ new: 2, learning: 0, young: 0, mature: 0, mastered: 0, total: 2 });
	});

	it('derives the state from the real FSRS replay', () => {
		const cards = [card('fresh'), card('again'), card('good')];
		const reviews = [review('again', 1, '2026-11-14T10:00:00.000Z'), review('good', 4, '2026-11-01T10:00:00.000Z')];
		const result = wordStateCounts(cards, reviews, [], NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(result.overall.new).toBe(1);
		expect(result.overall.learning).toBe(1);
		// One Easy review moves a card straight into review with a few days of stability.
		expect(result.overall.young).toBe(1);
		expect(result.overall.total).toBe(3);
	});

	it('uses the injected schedule for the 21- and 180-day boundaries (lib/stages)', () => {
		const stabilities: Record<string, number> = { a: 20.99, b: 21, c: 179.99, d: 180 };
		const cards = [card('a'), card('b'), card('c'), card('d')];
		const result = wordStateCounts(cards, [], [], NOW, DEFAULT_W, IDENTITY_CLOCK, (id) =>
			schedule(2, stabilities[id])
		);
		expect(result.overall).toEqual({ new: 0, learning: 0, young: 1, mature: 2, mastered: 1, total: 4 });
	});

	it('lists the five stages of lib/stages in order, with their names', () => {
		expect(WORD_STATES.map((s) => [s.state, s.label])).toEqual([
			['new', 'New'],
			['learning', 'Learning'],
			['young', 'Young'],
			['mature', 'Mature'],
			['mastered', 'Mastered']
		]);
	});

	it('counts vocab cards only', () => {
		const cards = [
			card('v'),
			card('s', ['general'], 'sentence'),
			card('w', ['general'], 'writing'),
			card('t', ['general'], 'tone')
		];
		expect(wordStateCounts(cards, [], [], NOW, DEFAULT_W, IDENTITY_CLOCK).overall.total).toBe(1);
	});

	it('counts a card in several decks once overall and in each deck row', () => {
		const decks = [deck('d1', 'HSK 1'), deck('d2', 'Travel')];
		const cards = [card('a', ['d1', 'd2']), card('b', ['general'])];
		const result = wordStateCounts(cards, [], decks, NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(result.overall.total).toBe(2);
		expect(result.decks.map((row) => [row.id, row.name, row.counts.total])).toEqual([
			['general', 'General', 1],
			['d1', 'HSK 1', 1],
			['d2', 'Travel', 1]
		]);
	});

	it('ignores deleted deck ids, and cards left in no known deck', () => {
		const decks = [deck('d1', 'HSK 1')];
		const cards = [card('a', ['d1', 'gone']), card('orphan', ['gone'])];
		const result = wordStateCounts(cards, [], decks, NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(result.overall.total).toBe(1);
		expect(result.decks.map((row) => row.id)).toEqual(['d1']);
	});

	it('lists user decks even when empty but General only with cards', () => {
		const result = wordStateCounts([], [], [deck('d1', 'Empty')], NOW, DEFAULT_W, IDENTITY_CLOCK);
		expect(result.decks).toEqual([{ id: 'd1', name: 'Empty', counts: emptyCounts() }]);
	});

	it('ignores reviews of cards that no longer exist', () => {
		const result = wordStateCounts(
			[card('a')],
			[review('gone', 3, '2026-11-10T00:00:00.000Z')],
			[],
			NOW,
			DEFAULT_W,
			IDENTITY_CLOCK
		);
		expect(result.overall).toEqual({ new: 1, learning: 0, young: 0, mature: 0, mastered: 0, total: 1 });
	});
});

describe('wordStateShares', () => {
	it('lists the non-empty states in percent, none for zero words', () => {
		expect(wordStateShares(emptyCounts())).toEqual([]);
		expect(wordStateShares({ new: 1, learning: 0, young: 1, mature: 1, mastered: 1, total: 4 })).toEqual([
			{ state: 'new', share: 25 },
			{ state: 'young', share: 25 },
			{ state: 'mature', share: 25 },
			{ state: 'mastered', share: 25 }
		]);
	});
});

describe('wordStateSummary', () => {
	it('describes the counts in words for the bar', () => {
		expect(wordStateSummary({ new: 3, learning: 1, young: 0, mature: 10, mastered: 2, total: 16 })).toBe(
			'16 words: 3 new, 1 learning, 0 young, 10 mature, 2 mastered'
		);
		expect(wordStateSummary({ new: 1, learning: 0, young: 0, mature: 0, mastered: 0, total: 1 })).toBe(
			'1 word: 1 new, 0 learning, 0 young, 0 mature, 0 mastered'
		);
	});
});
