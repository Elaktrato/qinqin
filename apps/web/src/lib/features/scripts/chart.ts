// The chart view's model: the items of a system by group, each with its stage (#360) and whether it is due.

import { scriptStage, type Stage } from '#lib/stages/stages.ts';
import { isDue, isKnown, type ItemState } from './progress';
import type { ScriptItem, ScriptSystem } from './types';

export interface ChartCell {
	item: ScriptItem;
	/** The letter's stage from its box (lib/stages scriptStage, #360). */
	stage: Stage;
	known: boolean;
	due: boolean;
}

export interface ChartGroup {
	id: string;
	cells: ChartCell[];
}

/** chartGroups: the system's groups in order (an empty one is left out), their cells in chart order. */
export function chartGroups(system: ScriptSystem, map: ReadonlyMap<string, ItemState>, now: number): ChartGroup[] {
	return system.groups
		.map((id) => ({
			id,
			cells: system.items
				.filter((item) => item.group === id)
				.map((item) => {
					const state = map.get(item.id);
					return {
						item,
						stage: scriptStage(state?.box ?? null),
						known: isKnown(state),
						due: isDue(state, now)
					};
				})
		}))
		.filter((g) => g.cells.length > 0);
}
