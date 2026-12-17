// Practice drills a workspace hides: the workspace-settings key `practiceDrills` (docs/contracts/settings/README.md,
// docs/contracts/drills/switches.json), an object drill id → boolean. `false` hides the drill from that workspace's
// Practice list and its "Practise my weakest" round; a drill it does not name, or names with anything but `false`,
// shows. Setup (lib/starter) writes it from the goals the learner picks; Settings → Features switches one at a time.
// Hiding only hides: the answers given stay and count as before.

/** PRACTICE_DRILLS_KEY: the workspace-settings key. */
export const PRACTICE_DRILLS_KEY = 'practiceDrills';

/** hiddenDrills reads the drills a workspace's settings hide. Anything but an object reads as none. */
export function hiddenDrills(settings: unknown): Set<string> {
	if (typeof settings !== 'object' || settings === null) return new Set();
	const raw = (settings as Record<string, unknown>)[PRACTICE_DRILLS_KEY];
	if (typeof raw !== 'object' || raw === null || Array.isArray(raw)) return new Set();
	return new Set(Object.entries(raw).flatMap(([id, on]) => (on === false ? [id] : [])));
}

/** shownDrills keeps the drills a workspace does not hide, in their order. */
export function shownDrills<D extends { id: string }>(drills: readonly D[], settings: unknown): D[] {
	const hidden = hiddenDrills(settings);
	return hidden.size === 0 ? [...drills] : drills.filter((d) => !hidden.has(d.id));
}

/**
 * drillsPatch: the merge patch that shows or hides drills: a hidden one is stored as `false`, a shown one removes
 * its member (`null`), so a workspace names only what it hides.
 */
export function drillsPatch(shown: Readonly<Record<string, boolean>>): Record<string, unknown> {
	const out: Record<string, false | null> = {};
	for (const [id, on] of Object.entries(shown)) out[id] = on ? null : false;
	return { [PRACTICE_DRILLS_KEY]: out };
}
