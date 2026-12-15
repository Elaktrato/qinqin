// Friends (#236) and profiles (#364) on a phone: a learner asks another account by user name (the form answers alike
// for anyone), the friend accepts and shares their streak with friends, the learner sees it in Community · Friends
// and on the friend's profile (and nothing the friend keeps), cheers them and proposes a shared goal there; the
// friend sees the nudge as a banner once and accepts the goal on the learner's profile, and the learner sees the bar.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { sessionState } from '../support/api';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('ask, accept, share, cheer and a shared goal', async ({ page, browser, baseURL, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	const friend = `mei-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username: friend, password });
	const login = await fetch(`${baseURL}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ username: friend, password })
	});
	const { token } = (await login.json()) as { token: string };
	const as = (method: string, path: string, body?: unknown) =>
		fetch(`${baseURL}${path}`, {
			method,
			headers: { authorization: `Bearer ${token}`, 'content-type': 'application/json' },
			body: body === undefined ? undefined : JSON.stringify(body)
		});
	const me = await learner.api.get<{ id: number; username: string }>('/api/auth/me');
	const them = (await (await as('GET', '/api/auth/me')).json()) as { id: number };

	// The learner asks by exact user name.
	await page.goto('/community/add-friend');
	await expect(page.getByRole('heading', { level: 1, name: msg('friends.add.title') })).toBeVisible();
	await page.getByRole('textbox', { name: msg('friends.add.name') }).fill(friend);
	await page.getByRole('button', { name: msg('friends.add.send') }).click();
	await expect(page.getByText(msg('friends.add.sent'))).toBeVisible();
	await page.goto('/community?tab=friends');
	await expect(page.getByRole('region', { name: msg('friends.requests.out') })).toContainText(friend);

	// The friend accepts and shares the streak with friends, keeping the about part to themselves.
	const list = (await (await as('GET', '/api/friends')).json()) as { incoming: { id: number }[] };
	expect((await as('POST', `/api/friend-requests/${list.incoming[0].id}/accept`)).status).toBe(204);
	expect((await as('PUT', '/api/profile', { name: 'Mei', about: 'Hidden text', languages: [] })).status).toBe(200);
	expect(
		(await as('PUT', '/api/friends/sharing', { streak: true, goal: false, week: false, course: false })).status
	).toBe(200);

	await page.reload();
	const friends = page.getByRole('region', { name: msg('friends.list.title') });
	await expect(friends).toContainText(friend);
	await expect(friends).toContainText(msg('friends.shared.streak', { count: 0 }));
	await expectNoSidewaysScroll(page, 'Community · Friends');

	// The friend's profile: the streak, never the about part.
	await friends.getByRole('link', { name: new RegExp(friend) }).click();
	await expect(page).toHaveURL(new RegExp(`/people/${them.id}$`));
	await expect(page.getByRole('heading', { level: 1, name: friend })).toBeVisible();
	await expect(page.getByText(msg('profile.stat.streak', { count: 0 }))).toBeVisible();
	await expect(page.getByText('Hidden text')).toHaveCount(0);
	await expectNoSidewaysScroll(page, 'a friend’s profile');
	await page.getByRole('button', { name: msg('profile.action.cheerNamed', { name: friend }) }).click();
	await expect(page.getByText(msg('friends.nudge.sent', { name: friend }))).toBeVisible();
	// The shared goal sheet (#364 SharedGoal board): the friend checked, 30 minutes on the stepper.
	await page.getByRole('button', { name: msg('friends.goal.proposeNamed', { name: friend }) }).click();
	const sheet = page.getByRole('dialog', { name: msg('friends.goal.sheetTitle') });
	await expect(sheet.getByRole('checkbox', { name: friend })).toBeChecked();
	await sheet.getByRole('button', { name: msg('friends.goal.propose'), exact: true }).click();
	await expect(page.getByText(msg('friends.goal.proposed', { minutes: 30, name: friend }))).toBeVisible();

	// The friend sees the nudge once and accepts the goal on the learner's profile.
	const ctx = await browser.newContext({
		viewport: PHONE,
		storageState: await sessionState(baseURL!, friend, password)
	});
	const other = await ctx.newPage();
	await other.goto('/');
	const banner = other.getByRole('region', { name: msg('friends.nudges.heading') });
	await expect(banner).toContainText(msg('friends.nudges.keepGoing', { name: me.username }));
	await expectNoSidewaysScroll(other, 'the nudge banner');
	await other.getByRole('button', { name: msg('friends.nudges.close') }).click();
	await expect(banner).toHaveCount(0);
	await other.goto(`/people/${me.id}`);
	await expect(other.getByText(msg('friends.goal.offer', { minutes: 30, name: me.username }))).toBeVisible();
	await other.getByRole('button', { name: msg('friends.goal.accept') }).click();
	await expect(other.getByText(msg('friends.goal.saved', { name: me.username }))).toBeVisible();
	await ctx.close();

	await page.reload();
	await expect(page.getByRole('progressbar', { name: msg('friends.goal.barNamed', { name: friend }) })).toBeVisible();
});

test('your profile, the edit page and the audience table', async ({ page }) => {
	await page.goto('/profile');
	await expect(page.getByRole('link', { name: msg('nav.settings') })).toBeVisible();
	await page.getByRole('link', { name: msg('profile.action.edit') }).click();
	await page.getByRole('textbox', { name: msg('profile.edit.name') }).fill('Ela');
	await page.getByRole('button', { name: msg('profile.edit.save') }).click();
	await expect(page).toHaveURL(/\/profile$/);
	await expect(page.getByRole('heading', { level: 1, name: 'Ela' })).toBeVisible();
	await expectNoSidewaysScroll(page, 'your profile');

	await page.getByRole('link', { name: msg('profile.action.privacy') }).click();
	await page.getByRole('button', { name: new RegExp(msg('profile.privacy.part.about')) }).click();
	await page.getByRole('radio', { name: new RegExp(msg('profile.audience.everyone')) }).click();
	await expect(page.getByText(msg('profile.privacy.saved'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'what others see');
	await page.getByRole('link', { name: msg('profile.preview.requester') }).click();
	await expect(page.getByRole('heading', { level: 1, name: 'Ela' })).toBeVisible();
	await expect(page.getByText(msg('profile.preview.note'))).toBeVisible();
});
