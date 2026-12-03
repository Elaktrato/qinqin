// Group challenges (#334) on a phone: a group admin makes a challenge with a shared total, joins it with a reviews
// target in their workspace, sees their progress and the total, and switches on that members may make challenges.
// The challenge page shows the participants as numbers only and fits 360 px.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('make a challenge, join with a target, see the numbers, allow members', async ({ page, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	const groupName = `Class ${tag}`;
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', { name: groupName, description: '' });
	const me = await learner.api.get<{ id: number; username: string }>('/api/auth/me');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, { role: 'groupAdmin', currentPassword: ADMIN.password });
	try {
		const name = `Sprint ${tag}`;
		await page.goto('/challenges');
		await expect(page.getByRole('heading', { level: 1, name: msg('challenges.title') })).toBeVisible();
		await page.getByRole('textbox', { name: msg('challenges.create.name') }).fill(name);
		await page.getByRole('combobox', { name: msg('challenges.create.total') }).selectOption('reviews');
		await page.getByRole('spinbutton', { name: msg('challenges.create.totalAmount') }).fill('50');
		await page.getByRole('button', { name: msg('challenges.create.submit') }).click();
		await expect(page.getByText(msg('challenges.create.done', { name }))).toBeVisible();
		const list = page.getByRole('list', { name: msg('challenges.list.title') });
		await expect(list).toContainText(name);
		await expectNoSidewaysScroll(page, 'the challenges page');

		await page.getByRole('checkbox', { name: msg('challenges.settings.membersCreate', { group: groupName }) }).check();
		await expect(page.getByText(msg('challenges.settings.on'))).toBeVisible();

		await list.getByRole('link', { name }).click();
		await expect(page.getByRole('heading', { level: 1, name })).toBeVisible();
		await page.getByRole('spinbutton', { name: msg('challenges.join.amount') }).fill('10');
		await page.getByRole('button', { name: msg('challenges.join.submit') }).click();
		await expect(page.getByText(msg('challenges.join.done'))).toBeVisible();
		const people = page.getByRole('list', { name: msg('challenges.people.title') });
		await expect(people).toContainText(msg('challenges.people.me', { name: me.username }));
		await expect(people).toContainText(msg('challenges.progress.reviews', { amount: 0, target: 10 }));
		await expect(page.getByRole('progressbar', { name: msg('challenges.total.bar') })).toBeVisible();
		await expectNoSidewaysScroll(page, 'a challenge page');
	} finally {
		await admin.call('DELETE', `/api/admin/groups/${group.id}`, { confirm: groupName, currentPassword: ADMIN.password });
	}
});
