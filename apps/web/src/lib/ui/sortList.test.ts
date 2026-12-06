import { describe, expect, it } from 'vitest';
import { dropIndex, previewOrder } from './sortList';

// The drag of SortList (#366, #397, #398): where a dragged row lands, from the pointer and the other rows' middles.
describe('dropIndex', () => {
	// Three rows of 50px: middles at 25, 75, 125.
	const mids = [25, 75, 125];
	it('stays put while the pointer is between its neighbours’ middles', () => {
		expect(dropIndex(60, mids, 1)).toBe(1);
		expect(dropIndex(110, mids, 1)).toBe(1);
	});
	it('passes a neighbour once the pointer crosses its middle', () => {
		expect(dropIndex(20, mids, 1)).toBe(0);
		expect(dropIndex(130, mids, 1)).toBe(2);
		expect(dropIndex(130, mids, 0)).toBe(2);
		expect(dropIndex(-500, mids, 2)).toBe(0);
	});
	it('one row cannot move', () => {
		expect(dropIndex(900, [25], 0)).toBe(0);
	});
});

describe('previewOrder', () => {
	it('shows the list as it will be after the drop', () => {
		expect(previewOrder(['a', 'b', 'c'], 0, 2)).toEqual(['b', 'c', 'a']);
		expect(previewOrder(['a', 'b', 'c'], 2, 0)).toEqual(['c', 'a', 'b']);
		expect(previewOrder(['a', 'b', 'c'], 1, 1)).toEqual(['a', 'b', 'c']);
	});
	it('an index out of range changes nothing', () => {
		expect(previewOrder(['a', 'b'], 5, 0)).toEqual(['a', 'b']);
	});
});
