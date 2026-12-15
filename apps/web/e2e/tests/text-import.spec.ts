// Import your own text (#69): paste a text with chapter headings, check the preview, change the title, import it
// and read it; the same text again is refused; a subtitle file becomes a book of its cues. Web addresses are tested
// in Go against a local server (the e2e server refuses private addresses, as it should).

import { expect, test } from '../support/fixtures';
import { msg } from '../support/messages';

const PASTE = '前書き\n第一章 学校\n私は学校に行きます。\n第二章 水\n水を飲みます。';

test('a pasted text with chapters is previewed, imported under a new title and read; the same text again is refused', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	// The Read place's Add text tile opens the Import page (#362).
	await page.goto('/reader');
	await page.getByRole('link', { name: msg('reader.places.addText') }).click();
	await expect(page).toHaveURL(/\/reader\/import$/);
	await expect(page.getByRole('heading', { level: 1, name: msg('reader.import.heading') })).toBeVisible();

	await page.getByLabel(msg('reader.import.textLabel'), { exact: true }).fill(PASTE);
	await page.getByRole('button', { name: msg('reader.import.next') }).click();

	const confirm = page.getByRole('region', { name: msg('reader.import.confirmHeading') });
	await expect(confirm).toBeVisible();
	await expect(confirm.getByLabel(msg('reader.import.titleLabel'))).toHaveValue('前書き');
	await expect(confirm.getByRole('list', { name: /chapters?$/ }).getByRole('listitem')).toHaveText([
		msg('reader.chapter', { n: 1 }),
		'第一章 学校',
		'第二章 水'
	]);
	await expect(confirm).toContainText(msg('reader.import.format.text'));

	await confirm.getByLabel(msg('reader.import.titleLabel')).fill('学校と水');
	await confirm.getByRole('button', { name: msg('reader.import.import') }).click();

	const read = page.getByRole('link', { name: msg('reader.import.read') });
	await expect(read).toBeVisible();

	// The same text again: the server refuses it as a book the library already has.
	await page.getByLabel(msg('reader.import.textLabel'), { exact: true }).fill(PASTE);
	await page.getByRole('button', { name: msg('reader.import.next') }).click();
	await page.getByRole('button', { name: msg('reader.import.import') }).click();
	await expect(page.getByRole('alert')).toHaveText(msg('apiError.bookExists'));

	await page.goto('/reader');
	await page.getByRole('link', { name: /^学校と水/ }).click();
	await expect(page).toHaveURL(/\/reader\/book\/\d+\/0$/);
	await expect(page.getByText('前書き')).toBeVisible();
});

test('a subtitle file becomes a book of its cues in ten-minute chapters', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.zh);
	await page.goto('/reader/import');
	await page.getByRole('tab', { name: msg('reader.import.tab.file') }).click();
	const srt = '1\n00:00:01,000 --> 00:00:03,000\n<i>你好</i>\n\n2\n00:11:00,000 --> 00:11:02,000\n我们走吧\n';
	await page
		.getByLabel(msg('reader.import.fileLabel'))
		.setInputFiles({ name: '第一集.srt', mimeType: 'application/x-subrip', buffer: Buffer.from(srt) });
	await expect(page.getByText(msg('reader.import.chosenFile', { name: '第一集.srt' }))).toBeVisible();
	await page.getByRole('button', { name: msg('reader.import.next') }).click();

	const confirm = page.getByRole('region', { name: msg('reader.import.confirmHeading') });
	await expect(confirm.getByLabel(msg('reader.import.titleLabel'))).toHaveValue('第一集');
	await expect(confirm.getByRole('list', { name: /chapters?$/ }).getByRole('listitem')).toHaveText([
		'0:00:00',
		'0:10:00'
	]);
	await expect(confirm).toContainText(msg('reader.import.format.srt'));
	await confirm.getByRole('button', { name: msg('reader.import.import') }).click();

	await page.getByRole('link', { name: msg('reader.import.read') }).click();
	await expect(page.getByText('你好', { exact: true })).toBeVisible();
	await expect(page.getByText('<i>')).toHaveCount(0);
});
