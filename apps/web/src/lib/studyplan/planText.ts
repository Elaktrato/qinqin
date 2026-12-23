// The study plan's words (#226): every line the page, the widget and the week line show, from a loaded plan. Pure
// apart from the catalogue; the components only lay these out.

import { t } from '#lib/i18n/index.ts';
import { formatDay, formatNumber } from '#lib/i18n/format.ts';
import type { PlanPace, PlanStatus } from './pace';
import type { PlanTarget } from './load';

/** The page of the plan. */
export const PLAN_HREF = '/plan';

/** Whether the target's list counts characters (a character list) or words. */
export function itemsAreCharacters(target: Pick<PlanTarget, 'scheme'>): boolean {
	return target.scheme.unit === 'character';
}

/** targetTitle: "Level 4 by 30 Jun 2027". */
export function targetTitle(levelName: string, date: string, locale?: string): string {
	return t('study.plan.target.title', { level: levelName, date: formatDay(date, { dateStyle: 'medium' }, locale) });
}

const STATUS: Record<PlanStatus, () => string> = {
	reached: () => t('study.plan.status.reached'),
	passed: () => t('study.plan.status.passed'),
	unknown: () => t('study.plan.status.unknown'),
	ahead: () => t('study.plan.status.ahead'),
	'on-track': () => t('study.plan.status.onTrack'),
	behind: () => t('study.plan.status.behind')
};

/** statusText: the verdict ("On track", "Behind plan", …). */
export function statusText(status: PlanStatus): string {
	return STATUS[status]();
}

/** statusTone: how the verdict's tag is drawn (a Tag tone): the accent while the plan needs a look, else muted. */
export function statusTone(status: PlanStatus): 'accent' | 'neutral' {
	return status === 'behind' || status === 'passed' ? 'accent' : 'neutral';
}

/** projectedText: when the words are all started at the recent pace; null while there is no pace. */
export function projectedText(pace: Pick<PlanPace, 'status' | 'projected'>, locale?: string): string | null {
	if (pace.status === 'reached' || pace.status === 'unknown') return null;
	if (pace.projected === null) return t('study.plan.projected.never');
	return t('study.plan.projected.on', { date: formatDay(pace.projected, { dateStyle: 'medium' }, locale) });
}

/** wordsPerDayText: "12 new words a day" (characters for a character list). */
export function wordsPerDayText(n: number, characters: boolean): string {
	return t(characters ? 'study.plan.amount.charactersPerDay' : 'study.plan.amount.wordsPerDay', {
		count: n,
		n: formatNumber(n)
	});
}

/** "n grammar points a week". */
export function grammarPerWeekText(n: number): string {
	return t('study.plan.amount.grammarPerWeek', { count: n, n: formatNumber(n) });
}

/** "n units a week". */
export function unitsPerWeekText(n: number): string {
	return t('study.plan.amount.unitsPerWeek', { count: n, n: formatNumber(n) });
}

/** "n reviews a day". */
export function reviewsPerDayText(n: number): string {
	return t('study.plan.amount.reviewsPerDay', { count: n, n: formatNumber(n) });
}

/** leftText: "640 of 1,200 words still to start". */
export function leftText(remaining: number, total: number, characters: boolean): string {
	return t(characters ? 'study.plan.left.characters' : 'study.plan.left.words', {
		count: total,
		left: formatNumber(remaining),
		total: formatNumber(total)
	});
}

/** recentText: "Your pace over the last two weeks: 8.5 new words a study day", or that there is none yet. */
export function recentText(recentPace: number | null, characters: boolean): string {
	if (recentPace === null) return t('study.plan.recent.none');
	const n = formatNumber(recentPace, { maximumFractionDigits: 1 });
	return t(characters ? 'study.plan.recent.characters' : 'study.plan.recent.words', { n });
}

/** "n days left". */
export function daysLeftText(daysLeft: number): string {
	return t('study.plan.daysLeft', { count: daysLeft, n: formatNumber(daysLeft) });
}

/** weekText: "This week: 15 of 40 new words", null once the date has passed. */
export function weekText(week: PlanPace['week'], characters: boolean): string | null {
	if (week.planned === null) return null;
	return t(characters ? 'study.plan.week.characters' : 'study.plan.week.words', {
		done: formatNumber(week.done),
		count: week.planned,
		planned: formatNumber(week.planned)
	});
}
