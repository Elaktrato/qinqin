import { afterEach, describe, expect, it, vi } from 'vitest';
import dash from '../../../../../docs/contracts/dashboard/dashboard.json';
import health from '../../../../../docs/contracts/health/report.json';
import { answerWith, requestOf } from '#lib/testing/contract.ts';
import { dashboardHealth, type DashboardAnswer } from './dashboard';
import { getHealth } from './adminHealth';

// docs/contracts/dashboard (healthRecent false without a recent run) and docs/contracts/health (?fast=1).
describe('dashboard health counts', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	it('keeps the dashboard counts, else runs the full checks', async () => {
		const answer = dash.answer as unknown as DashboardAnswer;
		const fetchMock = answerWith(health.answer);
		expect(await dashboardHealth(answer)).toEqual(answer.health);
		expect(fetchMock).not.toHaveBeenCalled();
		expect(await dashboardHealth({ ...answer, healthRecent: false })).toEqual(health.answer.report.summary);
		expect(requestOf(fetchMock, 0).url.pathname + requestOf(fetchMock, 0).url.search).toBe('/api/admin/health');
	});

	it('reads an older answer without pending as one with nothing pending', async () => {
		const { pending: _, ...older } = health.answer;
		answerWith(older);
		expect((await getHealth(true)).pending).toEqual([]);
	});

	it('asks for the fast checks with fast=1', async () => {
		const fetchMock = answerWith(health.answer);
		await getHealth(true);
		expect(requestOf(fetchMock, 0).url.search).toBe('?fast=1');
	});
});
