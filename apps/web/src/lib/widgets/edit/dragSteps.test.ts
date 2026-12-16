import { describe, expect, it } from 'vitest';
import type { WidgetDef } from '../types';
import { NEAR, dropOf, followPointer, nearArea } from './dragSteps';
import type { Box } from './gridDrag';
import type { Drag } from './homeWidgetsView';

// Home's edit mode (#493): the drag between pointer events, without a pointer.
const box = (left: number, top: number, width = 100, height = 100): Box => ({ left, top, width, height });
// a b
// c c   (c spans the row)
const boxes = [box(0, 0), box(120, 0), box(0, 120, 220)];
const area = box(0, 0, 220, 220);
const hidden = { id: 'd', title: 'Delta' } as WidgetDef;

const moving = (to = 0): Drag => ({ kind: 'move', id: 'a', from: 0, to, pointer: 1, boxes, origin: area });
const adding = (to: number | null = null, at: Box | null = area): Drag => ({
	kind: 'add',
	widget: hidden,
	to,
	pointer: 2,
	boxes,
	area: at,
	origin: at,
	x: 0,
	y: 0
});

describe('nearArea', () => {
	it('is the grid and NEAR px around it; an empty grid counts as 1 px high', () => {
		expect(nearArea(area, 100, 100)).toBe(true);
		expect(nearArea(area, -NEAR, 220 + NEAR)).toBe(true);
		expect(nearArea(area, -NEAR - 1, 0)).toBe(false);
		expect(nearArea(area, 0, 220 + NEAR + 1)).toBe(false);
		expect(nearArea(box(0, 0, 200, 0), 0, 1 + NEAR)).toBe(true);
		expect(nearArea(box(0, 0, 200, 0), 0, 2 + NEAR)).toBe(false);
		expect(nearArea(null, 0, 0)).toBe(false);
	});
});

describe('followPointer', () => {
	it('moves a widget to the nearest place; the same drag while it keeps its place', () => {
		const drag = moving();
		expect(followPointer(drag, { x: 50, y: 50 }, { x: 0, y: 0 })).toBe(drag);
		expect(followPointer(drag, { x: 170, y: 50 }, { x: 0, y: 0 })).toMatchObject({ kind: 'move', to: 1 });
		expect(followPointer(drag, { x: 100, y: 400 }, { x: 0, y: 0 })).toMatchObject({ to: 2 });
	});

	it('without boxes a moved widget stays', () => {
		const drag: Drag = { ...moving(), boxes: [] };
		expect(followPointer(drag, { x: 50, y: 50 }, { x: 0, y: 0 })).toBe(drag);
	});

	it('an added widget goes where it would be inserted near the grid, nowhere away from it; the chip follows', () => {
		expect(followPointer(adding(), { x: 80, y: 50 }, { x: 300, y: 400 })).toMatchObject({ to: 1, x: 300, y: 400 });
		expect(followPointer(adding(1), { x: 600, y: 50 }, { x: 600, y: 50 })).toMatchObject({ to: null, x: 600 });
		expect(followPointer(adding(null, null), { x: 10, y: 10 }, { x: 10, y: 10 })).toMatchObject({ to: null });
	});
});

describe('dropOf', () => {
	it('a moved widget that changed place moves; one back at its own does nothing', () => {
		expect(dropOf(moving(2))).toEqual({ kind: 'move', id: 'a', to: 2 });
		expect(dropOf(moving(0))).toBeNull();
	});

	it('an added widget over the grid is added; one dropped away from it is not', () => {
		expect(dropOf(adding(0))).toEqual({ kind: 'add', widget: hidden, to: 0 });
		expect(dropOf(adding(null))).toBeNull();
	});
});
