import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/dashboard/group.json';
import type { GroupDashboardAnswer } from '#lib/api/dashboard.ts';
import { usageBars, usageTotal } from '#lib/admin/dashboardView.ts';
import { GROUP_METRICS, GROUP_METRIC_LABELS, isGroupMetric } from './groupDashboardView';

// docs/contracts/dashboard/group.json: the answer the server sends a group's admins (#382).
const answer = fixture.answer as GroupDashboardAnswer;

describe('group dashboard contract', () => {
	it('the typed answer has exactly the fixture fields', () => {
		expect(Object.keys(answer).sort()).toEqual(fixture.fields.answer);
		expect(Object.keys(answer.members).sort()).toEqual(fixture.fields.members);
		expect(Object.keys(answer.usage[0]).sort()).toEqual(fixture.fields.usageDay);
		expect(Object.keys(answer.queues).sort()).toEqual(fixture.fields.queues);
		expect(fixture.days).toEqual([30, 90]);
	});

	it('the metrics are the day fields but the day', () => {
		expect([...GROUP_METRICS].sort()).toEqual(
			fixture.fields.usageDay.filter((k) => k !== 'day' && k !== 'hidden').sort()
		);
		for (const m of GROUP_METRICS) expect(GROUP_METRIC_LABELS[m]).not.toBe('');
		expect(isGroupMetric('reviews')).toBe(true);
		expect(isGroupMetric('signUps')).toBe(false);
	});
});

describe('the group chart', () => {
	it('uses the server dashboard’s bars and totals', () => {
		expect(usageBars(answer.usage, 'reviews').map((b) => b.value)).toEqual([412, 0]);
		expect(usageTotal(answer.usage, 'reviews')).toMatch(/412/);
		expect(usageTotal(answer.usage, 'activeUsers')).toMatch(/9/);
	});
});
