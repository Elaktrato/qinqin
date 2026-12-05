// Flow: bring cards from Anki (#60, docs/contracts/anki-import/). From the deck list the learner opens the import,
// picks a text export of three notes, sees two found in the dictionaries and one not, imports them into a deck named
// like the file, and finds the deck on the deck list. Importing the same file again creates nothing new.

import { expect, test } from '../support/fixtures';
import { msg } from '../support/messages';

const csv = 'Word,Reading,Meaning\n学校,がっこう,school\n水,みず,water\n龘,とう,dragons\n';

test('import a text export from Anki into a deck, then again without duplicates', async ({ page }) => {
	await page.goto('/flashcards');
	await page.getByRole('link', { name: new RegExp(`^${msg('flashcards.anki.title')}`) }).click();
	await expect(page.getByRole('heading', { level: 1, name: msg('flashcards.anki.title') })).toBeVisible();

	const file = { name: 'my words.csv', mimeType: 'text/csv', buffer: Buffer.from(csv) };
	await page.getByLabel(msg('flashcards.anki.file')).setInputFiles(file);
	await expect(page.getByRole('heading', { name: msg('flashcards.anki.found', { matched: 2, notes: 3 }) })).toBeVisible();
	await expect(page.getByText(msg('flashcards.anki.sample', { word: '学校' }))).toBeVisible();
	await page.getByText(msg('flashcards.anki.notFound', { count: 1 })).click();
	await expect(page.getByText('龘')).toBeVisible();
	await expect(page.getByText('my words', { exact: true })).toBeVisible();

	await page.getByRole('button', { name: msg('flashcards.anki.import', { count: 2 }) }).click();
	const done = page.getByRole('status').filter({ hasText: msg('flashcards.anki.doneCreated') });
	await expect(done).toContainText('2');

	// The same file again: the cards are already there.
	await page.getByRole('button', { name: msg('flashcards.anki.another') }).click();
	await page.getByLabel(msg('flashcards.anki.file')).setInputFiles(file);
	await page.getByRole('button', { name: msg('flashcards.anki.import', { count: 2 }) }).click();
	await expect(page.getByRole('status').filter({ hasText: msg('flashcards.anki.doneAlready') })).toContainText('2');

	// The deck list shows the new deck once a pull round has shipped it (the same-second rule).
	await page.getByRole('link', { name: msg('flashcards.anki.back') }).click();
	await expect(page.getByRole('link', { name: 'my words', exact: true })).toBeVisible();
});
