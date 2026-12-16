import { describe, expect, it, vi } from 'vitest';
import { manualTimers } from '#lib/testing/context.ts';
import { LONG_PRESS_MS, LONG_PRESS_SLOP } from '#lib/ui/longPress.ts';
import { PressHold } from './pressHold';

// Home's edit mode (#493): a finger held still starts a drag; moving first is a scroll.
describe('PressHold', () => {
	it('begins once the press was held long enough, once', () => {
		const timers = manualTimers();
		const press = new PressHold(timers);
		const begin = vi.fn();
		press.hold(1, 10, 10, begin);
		expect(press.pending).toBe(true);
		timers.advance(LONG_PRESS_MS - 1);
		expect(begin).not.toHaveBeenCalled();
		timers.advance(1);
		expect(begin).toHaveBeenCalledOnce();
		expect(press.pending).toBe(false);
		timers.advance(LONG_PRESS_MS);
		expect(begin).toHaveBeenCalledOnce();
	});

	it('a move of its pointer is its own: within the slop it holds on, beyond it the press is dropped', () => {
		const timers = manualTimers();
		const press = new PressHold(timers);
		const begin = vi.fn();
		press.hold(1, 10, 10, begin);
		expect(press.move(2, 500, 500)).toBe(false);
		expect(press.move(1, 10 + LONG_PRESS_SLOP, 10)).toBe(true);
		expect(press.pending).toBe(true);
		expect(press.move(1, 10 + LONG_PRESS_SLOP + 1, 10)).toBe(true);
		expect(press.pending).toBe(false);
		expect(timers.pending()).toBe(0);
		expect(press.move(1, 10, 10)).toBe(false);
		timers.advance(LONG_PRESS_MS);
		expect(begin).not.toHaveBeenCalled();
	});

	it('a release of its pointer, a clear or a new press drops it', () => {
		const timers = manualTimers();
		const press = new PressHold(timers);
		const first = vi.fn();
		const second = vi.fn();
		press.hold(1, 0, 0, first);
		press.release(2);
		expect(press.pending).toBe(true);
		press.release(1);
		expect(press.pending).toBe(false);
		press.hold(3, 0, 0, first);
		press.hold(4, 0, 0, second);
		expect(timers.pending()).toBe(1);
		timers.advance(LONG_PRESS_MS);
		expect(first).not.toHaveBeenCalled();
		expect(second).toHaveBeenCalledOnce();
		press.hold(5, 0, 0, first);
		press.clear();
		timers.advance(LONG_PRESS_MS);
		expect(first).not.toHaveBeenCalled();
	});
});
