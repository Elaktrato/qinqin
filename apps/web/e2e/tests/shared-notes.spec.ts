// Shared mnemonics (#332) on a phone: the learner shares a mnemonic on an entry anonymously with the whole server;
// another learner sees it without the author's name, upvotes it and copies it into their own note. Fresh accounts;
// the server is shared by the specs. Not run on the builder's machine (owner rule): CI runs it.

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { Api } from '../support/api';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { msg } from '../support/messages';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('share a mnemonic anonymously; another learner upvotes and copies it', async ({ page, browser, baseURL, admin, learner }) => {
	const tag = randomBytes(3).toString('hex');
	const username = `rin-${tag}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	const login = await fetch(`${baseURL}/api/auth/login`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ username, password }) });
	const rin = new Api(baseURL!, ((await login.json()) as { token: string }).token);
	await rin.post('/api/workspaces', { language: 'zh', name: '中文' });
	const entry = await learner.entryId('zh', '好');
	const text = `女 + 子 ${tag}`;

	// The learner shares a mnemonic on the entry page, anonymously, with everyone.
	await page.goto(`/entry/${entry}`);
	await page.getByRole('button', { name: msg('notes.shared.share') }).click();
	await page.getByRole('textbox', { name: msg('notes.shared.form.text') }).fill(text);
	await expect(page.getByText(msg('notes.shared.form.whoServer'))).toBeVisible();
	await page.getByRole('checkbox', { name: msg('notes.shared.form.anonymous') }).check();
	await page.getByRole('button', { name: msg('notes.shared.form.publish'), exact: true }).click();
	await expect(page.getByText(msg('notes.shared.published'))).toBeVisible();
	await expectNoSidewaysScroll(page, 'the shared mnemonics');

	// Rin sees it without a name, upvotes it and copies it into her note.
	const ctx = await browser.newContext({
		viewport: PHONE,
		hasTouch: true,
		isMobile: true,
		storageState: { cookies: [], origins: [{ origin: baseURL!, localStorage: [{ name: 'qinqin.token', value: rin.token }] }] }
	});
	const rinPage = await ctx.newPage();
	await rinPage.goto(`/entry/${entry}`);
	const item = rinPage.getByRole('listitem').filter({ hasText: text });
	await expect(item.getByText(msg('notes.shared.anonymous'), { exact: false })).toBeVisible();
	await expect(item.getByText(learner.username)).toHaveCount(0);
	await item.getByRole('button', { name: msg('notes.shared.upvote') }).click();
	await expect(item.getByText(msg('notes.shared.votes', { count: 1 }), { exact: false })).toBeVisible();
	await item.getByRole('button', { name: msg('notes.shared.copy') }).click();
	await expect(rinPage.getByTestId('note-text')).toHaveText(text);
	await expect(rinPage.getByRole('link', { name: msg('notes.copiedFrom') })).toBeVisible();
	await expectNoSidewaysScroll(rinPage, 'the shared mnemonics of another learner');
	await ctx.close();
});
