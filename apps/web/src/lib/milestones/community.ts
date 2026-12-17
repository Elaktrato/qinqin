// The Community achievements (docs/contracts/milestones/README.md "Community"): the server answers, per social family,
// the instants of its units oldest first; the n-th instant reaches the family's tier n, on its learner day. Pure. The
// values are the counts (a list stops at the family's highest tier, so a value past it is not known and not needed).

import type { StudyDay } from '#lib/time/studyDay.ts';
import { FAMILIES, milestoneId, type MilestoneFamily, type ThresholdFamily } from './catalogue';
import type { Reached } from './reached';

export interface CommunityResult {
	reached: Reached[];
	totals: Partial<Record<ThresholdFamily, number>>;
}

/** communityReached: the reached tiers and the values of the enabled social families from the server's instants. */
export function communityReached(
	instants: Readonly<Record<string, readonly string[]>>,
	families: ReadonlySet<MilestoneFamily>,
	day: Pick<StudyDay, 'dayOf'>
): CommunityResult {
	const reached: Reached[] = [];
	const totals: Partial<Record<ThresholdFamily, number>> = {};
	for (const def of FAMILIES) {
		if (def.source !== 'social' || !families.has(def.family)) continue;
		const family = def.family as ThresholdFamily;
		const times = (instants[family] ?? []).map((s) => Date.parse(s)).filter((ms) => Number.isFinite(ms));
		times.sort((a, b) => a - b);
		totals[family] = times.length;
		for (const n of def.thresholds) {
			const at = times[n - 1];
			if (at === undefined) break;
			reached.push({ id: milestoneId(family, n), at, day: day.dayOf(at) });
		}
	}
	return { reached, totals };
}
