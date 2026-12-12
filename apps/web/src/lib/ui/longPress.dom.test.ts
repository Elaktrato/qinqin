// The long press (v0.11.0 design §12, SessionMenu board): touch, mouse and keyboard reach the same menu.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { LONG_PRESS_MS, LONG_PRESS_SLOP, longPress } from './longPress';

function pointer(
	type: string,
	init: { x?: number; y?: number; id?: number; kind?: string; button?: number } = {}
): Event {
	const event = new Event(type, { bubbles: true, cancelable: true });
	Object.assign(event, {
		clientX: init.x ?? 10,
		clientY: init.y ?? 10,
		pointerId: init.id ?? 1,
		pointerType: init.kind ?? 'touch',
		button: init.button ?? 0,
		isPrimary: true
	});
	return event;
}

describe('longPress', () => {
	let node: HTMLElement;
	let onpress: ReturnType<typeof vi.fn<(source: 'pointer' | 'keyboard') => void>>;
	let action: ReturnType<typeof longPress>;

	beforeEach(() => {
		vi.useFakeTimers();
		node = document.createElement('div');
		node.tabIndex = 0;
		document.body.append(node);
		onpress = vi.fn();
		action = longPress(node, { onpress });
	});
	afterEach(() => {
		action.destroy?.();
		node.remove();
		vi.useRealTimers();
	});

	it('a touch held for the time opens it; a shorter one does not', () => {
		node.dispatchEvent(pointer('pointerdown'));
		vi.advanceTimersByTime(LONG_PRESS_MS - 1);
		node.dispatchEvent(pointer('pointerup'));
		expect(onpress).not.toHaveBeenCalled();
		node.dispatchEvent(pointer('pointerdown'));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		expect(onpress).toHaveBeenCalledWith('pointer');
	});

	it('a mouse hold with the main button opens it; another button does not', () => {
		node.dispatchEvent(pointer('pointerdown', { kind: 'mouse', button: 2 }));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		expect(onpress).not.toHaveBeenCalled();
		node.dispatchEvent(pointer('pointerdown', { kind: 'mouse' }));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		expect(onpress).toHaveBeenCalledTimes(1);
	});

	it('moving further than the slop (a scroll or a drag) cancels it', () => {
		node.dispatchEvent(pointer('pointerdown'));
		node.dispatchEvent(pointer('pointermove', { x: 10 + LONG_PRESS_SLOP + 1 }));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		expect(onpress).not.toHaveBeenCalled();
		node.dispatchEvent(pointer('pointerdown'));
		node.dispatchEvent(pointer('pointermove', { x: 10 + LONG_PRESS_SLOP - 1 }));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		expect(onpress).toHaveBeenCalledTimes(1);
	});

	it('the click after a held press is swallowed; an ordinary click is not', () => {
		const clicked = vi.fn();
		node.addEventListener('click', clicked);
		node.dispatchEvent(pointer('pointerdown'));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		node.dispatchEvent(pointer('pointerup'));
		node.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }));
		expect(clicked).not.toHaveBeenCalled();
		node.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }));
		expect(clicked).toHaveBeenCalledTimes(1);
	});

	it('the context-menu key and Shift+F10 open it from the keyboard; the browser menu is not shown', () => {
		const menu = new KeyboardEvent('keydown', { key: 'ContextMenu', bubbles: true, cancelable: true });
		node.dispatchEvent(menu);
		expect(menu.defaultPrevented).toBe(true);
		node.dispatchEvent(
			new KeyboardEvent('keydown', { key: 'F10', shiftKey: true, bubbles: true, cancelable: true })
		);
		node.dispatchEvent(new KeyboardEvent('keydown', { key: 'F10', bubbles: true, cancelable: true }));
		expect(onpress.mock.calls).toEqual([['keyboard'], ['keyboard']]);
	});

	it('the contextmenu event of the press (a phone long tap, a right click) opens it once', () => {
		const event = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
		node.dispatchEvent(event);
		expect(event.defaultPrevented).toBe(true);
		expect(onpress).toHaveBeenCalledTimes(1);
		// A long touch fires both the timer and contextmenu: one menu.
		node.dispatchEvent(pointer('pointerdown'));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		node.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }));
		expect(onpress).toHaveBeenCalledTimes(2);
	});

	it('a press inside a text field is left alone; disabled does nothing', () => {
		const input = document.createElement('input');
		node.append(input);
		input.dispatchEvent(pointer('pointerdown'));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ContextMenu', bubbles: true, cancelable: true }));
		expect(onpress).not.toHaveBeenCalled();
		action.update?.({ onpress, disabled: true });
		node.dispatchEvent(pointer('pointerdown'));
		vi.advanceTimersByTime(LONG_PRESS_MS);
		expect(onpress).not.toHaveBeenCalled();
	});
});
