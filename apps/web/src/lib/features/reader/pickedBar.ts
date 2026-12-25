// The selection bar's small rules (PickedBar, LookupController.picked): what is on the bar, how long a press on it
// keeps a selection that went away, and where the focus goes when it closes.
import { focusQuietly } from '#lib/ui/modal.ts';

/** How long after a press on the selection bar a selection that went away keeps the bar (the press took it). */
export const PICKED_PRESS_MS = 1000;

/** Whether an event target is on the selection bar. */
export const inPicked = (t: EventTarget | null): boolean =>
	t instanceof Element && t.closest('[data-picked-bar]') !== null;

/**
 * leaveBar is what `picked` becomes when the bar goes (null): a focus on the bar moves to `paragraph` (not a tab
 * stop) first, so it is not lost with the bar.
 */
export function leaveBar(picked: unknown, paragraph: HTMLElement | null): null {
	if (picked && paragraph && inPicked(document.activeElement)) focusQuietly(paragraph);
	return null;
}
