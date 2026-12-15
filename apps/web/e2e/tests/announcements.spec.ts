// Announcements (#320): the server administrator announces to everyone and a group admin to their group; on a phone
// the learner sees the banners (important first), dismisses one, finds both under Announcements, and an important
// announcement to everyone shows on the sign-in page. A group announcement never reaches someone outside the group.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { sessionState } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('banners, dismissal, the list, and a group admin writing to the group', async ({
	page,
	browser,
	baseURL,
	admin,
	learner
}) => {
	const tag = randomBytes(3).toString('hex');
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', {
		name: `Class ${tag}`,
		description: ''
	});
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, {
		role: 'groupAdmin',
		currentPassword: ADMIN.password
	});
	const everyone = `Maintenance ${tag}`;
	const { announcement } = await admin.post<{ announcement: { id: number } }>('/api/admin/announcements', {
		audience: 'all',
		severity: 'important',
		lang: 'en',
		title: everyone,
		body: 'Down on Sunday. <b>not bold</b> https://example.org/status'
	});
	try {
		// The group admin writes to the group on the group's page.
		const note = `Homework ${tag}`;
		await page.goto(`/groups/${group.id}/admin/announcements`);
		await page
			.getByRole('textbox', { name: msg('announcements.editor.title'), exact: true })
			.first()
			.fill(note);
		await page
			.getByRole('textbox', { name: msg('announcements.editor.body'), exact: true })
			.first()
			.fill('Page 12');
		await page.getByRole('button', { name: msg('announcements.editor.publish'), exact: true }).click();
		await expect(page.getByRole('list', { name: msg('announcements.manage.title') })).toContainText(note);

		// The banners, one at a time (#365): the important one first; the body's markup is text, its address a link.
		await page.goto('/');
		const first = page.getByRole('region', { name: everyone });
		await expect(first).toBeVisible();
		await expect(first).toContainText('<b>not bold</b>');
		await expect(first.getByRole('link', { name: 'https://example.org/status' })).toHaveAttribute(
			'rel',
			'noopener noreferrer nofollow'
		);
		await expect(page.getByRole('region', { name: note })).toHaveCount(0);
		await expectNoSidewaysScroll(page, 'Home with a banner');
		await first.getByRole('button', { name: msg('banners.next') }).click();
		const second = page.getByRole('region', { name: note });
		await expect(second).toContainText(msg('announcements.from.group', { name: `Class ${tag}` }));

		// Dismissing hides it for this person, also after a reload; the list keeps it.
		await page.getByRole('button', { name: msg('announcements.banner.dismiss', { title: note }) }).click();
		await expect(page.getByRole('region', { name: note })).toHaveCount(0);
		await page.reload();
		await expect(page.getByRole('region', { name: everyone })).toBeVisible();
		await page.goto('/announcements');
		const list = page.getByRole('main');
		await expect(list).toContainText(note);
		await expect(list).toContainText(everyone);

		// Someone outside the group sees only the announcement to everyone.
		const username = `out-${tag}`;
		const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
		await admin.post('/api/auth/register', { username, password });
		const res = await fetch(`${baseURL}/api/auth/login`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ username, password })
		});
		expect(res.ok).toBe(true);
		const ctx = await browser.newContext({
			viewport: PHONE,
			storageState: await sessionState(baseURL!, username, password)
		});
		const other = await ctx.newPage();
		await other.goto('/announcements');
		const theirs = other.getByRole('main');
		await expect(theirs).toContainText(everyone);
		await expect(theirs).not.toContainText(note);
		await ctx.close();

		// The sign-in page shows the important announcement to everyone.
		const anon = await browser.newContext({ viewport: PHONE, storageState: { cookies: [], origins: [] } });
		const signIn = await anon.newPage();
		await signIn.goto('/login');
		await expect(signIn.locator('.public-announcements')).toContainText(everyone);
		await expect(signIn.locator('.public-announcements')).not.toContainText(note);
		await anon.close();
	} finally {
		await admin.call('DELETE', `/api/admin/announcements/${announcement.id}`);
	}
});
