// Applying an update from Settings (#153, #155): with no provider configured (the default) an administrator sees
// the manual mode on a phone; the routes refuse a learner and an anonymous caller. The provider paths run against
// fake servers in the Go tests; the real providers are on the plan's local follow-up.

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('an administrator sees the update provider of the server', async ({ page, admin }) => {
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=updates');
	await expect(page.getByRole('heading', { name: msg('admin.update.apply.title') })).toBeVisible();
	await expect(page.getByText(msg('admin.update.apply.provider.manual'))).toBeVisible();
	// Nothing configured: no test button, no update button.
	await expect(page.getByRole('button', { name: msg('admin.update.apply.test') })).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'Settings → Admin → Updates');
});

test('only an administrator can apply an update', async ({ admin, learner, server }) => {
	for (const [method, path] of [
		['GET', '/api/admin/update/apply'],
		['POST', '/api/admin/update/apply'],
		['POST', '/api/admin/update/provider/test'],
		['POST', '/api/admin/update/seed']
	]) {
		const anonymous = await fetch(`${server.url}${path}`, { method });
		expect(anonymous.status, `${method} ${path} anonymous`).toBe(401);
		const asLearner = await fetch(`${server.url}${path}`, {
			method,
			headers: { Authorization: `Bearer ${learner.api.token}` }
		});
		expect(asLearner.status, `${method} ${path} as a learner`).toBe(403);
	}
	const res = await fetch(`${server.url}/api/admin/update/apply`, {
		method: 'POST',
		headers: { Authorization: `Bearer ${admin.token}`, 'Content-Type': 'application/json' },
		body: JSON.stringify({ target: '9.9.9', confirm: true, currentPassword: 'x' })
	});
	expect(res.status).toBe(409);
	expect((await res.json()).reason).toBe('no_provider');
});
