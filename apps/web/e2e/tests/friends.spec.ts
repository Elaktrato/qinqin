// Friends (#236) on a phone: a learner asks another account by user name (the form answers alike for anyone), the
// friend accepts and shares their streak, the learner sees it, nudges them and proposes a shared goal; the friend
// sees the nudge as a banner once and accepts the goal, and the learner sees the shared bar.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('ask, accept, share, nudge and a shared goal', async ({ page, browser, baseURL, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	const friend = `mei-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username: friend, password });
	const login = await fetch(`${baseURL}/api/auth/login`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ username: friend, password }) });
	const { token } = (await login.json()) as { token: string };
	const as = (method: string, path: string, body?: unknown) =>
		fetch(`${baseURL}${path}`, { method, headers: { authorization: `Bearer ${token}`, 'content-type': 'application/json' }, body: body === undefined ? undefined : JSON.stringify(body) });
	const me = await learner.api.get<{ id: number; username: string }>('/api/auth/me');

	// The learner asks by exact user name.
	await page.goto('/friends');
	await expect(page.getByRole('heading', { level: 1, name: msg('friends.title') })).toBeVisible();
	await page.getByRole('textbox', { name: msg('friends.add.name') }).fill(friend);
	await page.getByRole('button', { name: msg('friends.add.send') }).click();
	await expect(page.getByText(msg('friends.add.sent'))).toBeVisible();
	await expect(page.getByRole('list', { name: msg('friends.requests.out') })).toContainText(friend);

	// The friend accepts and shares the streak.
	const list = (await (await as('GET', '/api/friends')).json()) as { incoming: { id: number }[] };
	expect((await as('POST', `/api/friend-requests/${list.incoming[0].id}/accept`)).status).toBe(204);
	expect((await as('PUT', '/api/friends/sharing', { streak: true, goal: false, week: false, course: false })).status).toBe(200);

	await page.reload();
	const friends = page.getByRole('list', { name: msg('friends.list.title') });
	await expect(friends).toContainText(friend);
	await expect(friends).toContainText(msg('friends.shared.streak', { count: 0 }));
	await expectNoSidewaysScroll(page, 'the friends page');
	await page.getByRole('button', { name: msg('friends.nudge.sendNamed', { name: friend, nudge: msg('friends.nudge.keepGoing') }) }).click();
	await expect(page.getByText(msg('friends.nudge.sent', { name: friend }))).toBeVisible();
	await page.getByRole('button', { name: msg('friends.goal.proposeNamed', { name: friend }) }).click();
	await expect(page.getByText(msg('friends.goal.proposed', { minutes: 20, name: friend }))).toBeVisible();

	// The friend sees the nudge once and accepts the goal.
	const ctx = await browser.newContext({ viewport: PHONE, storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: token }] }] } });
	const other = await ctx.newPage();
	await other.goto('/');
	const banner = other.locator('.friend-nudges section');
	await expect(banner).toContainText(msg('friends.nudges.keepGoing', { name: me.username }));
	await expectNoSidewaysScroll(other, 'the nudge banner');
	await other.getByRole('button', { name: msg('friends.nudges.close') }).click();
	await expect(banner).toHaveCount(0);
	await other.goto('/friends');
	await expect(other.getByText(msg('friends.goal.offer', { minutes: 20, name: me.username }))).toBeVisible();
	await other.getByRole('button', { name: msg('friends.goal.accept') }).click();
	await expect(other.getByText(msg('friends.goal.saved', { name: me.username }))).toBeVisible();
	await ctx.close();

	await page.reload();
	await expect(page.getByRole('progressbar', { name: msg('friends.goal.barNamed', { name: friend }) })).toBeVisible();
});
