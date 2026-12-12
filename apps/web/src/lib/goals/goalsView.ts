// Progress → Goals (#363, ProgressGoals and ProgressGoalEdit boards): the steps of the goal sheet's stepper and the
// week's met line. Pure.

import type { GoalMetric } from './goals';
import type { GoalDay } from './progress';

/** goalStep: how far one tap of the sheet's stepper moves a target: reviews by 10, new cards and minutes by 5, else 1. */
export function goalStep(metric: GoalMetric, unit: 'count' | 'minutes'): number {
	if (metric === 'activity:review') return 10;
	if (metric === 'flashcards:new' || unit === 'minutes') return 5;
	return 1;
}

/** defaultTarget: where a newly chosen kind starts (the board's amounts): 50 reviews, 10 new cards, 20 minutes, else 1. */
export function defaultTarget(metric: GoalMetric | '', unit: 'count' | 'minutes'): number {
	if (metric === 'activity:review') return 50;
	if (metric === 'flashcards:new') return 10;
	return unit === 'minutes' ? 20 : 1;
}

/** stepped: the target one step up (`dir` 1) or down (-1): the next multiple of `step`, kept within 1…max. */
export function stepped(value: number, step: number, dir: 1 | -1, max: number): number {
	const next = dir > 0 ? Math.floor(value / step) * step + step : Math.ceil(value / step) * step - step;
	return Math.min(max, Math.max(1, next));
}

/** weekMet: the met days of the days that had a goal (vacation and no-longer-counted days left out); null for none. */
export function weekMet(week: readonly GoalDay[]): { met: number; of: number } | null {
	const counted = week.filter(
		(d) => !d.unavailable && (d.status === 'met' || d.status === 'missed' || d.status === 'open')
	);
	if (counted.length === 0) return null;
	return { met: counted.filter((d) => d.status === 'met').length, of: counted.length };
}
