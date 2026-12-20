// The Russian form index in the Reader (#716). This spec's server also holds two small Russian packs
// (fixtures/russian-reader: e2e-ru-reader, words with their parts of speech and English meanings, and e2e-ru-forms, a
// lemma-forms pack; no other spec sees them). Pointing at each word of a Russian sentence opens its dictionary entry:
// an inflected word its lemma's (пошла → пойти, детьми → ребёнок, лучше → хороший) with the form named, a capital at
// the start of a sentence its lower-case word, and an ambiguous form (стали) every lemma it can be.

import { expect, test as base } from '../support/fixtures';
import { fixtureRussianReader } from '../support/build';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';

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
