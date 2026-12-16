// What Home's edit mode (HomeWidgets, #493) shows beside the grid: the widgets parked by a switched-off feature, the
// default layout's titles for the reset confirmation, and the grid's order while a widget is dragged.
import { coreFeatures, widgetOffFeature } from '#lib/features/index.ts';
import { featureDef } from '#lib/features/defs.ts';
import type { FeatureSwitch } from '#lib/features/switches.svelte.ts';
import { t } from '#lib/i18n/index.ts';
import { previewOrder } from '#lib/ui/sortList.ts';
import { coreWidgets } from '../core';
import { editableLayout } from '../editor';
import { DEFAULT_LAYOUT } from '../layout';
import { allWidgets } from '../registry';
import type { WidgetDef } from '../types';
import type { Box } from './gridDrag';

// 'move': a widget of the grid; 'add': a hidden widget from the side panel. The boxes are measured once, when the
// drag begins (measuring the preview order again would chase itself); a scroll meanwhile moves the grid, so each
// pointer position is shifted by how far the grid moved since (`origin`, the grid's corner then).
export type Drag =
	| { kind: 'move'; id: string; from: number; to: number; pointer: number; boxes: Box[]; origin: Box | null }
	| {
			kind: 'add';
			widget: WidgetDef;
			to: number | null;
			pointer: number;
			boxes: Box[];
			area: Box | null;
			origin: Box | null;
			x: number;
			y: number;
	  };

/** The grid as the drag previews it: the moved widget at its new place, an added one where it would land. */
export function previewWidgets(onHome: WidgetDef[], drag: Drag | null): WidgetDef[] {
	if (drag?.kind === 'move') return previewOrder(onHome, drag.from, drag.to);
	if (drag?.kind === 'add' && drag.to !== null) {
		const out = [...onHome];
		out.splice(drag.to, 0, drag.widget);
		return out;
	}
	return onHome;
}

/** A stored widget kept away by a switched-off feature, with that feature's name. */
export interface ParkedWidget {
	id: string;
	title: string;
	feature: string;
}

function ownerLabel(owner: string): string {
	if (owner === 'core') return t('settings.home.core');
	return coreFeatures.find((f) => f.id === owner)?.title ?? owner;
}

/**
 * Stored ids of widgets this build knows whose feature is switched off: they stay in the layout and come back with it
 * (a quiet note in the list of hidden widgets), with the feature that keeps each away.
 */
export function parkedWidgets(states: readonly FeatureSwitch[], stored: readonly string[] | null): ParkedWidget[] {
	const shown = new Set(
		allWidgets(states, null)
			.filter((w) => w.surfaces.includes('home'))
			.map((w) => w.id)
	);
	return editableLayout(stored).flatMap((id) => {
		if (shown.has(id)) return [];
		for (const feature of coreFeatures) {
			const widget = featureDef(feature.id).widgets?.find((w) => w.id === id);
			if (!widget) continue;
			const off = widgetOffFeature(widget, states) ?? feature.id;
			return [{ id, title: widget.title, feature: ownerLabel(off) }];
		}
		return [];
	});
}

/** The default layout's titles, joined as a sentence, for the reset confirmation. */
export function defaultLayoutTitles(): string {
	const known = [...coreWidgets, ...coreFeatures.flatMap((f) => featureDef(f.id).widgets ?? [])];
	return DEFAULT_LAYOUT.map((id) => known.find((w) => w.id === id)?.title ?? id).reduce((before, after) =>
		t('settings.home.thenJoin', { before, after })
	);
}

/** An element's box in viewport coordinates. */
export function box(el: Element): Box {
	const r = el.getBoundingClientRect();
	return { left: r.left, top: r.top, width: r.width, height: r.height };
}

/** The boxes of the grid's widgets and of the grid itself, once at the start of a drag. */
export function measureGrid(grid: HTMLElement | null): { boxes: Box[]; area: Box | null } {
	if (!grid) return { boxes: [], area: null };
	return { boxes: [...grid.querySelectorAll(':scope > [data-widget]')].map(box), area: box(grid) };
}

/** The pointer in the coordinates the boxes were measured in: shifted by how far the grid scrolled since. */
export function pointerAt(grid: HTMLElement | null, event: PointerEvent, origin: Box | null): { x: number; y: number } {
	if (!grid || !origin) return { x: event.clientX, y: event.clientY };
	const now = grid.getBoundingClientRect();
	return { x: event.clientX - (now.left - origin.left), y: event.clientY - (now.top - origin.top) };
}
