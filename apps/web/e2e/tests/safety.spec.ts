// Safety (#329) on a phone: a member reports and blocks the group's admin from the group's page (the dialog says who
// reads it and that the reporter stays private), finds the block in Settings → Privacy and lifts it; the server
// administrator sees the report with the reporter in Admin → Reports and warns; the warned group admin sees the
// warning once, without the reporter's name, and their group's queue never shows a report about themselves.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('report and block a group admin, the queues, a warning', async ({ page, browser, baseURL, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', { name: `Class ${tag}`, description: '' });
	const me = await learner.api.get<{ id: number; username: string }>('/api/auth/me');
	// The teacher: another account, the group's admin.
	const teacher = `teacher-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username: teacher, password });
	const login = await fetch(`${baseURL}/api/auth/login`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ username: teacher, password }) });
	const { token } = (await login.json()) as { token: string };
	const user = (await (await fetch(`${baseURL}/api/auth/me`, { headers: { authorization: `Bearer ${token}` } })).json()) as { id: number };
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${user.id}`, { role: 'groupAdmin', currentPassword: ADMIN.password });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, { role: 'member' });

	// The member reports the teacher and blocks them in the same step.
	await page.goto(`/groups/${group.id}`);
	await page.getByRole('button', { name: msg('safety.person.reportNamed', { name: teacher }) }).click();
	const dialog = page.getByRole('dialog', { name: msg('safety.report.titleNamed', { name: teacher }) });
	await expect(dialog).toContainText(msg('safety.report.whoGroup'));
	await expect(dialog).toContainText(msg('safety.report.private'));
	await expectNoSidewaysScroll(page, 'the report dialog');
	await dialog.getByRole('combobox', { name: msg('safety.report.reason') }).selectOption('harassment');
	await dialog.getByRole('textbox', { name: msg('safety.report.note') }).fill(`Rude ${tag}`);
	await dialog.getByRole('checkbox', { name: msg('safety.report.alsoBlockNamed', { name: teacher }) }).check();
	await dialog.getByRole('button', { name: msg('safety.report.send') }).click();
	await expect(page.getByText(msg('safety.report.sentBlocked', { name: teacher }))).toBeVisible();

	// Settings → Privacy lists the block; unblocking removes it.
	await page.goto('/settings?tab=privacy');
	const blocked = page.getByRole('list', { name: msg('safety.blocked.title') });
	await expect(blocked).toContainText(teacher);
	await expectNoSidewaysScroll(page, 'Settings → Privacy');
	await page.getByRole('button', { name: msg('safety.blocked.unblockNamed', { name: teacher }) }).click();
	await expect(page.getByText(msg('safety.blocked.none'))).toBeVisible();

	// The teacher's own group queue never shows the report about them.
	const reports = await (await fetch(`${baseURL}/api/groups/${group.id}/reports`, { headers: { authorization: `Bearer ${token}` } })).json();
	expect(reports).toEqual({ reports: [] });

	// The server administrator sees it with the reporter and warns.
	const adminCtx = await browser.newContext({ viewport: PHONE, storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: admin.token }] }] } });
	const adminPage = await adminCtx.newPage();
	await adminPage.goto('/settings?tab=admin&section=reports');
	const queue = adminPage.getByRole('list', { name: msg('safety.queue.title') });
	await expect(queue).toContainText(`Rude ${tag}`);
	await expect(queue).toContainText(msg('safety.queue.reportedBy', { name: me.username }));
	await expectNoSidewaysScroll(adminPage, 'Admin → Reports');
	await adminPage.getByRole('button', { name: msg('safety.queue.actionNamed', { action: msg('safety.action.warn'), name: teacher }) }).first().click();
	const warn = adminPage.getByRole('dialog', { name: msg('safety.queue.warnTitle', { name: teacher }) });
	await warn.getByRole('textbox', { name: msg('safety.queue.message') }).fill(`Please be kind ${tag}`);
	await warn.getByRole('button', { name: msg('safety.action.warn') }).click();
	await expect(adminPage.getByText(msg('safety.queue.noneOpen'))).toBeVisible();
	await adminCtx.close();

	// The teacher sees the warning once, without the reporter.
	const teacherCtx = await browser.newContext({ viewport: PHONE, storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: token }] }] } });
	const teacherPage = await teacherCtx.newPage();
	await teacherPage.goto('/');
	const banner = teacherPage.locator('.safety-warnings section');
	await expect(banner).toContainText(`Please be kind ${tag}`);
	await expect(banner).toContainText(msg('safety.warning.fromServer'));
	await expect(banner).not.toContainText(me.username);
	await expectNoSidewaysScroll(teacherPage, 'the warning banner');
	await teacherPage.getByRole('button', { name: msg('safety.warning.close') }).click();
	await expect(banner).toHaveCount(0);
	await teacherPage.reload();
	await expect(teacherPage.getByRole('heading', { level: 1 }).first()).toBeVisible();
	await expect(teacherPage.locator('.safety-warnings section')).toHaveCount(0);
	await teacherCtx.close();
});
