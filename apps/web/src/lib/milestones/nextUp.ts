// The milestones "next up" (#363, the Milestones board): of the log families, the ones closest to their next
// threshold. Pure. Rule and fixture: docs/contracts/milestones/ "Next up" (next-up.json).

import { FAMILIES, milestoneId, type MilestoneFamily } from './catalogue';
import type { LogTotals } from './reached';

/** The totals "next up" reads (a LogTotals has them all). */
export type NextTotals = Pick<LogTotals, (typeof NEXT_FAMILIES)[number]>;

/** The families "next up" reads, in catalogue order. */
const NEXT_FAMILIES = [
	'reviews',
	'words-studied',
	'streak',
	'days-active',
	'reading-hours',
	'journal-entries'
] as const;

/** At most this many are next up. */
export const NEXT_MAX = 3;

export interface NextUp {
	id: string;
	family: (typeof NEXT_FAMILIES)[number];
	/** The total and the threshold in the family's measure (seconds for reading hours). */
	value: number;
	threshold: number;
	left: number;
	/** value / threshold, 0–1. */
	share: number;
}

/** nextUp: the enabled log families with a total above 0 and a threshold left, closest first (ties in catalogue order). */
export function nextUp(totals: NextTotals, enabled: ReadonlySet<MilestoneFamily>): NextUp[] {
	const out: NextUp[] = [];
	for (const family of NEXT_FAMILIES) {
		if (!enabled.has(family)) continue;
		const value = totals[family];
		if (!(value > 0)) continue;
		const scale = family === 'reading-hours' ? 3600 : 1;
		const n = FAMILIES.find((f) => f.family === family)?.thresholds.find((t) => t * scale > value);
		if (n === undefined) continue;
		const threshold = n * scale;
		out.push({
			id: milestoneId(family, n),
			family,
			value,
			threshold,
			left: threshold - value,
			share: value / threshold
		});
	}
	// A stable sort keeps catalogue order among equal shares.
	return out.sort((a, b) => b.share - a.share).slice(0, NEXT_MAX);
}
