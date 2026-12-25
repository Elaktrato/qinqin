// The selection bar's small rules (PickedBar, LookupController.picked): what is on the bar, how long a press on it
// keeps a selection that went away, and where the focus goes when it closes.
import { untrack } from 'svelte';
import { focusQuietly } from '#lib/ui/modal.ts';

/** How long after a press on the selection bar a selection that went away keeps the bar (the press took it). */
export const PICKED_PRESS_MS = 1000;

/** Whether an event target is on the selection bar. */
export const inPicked = (t: EventTarget | null): boolean =>
	t instanceof Element && t.closest('[data-picked-bar]') !== null;

/**
 * leaveBar is what `picked` becomes when the bar goes (null): a focus on the bar moves to `paragraph` (not a tab
 * stop) first, so it is not lost with the bar. `picked` is read untracked: effects close the lookup, and must not
 * come to depend on the bar.
 */
export function leaveBar(picked: () => unknown, paragraph: HTMLElement | null): null {
	if (untrack(picked) && paragraph && inPicked(document.activeElement)) focusQuietly(paragraph);
	return null;
}

/** Whether two spans are the same place (a selection read again). */
export function samePlace(
	a: { p: number; start: number; end: number } | undefined,
	b: { p: number; start: number; end: number }
): boolean {
	return a !== undefined && a.p === b.p && a.start === b.start && a.end === b.end;
}
