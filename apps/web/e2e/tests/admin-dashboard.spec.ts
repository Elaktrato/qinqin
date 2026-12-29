// The server admin home (#367, AdminHome board) and the server totals (#338): on a phone the administrator opens
// Settings → Server admin, sees the totals and the list in six groups (never a name), opens the Server totals row
// under Maintenance, switches the chart to 90 days and follows a link to a detail section.

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('the administrator sees the admin home and the server totals on a phone, totals only', async ({
	page,
	admin,
	learner
}) => {
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin');
	await expect(page.getByRole('heading', { name: msg('admin.section.home'), level: 1 })).toBeVisible();
	for (const group of ['people', 'security', 'content', 'server', 'community', 'maintenance'] as const) {
		await expect(page.getByRole('heading', { name: msg(`admin.home.group.${group}`), exact: true })).toBeVisible();
	}
	await expect(page.getByRole('link', { name: new RegExp(`^${msg('admin.section.users')}`) })).toBeVisible();
	const totals = page.getByRole('region', { name: msg('admin.home.totals') });
	await expect(totals.getByText(msg('admin.home.stat.people'))).toBeVisible();
	await expect(page.locator('main')).not.toContainText(learner.username);
	await expectNoSidewaysScroll(page, 'Server admin');

	await page.getByRole('link', { name: new RegExp(`^${msg('admin.section.dashboard')}`) }).click();
	await expect(page.getByRole('heading', { name: msg('admin.section.dashboard'), level: 1 })).toBeVisible();
	const board = page.getByTestId('dashboard');
	await expect(board.getByRole('heading', { name: msg('admin.dashboard.users') })).toBeVisible();
	await expect(page.getByTestId('dashboard-chart').locator('li')).toHaveCount(30);
	await expect(board).not.toContainText(learner.username);
	await expectNoSidewaysScroll(page, 'Server admin → Server totals');

	await page.getByLabel(msg('admin.dashboard.window'), { exact: true }).selectOption('90');
	await expect(page.getByTestId('dashboard-chart').locator('li')).toHaveCount(90);

	await board
		.getByRole('link', { name: msg('admin.dashboard.open', { section: msg('admin.section.health') }) })
		.click();
	await expect(page).toHaveURL(/section=health/);
	await page.getByRole('link', { name: msg('admin.section.home') }).click();
	await expect(page).toHaveURL(/tab=admin$/);
});
