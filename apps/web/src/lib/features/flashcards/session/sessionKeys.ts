// The study session's keys: the key map of each card kind and Back (#131), suspend (#302) and play. Split out of
// sessionController.svelte.ts (#477); the controller keeps the state and calls these with itself.
import { canSound } from '#lib/audio/button.ts';
import { revealsOnKey } from '#lib/features/flashcards/session/cardFlow.ts';
import type { ReviewGrade } from '#lib/studycore/types.ts';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { SessionDeps } from './sessionDeps.ts';

export const GRADES: readonly ReviewGrade[] = [1, 2, 3, 4];
// The key line describes the default keys; with the learner's own keys it points to the overlay.
export const STUDY_SCOPES = new Set(['study', 'study.flip', 'study.grade', 'study.tone', 'study.tiles', 'choice']);

/** Focused form controls, buttons and links keep native Space/Enter. */
function isInteractive(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false;
	return target.closest('input, textarea, select, button, a, [contenteditable="true"]') !== null;
}

/**
 * Grade digits never fire into a text field or while a card's own
 * input (writing pad, word tiles, tone pads) holds focus.
 */
function blocksGradeKeys(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false;
	return target.closest('input, textarea, select, [contenteditable="true"], [data-card-input]') !== null;
}

/**
 * Reveals the card's answer from the keyboard, the way its Show answer button does; a card that does not reveal on a
 * key is left alone.
 */
export function revealByKey(c: StudySessionController): void {
	const resolved = c.resolved;
	if (resolved === null || !revealsOnKey(resolved.item.kind)) return;
	// A reverse card finishes through its own path, so what was typed and the
	// shown reading count (suggestion and hint) like the Show answer button.
	if (resolved.item.kind === 'reverse' && c.reverseCard !== null) {
		c.reverseCard.finish();
		return;
	}
	// A dictation card (#229) likewise checks what was typed and counts its replays.
	if (resolved.item.kind === 'dictation' && c.dictationCard !== null) {
		c.dictationCard.finish();
		return;
	}
	void c.onCardDone({ suggested: null, meta: {} });
}

/**
 * Key map: vocab and reverse — Space/Enter reveal, then 1–4 grade. Other kinds own
 * their keys until the learner finishes the card (tone uses 1–5 for
 * tones), then 1–4 grade. The runner never handles a key before then.
 */
export function onKeydown(c: StudySessionController, d: SessionDeps, event: KeyboardEvent): void {
	// The registry refuses held, handled, composing and Ctrl/Meta presses (lib/shortcuts).
	if (event.defaultPrevented || event.repeat) return;
	if (holdsKey(c, d, event)) {
		event.preventDefault();
		// A copy: the registry refuses a press already handled, and this one is (no scroll, no button press).
		const { key, code, altKey, shiftKey, ctrlKey, metaKey } = event;
		c.heldKeys = [...c.heldKeys, new KeyboardEvent('keydown', { key, code, altKey, shiftKey, ctrlKey, metaKey })];
		return;
	}
	handleKey(c, d, event);
}

/** The most key presses kept while a grade saves: more are typing ahead too far to mean a card. */
export const HELD_KEYS_MAX = 8;

/**
 * holdsKey: a reveal or grade key pressed while the last grade still saves, or before the next card is on screen,
 * belongs to the next card. Dropping it would move every later key one card off (a fast Space, 1, Space, 4 graded
 * the wrong cards), so it waits in order and releaseHeldKeys replays it once the next card can take it.
 */
function holdsKey(c: StudySessionController, d: SessionDeps, event: KeyboardEvent): boolean {
	const between = c.grading || (c.resolved === null && c.steps.length > 0 && !c.complete);
	if (!between || c.viewing !== null || c.heldKeys.length >= HELD_KEYS_MAX) return false;
	if (isInteractive(event.target) && !(event.target instanceof HTMLButtonElement)) return false;
	if (blocksGradeKeys(event.target)) return false;
	return d.shortcuts.matches('study.reveal', event) || c.gradeOfKey(event) !== undefined;
}

/**
 * releaseHeldKeys replays the held keys one by one while the current card can take them. The controller calls it
 * once the next card is on screen; a key that starts a grade stops the replay, and the card after it calls it again.
 * Leaving for an earlier card (Back) or the end of the session forgets them.
 */
export function releaseHeldKeys(c: StudySessionController, d: SessionDeps): void {
	if (c.viewing !== null || c.complete) {
		c.heldKeys = [];
		return;
	}
	while (c.heldKeys.length > 0 && !c.grading && c.resolved !== null) {
		const [next, ...rest] = c.heldKeys;
		c.heldKeys = rest;
		handleKey(c, d, next);
	}
}

/** handleKey runs one key press; a replayed copy has no target, like a press on the page. */
function handleKey(c: StudySessionController, d: SessionDeps, event: KeyboardEvent): void {
	const target = event.target;
	const shortcuts = d.shortcuts;
	// The leech rescue sheet is open (sessionRescue.ts): its own controls take the keys.
	if (c.rescueOpen && c.leechCardId !== null) return;
	// Back (#131): Z steps back, Escape returns; never into a field or a card's input.
	if (!blocksGradeKeys(target)) {
		if (shortcuts.matches('study.back', event) && c.steps.length > 0 && !c.grading) {
			event.preventDefault();
			void c.goBack();
			return;
		}
		if (shortcuts.matches('study.leave', event) && c.viewing !== null) {
			event.preventDefault();
			void c.leaveBack();
			return;
		}
		// Suspend (#302): S (study.suspend), before or after the answer.
		if (shortcuts.matches('study.suspend', event) && c.canSuspend) {
			event.preventDefault();
			void c.suspendCurrent();
			return;
		}
	}
	const viewing = c.viewing;
	if (viewing !== null) {
		if (blocksGradeKeys(target) || viewing.suspended === true) return;
		const value = c.gradeOfKey(event);
		if (value !== undefined) {
			event.preventDefault();
			void c.regrade(value);
		}
		return;
	}
	const current = c.resolved;
	if (current === null || c.complete) return;

	if (!c.done) {
		// A listening card's front is its sound (#135): P plays it again before the answer too.
		if (
			current.item.kind === 'listening' &&
			!isInteractive(target) &&
			shortcuts.matches('study.play', event) &&
			canSound(c.currentAudio)
		) {
			event.preventDefault();
			c.playCurrent();
			return;
		}
		// A speaking card (#136) plays its model with P before it is done too.
		if (
			current.item.kind === 'speaking' &&
			!isInteractive(target) &&
			shortcuts.matches('study.play', event) &&
			canSound(c.currentAudio)
		) {
			event.preventDefault();
			c.playCurrent();
			return;
		}
		// A dictation card (#229) replays with P, or Alt+P from its field (study.play is a field shortcut); it counts.
		if (current.item.kind === 'dictation' && shortcuts.matches('study.play', event) && canSound(c.currentAudio)) {
			event.preventDefault();
			c.dictationCard?.replay();
			return;
		}
		if (!revealsOnKey(current.item.kind) || isInteractive(target)) return;
		if (shortcuts.matches('study.reveal', event)) {
			event.preventDefault();
			c.revealByKey();
		}
		return;
	}

	if (blocksGradeKeys(target)) return;
	if (shortcuts.matches('study.play', event) && canSound(c.currentAudio)) {
		// Only after the reveal: this branch is past the `!done` return.
		event.preventDefault();
		c.playCurrent();
		return;
	}
	const value = c.gradeOfKey(event);
	if (value !== undefined) {
		event.preventDefault();
		void c.submitGrade(value, 'key-digit');
	}
}
