// Malay in the Reader (#210): the form index. This spec's server holds two small Malay packs (fixtures/malay-reader:
// e2e-ms-reader, words with their parts of speech and English meanings, and e2e-ms-forms, a lemma-forms pack like the
// ms-forms data pack; no other spec sees them). Pointing at each word of a Malay paragraph opens its dictionary entry: a
// word with an affix its root's (membaca → baca, active; dimakan → makan, passive), a doubled noun the noun (buku-buku →
// buku, plural) and a word with -nya the word (rumahnya → rumah). The Words tab counts words by their root.

import { expect, test as base } from '../support/fixtures';
import { fixtureMalayReader } from '../support/build';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { msg } from '../support/messages';
import { addBook } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `malay-reader-w${workerInfo.workerIndex}`, {
				seed: [fixtureMalayReader]
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const first = 'Saya membaca buku-buku itu di rumahnya.';
const second = 'Nasi itu dimakan oleh adik bersama makanan lain.';

test('each word of a Malay paragraph in the Reader opens its root', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'ms', 'Buku', [first, second]);
	await page.goto(`/reader/book/${bookId}/0`);
	const one = page.getByText(first);
	const two = page.getByText(second);
	await expect(one).toBeVisible();

	// [text pointed at, the paragraph, the word matched, the first headword, the texts the popup shows]
	const words: [string, typeof one, string, string, string[]][] = [
		['Saya', one, 'Saya', 'saya', ['I, me']],
		['membaca', one, 'membaca', 'baca', ['to read', 'active']],
		// The pointer on the first half (the centre of buku-buku is its hyphen, which opens nothing).
		['buku', one, 'buku-buku', 'buku', ['book', 'plural']],
		[' itu ', one, 'itu', 'itu', ['that']],
		[' di ', one, 'di', 'di', ['at, in']],
		['rumahnya', one, 'rumahnya', 'rumah', ['house']],
		['Nasi', two, 'Nasi', 'nasi', ['cooked rice']],
		['dimakan', two, 'dimakan', 'makan', ['to eat', 'passive']],
		['oleh', two, 'oleh', 'oleh', ['by']],
		['adik', two, 'adik', 'adik', ['younger sibling']],
		// A word the dictionary has whole is its own entry first (makanan, food), not its root's.
		['makanan', two, 'makanan', 'makanan', ['food']]
	];
	for (const [text, paragraph, matched, headword, shown] of words) {
		await pointAt(page, paragraph, text);
		const popup = page.getByRole('dialog', { name: `Dictionary: ${matched}` });
		await expect(popup, `${text} → ${headword}`).toBeVisible();
		await expect(popup.getByRole('link', { name: `Open the entry for ${headword}` }).first()).toBeVisible();
		for (const s of shown) await expect(popup, `${text}: ${s}`).toContainText(s);
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();
	}
});

test('the Words tab of a Malay book counts words by their root', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'ms', 'Perkataan', [first]);
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText(first)).toBeVisible();
	await page.getByRole('tab', { name: msg('reader.words.title') }).click();

	await expect(page.getByText(msg('reader.words.coverageChapter', { percent: '0%' }))).toBeVisible();
	const list = page.getByRole('group', { name: msg('reader.words.list') });
	for (const root of ['baca', 'buku', 'rumah']) await expect(list.getByText(root, { exact: true })).toBeVisible();
	await expect(list.getByText('membaca', { exact: true })).toHaveCount(0);
});
