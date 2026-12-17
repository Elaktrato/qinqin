// The pointer drag of Home's edit mode (HomeWidgets, #493), as a runes class the component holds for its lifetime
// (record 0009): a widget of the grid moved to another place, or a hidden widget of the side panel dragged into the
// grid. A drag is a pointer drag (pointer events, so a finger works too), Escape cancels it. The grid is measured
// once as the drag begins (homeWidgetsView.ts); the steps between pointer events are dragSteps.ts, the long press
// pressHold.ts. The component owns what a drop does (`onmove`, `onadd`).
import type { Timers } from '#lib/context/deps.ts';
import type { WidgetDef } from '../types';
import { dropOf, followPointer } from './dragSteps';
import { measureGrid, pointerAt, type Drag } from './homeWidgetsView';
import { PressHold } from './pressHold';

export interface HomeDragHooks {
	/** Changes wait while the layout is read again (HomeLayout.canEdit): no drag begins meanwhile. */
	locked(): boolean;
	/** The ids in the grid, in order. */
	listed(): readonly string[];
	/** A widget of the grid dropped at `to` (looked up by id: the layout may have changed under the drag). */
	onmove(id: string, to: number): void;
	/** A hidden widget dropped into the grid at `to`. */
	onadd(widget: WidgetDef, to: number): void;
}

/** The pointer drag of Home's edit mode (#493): moving a widget, or dragging a hidden one in; Escape cancels. */
export class HomeDrag {
	drag = $state<Drag | null>(null);
	/** The grid's element (bound by the component). */
	grid = $state<HTMLElement | null>(null);

	#hooks: HomeDragHooks;
	// A long press starts the drag; moving first is a scroll.
	#press: PressHold;

	constructor(hooks: HomeDragHooks, timers: Pick<Timers, 'set' | 'clear'>) {
		this.#hooks = hooks;
		this.#press = new PressHold(timers);
	}

	beginMove(id: string, pointer: number, el: Element | null): void {
		if (this.#hooks.locked()) return;
		const listed = this.#hooks.listed();
		const from = listed.indexOf(id);
		if (from < 0 || listed.length < 2) return;
		const { boxes, area } = measureGrid(this.grid);
		capture(el, pointer);
		this.drag = { kind: 'move', id, from, to: from, pointer, boxes, origin: area };
	}

	beginAdd(widget: WidgetDef, pointer: number, x: number, y: number, el: Element | null): void {
		if (this.#hooks.locked()) return;
		const { boxes, area } = measureGrid(this.grid);
		capture(el, pointer);
		this.drag = { kind: 'add', widget, to: null, pointer, boxes, area, origin: area, x, y };
	}

	// The handle: a drag at once, with any pointer (a finger too: the handle takes no scroll).
	grab(event: PointerEvent, id: string): void {
		if (event.button !== 0) return;
		event.preventDefault();
		event.stopPropagation();
		this.beginMove(id, event.pointerId, event.currentTarget as Element);
	}

	// A hidden widget in the side panel: dragged into the grid at a place. A mouse or pen drags at once; a finger
	// holds first (as on a phone card) unless it is on the handle, so the panel still scrolls on a wide touch screen.
	grabHidden(event: PointerEvent, widget: WidgetDef): void {
		const target = event.target as Element;
		if (event.button !== 0 || target.closest('button')) return;
		const el = event.currentTarget as Element;
		if (event.pointerType === 'touch' && !target.closest('.grip')) {
			this.#holdThen(event, () => this.beginAdd(widget, event.pointerId, event.clientX, event.clientY, el));
			return;
		}
		event.preventDefault();
		this.beginAdd(widget, event.pointerId, event.clientX, event.clientY, el);
	}

	// A phone card: a long press drags it (a mouse, and a press on its buttons, do not).
	pressStart(event: PointerEvent, id: string): void {
		if (event.pointerType === 'mouse' || (event.target as Element).closest('button, a, input, [role="radio"]'))
			return;
		const el = event.currentTarget as Element;
		this.#holdThen(event, () => this.beginMove(id, event.pointerId, el));
	}

	#holdThen(event: PointerEvent, begin: () => void): void {
		this.#press.hold(event.pointerId, event.clientX, event.clientY, begin);
	}

	pointerMove(event: PointerEvent): void {
		if (this.#press.move(event.pointerId, event.clientX, event.clientY)) return;
		const drag = this.drag;
		if (!drag || event.pointerId !== drag.pointer) return;
		const at = pointerAt(this.grid, event, drag.origin);
		const next = followPointer(drag, at, { x: event.clientX, y: event.clientY });
		if (next !== drag) this.drag = next;
	}

	pointerUp(event: PointerEvent): void {
		this.#press.release(event.pointerId);
		const drag = this.drag;
		if (!drag || event.pointerId !== drag.pointer) return;
		const drop = dropOf(drag);
		this.drag = null;
		if (drop?.kind === 'move') this.#hooks.onmove(drop.id, drop.to);
		else if (drop?.kind === 'add') this.#hooks.onadd(drop.widget, drop.to);
	}

	pointerCancel(): void {
		this.#press.clear();
		this.drag = null;
	}

	keydown(event: KeyboardEvent): void {
		if (this.drag && event.key === 'Escape') {
			event.preventDefault();
			this.drag = null;
		}
	}

	/** Ends a drag without a drop (Done). */
	cancel(): void {
		this.drag = null;
	}

	/** The component is gone: a press held meanwhile never begins. */
	dispose(): void {
		this.#press.clear();
	}
}

// The element that started a drag keeps the pointer (a release outside the window still ends the drag).
function capture(el: Element | null, pointer: number): void {
	try {
		el?.setPointerCapture?.(pointer);
	} catch {
		// The pointer is gone already: its pointerup / pointercancel ends the drag.
	}
}
