// The server admin home (#367, AdminHome board): totals only, the grid in three groups with count badges.
import { testContext } from '#lib/testing/context.ts';
import { cleanup, render, screen, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('#lib/api/dashboard.ts', () => ({ getDashboard: vi.fn(), dashboardHealth: vi.fn() }));
import { dashboardHealth, getDashboard } from '#lib/api/dashboard.ts';
import AdminHome from './AdminHome.svelte';

const answer = {
	computedAt: '2026-12-05T10:00:00Z',
	days: 30,
	users: { total: 14, admins: 2, disabled: 1, active7: 6, active30: 9 },
	usage: [],
	storage: { computedAt: '', totalBytes: 21_000_000_000, databaseBytes: 0, walBytes: 0, categories: [] },
	health: { ok: 10, warning: 1, problem: 0 },
	healthRecent: true,
	jobs: { maintenance: false, inactivityPolicy: false, mailQueue: null, offsite: null, update: null },
	sinceStart: {},
	queues: { openReports: 3, waitingSignUps: 2, newProblemReports: 1 },
	adminActions: []
};

afterEach(() => {
	cleanup();
	vi.clearAllMocks();
});

describe('AdminHome', () => {
	it('shows the totals and badges the tiles, naming no one', async () => {
		vi.mocked(getDashboard).mockResolvedValue(answer as never);
		render(AdminHome, { context: testContext().context });
		const totals = await screen.findByRole('region', { name: 'Server totals' });
		expect(await within(totals).findByText('14')).toBeTruthy();
		expect(within(totals).getByText('active this week')).toBeTruthy();
		for (const group of [
			'People',
			'Sign-in and security',
			'Learning content',
			'Server',
			'Community and feedback',
			'Maintenance'
		])
			expect(screen.getByRole('heading', { name: group })).toBeTruthy();
		// Each place says what its page holds (the designer review).
		expect(screen.getByRole('link', { name: /^Email/ }).textContent).toContain('SMTP');
		expect(screen.getByRole('link', { name: /^Sign-up and invites/ }).textContent).toContain('2');
		expect(screen.getByRole('link', { name: /^Reports about people/ }).getAttribute('href')).toBe(
			'/settings?tab=admin&section=reports'
		);
		expect(screen.getByRole('link', { name: /^Packs/ }).getAttribute('href')).toBe(
			'/settings?tab=admin&section=packs'
		);
		expect(screen.getByRole('link', { name: /^Activity log/ }).getAttribute('href')).toBe(
			'/settings?tab=admin&section=audit'
		);
	});

	it('badges the health tile from a run of the checks when the dashboard has no recent counts', async () => {
		vi.mocked(getDashboard).mockResolvedValue({
			...answer,
			health: { ok: 0, warning: 0, problem: 0 },
			healthRecent: false
		} as never);
		vi.mocked(dashboardHealth).mockResolvedValue({ ok: 9, warning: 2, problem: 1 });
		render(AdminHome, { context: testContext().context });
		const health = await screen.findByRole('link', { name: /^Health/ });
		await vi.waitFor(() => expect(health.textContent).toContain('3'));
		expect(dashboardHealth).toHaveBeenCalledTimes(1);
	});

	it('keeps the list when the totals cannot be loaded', async () => {
		vi.mocked(getDashboard).mockRejectedValue(new Error('down'));
		render(AdminHome, { context: testContext().context });
		expect(await screen.findByText('The totals can’t be loaded right now.')).toBeTruthy();
		expect(screen.getByRole('link', { name: /^Accounts/ })).toBeTruthy();
	});
});
