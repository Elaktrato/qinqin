// The inactive account policy (#341): on a phone, an administrator opens Settings → Admin → Inactive accounts, cannot
// switch the policy on before a preview of the same steps, previews who would be affected, exempts a learner, and
// switches it on with their password. It is switched off again at the end (the server is shared).

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { confirmAsAdmin } from '../support/adminConfirm';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const OFF = {
	enabled: false,
	warnMonths: 11,
	disableMonths: 0,
	deleteMonths: 12,
	exemptTokenHolders: true,
	exemptGroups: []
};

test('preview first, exempt a learner, switch on with the password', async ({ page, admin, learner }) => {
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	try {
		await page.goto('/settings?tab=admin&section=inactivity');
		await expect(page.getByRole('heading', { name: msg('admin.section.inactivity'), level: 1 })).toBeVisible();
		await expect(page.getByTestId('inactivity-state')).toContainText(msg('admin.inactivity.state.off'));

		// Switching on needs a preview of these steps first.
		await page.getByRole('switch', { name: msg('admin.inactivity.enabled') }).click();
		await expect(page.getByTestId('inactivity-preview-first')).toBeVisible();
		const save = page.getByRole('button', { name: msg('admin.inactivity.save'), exact: true });
		await expect(save).toBeDisabled();

		await page.getByRole('button', { name: msg('admin.inactivity.preview.run'), exact: true }).click();
		const preview = page.getByTestId('inactivity-preview');
		await expect(preview).toContainText(learner.username);
		await expect(preview).not.toContainText('@');
		await expect(page.getByTestId('inactivity-preview-first')).toHaveCount(0);
		await expectNoSidewaysScroll(page, 'Settings → Admin → Inactive accounts with a preview');

		// Exempt the learner: listed under the exempt accounts.
		await page
			.getByRole('button', { name: msg('admin.inactivity.exemptNamed', { name: learner.username }) })
			.click();
		await expect(page.getByTestId('inactivity-exempt')).toContainText(learner.username);

		// Switch on, confirmed with the administrator's own password in the confirm sheet.
		await expect(save).toBeEnabled();
		await save.click();
		await confirmAsAdmin(page, msg('admin.inactivity.confirmTitle'), msg('admin.inactivity.save'));
		await expect(page.getByRole('status').filter({ hasText: msg('admin.inactivity.saved.on') })).toBeVisible();
		await expect(page.getByTestId('inactivity-state')).not.toContainText(msg('admin.inactivity.state.off'));
		await expectNoSidewaysScroll(page, 'Settings → Admin → Inactive accounts');
	} finally {
		await admin.call('PUT', '/api/admin/inactivity', OFF);
		await admin.call('PUT', `/api/admin/users/${me.id}/inactivity-exempt`, { exempt: false });
	}
});

test('a learner cannot read or change the policy', async ({ learner, server }) => {
	for (const [method, path] of [
		['GET', '/api/admin/inactivity'],
		['POST', '/api/admin/inactivity/preview']
	] as const) {
		const res = await fetch(`${server.url}${path}`, {
			method,
			headers: { Authorization: `Bearer ${learner.api.token}`, 'content-type': 'application/json' },
			body: method === 'GET' ? undefined : '{}'
		});
		expect(res.status).toBe(403);
	}
});
