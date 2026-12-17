import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/group-board/api.json';
import type { Board, BoardPerson } from '#lib/api/groupBoard.ts';
import { amountOf, MEASURES, ordered, shareOf } from './board';

const board = fixture.board.answer as Board;
const off = fixture.offBoard.answer as Board;

describe('group board (docs/contracts/group-board/api.json)', () => {
	it('names the contract measures', () => {
		expect(MEASURES).toEqual(fixture.measures);
	});

	it('decodes the answers', () => {
		expect(board.people).toHaveLength(3);
		expect(off.people).toEqual([]);
		expect(off.on).toBe(false);
	});

	it('orders by the rank of a measure, the unranked last', () => {
		expect(ordered(board.people, 'reviews').map((p) => p.username)).toEqual(['ann', 'ben', 'cat']);
		expect(ordered(board.people, 'minutes').map((p) => p.username)).toEqual(['ben', 'ann', 'cat']);
		// A shared rank orders by name.
		expect(ordered(board.people, 'days').map((p) => p.username)).toEqual(['ann', 'ben', 'cat']);
	});

	it('reads the amount and the bar share', () => {
		const [ann, ben, cat] = board.people as [BoardPerson, BoardPerson, BoardPerson];
		expect(amountOf(ann, 'reviews')).toBe(310);
		expect(amountOf(ben, 'minutes')).toBe(61);
		expect(shareOf(ann, board.people, 'reviews')).toBe(1);
		expect(shareOf(ann, board.people, 'days')).toBeCloseTo(4 / 7);
		expect(shareOf(cat, [cat], 'reviews')).toBe(0);
	});
});
