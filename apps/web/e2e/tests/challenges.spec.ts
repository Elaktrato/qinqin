// Group challenges (#334) on a phone: a group admin makes a challenge with a shared total, joins it with a reviews
// target in their workspace, sees their progress and the total, and switches on that members may make challenges.
// The challenge page shows the participants as numbers only and fits 360 px.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('start a challenge in the sheet, join with a target, see the numbers, allow members', async ({
	page,
	admin,
	learner
}) => {
	const tag = randomBytes(3).toString('hex');
	const groupName = `Class ${tag}`;
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', {
		name: groupName,
		description: ''
	});
	const me = await learner.api.get<{ id: number; username: string }>('/api/auth/me');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, {
		role: 'groupAdmin',
		currentPassword: ADMIN.password
	});
	try {
		const name = `Sprint ${tag}`;
		await page.goto('/challenges');
		await expect(page.getByRole('heading', { level: 1, name: msg('challenges.title') })).toBeVisible();
		await page.getByRole('button', { name: msg('challenges.create.title') }).click();
		const sheet = page.getByRole('dialog', { name: msg('challenges.create.title') });
		await sheet.getByRole('textbox', { name: msg('challenges.create.name') }).fill(name);
		await sheet.getByRole('radio', { name: msg('challenges.kind.reviews') }).click();
		await sheet.getByRole('button', { name: msg('challenges.create.submit') }).click();
		await expect(page.getByRole('heading', { level: 1, name })).toBeVisible();
		await expectNoSidewaysScroll(page, 'a challenge page');

		await page.getByRole('button', { name: new RegExp(`^${msg('challenges.create.more')}`) }).click();
		await page.getByRole('button', { name: msg('challenges.join.submit'), exact: true }).click();
		await expect(page.getByText(msg('challenges.join.done'))).toBeVisible();
		await expect(
			page.getByRole('progressbar', {
				name: new RegExp(msg('challenges.people.me', { name: me.username }).replace(/[()]/g, '\\$&'))
			})
		).toBeVisible();
		await expect(page.getByRole('progressbar', { name: msg('challenges.total.bar') })).toHaveAttribute(
			'aria-valuetext',
			msg('challenges.progress.reviews', { amount: 0, target: 500 })
		);

		await page.goto('/challenges');
		await expect(page.getByRole('link', { name: new RegExp(name) })).toBeVisible();
		await expectNoSidewaysScroll(page, 'the challenges page');

		// Who may start challenges is on the group's manage page.
		await page.goto(`/groups/${group.id}/manage`);
		await page.getByRole('switch', { name: new RegExp(msg('groups.manage.startChallenges')) }).click();
		await expect(page.getByText(msg('challenges.settings.on'))).toBeVisible();
	} finally {
		await admin.call('DELETE', `/api/admin/groups/${group.id}`, {
			confirm: groupName,
			currentPassword: ADMIN.password
		});
	}
});
