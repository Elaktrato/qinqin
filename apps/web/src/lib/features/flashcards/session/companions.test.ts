import { describe, expect, it } from 'vitest';

import { COMPANION_PREFIX, isCompanionId, planCompanions } from './companions';
import { studyDay } from '#lib/time/studyDay.ts';
import type { StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import * as build from '#lib/testing/study.ts';

function card(
	id: string,
	kind: StudyCardKind,
	entryId: number,
	opts: { deckIds?: string[]; createdAt?: string; written?: string | null } = {}
): StudyCard {
	const written = opts.written === null ? undefined : (opts.written ?? `w${entryId}`);
	return build.card({ id, kind, entryId, deckIds: opts.deckIds, createdAt: opts.createdAt, written });
}

describe('planCompanions', () => {
	const cards = [
		card('a', 'vocab', 1, { createdAt: '2026-01-01T00:00:00.000Z' }),
		card('b', 'vocab', 2, { createdAt: '2026-01-02T00:00:00.000Z' }),
		card('c', 'vocab', 3, { createdAt: '2026-01-03T00:00:00.000Z' })
	];
	const base = {
		cards,
		kinds: ['sentence'] as StudyCardKind[],
		deckIds: ['general'],
		newBudget: 10
	};

	it('plans one virtual item per vocab card, ordered by createdAt', () => {
		const items = planCompanions({ ...base, cards: [...cards].reverse() });
		expect(items.map((i) => i.cardId)).toEqual([
			'companion:sentence:1',
			'companion:sentence:2',
			'companion:sentence:3'
		]);
		expect(items[0]).toEqual({
			cardId: 'companion:sentence:1',
			kind: 'sentence',
			entryId: 1,
			written: 'w1',
			deckIds: ['general'],
			virtual: true
		});
	});

	it('skips vocab cards that already have the kind', () => {
		const items = planCompanions({ ...base, cards: [...cards, card('s2', 'sentence', 2)] });
		expect(items.map((i) => i.entryId)).toEqual([1, 3]);
	});

	it('no longer plans a companion once its card exists', () => {
		expect(planCompanions(base).map((i) => i.entryId)).toEqual([1, 2, 3]);
		const after = [...cards, card('s1', 'sentence', 1)];
		expect(planCompanions({ ...base, cards: after }).map((i) => i.entryId)).toEqual([2, 3]);
	});

	it('respects the deck filter', () => {
		const scoped = [...cards, card('d', 'vocab', 4, { deckIds: ['other'] })];
		expect(planCompanions({ ...base, cards: scoped }).map((i) => i.entryId)).toEqual([1, 2, 3]);
		expect(planCompanions({ ...base, cards: scoped, deckIds: ['other'] }).map((i) => i.entryId)).toEqual([4]);
	});

	it('respects the new budget', () => {
		expect(planCompanions({ ...base, newBudget: 2 })).toHaveLength(2);
		expect(planCompanions({ ...base, newBudget: 0 })).toEqual([]);
		expect(planCompanions({ ...base, newBudget: -3 })).toEqual([]);
	});

	it('round-robins kinds within the budget', () => {
		const items = planCompanions({
			...base,
			kinds: ['sentence', 'writing', 'tone'],
			newBudget: 4
		});
		expect(items.map((i) => i.cardId)).toEqual([
			'companion:sentence:1',
			'companion:writing:1',
			'companion:tone:1',
			'companion:sentence:2'
		]);
	});

	it('ignores vocab as a companion kind and kinds not requested', () => {
		expect(planCompanions({ ...base, kinds: ['vocab'] })).toEqual([]);
		const items = planCompanions({ ...base, kinds: ['tone'] });
		expect(items.every((i) => i.kind === 'tone')).toBe(true);
	});

	it('is empty for an empty kind list', () => {
		expect(planCompanions({ ...base, kinds: [] })).toEqual([]);
	});

	it('plans Round 1 vocab cards that have no written snapshot', () => {
		const items = planCompanions({
			...base,
			cards: [card('x', 'vocab', 9, { written: null }), ...cards]
		});
		expect(items.map((i) => i.entryId)).toEqual([1, 9, 2, 3]);
		expect(items[1].written).toBeUndefined();
		expect('written' in items[1]).toBe(false);
	});

	it('does not plan from non-vocab cards', () => {
		expect(planCompanions({ ...base, cards: [card('s', 'sentence', 7)] })).toEqual([]);
	});
});

describe('isCompanionId', () => {
	it('recognises the prefix', () => {
		expect(COMPANION_PREFIX).toBe('companion:');
		expect(isCompanionId('companion:tone:5')).toBe(true);
		expect(isCompanionId('01JABC')).toBe(false);
	});
});

describe('planCompanions for character cards', () => {
	const chars: StudyCard[] = [{ ...card('a', 'vocab', 1), entryKind: 'character' }];
	const base = {
		cards: chars,
		kinds: ['sentence', 'writing', 'tone'] as StudyCardKind[],
		deckIds: ['general'],
		newBudget: 10
	};
	const day = studyDay([]);
	const rev = (ts: string) => ({
		id: ts,
		workspaceId: 1,
		device: 'd',
		ts,
		type: 'review' as const,
		payload: { cardId: 'a', mode: 'vocab' as const, grade: 4 as const }
	});

	it('plans the word salad and the tone, and no writing before an earlier-day review', () => {
		expect(planCompanions(base).map((i) => i.cardId)).toEqual(['companion:sentence:1', 'companion:tone:1']);
		expect(
			planCompanions({
				...base,
				studyDay: day,
				now: Date.parse('2026-03-01T10:00:00Z'),
				reviews: [rev('2026-03-01T08:00:00Z')]
			}).map((i) => i.kind)
		).toEqual(['sentence', 'tone']);
	});

	it('plans one writing card once the vocab card was first reviewed on an earlier day', () => {
		const items = planCompanions({
			...base,
			studyDay: day,
			now: Date.parse('2026-03-02T00:10:00Z'),
			reviews: [rev('2026-03-01T23:30:00Z')]
		});
		expect(items.map((i) => i.cardId)).toEqual(['companion:sentence:1', 'companion:writing:1', 'companion:tone:1']);
	});

	it('plans the cloze of a deck that has it on, never reverse, listening, dictation or speaking', () => {
		const items = planCompanions({
			...base,
			kinds: ['reverse', 'cloze', 'listening', 'dictation', 'speaking'] as StudyCardKind[],
			deckSettings: {
				general: {
					deckId: 'general',
					cardTypes: ['reverse', 'cloze', 'listening', 'dictation', 'speaking'],
					extra: {}
				}
			} as never
		});
		expect(items.map((i) => i.cardId)).toEqual(['companion:cloze:1']);
		// A character with no sentence: the eligibility index rules its cloze out.
		expect(
			planCompanions({
				...base,
				kinds: ['cloze'] as StudyCardKind[],
				skip: new Set(['cloze:1']),
				deckSettings: { general: { deckId: 'general', cardTypes: ['cloze'], extra: {} } } as never
			})
		).toEqual([]);
	});

	it('leaves cards without the snapshot as before', () => {
		const old = [card('b', 'vocab', 2)];
		expect(planCompanions({ ...base, cards: old }).map((i) => i.kind)).toEqual(['sentence', 'writing', 'tone']);
	});
});

describe('planCompanions offline', () => {
	const cards = [card('a', 'vocab', 1), card('b', 'vocab', 2)];

	it('plans no virtual item of any kind: creating a card is a plugin-data write', () => {
		const base = {
			cards,
			kinds: ['sentence', 'writing', 'tone', 'reverse', 'cloze'] as StudyCardKind[],
			deckIds: ['general'],
			newBudget: 50,
			deckSettings: { general: { reverse: true, cloze: true } } as never
		};
		expect(planCompanions({ ...base }).length).toBeGreaterThan(0);
		expect(planCompanions({ ...base, offline: true })).toEqual([]);
	});
});
