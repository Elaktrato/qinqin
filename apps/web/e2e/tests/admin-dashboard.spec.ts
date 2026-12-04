// The server dashboard (#338): on a phone the administrator opens Settings → Admin → Dashboard, first in the list,
// sees server-wide totals (never a name), switches the chart to 90 days and follows a link to a detail section.

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('the administrator sees the dashboard on a phone, totals only', async ({ page, admin, learner }) => {
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=dashboard');
	await expect(page.getByRole('heading', { name: msg('admin.dashboard.title'), exact: true })).toBeVisible();
	const nav = page.getByRole('navigation', { name: msg('settings.admin.sections') });
	await expect(nav.getByRole('link').first()).toHaveText(msg('settings.admin.dashboard'));

	const board = page.getByTestId('dashboard');
	await expect(board.getByRole('heading', { name: msg('admin.dashboard.users') })).toBeVisible();
	await expect(page.getByTestId('dashboard-chart').locator('li')).toHaveCount(30);
	// Nothing names a person.
	await expect(board).not.toContainText(learner.username);
	await expectNoSidewaysScroll(page, 'Admin → Dashboard');

	await page.getByLabel(msg('admin.dashboard.window'), { exact: true }).selectOption('90');
	await expect(page.getByTestId('dashboard-chart').locator('li')).toHaveCount(90);
	await expectNoSidewaysScroll(page, 'Admin → Dashboard, 90 days');

	await board.getByRole('link', { name: msg('admin.dashboard.open', { section: msg('settings.admin.health') }) }).click();
	await expect(page).toHaveURL(/section=health/);
});
