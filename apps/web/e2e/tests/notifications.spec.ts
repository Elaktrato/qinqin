// The inbox behind the bell (#365) on a phone: someone asks the learner to be friends; the bell gets its dot and says
// how many are new; the inbox lists the request, which is accepted in place; Mark all read empties the bell.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('a friend request in the bell, accepted in place', async ({ page, admin, baseURL, learner }) => {
	const other = `lena-${randomBytes(3).toString('hex')}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username: other, password });
	const login = await fetch(`${baseURL}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ username: other, password })
	});
	const { token } = (await login.json()) as { token: string };
	const me = await learner.api.get<{ username: string }>('/api/auth/me');
	const asked = await fetch(`${baseURL}/api/friend-requests`, {
		method: 'POST',
		headers: { authorization: `Bearer ${token}`, 'content-type': 'application/json' },
		body: JSON.stringify({ name: me.username })
	});
	expect(asked.status).toBe(202);

	await page.goto('/');
	const bell = page.getByRole('link', { name: msg('nav.bell.new', { count: 1 }) });
	await expect(bell).toBeVisible();
	await bell.click();
	await expect(page).toHaveURL(/\/notifications$/);
	await expect(
		page.getByRole('link', { name: new RegExp(msg('inbox.item.friendRequest', { name: other })) })
	).toBeVisible();
	await expectNoSidewaysScroll(page, 'the inbox');
	await page.getByRole('button', { name: msg('friends.requests.acceptNamed', { name: other }) }).click();
	await expect(page.getByText(msg('friends.requests.accepted', { name: other }))).toBeVisible();
	await page.reload();
	await expect(page.getByRole('link', { name: msg('nav.bell') })).toBeVisible();
});
