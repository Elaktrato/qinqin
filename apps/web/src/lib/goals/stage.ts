// The flower stage of a goal day (design §9 "Home"): derived, never stored.
// Drawn as the owner's lotus (#107, ui/LotusMark.svelte) and named in words. Pure.
// Rule and fixture: docs/contracts/goals/README.md, flower-stages.json.

import type { GoalDay } from './progress';

export const FLOWER_STAGES = ['soil', 'sprout', 'bud', 'opening', 'bloom', 'resting'] as const;
export type FlowerStage = (typeof FLOWER_STAGES)[number];

/**
 * flowerStage: no goal (or an unavailable one) → null; vacation → resting
 * (before the amount); met → bloom; otherwise by the fraction of the raw
 * amount (seconds for time goals): 0 → soil, < 1/3 → sprout, ≥ 1/3 → bud,
 * ≥ 2/3 → opening.
 */
export function flowerStage(day: GoalDay): FlowerStage | null {
	if (day.status === 'none' || day.unavailable) return null;
	if (day.status === 'vacation') return 'resting';
	if (day.status === 'met') return 'bloom';
	return openStage(day.fraction);
}

/** openStage: the stage of a goal not reached yet, by how much of it is done. */
function openStage(fraction: number): FlowerStage {
	if (!(fraction > 0)) return 'soil';
	if (fraction >= 2 / 3) return 'opening';
	if (fraction >= 1 / 3) return 'bud';
	return 'sprout';
}

/**
 * strengthStage: today's lotus without a goal, by how full the day looks (0–1, the strength its ripples would have);
 * a full day is in bloom. Only for drawing: a day without a goal has no stage in words.
 */
export function strengthStage(strength: number, vacation: boolean): FlowerStage {
	if (vacation) return 'resting';
	return strength >= 1 ? 'bloom' : openStage(strength);
}
