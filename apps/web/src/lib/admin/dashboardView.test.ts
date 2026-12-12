import { describe, expect, it } from 'vitest';
import fixture from '../../../../../docs/contracts/dashboard/dashboard.json';
import type { DashboardAnswer } from '#lib/api/dashboard.ts';
import { METRIC_LABELS, USAGE_METRICS, runResult, updateResult, usageBars, usageTotal } from './dashboardView';

// docs/contracts/dashboard/dashboard.json: the answer the server sends.
const answer = fixture.answer as DashboardAnswer;

describe('dashboard contract', () => {
	it('the typed answer has exactly the fixture fields', () => {
		expect(Object.keys(answer).sort()).toEqual(fixture.fields.answer);
		expect(Object.keys(answer.users).sort()).toEqual(fixture.fields.users);
		expect(Object.keys(answer.usage[0]).sort()).toEqual(fixture.fields.usageDay);
		expect(Object.keys(answer.jobs).sort()).toEqual(fixture.fields.jobs);
		expect(Object.keys(answer.sinceStart).sort()).toEqual(fixture.fields.sinceStart);
		expect(fixture.days).toEqual([30, 90]);
	});

	it('the usage metrics are the day fields but the day', () => {
		expect([...USAGE_METRICS].sort()).toEqual(fixture.fields.usageDay.filter((k) => k !== 'day').sort());
		for (const m of USAGE_METRICS) expect(METRIC_LABELS[m]).not.toBe('');
	});
});

describe('usageBars', () => {
	it('scales each day to the busiest one', () => {
		const bars = usageBars(answer.usage, 'reviews');
		expect(bars.map((b) => b.value)).toEqual([210, 96]);
		expect(bars[0].height).toBe(1);
		expect(bars[1].height).toBeCloseTo(96 / 210);
		expect(bars[0].label).toContain('2026-12-01');
	});

	it('an empty window draws flat bars, never NaN', () => {
		const bars = usageBars(
			[{ day: '2026-12-02', activeUsers: 0, reviews: 0, signUps: 0, journalEntries: 0 }],
			'signUps'
		);
		expect(bars[0].height).toBe(0);
	});
});

describe('usageTotal', () => {
	it('adds counts, but shows the busiest day for active users', () => {
		expect(usageTotal(answer.usage, 'reviews')).toContain('306');
		expect(usageTotal(answer.usage, 'activeUsers')).toContain('4');
		expect(usageTotal(answer.usage, 'activeUsers')).not.toContain('7');
	});
});

describe('job results', () => {
	it('maps run statuses and update states to three words', () => {
		expect(runResult('ok')).toBe('admin.dashboard.runOk');
		expect(runResult('failed')).toBe('admin.dashboard.runFailed');
		expect(runResult('running')).toBe('admin.dashboard.runRunning');
		expect(updateResult('completed')).toBe('admin.dashboard.runOk');
		expect(updateResult('sent')).toBe('admin.dashboard.runRunning');
		for (const s of ['rejected', 'older', 'timed_out']) expect(updateResult(s)).toBe('admin.dashboard.runFailed');
	});
});
