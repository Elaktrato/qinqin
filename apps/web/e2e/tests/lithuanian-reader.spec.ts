// Lithuanian in the Reader (#206): the form index and the accent marks. This spec's server holds two small Lithuanian
// packs (fixtures/lithuanian-reader: e2e-lt-reader, words with their accented spellings and English meanings, and
// e2e-lt-forms, a lemma-forms pack like the lt-forms data pack with each form's accented spelling; no other spec sees
// them). Pointing at each word of a Lithuanian paragraph opens its dictionary entry: a case form its noun's (vaikai →
// vaikas, nominative plural; namuose → namas, locative plural) and a conjugated verb its infinitive's (skaitė →
// skaityti, eina → eiti). Each word is drawn with the accent its dictionary writes (vaikaĩ, knygàs), copying gives the
// text as written, and the Words tab counts words by their dictionary form.

import { expect, test as base } from '../support/fixtures';
import { fixtureLithuanianReader } from '../support/build';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { msg } from '../support/messages';
import { addBook } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`lithuanian-reader-w${workerInfo.workerIndex}`,
				{ seed: [fixtureLithuanianReader] }
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const first = 'Vaikai skaitė knygas namuose.';
const second = 'Žmonės eina namo.';

test('each word of a Lithuanian paragraph in the Reader opens its dictionary form', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'lt', 'Knyga', [first, second]);
	await page.goto(`/reader/book/${bookId}/0`);
	const one = page.getByText(first);
	const two = page.getByText(second);
	await expect(one).toBeVisible();

	// [text pointed at, the paragraph, the headword, its meaning, the form named ('' for the word itself)]
	const words: [string, typeof one, string, string, string][] = [
		['Vaikai', one, 'vaikas', 'child', 'nominative plural'],
		['skaitė', one, 'skaityti', 'to read', 'past 3rd person'],
		['knygas', one, 'knyga', 'book', 'accusative plural'],
		['namuose', one, 'namas', 'house', 'locative plural'],
		// A capital Ž at the start of a sentence still finds the word.
		['Žmonės', two, 'žmogus', 'person', 'nominative plural'],
		['eina', two, 'eiti', 'to go, to walk', 'present 3rd person'],
		['namo', two, 'namo', 'home (to)', '']
	];
	for (const [text, paragraph, headword, meaning, form] of words) {
		await pointAt(page, paragraph, text);
		const popup = page.getByRole('dialog', { name: `Dictionary: ${text}` });
		await expect(popup, `${text} → ${headword}`).toBeVisible();
		await expect(popup.getByRole('link', { name: `Open the entry for ${headword}` }).first()).toBeVisible();
		await expect(popup).toContainText(meaning);
		if (form) await expect(popup).toContainText(form);
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();
	}
});

test('a Lithuanian book draws each word with its accent and copies the text as written', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'lt', 'Kirčiai', [first]);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.locator('p[data-p]').first();
	await expect(paragraph).toContainText(first);

	// vaikaĩ, skaĩtė (tilde), knygàs, namuosè (grave): the mark sits on the letter the dictionary accents.
	const marks = () =>
		paragraph
			.locator('.stress-mark')
			.evaluateAll((els) =>
				els.map(
					(el) =>
						`${el.textContent}:${el.classList.contains('accent-grave') ? 'grave' : el.classList.contains('accent-tilde') ? 'tilde' : 'acute'}`
				)
			);
	await expect.poll(marks).toEqual(['i:tilde', 'i:tilde', 'a:grave', 'e:grave']);
	const copied = await paragraph.evaluate((p) => {
		const range = document.createRange();
		range.selectNodeContents(p);
		const selection = window.getSelection();
		selection?.removeAllRanges();
		selection?.addRange(range);
		return selection?.toString() ?? '';
	});
	expect(copied.trim()).toBe(first);
	await page.evaluate(() => window.getSelection()?.removeAllRanges());
});

test('the Words tab of a Lithuanian book counts words by their dictionary form', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'lt', 'Žodžiai', [first]);
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText(first)).toBeVisible();
	await page.getByRole('tab', { name: msg('reader.words.title') }).click();

	await expect(page.getByText(msg('reader.words.coverageChapter', { percent: '0%' }))).toBeVisible();
	const list = page.getByRole('group', { name: msg('reader.words.list') });
	for (const word of ['vaikas', 'skaityti', 'knyga', 'namas'])
		await expect(list.getByText(word, { exact: true })).toBeVisible();
	await expect(list.getByText('vaikai', { exact: true })).toHaveCount(0);
});
