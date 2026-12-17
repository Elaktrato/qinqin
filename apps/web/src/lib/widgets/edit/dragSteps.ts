// The steps of a drag in Home's edit mode (#493) between pointer events: where the dragged widget goes as the pointer
// moves, and what the release does. Pure, so it is tested without a pointer; HomeWidgets measures the grid and keeps
// the drag in its state.
import type { WidgetDef } from '../types';
import { insertIndex, nearestIndex, type Box } from './gridDrag';
import type { Drag } from './homeWidgetsView';

/** px around the grid that still drops into it */
export const NEAR = 32;

/** Whether (x, y) is on the grid or within NEAR of it (an empty grid counts as 1 px high). */
export function nearArea(area: Box | null, x: number, y: number): boolean {
	return (
		area !== null &&
		x >= area.left - NEAR &&
		x <= area.left + area.width + NEAR &&
		y >= area.top - NEAR &&
		y <= area.top + Math.max(area.height, 1) + NEAR
	);
}

/**
 * The drag after the pointer moved: `at` is the pointer in the coordinates the boxes were measured in (pointerAt),
 * `client` where it is on the screen (the chip of an added widget follows it). A moved widget goes to the nearest
 * place; an added one to where it would be inserted while the pointer is near the grid, nowhere otherwise. The same
 * drag comes back when a moved widget keeps its place.
 */
export function followPointer(drag: Drag, at: { x: number; y: number }, client: { x: number; y: number }): Drag {
	if (drag.kind === 'move') {
		const to = nearestIndex(at.x, at.y, drag.boxes);
		return to >= 0 && to !== drag.to ? { ...drag, to } : drag;
	}
	const to = nearArea(drag.area, at.x, at.y) ? insertIndex(at.x, at.y, drag.boxes) : null;
	return { ...drag, x: client.x, y: client.y, to };
}

/** What a release does: move a widget (by its id: the layout may have changed under the drag), add one, or nothing. */
export type Drop = { kind: 'move'; id: string; to: number } | { kind: 'add'; widget: WidgetDef; to: number } | null;

/** What releasing a drag does: a move, an add, or nothing when it ends where it started. */
export function dropOf(drag: Drag): Drop {
	if (drag.kind === 'move') return drag.to !== drag.from ? { kind: 'move', id: drag.id, to: drag.to } : null;
	return drag.to !== null ? { kind: 'add', widget: drag.widget, to: drag.to } : null;
}
