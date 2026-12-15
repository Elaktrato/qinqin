// User groups (#313): the server administrator makes a group and a group admin; on a phone the group admin
// invites an account by its username and makes an invite link; the invited person accepts, a third person joins
// with the link; members see the group but not its members; the lock keeps a member in.

import { randomBytes } from 'node:crypto';
import type { Browser, Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { Api, login, sessionState, signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

async function account(
	server: { url: string },
	admin: Api,
	prefix: string
): Promise<{ username: string; password: string; api: Api }> {
	const username = `${prefix}-${randomBytes(4).toString('hex')}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	// The shared sign-in (support/api.ts): its own forwarded address, so the
	// per-address sign-in limit never trips, and a failed sign-in fails here.
	return { username, password, api: new Api(server.url, await login(server.url, username, password)) };
}

async function signedInPage(
	browser: Browser,
	baseURL: string,
	who: { username: string; password: string }
): Promise<Page> {
	const ctx = await browser.newContext({
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: await sessionState(baseURL, who.username, who.password)
	});
	return ctx.newPage();
}

test('a group admin invites people; members see the group, not its members', async ({
	page,
	browser,
	baseURL,
	admin,
	learner,
	server
}) => {
	const name = `Class ${randomBytes(3).toString('hex')}`;
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', {
		name,
		description: 'Thursdays'
	});
	const me = (await learner.api.get<{ id: number }>('/api/auth/me')) as { id: number };
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, {
		role: 'groupAdmin',
		currentPassword: ADMIN.password
	});
	const tom = await account(server, admin, 'tom');
	const ann = await account(server, admin, 'ann');

	// The group admin's pages: the group, Manage → Members and settings, invite a person by username.
	await page.goto('/groups');
	await page.getByRole('link', { name: new RegExp(name) }).click();
	await expect(page.getByRole('heading', { level: 1, name })).toBeVisible();
	await page.getByRole('link', { name: msg('groups.page.manage') }).click();
	await expect(page.getByRole('heading', { name: msg('groups.admin.needs') })).toHaveCount(0);
	await page.getByRole('link', { name: new RegExp(msg('groups.admin.manage')) }).click();
	await page.getByRole('textbox', { name: msg('groups.members.username'), exact: true }).fill(tom.username);
	await page.getByRole('button', { name: msg('groups.members.ask'), exact: true }).click();
	await expect(
		page.getByRole('status').filter({ hasText: msg('groups.members.asked', { name: tom.username }) })
	).toBeVisible();
	await expect(page.getByText(tom.username, { exact: true })).toBeVisible();
	await expect(page.getByText(msg('groups.status.pending')).first()).toBeVisible();
	await expectNoSidewaysScroll(page, 'the members and settings page');

	// An invite link for people with an account.
	await page.goto(`/groups/${group.id}/invites`);
	await page.getByRole('button', { name: msg('admin.invites.create') }).click();
	const link = await page.getByRole('textbox', { name: msg('groups.invites.joinLink'), exact: true }).inputValue();
	expect(link).toMatch(/\/groups#join=[A-Za-z0-9_-]{43}$/);
	await expect(page.getByText(msg('groups.invites.noNewAccounts'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'the invite links page');

	// tom accepts the invitation on his phone; he sees the group admins, never the member list.
	const tomPage = await signedInPage(browser, baseURL!, tom);
	await tomPage.goto('/groups');
	await tomPage.getByRole('button', { name: msg('groups.request.acceptNamed', { name }) }).click();
	await expect(
		tomPage.getByRole('status').filter({ hasText: msg('groups.request.accepted', { name }) })
	).toBeVisible();
	await tomPage.getByRole('link', { name: new RegExp(name) }).click();
	await expect(tomPage.getByRole('heading', { level: 1, name })).toBeVisible();
	await expect(tomPage.getByText(msg('groups.admins', { names: learner.username })).first()).toBeVisible();
	await tomPage.getByRole('tab', { name: msg('groups.page.tab.members') }).click();
	await expect(tomPage.getByText(msg('groups.page.membersHidden'))).toBeVisible();
	await expectNoSidewaysScroll(tomPage, 'the group page as a member');

	// ann joins with the link: the fragment opens the join sheet with the group found, she joins.
	const annPage = await signedInPage(browser, baseURL!, ann);
	await annPage.goto(link);
	await annPage.getByRole('button', { name: msg('groups.join.submitNamed', { name }), exact: true }).click();
	await expect(annPage.getByRole('status').filter({ hasText: msg('groups.join.done', { name }) })).toBeVisible();
	await expect(annPage).toHaveURL(/\/groups$/);

	// The group admin locks the group: tom can no longer leave, the server says so too.
	await page.goto(`/groups/${group.id}/manage`);
	await page.getByRole('switch', { name: new RegExp(msg('groups.manage.canLeave')) }).click();
	await page.getByRole('button', { name: msg('groups.settings.save'), exact: true }).click();
	await expect(page.getByRole('status').filter({ hasText: msg('groups.settings.saved') })).toBeVisible();
	await tomPage.reload();
	await expect(tomPage.getByText(msg('groups.leave.locked'))).toBeVisible();
	await expect(tomPage.getByRole('button', { name: msg('groups.leave.submit') })).toHaveCount(0);
	const res = await fetch(`${server.url}/api/groups/${group.id}/leave`, {
		method: 'POST',
		headers: { authorization: `Bearer ${tom.api.token}` }
	});
	expect(res.status).toBe(409);

	// A member reaches none of the group admin's routes; someone outside the group not even the group.
	const asTom = await fetch(`${server.url}/api/groups/${group.id}/members`, {
		headers: { authorization: `Bearer ${tom.api.token}` }
	});
	expect(asTom.status).toBe(403);
	const outsider = await account(server, admin, 'out');
	const asOutsider = await fetch(`${server.url}/api/groups/${group.id}`, {
		headers: { authorization: `Bearer ${outsider.api.token}` }
	});
	expect(asOutsider.status).toBe(404);
});

test('the server administrator manages a group in Settings → Admin → Groups', async ({ page, admin }) => {
	const name = `Club ${randomBytes(3).toString('hex')}`;
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=groups');
	await page.getByRole('textbox', { name: msg('groups.field.name'), exact: true }).fill(name);
	await page.getByRole('button', { name: msg('admin.groups.create.submit') }).click();
	await expect(page.getByRole('heading', { name })).toBeVisible();
	await expect(page.getByText(msg('admin.groups.noAdminsHint'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'an admin group view');

	// Allowing new accounts asks for the administrator's password first.
	await page.getByRole('switch', { name: new RegExp(`^${msg('admin.groups.field.newAccounts')}`) }).click();
	await page.getByRole('button', { name: msg('groups.settings.save'), exact: true }).click();
	const sheet = page.getByRole('dialog', { name: msg('admin.groups.confirm.title') });
	await expect(sheet.getByText(msg('admin.groups.confirm.newAccounts'))).toBeVisible();
	await sheet.getByLabel(msg('common.confirm.password')).fill(ADMIN.password);
	await sheet.getByRole('button', { name: msg('admin.groups.confirm.submit') }).click();
	await expect(page.getByRole('status').filter({ hasText: msg('groups.settings.saved') })).toBeVisible();

	// Delete it: typed name and password.
	await page.getByRole('button', { name: msg('admin.groups.delete.open') }).click();
	const dialog = page.getByRole('dialog');
	await dialog.getByLabel(msg('admin.groups.delete.typeToConfirm', { name })).fill(name);
	await dialog.getByLabel(msg('common.confirm.password')).fill(ADMIN.password);
	await dialog.getByRole('button', { name: msg('admin.groups.delete.submit') }).click();
	await expect(page.getByRole('heading', { name: msg('admin.groups.title'), level: 2 })).toBeVisible();
	await expect(page.getByText(name)).toHaveCount(0);
});
