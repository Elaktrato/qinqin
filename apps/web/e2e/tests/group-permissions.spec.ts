// Permissions per group (#319): the server administrator denies uploads for a group, a group admin turns the theme
// off for it; a member then sees notes instead of those controls, and the server refuses the requests. Fresh
// accounts only, and the server defaults stay as they are (the server is shared by the specs).

import { randomBytes } from 'node:crypto';
import type { Browser, Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { Api, sessionState, signInPage } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

/** A RegExp source matching `text` literally (the de and ja labels hold no metacharacters today; a name may). */
const literal = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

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

test('a group denies uploads and a group admin turns the theme off; the member sees notes', async ({
	page,
	browser,
	baseURL,
	admin,
	server
}) => {
	const name = `Kids ${randomBytes(3).toString('hex')}`;
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', { name });
	const kim = await account(server, admin, 'kim');
	const lee = await account(server, admin, 'lee');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${kim.id}`, {
		role: 'groupAdmin',
		currentPassword: ADMIN.password
	});
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${lee.id}`, { role: 'member' });

	// The server administrator: Server admin → Roles (the server's defaults, #367), then Groups → the group → Permissions.
	await signInPage(page, admin.base, ADMIN.username, ADMIN.password);
	await page.goto('/settings?tab=admin&section=roles');
	await expect(page.getByRole('heading', { name: msg('groups.permissions.defaults.heading') })).toBeVisible();
	await page.goto('/settings?tab=admin&section=groups');
	await page.getByRole('link', { name: new RegExp(`^${literal(name)}`) }).click();
	await expect(page.getByRole('heading', { name: msg('groups.permissions.heading') })).toBeVisible();
	const adminSection = page.getByRole('region', { name: msg('groups.permissions.heading') });
	const uploads = adminSection.getByLabel(msg('groups.permissions.key.uploadTexts.label'));
	await expect(uploads).toBeEnabled();
	// The section's status is in the accessibility tree, empty, before the change (#446): a live region created
	// with its text is not announced.
	await expect(adminSection.getByRole('status')).toHaveText('');
	await uploads.selectOption('deny');
	// The section's own status, word for word ("Saved." is also the start of other statuses on the page).
	await expect(adminSection.getByRole('status')).toHaveText(msg('groups.permissions.saved'));
	await expectNoSidewaysScroll(page, 'a group’s permissions as the server administrator');

	// The group admin narrows: the theme is turned off for the group.
	const kimPage = await signedInPage(browser, baseURL!, kim);
	await kimPage.goto(`/groups/${group.id}/admin/permissions`);
	const kimSection = kimPage.getByRole('region', { name: msg('groups.permissions.heading') });
	const theme = kimSection.getByRole('switch', {
		name: new RegExp(`^${literal(msg('groups.permissions.key.changeTheme.label'))}`)
	});
	await expect(theme).toHaveAttribute('aria-checked', 'true');
	await expect(
		kimSection.getByRole('switch', {
			name: new RegExp(`^${literal(msg('groups.permissions.key.uploadTexts.label'))}`)
		})
	).toBeDisabled();
	await expect(kimSection.getByRole('status')).toHaveText('');
	await theme.click();
	// The answer first, then what it stored (the switch shows the change while the save is out, #446).
	await expect(kimSection.getByRole('status')).toHaveText(msg('groups.permissions.saved'));
	await expect(theme).toHaveAttribute('aria-checked', 'false');
	await expectNoSidewaysScroll(kimPage, 'a group’s permissions as its group admin');

	// The member: notes instead of the controls, and the server refuses.
	const leePage = await signedInPage(browser, baseURL!, lee);
	await leePage.goto('/settings?tab=appearance');
	await expect(leePage.getByText(msg('groups.permissions.off.changeTheme'))).toBeVisible();
	await expect(leePage.getByRole('radiogroup', { name: msg('settings.appearance.mode.legend') })).toHaveCount(0);
	const upload = await fetch(`${server.url}/api/library/import`, {
		method: 'POST',
		headers: { authorization: `Bearer ${lee.api.token}`, 'content-type': 'application/json' },
		body: '{}'
	});
	expect(upload.status).toBe(403);
	expect(((await upload.json()) as { error: string; permission: string }).permission).toBe('uploadTexts');
	const mine = await lee.api.get<{ permissions: Record<string, { allowed: boolean; reason: string }> }>(
		'/api/account/permissions'
	);
	expect(mine.permissions.uploadTexts).toEqual({ allowed: false, reason: 'denied' });
	expect(mine.permissions.changeTheme).toEqual({ allowed: false, reason: 'denied' });
	expect(mine.permissions.aiOwnKey.allowed).toBe(true);
});
