// The Community achievements (docs/contracts/milestones/README.md "Community"): the server answers, per social family,
// the learner days of its units oldest first; the n-th day reaches the family's tier n. Pure. The values are the
// counts (a list stops at the family's highest tier, so a value past it is not known and not needed).

import type { StudyDay } from '#lib/time/studyDay.ts';
import { FAMILIES, milestoneId, type MilestoneFamily, type ThresholdFamily } from './catalogue';
import type { Reached } from './reached';

export interface CommunityResult {
	reached: Reached[];
	totals: Partial<Record<ThresholdFamily, number>>;
}

const DAY = /^\d{4}-\d{2}-\d{2}$/;

/** communityReached: the reached tiers and the values of the enabled social families from the server's days. */
export function communityReached(
	days: Readonly<Record<string, readonly string[]>>,
	families: ReadonlySet<MilestoneFamily>,
	day: Pick<StudyDay, 'dayStart'>
): CommunityResult {
	const reached: Reached[] = [];
	const totals: Partial<Record<ThresholdFamily, number>> = {};
	for (const def of FAMILIES) {
		if (def.source !== 'social' || !families.has(def.family)) continue;
		const family = def.family as ThresholdFamily;
		const list = (days[family] ?? []).filter((d) => DAY.test(d)).sort();
		totals[family] = list.length;
		for (const n of def.thresholds) {
			const d = list[n - 1];
			if (d === undefined) break;
			reached.push({ id: milestoneId(family, n), at: day.dayStart(d), day: d });
		}
	}
	return { reached, totals };
}
