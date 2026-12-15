// The health checks (#309): an administrator opens Settings → Admin → Health on a phone, sees the summary and the
// passed checks folded away by area, rebuilds the search index from the page, and a learner cannot reach the route.

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('an administrator checks the server and runs a repair', async ({ page, admin }) => {
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=health');
	await expect(page.getByRole('heading', { name: msg('admin.health.title'), exact: true }).first()).toBeVisible();
	const summary = page.getByTestId('health-summary');
	await expect(summary).toContainText(/\d/, { timeout: 30_000 });
	// The database of the e2e server is healthy: its area is folded away as passed.
	await expect(page.locator('summary').filter({ hasText: msg('admin.health.area.database') })).toBeVisible();
	await expect(page.getByText('qinqin doctor', { exact: true })).toBeVisible();
	await expectNoSidewaysScroll(page, 'Settings → Admin → Health');

	// A repair through the route the page uses (the search index has nothing to report on a fresh server, so the
	// button may not show): it is accepted, runs in the background and the page checks again.
	const res = await admin.post<{ repair: string; running: boolean }>('/api/admin/health/repair', {
		repair: 'reindexSearch'
	});
	expect(res.running).toBe(true);
	await page.getByRole('button', { name: msg('admin.health.run') }).click();
	await expect(summary).toContainText(/\d/);
	await expectNoSidewaysScroll(page, 'Settings → Admin → Health after a check');
});

test('a learner cannot run the health checks', async ({ learner, server }) => {
	const res = await fetch(`${server.url}/api/admin/health`, {
		headers: { Authorization: `Bearer ${learner.api.token}` }
	});
	expect(res.status).toBe(403);
	const anonymous = await fetch(`${server.url}/api/admin/health`);
	expect(anonymous.status).toBe(401);
});
