// The long press (v0.11.0 design §12; SessionMenu board): a Svelte action that opens an element's menu by touch,
// mouse or keyboard. A pointer held still for LONG_PRESS_MS (moving more than LONG_PRESS_SLOP px is a scroll or a
// drag: cancelled), the element's `contextmenu` event (a right click, a phone's own long tap; the browser menu is
// not shown), and from the keyboard the context-menu key or Shift+F10 while focus is inside. A press that opened
// the menu swallows the click that follows its release, so a held card does not also answer. Presses that start in
// a text field are left to the field (its own selection menu). The caller always offers a visible button as well:
// a long press cannot be discovered.
//
// API: use:longPress={{ onpress, disabled? }} — onpress(source: 'pointer' | 'keyboard')

export const LONG_PRESS_MS = 500;
export const LONG_PRESS_SLOP = 10;

export interface LongPressOptions {
	onpress: (source: 'pointer' | 'keyboard') => void;
	disabled?: boolean;
}

const FIELD = 'input, textarea, select, [contenteditable=""], [contenteditable="true"]';

function inField(target: EventTarget | null): boolean {
	return target instanceof Element && target.closest(FIELD) !== null;
}

/**
 * Svelte action: opens an element's menu on a held press (touch or mouse), its contextmenu event, or the
 * context-menu key or Shift+F10.
 */
export function longPress(node: HTMLElement, initial: LongPressOptions) {
	let options = initial;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let start: { x: number; y: number; id: number } | null = null;
	/** The press opened the menu: the click of its release and its own contextmenu are not a second action. */
	let fired = false;

	function cancel(): void {
		clearTimeout(timer);
		timer = undefined;
		start = null;
	}

	function open(source: 'pointer' | 'keyboard'): void {
		if (options.disabled) return;
		options.onpress(source);
	}

	function down(event: PointerEvent): void {
		if (options.disabled || inField(event.target)) return;
		if (event.pointerType === 'mouse' && event.button !== 0) return;
		cancel();
		fired = false;
		start = { x: event.clientX, y: event.clientY, id: event.pointerId };
		timer = setTimeout(() => {
			timer = undefined;
			start = null;
			fired = true;
			open('pointer');
		}, LONG_PRESS_MS);
	}

	function move(event: PointerEvent): void {
		if (start === null || event.pointerId !== start.id) return;
		if (Math.hypot(event.clientX - start.x, event.clientY - start.y) > LONG_PRESS_SLOP) cancel();
	}

	function click(event: MouseEvent): void {
		if (!fired) return;
		fired = false;
		event.preventDefault();
		event.stopPropagation();
	}

	function contextmenu(event: MouseEvent): void {
		if (options.disabled || inField(event.target)) return;
		event.preventDefault();
		// A long touch fires the timer and then contextmenu: one menu.
		if (fired || timer !== undefined) {
			const pending = timer !== undefined;
			cancel();
			if (pending) {
				fired = true;
				open('pointer');
			}
			return;
		}
		open('pointer');
	}

	function keydown(event: KeyboardEvent): void {
		if (options.disabled || inField(event.target)) return;
		if (event.key === 'ContextMenu' || (event.key === 'F10' && event.shiftKey)) {
			event.preventDefault();
			open('keyboard');
		}
	}

	node.addEventListener('pointerdown', down);
	node.addEventListener('pointermove', move);
	node.addEventListener('pointerup', cancel);
	node.addEventListener('pointercancel', cancel);
	node.addEventListener('pointerleave', cancel);
	node.addEventListener('click', click, true);
	node.addEventListener('contextmenu', contextmenu);
	node.addEventListener('keydown', keydown);

	return {
		update(next: LongPressOptions) {
			options = next;
			if (next.disabled) cancel();
		},
		destroy() {
			cancel();
			node.removeEventListener('pointerdown', down);
			node.removeEventListener('pointermove', move);
			node.removeEventListener('pointerup', cancel);
			node.removeEventListener('pointercancel', cancel);
			node.removeEventListener('pointerleave', cancel);
			node.removeEventListener('click', click, true);
			node.removeEventListener('contextmenu', contextmenu);
			node.removeEventListener('keydown', keydown);
		}
	};
}
