import { describe, expect, it } from 'vitest';
import { DEFAULT_LAYOUT } from '../layout';
import { HEATMAP_LAYOUTS } from '../options';
import { HEATMAP_LAYOUT_TEXT, SaveWaiters, clampSlot, focusAfterMove, restoreAt } from './homeEdits';

// Home's edit mode (#493): the arithmetic behind its buttons, Undo and Done.
describe('clampSlot', () => {
	it('holds a place within the list', () => {
		expect(clampSlot(-1, 3)).toBe(0);
		expect(clampSlot(1, 3)).toBe(1);
		expect(clampSlot(3, 3)).toBe(2);
	});
});

describe('focusAfterMove', () => {
	it('keeps focus on the button pressed, or on the other one at the end it reached', () => {
		expect(focusAfterMove(-1, 1, 3)).toBe('up');
		expect(focusAfterMove(-1, 0, 3)).toBe('down');
		expect(focusAfterMove(1, 1, 3)).toBe('down');
		expect(focusAfterMove(1, 2, 3)).toBe('up');
	});
});

describe('restoreAt', () => {
	it('puts a removed widget back into its exact slot; what changed since keeps its place', () => {
		expect(restoreAt(['a', 'c'], 'b', 1)).toEqual(['a', 'b', 'c']);
		expect(restoreAt(['c', 'a'], 'b', 1)).toEqual(['c', 'b', 'a']);
		expect(restoreAt(['a'], 'b', 5)).toEqual(['a', 'b']);
		expect(restoreAt(['a', 'b'], 'b', 0)).toEqual(['b', 'a']);
	});

	it('builds on the default layout when nothing is stored', () => {
		expect(restoreAt(null, 'x', 0)).toEqual(['x', ...DEFAULT_LAYOUT]);
	});
});

describe('HEATMAP_LAYOUT_TEXT', () => {
	it('names every heatmap layout', () => {
		expect(Object.keys(HEATMAP_LAYOUT_TEXT).sort()).toEqual([...HEATMAP_LAYOUTS].sort());
	});
});

describe('SaveWaiters', () => {
	it('resolves at once when nothing saves, else at the next release, every wait once', async () => {
		const waiters = new SaveWaiters();
		const order: string[] = [];
		await waiters.wait(false).then(() => order.push('idle'));
		const first = waiters.wait(true).then(() => order.push('first'));
		const second = waiters.wait(true).then(() => order.push('second'));
		await Promise.resolve();
		expect(order).toEqual(['idle']);
		waiters.release();
		await Promise.all([first, second]);
		expect(order).toEqual(['idle', 'first', 'second']);
		waiters.release();
		expect(order).toHaveLength(3);
	});
});
