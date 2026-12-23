// The phone bottom bar's items (#188; the five places of v0.11.0, #356): from the visible sections (Home first,
// then the frame order of lib/frame/sections.ts) and the stored pins (lib/frame/navLayout.ts) to what the bar
// shows. Pure, so the five-item rule is tested without rendering (contract: docs/contracts/settings/
// nav-layout.json, `items`).
//
// - Pins count when visible, each once (the first wins); hidden and unknown ids are skipped (and stay stored).
// - The bar's list: the pins in their order, then the top-level sections that are not pinned (the places and any
//   plugin section), Home excepted (the logo is Home), in frame order. A place's members and Home show only when
//   pinned: the place lists its members.
// - Five or fewer: all are shown. No More.
// - Otherwise: the first four, then More. More lists the rest of the list, then the unpinned members in frame order.
// - Current: the current section's item, else its place's item, else More when the section or its place is one of
//   its rows, else nothing (a page of no section: Settings, Sources; Home when it is not pinned).

import { BAR_MAX_ITEMS } from './navLayout';
import type { FrameSection } from './sections';

/** The More item (a marker, not a section). */
export const MORE = Symbol('more');
export type BarItem = FrameSection | typeof MORE;

export interface BarLayout {
	items: BarItem[];
	/** The rows of the More sheet (empty when there is no More). */
	more: FrameSection[];
	/** The id of the current item, `more`, or null. */
	current: string | null;
}

/**
 * What the phone bottom bar shows: the pinned sections, then the others, at most BAR_MAX_ITEMS items with the rest
 * under More.
 */
export function barItems(visible: readonly FrameSection[], bar: readonly string[], current: string | null): BarLayout {
	const byId = new Map(visible.map((section) => [section.id, section]));
	const pinned: FrameSection[] = [];
	for (const id of bar) {
		const section = byId.get(id);
		if (section && !pinned.includes(section)) pinned.push(section);
	}
	const unpinned = visible.filter((section) => !pinned.includes(section));
	const list = [...pinned, ...unpinned.filter((s) => s.parent === undefined && s.id !== 'home')];

	const fits = list.length <= BAR_MAX_ITEMS;
	const shown = fits ? list : list.slice(0, BAR_MAX_ITEMS - 1);
	const more = fits ? [] : [...list.slice(BAR_MAX_ITEMS - 1), ...unpinned.filter((s) => s.parent !== undefined)];

	const place = current === null ? undefined : byId.get(current)?.parent;
	const isShown = (id: string | undefined) => id !== undefined && shown.some((s) => s.id === id);
	const inMore = (id: string | undefined) => id !== undefined && more.some((s) => s.id === id);
	let mark: string | null = null;
	if (current !== null && byId.has(current)) {
		if (isShown(current)) mark = current;
		else if (isShown(place)) mark = place!;
		else if (inMore(current) || inMore(place)) mark = 'more';
	}
	return { items: fits ? shown : [...shown, MORE], more, current: mark };
}

/**
 * Pages without the bottom bar (whole path segments): the study session,
 * which has its own docked grade buttons and an exit, and the course lesson
 * player (#222), a full-screen flow like it, and Setup (#368), whose steps end in their own primary.
 */
export const BAR_HIDDEN_PATHS: readonly string[] = ['/study/session', '/courses/play', '/setup'];

/** barHiddenOn: true on a page that hides the bottom bar. */
export function barHiddenOn(path: string): boolean {
	return BAR_HIDDEN_PATHS.some((prefix) => path === prefix || path.startsWith(`${prefix}/`));
}
