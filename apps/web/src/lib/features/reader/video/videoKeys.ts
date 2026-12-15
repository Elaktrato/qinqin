// The video page's keys (#554): the shortcut registry's scope `video` (docs/contracts/shortcuts/), so the learner's
// own keys apply and the `?` list shows them. A focused button, switch, radio or link keeps Space and Enter (they
// press it); the video element does not, so the page's keys stay the same wherever the video has the focus.
import type { KeyEventLike } from '#lib/shortcuts/keys.ts';

export type VideoAction =
	'play' | 'previous' | 'next' | 'replay' | 'pauseAfter' | 'second' | 'loop' | 'speed' | 'fullScreen';

const ACTIONS: readonly [string, VideoAction][] = [
	['video.play', 'play'],
	['video.previous', 'previous'],
	['video.next', 'next'],
	['video.replay', 'replay'],
	['video.pauseAfter', 'pauseAfter'],
	['video.second', 'second'],
	['video.loop', 'loop'],
	['video.speed', 'speed'],
	['video.fullScreen', 'fullScreen']
];

const PRESSES = new Set(['BUTTON', 'A', 'SUMMARY', 'SELECT']);
const PRESS_ROLES = new Set(['button', 'switch', 'radio', 'checkbox', 'link', 'menuitem', 'tab']);

/** A control that Space or Enter presses: the key is its own, not the page's. */
function pressable(target: unknown): boolean {
	if (typeof target !== 'object' || target === null) return false;
	const el = target as { tagName?: unknown; getAttribute?: (name: string) => string | null };
	const tag = typeof el.tagName === 'string' ? el.tagName.toUpperCase() : '';
	const role = typeof el.getAttribute === 'function' ? el.getAttribute('role') : null;
	return PRESSES.has(tag) || (role !== null && PRESS_ROLES.has(role));
}

/** videoKeyAction: the player's action for a key press, or null (not one of its keys, or the control's own key). */
export function videoKeyAction(e: KeyEventLike, matches: (id: string, e: KeyEventLike) => boolean): VideoAction | null {
	if ((e.key === ' ' || e.key === 'Enter') && pressable(e.target)) return null;
	for (const [id, action] of ACTIONS) if (matches(id, e)) return action;
	return null;
}
