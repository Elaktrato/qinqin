import { describe, expect, it } from 'vitest';
import { insertIndex, nearestIndex, type Box } from './gridDrag';

// Home's edit mode (#493): where a widget dragged in the two-column grid lands, from the pointer and the boxes the
// widgets had when the drag began.
const box = (left: number, top: number, width = 100, height = 100): Box => ({ left, top, width, height });
// a b
// c c   (c spans the row)
const grid = [box(0, 0), box(120, 0), box(0, 120, 220)];

describe('nearestIndex', () => {
	it('is the box under the pointer', () => {
		expect(nearestIndex(50, 50, grid)).toBe(0);
		expect(nearestIndex(170, 40, grid)).toBe(1);
		expect(nearestIndex(200, 200, grid)).toBe(2);
	});
	it('outside every box: the nearest one', () => {
		expect(nearestIndex(500, 10, grid)).toBe(1);
		expect(nearestIndex(-40, 400, grid)).toBe(2);
	});
	it('no boxes: -1', () => {
		expect(nearestIndex(0, 0, [])).toBe(-1);
	});
});

describe('insertIndex', () => {
	it('before a box when the pointer is in its first half, after it in its second', () => {
		expect(insertIndex(20, 50, grid)).toBe(0);
		expect(insertIndex(80, 50, grid)).toBe(1);
		expect(insertIndex(140, 50, grid)).toBe(1);
		expect(insertIndex(210, 50, grid)).toBe(2);
	});
	it('below the last box: the end; above the first: the start', () => {
		expect(insertIndex(50, 400, grid)).toBe(3);
		expect(insertIndex(50, -40, grid)).toBe(0);
	});
	it('an empty grid takes it at 0', () => {
		expect(insertIndex(10, 10, [])).toBe(0);
	});
});
