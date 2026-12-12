// Off-site backups (#233): an administrator on a phone sets the backup passphrase, sends backups to the server's
// directory (QINQIN_BACKUP_LOCAL_DIR, which support/server.ts gives every e2e server), backs up now and runs a restore
// test with the passphrase. The passphrase and the own password never come back in an answer.

import { expect, test } from '../support/fixtures';
import { signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { confirmAsAdmin } from '../support/adminConfirm';
import { msg, msgPattern } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const PASSPHRASE = 'e2e passphrase of the admin';

test('an administrator backs up to the server directory and tests the restore', async ({ page, admin }) => {
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=backup');
	await expect(page.getByRole('heading', { name: msg('admin.offsite.title'), exact: true })).toBeVisible();
	await expect(page.getByTestId('offsite-status')).toContainText(msg('admin.offsite.status.never'));

	// The passphrase, twice, with the own password.
	await page.getByLabel(msg('admin.offsite.passphrase.new'), { exact: true }).fill(PASSPHRASE);
	await page.getByLabel(msg('admin.offsite.passphrase.again'), { exact: true }).fill(PASSPHRASE);
	await page.getByRole('button', { name: msg('admin.offsite.passphrase.save') }).click();
	await confirmAsAdmin(page, msg('admin.offsite.keyTitle'), msg('admin.offsite.passphrase.save'));
	await expect(page.getByRole('status').filter({ hasText: msg('admin.offsite.passphrase.saved') })).toBeVisible();

	// The target: the directory on the server.
	await page.getByRole('radio', { name: msg('admin.offsite.target.local') }).click();
	await expect(page.getByText(msg('admin.offsite.local.on'))).toBeVisible();
	await page.getByRole('button', { name: msg('admin.offsite.save'), exact: true }).click();
	await confirmAsAdmin(page, msg('admin.offsite.saveTitle'), msg('admin.offsite.save'));
	await expect(page.getByRole('status').filter({ hasText: msg('admin.offsite.saved') })).toBeVisible();

	// Back up now: the page follows the run until it is done.
	await page.getByRole('button', { name: msg('admin.offsite.run') }).click();
	await expect(
		page.getByTestId('offsite-status').getByText(msgPattern('admin.offsite.status.lastSuccess'))
	).toBeVisible({ timeout: 60_000 });

	// The restore test with the passphrase.
	await page.getByLabel(msg('admin.offsite.test.passphrase'), { exact: true }).fill(PASSPHRASE);
	await page.getByRole('button', { name: msg('admin.offsite.test.start') }).click();
	await expect(page.getByTestId('offsite-status').getByText(msgPattern('admin.offsite.status.testOk'))).toBeVisible({
		timeout: 60_000
	});
	await expectNoSidewaysScroll(page, 'Settings → Admin → Backup with off-site backups');

	const answer = await admin.get<Record<string, unknown>>('/api/admin/offsite-backup');
	expect(JSON.stringify(answer)).not.toContain(PASSPHRASE);
	expect(JSON.stringify(answer)).not.toContain(ADMIN.password);
});

test('only administrators reach the off-site backup routes', async ({ learner, server }) => {
	for (const [method, path] of [
		['GET', '/api/admin/offsite-backup'],
		['POST', '/api/admin/offsite-backup/run']
	]) {
		const res = await fetch(`${server.url}${path}`, {
			method,
			headers: { Authorization: `Bearer ${learner.api.token}` }
		});
		expect(res.status, `${method} ${path} as a learner`).toBe(403);
		const anonymous = await fetch(`${server.url}${path}`, { method });
		expect(anonymous.status, `${method} ${path} anonymous`).toBe(401);
	}
});
