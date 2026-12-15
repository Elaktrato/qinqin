// Defaults for new members (#314): a group admin sets a default on the group's page; a member who joins later gets
// it, and "Apply to existing members" gives it to those already in the group after a count, never over a choice
// someone made. Fresh accounts only; the server's own defaults stay as they are (the server is shared by the specs).

import { randomBytes } from 'node:crypto';
import type { Browser, Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { Api, sessionState } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

async function account(
	server: { url: string },
	admin: Api,
	prefix: string
): Promise<{ id: number; username: string; password: string; api: Api }> {
	const username = `${prefix}-${randomBytes(4).toString('hex')}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	const res = await fetch(`${server.url}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ username, password })
	});
	const { token } = (await res.json()) as { token: string };
	const api = new Api(server.url, token);
	const me = await api.get<{ id: number }>('/api/auth/me');
	return { id: me.id, username, password, api };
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

async function journalOn(api: Api): Promise<boolean> {
	const list = await api.get<{ id: string; enabled: boolean }[]>('/api/features');
	return list.find((f) => f.id === 'journal')?.enabled ?? true;
}

test('a group admin sets a default; a new member gets it, existing members after a count', async ({
	browser,
	baseURL,
	admin,
	server
}) => {
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', {
		name: `Class ${randomBytes(3).toString('hex')}`
	});
	const kim = await account(server, admin, 'kim');
	const lee = await account(server, admin, 'lee');
	const ann = await account(server, admin, 'ann');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${kim.id}`, {
		role: 'groupAdmin',
		currentPassword: ADMIN.password
	});
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${lee.id}`, { role: 'member' });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${ann.id}`, { role: 'member' });
	// Ann chose for herself before: the default never changes that.
	await ann.api.call('PUT', '/api/features/journal', { enabled: true });

	// The group admin: the group's page → Defaults for new members → Journal off → Save.
	const kimPage = await signedInPage(browser, baseURL!, kim);
	await kimPage.goto(`/groups/${group.id}/admin/defaults`);
	await expect(
		kimPage.getByRole('heading', { name: msg('groups.defaults.heading.group'), exact: true })
	).toBeVisible();
	await kimPage.getByRole('combobox', { name: msg('features.journal.title') }).selectOption('off');
	await kimPage.getByRole('button', { name: msg('groups.defaults.save') }).click();
	await expect(kimPage.getByRole('status').filter({ hasText: msg('groups.defaults.saved') })).toBeVisible();
	await expectNoSidewaysScroll(kimPage, 'a group’s defaults as its group admin');

	// A member who joins now gets the default.
	const new1 = await account(server, admin, 'neo');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${new1.id}`, { role: 'member' });
	expect(await journalOn(new1.api)).toBe(false);

	// Existing members: count first (kim and lee have not chosen; ann has), then apply.
	await kimPage.getByRole('button', { name: msg('groups.defaults.apply.preview') }).click();
	await expect(kimPage.getByText(msg('groups.defaults.apply.count', { count: 2 }))).toBeVisible();
	expect(await journalOn(lee.api)).toBe(true);
	await kimPage.getByRole('button', { name: msg('groups.defaults.apply.submit'), exact: true }).click();
	await expect(
		kimPage.getByRole('status').filter({ hasText: msg('groups.defaults.apply.done', { count: 2 }) })
	).toBeVisible();
	expect(await journalOn(lee.api)).toBe(false);
	expect(await journalOn(ann.api)).toBe(true);
});
