// The arithmetic of Home's edit mode (#493) that needs no DOM: where a moved or added widget lands, which button keeps
// focus after a move, where Undo puts a removed widget back, the heatmap layouts' names, and the waits of Done.
import type { MessageKey } from '#lib/i18n/index.ts';
import { editableLayout } from '../editor';
import type { HeatmapLayout } from '../options';
import type { HomeSection } from './homeSection.ts';

/** A place in a list of `count`: index held to 0 … count - 1. */
export function clampSlot(index: number, count: number): number {
	return Math.max(0, Math.min(count - 1, index));
}

/**
 * The button that keeps focus after Move up (-1) or Move down (1) put a widget at `at` of `count`: the one pressed,
 * or the other one once the widget reached the end it moved to (the pressed one is disabled there).
 */
export function focusAfterMove(viaButton: -1 | 1, at: number, count: number): 'up' | 'down' {
	const atEnd = viaButton === -1 ? at === 0 : at === count - 1;
	return (viaButton === -1) !== atEnd ? 'up' : 'down';
}

/**
 * What Undo offers after a removal. `index`: the widget's slot in the whole stored layout (ids of other workspaces and
 * switched-off features too); `section`: a part outside the grid was taken off instead (it comes back to its own place).
 */
export interface UndoEntry {
	message: string;
	id: string;
	title: string;
	index: number;
	section?: HomeSection;
}

/** The stored layout with `id` back into its exact slot; anything changed since keeps its place. */
export function restoreAt(stored: readonly string[] | null, id: string, index: number): string[] {
	const ids = editableLayout(stored).filter((other) => other !== id);
	ids.splice(Math.max(0, Math.min(ids.length, index)), 0, id);
	return ids;
}

export const HEATMAP_LAYOUT_TEXT: Record<HeatmapLayout, MessageKey> = {
	garden: 'settings.home.layout.garden',
	month: 'settings.home.layout.month',
	week: 'settings.home.layout.week'
};

/** Promises that wait for saves under way: `wait` resolves at once when nothing is saving, else at the next `release`. */
export class SaveWaiters {
	#waiting: (() => void)[] = [];

	wait(saving: boolean): Promise<void> {
		if (!saving) return Promise.resolve();
		return new Promise((resolve) => this.#waiting.push(resolve));
	}

	/** Nothing saves any more: every wait resolves. */
	release(): void {
		const waiting = this.#waiting;
		this.#waiting = [];
		for (const resolve of waiting) resolve();
	}
}
