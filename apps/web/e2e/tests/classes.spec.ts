// Classes (#187) on a phone: the learner is the group admin (the teacher) of a fresh class, shares a text with it and
// assigns it with a due date; a student finds it under "Assigned to me", marks it done, and the teacher sees one of
// one student done. Fresh accounts and a fresh group; the server is shared by the specs.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { Api } from '../support/api';
import { ADMIN } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('a teacher assigns a text; a student marks it done; the teacher sees who is done', async ({ page, browser, baseURL, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	const username = `stu-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	const login = await fetch(`${baseURL}/api/auth/login`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ username, password }) });
	const stu = new Api(baseURL!, ((await login.json()) as { token: string }).token);
	const stuId = (await stu.get<{ id: number }>('/api/auth/me')).id;
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	const name = `Class ${tag}`;
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', { name });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, { role: 'groupAdmin', currentPassword: ADMIN.password });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${stuId}`, { role: 'member' });

	// The teacher's text, shared with the class.
	const title = `課題 ${tag}`;
	const form = new FormData();
	form.set('workspace', String(learner.workspaces.ja));
	form.set('kind', 'paste');
	form.set('title', title);
	form.set('file', new Blob(['猫が好きです。'], { type: 'text/plain' }), 'paste.txt');
	const imported = await fetch(`${baseURL}/api/library/import`, { method: 'POST', headers: { authorization: `Bearer ${learner.api.token}` }, body: form });
	expect(imported.status).toBe(201);
	const book = (await imported.json()) as { id: number };
	await learner.api.call('PUT', `/api/library/books/${book.id}/share`, { groups: [{ id: group.id, highlights: false }] });

	// The teacher assigns it on the group page.
	await page.goto(`/groups/${group.id}`);
	await expect(page.getByRole('heading', { name: msg('groups.class.title'), exact: true })).toBeVisible();
	await page.getByRole('combobox', { name: msg('groups.class.assign.kind'), exact: true }).selectOption('text');
	await page.getByRole('combobox', { name: msg('groups.class.assign.target'), exact: true }).selectOption({ label: title });
	await page.getByLabel(msg('groups.class.field.due'), { exact: true }).fill('2099-01-10');
	// Leave the field first: on a touch screen a focused field counts as the keyboard being open and the bottom bar
	// steps aside (lib/frame/keyboard.ts). A click straight from the field blurs it on mousedown, the bar comes back
	// over the Assign button before mouseup, and the click never reaches the button.
	await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
	await expect(page.locator('html')).not.toHaveAttribute('data-keyboard');
	await page.getByRole('button',{ name: msg('groups.class.assign.submit'), exact: true }).click();
	await expect(page.getByRole('status').filter({ hasText: msg('groups.class.assign.done') })).toBeVisible();
	await expect(page.getByText(msg('groups.class.doneCount', { done: 0, total: 1 }))).toBeVisible();
	await expectNoSidewaysScroll(page, 'the class page as its teacher');

	// The student's Assigned to me.
	const ctx = await browser.newContext({
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: stu.token }] }] }
	});
	const stuPage = await ctx.newPage();
	await stuPage.goto('/assignments');
	await expect(stuPage.getByRole('heading', { level: 1, name: msg('groups.class.mine.title') })).toBeVisible();
	await expect(stuPage.getByRole('link', { name: title })).toHaveAttribute('href', '/reader');
	await expectNoSidewaysScroll(stuPage, 'Assigned to me');
	await stuPage.getByRole('button', { name: msg('groups.class.markNamed', { title }) }).click();
	await expect(stuPage.getByText(msg('groups.class.marked', { title }))).toBeVisible();
	await ctx.close();

	// The teacher sees one of one done.
	await page.reload();
	await expect(page.getByText(msg('groups.class.doneCount', { done: 1, total: 1 }))).toBeVisible();
	await expect(page.getByTestId('class-progress')).toContainText(username);
});
