import { describe, expect, it } from 'vitest';
import * as build from '#lib/testing/study.ts';
import { decksContaining, entryDeckState } from './decks';

const cards = [
	build.card({ id: 'a', entryId: 5, deckIds: ['d1', 'd2'] }),
	build.card({ id: 'b', entryId: 5, deckIds: ['d2', 'd3'] }),
	build.card({ id: 'c', entryId: 6, deckIds: ['d4'] })
];

describe('decksContaining', () => {
	it('counts the distinct decks holding a card of the entry', () => {
		expect(decksContaining({ cards }, 5)).toBe(3);
		expect(decksContaining({ cards }, 7)).toBe(0);
	});
});

describe('entryDeckState', () => {
	it('gives the deck count and whether the entry is marked known', () => {
		expect(entryDeckState({ cards, known: [6, 5] }, 5)).toEqual({ inDecks: 3, known: true });
		expect(entryDeckState({ cards, known: [6] }, 5)).toEqual({ inDecks: 3, known: false });
	});

	it('no known rows: not known', () => {
		expect(entryDeckState({ cards }, 6)).toEqual({ inDecks: 1, known: false });
	});
});
