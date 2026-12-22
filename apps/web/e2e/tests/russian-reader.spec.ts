// The Russian form index in the Reader (#716). This spec's server also holds two small Russian packs
// (fixtures/russian-reader: e2e-ru-reader, words with their parts of speech and English meanings, and e2e-ru-forms, a
// lemma-forms pack; no other spec sees them). Pointing at each word of a Russian sentence opens its dictionary entry:
// an inflected word its lemma's (пошла → пойти, детьми → ребёнок, лучше → хороший) with the form named, a capital at
// the start of a sentence its lower-case word, and an ambiguous form (стали) every lemma it can be. The stress (#719):
// a new Russian workspace draws each word's stress over its vowel, a word stressed two ways (руки) none, copying gives
// the text as written, and Display → Stress marks turns the marks off for the workspace.

import { expect, test as base } from '../support/fixtures';
import { fixtureRussianReader } from '../support/build';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';
import { msg } from '../support/messages';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`russian-reader-w${workerInfo.workerIndex}`,
				{
					seed: fixtureRussianReader
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const first = 'Она пошла с детьми за книгами.';
const second = 'Дни стали лучше.';

test('each word of a Russian sentence in the Reader opens its lemma', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'ru', 'Книги', [first, second]);
	await page.goto(`/reader/book/${bookId}/0`);
	const one = page.getByText(first);
	const two = page.getByText(second);
	await expect(one).toBeVisible();

	// [text pointed at, the paragraph, the headword, its meaning, the form named ('' for the word itself)]
	const words: [string, typeof one, string, string, string][] = [
		['Она', one, 'она', 'she', ''],
		['пошла', one, 'пойти', 'to go, to set off', 'past feminine singular'],
		[' с ', one, 'с', 'with', ''],
		['детьми', one, 'ребёнок', 'child', 'instrumental plural'],
		[' за ', one, 'за', 'for (to fetch)', ''],
		['книгами', one, 'книга', 'book', 'instrumental plural'],
		['Дни', two, 'день', 'day', 'nominative plural'],
		['лучше', two, 'хороший', 'good', 'comparative']
	];
	for (const [text, paragraph, headword, meaning, form] of words) {
		await pointAt(page, paragraph, text);
		// The popup is named after the text matched; its entry is the lemma's.
		const popup = page.getByRole('dialog', { name: `Dictionary: ${text.trim()}` });
		await expect(popup, `${text} → ${headword}`).toBeVisible();
		await expect(popup.getByRole('link', { name: `Open the entry for ${headword}` })).toBeVisible();
		await expect(popup).toContainText(meaning);
		if (form) await expect(popup).toContainText(form);
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();
	}

	// стали is the plural past of стать and a form of сталь: both are listed.
	await pointAt(page, two, 'стали');
	const both = page.getByRole('dialog', { name: 'Dictionary: стали' });
	await expect(both).toBeVisible();
	await expect(both).toContainText('to become');
	await expect(both).toContainText('steel');
});

test('a Russian book draws stress over each word, copies without it, and Display turns it off', async ({
	page,
	learner
}) => {
	const third = 'Руки.';
	const bookId = await addBook(learner, 'ru', 'Ударения', [first, second, third]);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraphs = page.locator('p[data-p]');
	const marked = (p: number) =>
		paragraphs
			.nth(p)
			.locator('.stress-mark')
			.evaluateAll((els) => els.map((el) => el.textContent));

	// Always, by default: Она́ пошла́ с детьми́ за кни́гами; ста́ли лу́чше (Дни has no mark); руки is ру́ки or руки́: none.
	await expect.poll(() => marked(0)).toEqual(['а', 'а', 'и', 'и']);
	await expect.poll(() => marked(1)).toEqual(['а', 'у']);
	expect(await marked(2)).toEqual([]);
	// The mark is drawn by the stylesheet (a combining acute after the vowel), not written into the text.
	const after = await paragraphs
		.nth(0)
		.locator('.stress-mark')
		.first()
		.evaluate((el) => getComputedStyle(el, '::after').content);
	expect(after).toContain('\u0301');
	const copied = await paragraphs.nth(0).evaluate((p) => {
		const range = document.createRange();
		range.selectNodeContents(p);
		const selection = window.getSelection();
		selection?.removeAllRanges();
		selection?.addRange(range);
		return { selected: selection?.toString() ?? '', text: p.textContent ?? '' };
	});
	expect(copied.selected.trim()).toBe(first);
	expect(copied.text).not.toContain('\u0301');
	await page.evaluate(() => window.getSelection()?.removeAllRanges());

	// The popup of руки lists both stressed spellings with the forms each is, and draws them over the vowel.
	await pointAt(page, paragraphs.nth(2), 'Руки');
	const popup = page.getByRole('dialog', { name: 'Dictionary: Руки' });
	await expect(popup).toBeVisible();
	await expect(popup).toContainText('genitive singular');
	await expect(popup).toContainText('nominative plural');
	await expect(popup.locator('.inflected .stress-mark')).toHaveCount(2);
	await page.keyboard.press('Escape');
	await expect(popup).toBeHidden();

	// Display → Stress marks: Never takes them away and is kept for the workspace.
	await page.getByRole('tab', { name: msg('reader.rail.display') }).click();
	const choice = page.getByRole('radiogroup', { name: msg('reader.display.stress') });
	await expect(choice.getByRole('radio', { name: msg('reader.display.always') })).toBeChecked();
	await choice.getByRole('radio', { name: msg('reader.display.never') }).click();
	await expect(paragraphs.locator('.stress-mark')).toHaveCount(0);
	await expect
		.poll(async () => {
			const list =
				await learner.api.get<{ id: number; settings: { reader?: { readings?: string } } }[]>(
					'/api/workspaces'
				);
			return list.find((w) => w.id === learner.workspaces.ru)?.settings.reader?.readings;
		})
		.toBe('never');
});

test('the Words tab of a Russian book counts words by their dictionary form (#728)', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'ru', 'Слова', [first]);
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText(first)).toBeVisible();
	await page.getByRole('tab', { name: msg('reader.words.title') }).click();

	// Она пошла с детьми за книгами: six words, none known; each listed by its lemma, without a stressed form.
	await expect(page.getByText(msg('reader.words.coverageChapter', { percent: '0%' }))).toBeVisible();
	const list = page.getByRole('group', { name: msg('reader.words.list') });
	for (const lemma of ['пойти', 'ребёнок', 'книга'])
		await expect(list.getByText(lemma, { exact: true })).toBeVisible();
	await expect(list).not.toContainText('\u0301');
	await expect(list.getByText('детьми', { exact: true })).toHaveCount(0);
});
