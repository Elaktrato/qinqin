// The shared reading library (#322) on a phone: the learner shares a text with their group (the share panel says
// who is responsible for the right to share), a member finds it under "Shared with you", reads it through their own
// copy and their position stays their own. Fresh accounts and a fresh group; the server is shared by the specs.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { Api, sessionState } from '../support/api';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('share a text with the group; a member reads their own copy', async ({
	page,
	browser,
	baseURL,
	admin,
	learner
}) => {
	const tag = randomBytes(3).toString('hex');
	const username = `mei-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	const login = await fetch(`${baseURL}/api/auth/login`, {
		method: 'POST',
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify({ username, password })
	});
	const mei = new Api(baseURL!, ((await login.json()) as { token: string }).token);
	const meiId = (await mei.get<{ id: number }>('/api/auth/me')).id;
	const me = await learner.api.get<{ id: number }>('/api/auth/me');
	const { group } = await admin.post<{ group: { id: number } }>('/api/admin/groups', { name: `Book club ${tag}` });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${me.id}`, { role: 'member' });
	await admin.call('PUT', `/api/admin/groups/${group.id}/members/${meiId}`, { role: 'member' });

	// The learner pastes a text into their Japanese library.
	const title = `本 ${tag}`;
	const form = new FormData();
	form.set('workspace', String(learner.workspaces.ja));
	form.set('kind', 'paste');
	form.set('title', title);
	form.set('file', new Blob(['猫が好きです。\n\n犬も好きです。'], { type: 'text/plain' }), 'paste.txt');
	const imported = await fetch(`${baseURL}/api/library/import`, {
		method: 'POST',
		headers: { authorization: `Bearer ${learner.api.token}` },
		body: form
	});
	expect(imported.status).toBe(201);
	const book = (await imported.json()) as { id: number };

	// The learner opens the share panel in the library and shares with the group.
	await page.goto('/reader');
	await page.getByRole('button', { name: msg('reader.library.moreNamed', { title }) }).click();
	await page.getByRole('menuitem', { name: msg('reader.share.button') }).click();
	await expect(page.getByText(msg('reader.share.copyright'))).toBeVisible();
	await page.getByRole('checkbox', { name: `Book club ${tag}` }).check();
	await expect(
		page.getByRole('switch', { name: msg('reader.share.highlights', { group: `Book club ${tag}` }) })
	).toHaveAttribute('aria-checked', 'false');
	await page.getByRole('button', { name: msg('reader.share.save') }).click();
	await expect(page.getByText(msg('reader.share.saved'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'the share panel');

	// The member finds it under "Shared with you" in their Japanese workspace and reads it.
	await mei.post('/api/workspaces', { language: 'ja', name: '日本語' });
	const ctx = await browser.newContext({
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: await sessionState(baseURL!, username, password)
	});
	const meiPage = await ctx.newPage();
	await meiPage.goto('/reader');
	await expect(meiPage.getByRole('heading', { name: msg('reader.shared.heading') })).toBeVisible();
	await expectNoSidewaysScroll(meiPage, 'the shared section');
	await meiPage.getByRole('button', { name: msg('reader.shared.readNamed', { title }) }).click();
	await expect(meiPage.getByText('猫が好きです。')).toBeVisible();

	// Her copy is her own: the learner's book keeps no position of hers.
	const own = await learner.api.get<{ position: string }>(`/api/library/books/${book.id}`);
	expect(own.position).toBe('');
	await ctx.close();
});
