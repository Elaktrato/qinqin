// Pure logic of Settings -> Admin -> Dashboard (#338, docs/contracts/dashboard/): server-wide totals only.
import { labelRecord, t, type MessageKey } from '#lib/i18n/index.ts';
import { formatNumber } from '#lib/i18n/format.ts';
import type { DashboardDay } from '#lib/api/dashboard.ts';

export type UsageMetric = 'activeUsers' | 'reviews' | 'signUps' | 'journalEntries';

export const USAGE_METRICS: readonly UsageMetric[] = ['activeUsers', 'reviews', 'signUps', 'journalEntries'];

export const METRIC_LABELS: Readonly<Record<UsageMetric, string>> = labelRecord({
	activeUsers: 'admin.dashboard.metric.activeUsers',
	reviews: 'admin.dashboard.metric.reviews',
	signUps: 'admin.dashboard.metric.signUps',
	journalEntries: 'admin.dashboard.metric.journalEntries'
});

export interface UsageBar {
	day: string;
	value: number;
	/** 0..1 of the window's largest day. */
	height: number;
	label: string;
}

/** A day of a usage chart: the server's (DashboardDay) or a group's (#382), which has fewer metrics. */
type UsageDay<M extends UsageMetric> = Pick<DashboardDay, 'day'> & Record<M, number>;

/** One bar per day of the window for a metric, scaled to the largest day. */
export function usageBars<M extends UsageMetric, D extends UsageDay<M>>(days: readonly D[], metric: M): UsageBar[] {
	const most = Math.max(1, ...days.map((d) => d[metric]));
	return days.map((d) => ({
		day: d.day,
		value: d[metric],
		height: d[metric] / most,
		label: t('admin.dashboard.dayLine', { day: d.day, count: formatNumber(d[metric]) })
	}));
}

/**
 * The window's total of a metric. Active users have no total (one person on
 * many days is one person): the busiest day stands in for it.
 */
export function usageTotal<M extends UsageMetric, D extends UsageDay<M>>(days: readonly D[], metric: M): string {
	if (metric === 'activeUsers') {
		return t('admin.dashboard.busiestDay', { count: formatNumber(Math.max(0, ...days.map((d) => d[metric]))) });
	}
	return t('admin.dashboard.windowTotal', { count: formatNumber(days.reduce((sum, d) => sum + d[metric], 0)) });
}

/** The words for the last off-site backup run's status. */
export function runResult(status: string): MessageKey {
	if (status === 'ok') return 'admin.dashboard.runOk';
	if (status === 'failed') return 'admin.dashboard.runFailed';
	return 'admin.dashboard.runRunning';
}

/** The words for the last update attempt's state (docs/contracts/updates/apply.json). */
export function updateResult(state: string): MessageKey {
	if (state === 'completed') return 'admin.dashboard.runOk';
	if (state === 'requested' || state === 'sent') return 'admin.dashboard.runRunning';
	return 'admin.dashboard.runFailed';
}
