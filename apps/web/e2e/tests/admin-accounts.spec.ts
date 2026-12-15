// The accounts (#367, AdminUsers, AdminUser, AdminConfirm, AdminAudit boards): the administrator finds an account,
// signs it out everywhere through the confirm sheet — which asks for the administrator's own password, as every
// destructive account action does (contract 146) — and finds the action in the activity log.

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('signing an account out everywhere asks for the own password and lands in the activity log', async ({
	page,
	admin,
	learner
}) => {
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=users');
	await expect(page.getByRole('heading', { name: msg('admin.section.users'), level: 1 })).toBeVisible();
	await page.getByRole('searchbox', { name: msg('admin.users.search') }).fill(learner.username);
	await page.getByRole('link', { name: new RegExp(learner.username) }).click();
	await expect(page.getByRole('heading', { name: learner.username, level: 1 })).toBeVisible();
	await expectNoSidewaysScroll(page, 'Server admin → one account');

	await page.getByRole('button', { name: new RegExp(`^${msg('admin.user.signOut')}`) }).click();
	const sheet = page.getByRole('dialog', { name: msg('admin.user.signOut.title', { name: learner.username }) });
	await expect(sheet.getByText(msg('admin.user.logged'))).toBeVisible();
	const confirm = sheet.getByRole('button', { name: msg('admin.user.signOut.confirm'), exact: true });
	await expect(confirm).toBeDisabled();
	await sheet.getByLabel(msg('common.confirm.password')).fill('not-the-password');
	await confirm.click();
	await expect(sheet.getByRole('alert')).toHaveText(msg('admin.reauth.error.wrongPassword'));
	await sheet.getByLabel(msg('common.confirm.password')).fill(ADMIN.password);
	await confirm.click();
	await expect(sheet).toBeHidden();
	await expect(page.getByRole('status').filter({ hasText: learner.username })).toBeVisible();

	// The learner's own session is gone.
	await expect
		.poll(() =>
			fetch(`${learner.api.base}/api/auth/me`, {
				headers: { authorization: `Bearer ${learner.api.token}` }
			}).then((r) => r.status)
		)
		.toBe(401);

	await page.goto('/settings?tab=admin&section=audit');
	await expect(page.getByRole('heading', { name: msg('admin.section.audit'), level: 1 })).toBeVisible();
	await expect(page.locator('main')).toContainText(learner.username);
	await expectNoSidewaysScroll(page, 'Server admin → activity log');
});
