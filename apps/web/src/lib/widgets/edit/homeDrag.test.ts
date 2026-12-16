import { beforeEach, describe, expect, it, vi } from 'vitest';
import { manualTimers } from '#lib/testing/context.ts';
import { LONG_PRESS_MS } from '#lib/ui/longPress.ts';
import type { WidgetDef } from '../types';
import type { Box } from './gridDrag';
import { HomeDrag, type HomeDragHooks } from './homeDrag.svelte.ts';

// Home's edit mode (#493): the pointer drag as a class, with a grid of fixed boxes and plain event objects.
const rect = (b: Box) => ({
	getBoundingClientRect: () => ({ ...b, right: b.left + b.width, bottom: b.top + b.height })
});
// a b
// c c
const BOXES = [
	{ left: 0, top: 0, width: 100, height: 100 },
	{ left: 120, top: 0, width: 100, height: 100 },
	{ left: 0, top: 120, width: 220, height: 100 }
];
const grid = () =>
	({
		...rect({ left: 0, top: 0, width: 220, height: 220 }),
		querySelectorAll: () => BOXES.map(rect)
	}) as unknown as HTMLElement;

const hidden = { id: 'd', title: 'Delta' } as WidgetDef;

function setup(over: Partial<HomeDragHooks> = {}) {
	const timers = manualTimers();
	const hooks = {
		locked: () => false,
		listed: () => ['a', 'b', 'c'],
		onmove: vi.fn(),
		onadd: vi.fn(),
		...over
	};
	const drag = new HomeDrag(hooks, timers);
	drag.grid = grid();
	return { drag, hooks, timers };
}

const capture = vi.fn();
beforeEach(() => capture.mockClear());
function pointer(fields: Partial<Omit<PointerEvent, 'target'>> & { target?: unknown }): PointerEvent {
	const el = { setPointerCapture: capture, closest: () => null };
	return {
		button: 0,
		pointerId: 1,
		pointerType: 'mouse',
		clientX: 0,
		clientY: 0,
		target: el,
		currentTarget: el,
		preventDefault: vi.fn(),
		stopPropagation: vi.fn(),
		...fields
	} as unknown as PointerEvent;
}

describe('HomeDrag', () => {
	it('the handle moves a widget at once; the release drops it where the pointer is', () => {
		const { drag, hooks } = setup();
		drag.grab(pointer({ clientX: 50, clientY: 50 }), 'a');
		expect(drag.drag).toMatchObject({ kind: 'move', id: 'a', from: 0, to: 0 });
		expect(capture).toHaveBeenCalledWith(1);
		drag.pointerMove(pointer({ clientX: 50, clientY: 180 }));
		expect(drag.drag).toMatchObject({ to: 2 });
		drag.pointerUp(pointer({ pointerId: 2 }));
		expect(drag.drag).not.toBeNull();
		drag.pointerUp(pointer({}));
		expect(drag.drag).toBeNull();
		expect(hooks.onmove).toHaveBeenCalledWith('a', 2);
	});

	it('no drag while locked, with one widget, or by another button; Escape and cancel end one without a drop', () => {
		const locked = setup({ locked: () => true });
		locked.drag.grab(pointer({}), 'a');
		expect(locked.drag.drag).toBeNull();
		const single = setup({ listed: () => ['a'] });
		single.drag.grab(pointer({}), 'a');
		expect(single.drag.drag).toBeNull();
		const { drag, hooks } = setup();
		drag.grab(pointer({ button: 2 }), 'a');
		expect(drag.drag).toBeNull();
		drag.grab(pointer({}), 'a');
		const escape = { key: 'Escape', preventDefault: vi.fn() } as unknown as KeyboardEvent;
		drag.keydown(escape);
		expect(drag.drag).toBeNull();
		drag.grab(pointer({}), 'b');
		drag.cancel();
		drag.pointerUp(pointer({}));
		expect(hooks.onmove).not.toHaveBeenCalled();
	});

	it('a hidden widget dragged by mouse is added where it is dropped over the grid, not away from it', () => {
		const { drag, hooks } = setup();
		drag.grabHidden(pointer({ clientX: 600, clientY: 20 }), hidden);
		expect(drag.drag).toMatchObject({ kind: 'add', to: null, x: 600, y: 20 });
		drag.pointerMove(pointer({ clientX: 140, clientY: 50 }));
		expect(drag.drag).toMatchObject({ to: 1, x: 140, y: 50 });
		drag.pointerMove(pointer({ clientX: 600, clientY: 50 }));
		expect(drag.drag).toMatchObject({ to: null });
		drag.pointerUp(pointer({}));
		expect(hooks.onadd).not.toHaveBeenCalled();
		drag.grabHidden(pointer({}), hidden);
		drag.pointerMove(pointer({ clientX: 20, clientY: 50 }));
		drag.pointerUp(pointer({}));
		expect(hooks.onadd).toHaveBeenCalledWith(hidden, 0);
	});

	it('a finger holds first: on a phone card and on a hidden widget away from its handle', () => {
		const { drag, timers } = setup();
		drag.pressStart(pointer({ pointerType: 'touch' }), 'b');
		expect(drag.drag).toBeNull();
		timers.advance(LONG_PRESS_MS);
		expect(drag.drag).toMatchObject({ kind: 'move', id: 'b', from: 1 });
		drag.pointerCancel();
		drag.grabHidden(pointer({ pointerType: 'touch' }), hidden);
		drag.pointerMove(pointer({ pointerType: 'touch', clientY: 60 }));
		timers.advance(LONG_PRESS_MS);
		expect(drag.drag).toBeNull();
		const onGrip = { setPointerCapture: capture, closest: (s: string) => (s === '.grip' ? {} : null) };
		drag.grabHidden(pointer({ pointerType: 'touch', target: onGrip }), hidden);
		expect(drag.drag).toMatchObject({ kind: 'add' });
	});

	it('a mouse, or a press on a button of the card, does not start a long press; dispose drops one held', () => {
		const { drag, timers } = setup();
		drag.pressStart(pointer({ pointerType: 'mouse' }), 'a');
		const onButton = { closest: () => ({}) };
		drag.pressStart(pointer({ pointerType: 'touch', target: onButton }), 'a');
		expect(timers.pending()).toBe(0);
		drag.pressStart(pointer({ pointerType: 'touch' }), 'a');
		drag.dispose();
		timers.advance(LONG_PRESS_MS);
		expect(drag.drag).toBeNull();
	});
});
