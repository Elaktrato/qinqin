// Settings -> Admin -> Dashboard (#338): the health counts fill in after the answer when it has none.
import { testContext } from '#lib/testing/context.ts';
import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import fixture from '../../../../../docs/contracts/dashboard/dashboard.json';
import type { DashboardAnswer, DashboardHealth } from '#lib/api/dashboard.ts';

vi.mock('#lib/api/dashboard.ts', () => ({ getDashboard: vi.fn(), dashboardHealth: vi.fn() }));
import * as api from '#lib/api/dashboard.ts';
import DashboardAdmin from './DashboardAdmin.svelte';

const answer = {
	...structuredClone(fixture.answer),
	health: { ok: 0, warning: 0, problem: 0 },
	healthRecent: false
} as unknown as DashboardAnswer;

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('DashboardAdmin', () => {
	it('shows the page at once, then the counts of one health run, which a refresh waits for too', async () => {
		let finish: (h: DashboardHealth) => void = () => {};
		vi.mocked(api.getDashboard).mockResolvedValue(answer);
		vi.mocked(api.dashboardHealth).mockReturnValue(new Promise((resolve) => (finish = resolve)));
		render(DashboardAdmin, { context: testContext().context });
		expect(await screen.findByTestId('dash-health-checking')).toHaveProperty('textContent', 'Checking…');
		await fireEvent.click(screen.getByRole('button', { name: 'Refresh' }));
		await vi.waitFor(() => expect(api.getDashboard).toHaveBeenCalledTimes(2));
		finish({ ok: 7, warning: 4, problem: 2 });
		const health = await screen.findByRole('region', { name: 'Health' });
		await vi.waitFor(() => expect(health.textContent).toContain('4'));
		expect(screen.queryByTestId('dash-health-checking')).toBeNull();
		expect(api.dashboardHealth).toHaveBeenCalledTimes(1);
	});

	it('says when the health run fails', async () => {
		vi.mocked(api.getDashboard).mockResolvedValue(answer);
		vi.mocked(api.dashboardHealth).mockRejectedValue(new Error('down'));
		render(DashboardAdmin, { context: testContext().context });
		await vi.waitFor(() =>
			expect(screen.getByTestId('dash-health-checking').textContent).toBe('The checks could not run.')
		);
	});
});
