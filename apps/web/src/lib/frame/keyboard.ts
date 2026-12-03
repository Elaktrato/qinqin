// Is the phone's on-screen keyboard open? (#188) The bottom bar steps aside
// while it is, so it never rides up over the field being typed in. Two
// signals, either one is enough:
//
// - the visual viewport is shrunk well below the layout viewport (the
//   keyboard covers the bottom; pinch zoom is told apart by its scale), and
// - a text field has focus on a touch screen (where the browser resizes the
//   layout viewport instead, the first signal never fires; a hardware
//   keyboard on a touch screen is the cost: the bar hides while typing).

/** How much of the window the keyboard must cover, in CSS px (more than any browser toolbar). */
export const KEYBOARD_MIN_PX = 150;

const NO_KEYBOARD_INPUTS = new Set([
	'button',
	'checkbox',
	'color',
	'file',
	'hidden',
	'image',
	'radio',
	'range',
	'reset',
	'submit'
]);

/** viewportShrunk: true when the visual viewport is shrunk by a keyboard, not by zoom. */
export function viewportShrunk(innerHeight: number, viewport: { height: number; scale: number } | null): boolean {
	if (!viewport || !(innerHeight > 0)) return false;
	return innerHeight - viewport.height * viewport.scale > KEYBOARD_MIN_PX;
}

/** typesText: an element that brings up the on-screen keyboard when focused. */
export function typesText(el: Element | null): boolean {
	if (!(el instanceof HTMLElement)) return false;
	if (el.isContentEditable) return true;
	if (el instanceof HTMLTextAreaElement) return !el.readOnly && !el.disabled;
	if (el instanceof HTMLInputElement) return !NO_KEYBOARD_INPUTS.has(el.type) && !el.readOnly && !el.disabled;
	return false;
}

/**
 * watchKeyboard calls `change` with true/false whenever the keyboard opens
 * or closes (and once at the start); returns the unsubscribe.
 *
 * Opening (the bar steps aside) is reported at once. Closing after a focus
 * change waits until the tap that moved focus is over: a tap on a button
 * blurs the field on mousedown, and Chromium hit-tests again before mouseup,
 * so a bar back in between would take the button's click (review web-2).
 * It waits for the finger to lift (pointerup) and then one task, after the
 * click.
 */
export function watchKeyboard(change: (open: boolean) => void, win: Window = window): () => void {
	const coarse = typeof win.matchMedia === 'function' ? win.matchMedia('(pointer: coarse)') : null;
	let last: boolean | null = null;
	let pressed = false;
	let waiting = false;
	const isOpen = (): boolean => {
		const vv = win.visualViewport;
		const shrunk = viewportShrunk(win.innerHeight, vv ? { height: vv.height, scale: vv.scale } : null);
		const typing = coarse?.matches === true && typesText(win.document.activeElement);
		return shrunk || typing;
	};
	const check = (): void => {
		const open = isOpen();
		if (open !== last) {
			last = open;
			change(open);
		}
	};
	// A focus change: hide now, show only after the tap (focusout fires before the next element has focus).
	const later = (): void => {
		if (pressed) waiting = true;
		else void setTimeout(check);
	};
	const focused = (): void => (isOpen() ? check() : later());
	const down = (): void => {
		pressed = true;
	};
	const up = (): void => {
		pressed = false;
		if (!waiting) return;
		waiting = false;
		void setTimeout(check);
	};
	const opts = { capture: true, passive: true } as const;
	win.visualViewport?.addEventListener('resize', check);
	win.document.addEventListener('focusin', focused);
	win.document.addEventListener('focusout', later);
	win.document.addEventListener('pointerdown', down, opts);
	win.document.addEventListener('pointerup', up, opts);
	win.document.addEventListener('pointercancel', up, opts);
	check();
	return () => {
		win.visualViewport?.removeEventListener('resize', check);
		win.document.removeEventListener('focusin', focused);
		win.document.removeEventListener('focusout', later);
		win.document.removeEventListener('pointerdown', down, opts);
		win.document.removeEventListener('pointerup', up, opts);
		win.document.removeEventListener('pointercancel', up, opts);
	};
}
