// The user overview (#315): on a phone the server administrator finds a learner in Settings → Admin → Overview with
// their numbers (never a card or deck), opens their details; the learner, a group admin, sees their group's activity
// on the group page; a plain member is refused (403) and someone outside the group gets 404.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { Api } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });
// Room for the wait on the server's one-minute activity cache below.
test.describe.configure({ timeout: 180_000 });

async function account(server: { url: string }, admin: Api, prefix: string): Promise<{ username: string; id: number; api: Api }> {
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
	return { username, id: me.id, api };
}

test('the administrator sees numbers only; a group admin sees the group activity', async ({ page, browser, baseURL, admin, learner, server }) => {
	await addCards(learner, 'ja', [{ kind: 'vocab', written: '水', reviewedDaysAgo: 0 }]);
	const name = `Class ${randomBytes(3).toString('hex')}`;
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', { name });
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, { role: 'groupAdmin', currentPassword: ADMIN.password });
	const tom = await account(server, admin, 'tom');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${tom.id}`, { role: 'member' });

	// Activity is cached for a minute on the server (another spec on this worker may have just read it): wait until
	// the review counts.
	await expect
		.poll(
			async () => {
				const p = await admin.get<{ users: { activity: { reviews7: number } }[] }>(
					`/api/admin/user-overview?q=${encodeURIComponent(learner.username)}`
				);
				return p.users[0]?.activity.reviews7;
			},
			{ timeout: 90_000, intervals: [1_000, 5_000] }
		)
		.toBe(1);

	// The administrator's overview, on a phone.
	await page.addInitScript((token) => localStorage.setItem('qinqin.token', token), admin.token);
	await page.goto('/settings?tab=admin&section=overview');
	await expect(page.getByRole('heading', { name: msg('admin.overview.title'), exact: true })).toBeVisible();
	await page.getByRole('searchbox', { name: msg('admin.overview.search') }).fill(learner.username);
	await page.getByRole('button', { name: msg('admin.overview.apply'), exact: true }).click();
	const list = page.getByTestId('overview-users');
	await expect(list).toContainText(learner.username);
	await expect(list).toContainText(msg('admin.overview.reviews', { week: '1', month: '1' }));
	await expect(list).toContainText(msg('admin.overview.since.today'));
	await expect(list).toContainText(name);
	await expectNoSidewaysScroll(page, 'Settings → Admin → Overview');
	await page.getByRole('button', { name: msg('admin.overview.detailsFor', { name: learner.username }) }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByTestId('overview-chart')).toBeVisible();
	await expect(dialog).toContainText(msg('admin.overview.detail.activeDays', { count: 1 }));
	await expectNoSidewaysScroll(page, 'a user in the overview');
	// Numbers only: the card's word is nowhere on the page.
	await expect(page.locator('body')).not.toContainText('水');
	await dialog.getByRole('button', { name: msg('common.action.close') }).click();

	// The group admin's view of the group, in another context.
	const ctx = await browser.newContext({
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: learner.api.token }] }] }
	});
	const gpage = await ctx.newPage();
	await gpage.goto(`/groups/${group.id}`);
	await expect(gpage.getByRole('heading', { name: msg('groups.activity.title') })).toBeVisible();
	const activity = gpage.getByTestId('group-activity');
	await expect(activity).toContainText(tom.username);
	await expect(activity).toContainText(msg('admin.overview.since.never'));
	await expect(activity).toContainText(msg('admin.overview.reviews', { week: '1', month: '1' }));
	await expectNoSidewaysScroll(gpage, 'the group activity');

	// A plain member is refused; someone outside the group does not learn it exists; the overview is the admin's.
	const asTom = await fetch(`${server.url}/api/groups/${group.id}/overview`, { headers: { authorization: `Bearer ${tom.api.token}` } });
	expect(asTom.status).toBe(403);
	const outsider = await account(server, admin, 'out');
	const asOutsider = await fetch(`${server.url}/api/groups/${group.id}/overview`, { headers: { authorization: `Bearer ${outsider.api.token}` } });
	expect(asOutsider.status).toBe(404);
	const notAdmin = await fetch(`${server.url}/api/admin/user-overview`, { headers: { authorization: `Bearer ${learner.api.token}` } });
	expect(notAdmin.status).toBe(403);
	await ctx.close();
});
