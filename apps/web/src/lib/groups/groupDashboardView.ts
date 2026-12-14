// Pure logic of a group's dashboard (#382, docs/contracts/dashboard/group.json): the group's totals for its admins.
import { labelRecord } from '#lib/i18n/index.ts';
import type { UsageMetric } from '#lib/admin/dashboardView.ts';

/** The metrics a group's chart offers: the server dashboard's that a group has. */
export type GroupMetric = Extract<UsageMetric, 'activeUsers' | 'reviews'>;

export const GROUP_METRICS: readonly GroupMetric[] = ['activeUsers', 'reviews'];

export const GROUP_METRIC_LABELS: Readonly<Record<GroupMetric, string>> = labelRecord({
	activeUsers: 'groups.dashboard.metric.activeMembers',
	reviews: 'groups.dashboard.metric.reviews'
});

/** Whether a metric names one of the group's. */
export function isGroupMetric(v: string): v is GroupMetric {
	return (GROUP_METRICS as readonly string[]).includes(v);
}
