// Search your own content (#308): the Dictionary's My notes tab (#361) lists
// the learner's journal entries, books and notes that
// hold the query; a kana query finds the kanji spelling; the counts filter;
// a book result opens the reader at the paragraph; a deleted entry is gone;
// another learner's text is never shown. The note is written through the
// rows route and awaited in a pull round (putRow) before the search reads the
// server (the same-second sync rule).

import { randomBytes } from 'node:crypto';
import { expect, test } from '../support/fixtures';
import { Api, login } from '../support/api';
import { addBook, putRow } from '../support/study';
import { msg } from '../support/messages';

test('own texts are found by a kana query, filtered, and opened at their place (#308)', async ({ page, learner }) => {
	const ws = learner.workspaces.ja;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await learner.api.call('PUT', `/api/journal/entries/j1?workspace=${ws}`, {
		date: '2026-11-30',
		title: '晩ご飯',
		text: '毎日ご飯を食べる。',
		source: 'typed'
	});
	const bookId = await addBook(learner, 'ja', '料理の本', ['私は学校に行きます。', '友達と一緒に食べる。']);
	const entry = await learner.entryId('ja', '食べる');
	await putRow(learner, ws, `note:${entry}`, { version: 1, entryId: entry, text: '食べる: to eat' });

	await page.goto(`/search?q=${encodeURIComponent('たべる')}&kind=notes`);
	const own = page.getByTestId('own-results');
	await expect(own.getByRole('heading', { name: msg('search.own.heading') })).toBeVisible();
	await expect(own.getByRole('button', { name: new RegExp(`^${msg('search.own.all')}\\s*3$`) })).toHaveAttribute(
		'aria-pressed',
		'true'
	);
	await expect(own.locator('a.result')).toHaveCount(3);
	await expect(own.locator('mark')).toHaveText(['食べる', '食べる', '食べる']);
	await expect(own.locator('a.result').first()).toHaveAttribute('href', '/journal/e/j1');

	await own.getByRole('button', { name: new RegExp(`^${msg('search.own.source.book')}`) }).click();
	await expect(own.locator('a.result')).toHaveCount(1);
	await own.locator('a.result').click();
	await expect(page).toHaveURL(new RegExp(`/reader/book/${bookId}/0\\?at=1:6-9$`));

	// A deleted entry is not found again.
	await learner.api.call('DELETE', `/api/journal/entries/j1?workspace=${ws}`);
	await page.goto(`/search?q=${encodeURIComponent('たべる')}&kind=notes`);
	await expect(own.getByRole('button', { name: new RegExp(`^${msg('search.own.all')}\\s*2$`) })).toBeVisible();
	await expect(own.getByRole('button', { name: new RegExp(`^${msg('search.own.source.journal')}`) })).toHaveCount(0);
});

test("another learner's texts are never in the results (#308)", async ({ page, learner, admin, server }) => {
	// A second learner with a journal entry holding the query.
	const username = `other-${randomBytes(4).toString('hex')}`;
	const password = `e2e-${randomBytes(8).toString('hex')}-Pw!`;
	await admin.post('/api/auth/register', { username, password });
	const other = new Api(server.url, await login(server.url, username, password));
	const theirs = (await other.get<{ id: number; language: string }[]>('/api/workspaces')).find(
		(w) => w.language === 'zh'
	)!.id;
	await other.call('PUT', `/api/journal/entries/s1?workspace=${theirs}`, {
		date: '2026-11-30',
		title: '',
		text: '我的秘密日记',
		source: 'typed'
	});

	const ws = learner.workspaces.zh;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await page.goto(`/search?q=${encodeURIComponent('秘密日记')}&kind=notes`);
	await expect(
		page.getByTestId('own-results').getByText(msg('search.own.none', { query: '秘密日记' }))
	).toBeVisible();
	// The other learner finds it.
	const theirAnswer = await other.get<{ total: number }>(
		`/api/search/own?workspace=${theirs}&q=${encodeURIComponent('秘密日记')}`
	);
	expect(theirAnswer.total).toBe(1);
});
