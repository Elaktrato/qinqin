// Spanish in the Reader (#207, Spanish plan S8): the form index and the object pronouns Spanish joins to a verb. This
// spec's server also holds three small Spanish packs (fixtures/spanish-reader: e2e-es-reader, words with their parts of
// speech and English meanings, e2e-es-reader-en, levantar's senses with Wiktionary's labels, and e2e-es-forms, a
// lemma-forms pack; no other spec sees them). Pointing at a word of a Spanish paragraph opens its dictionary entry: a
// verb with its pronouns joined (dámelo, levantarse) the verb with the pronouns named, its reflexive sense first for
// se, then each pronoun's entry; an inflected word its lemma's (hablamos → hablar) with the form named, an ambiguous
// form (fui) every lemma it can be, and a word that only looks like a verb and a pronoun (pelo) itself. The Words tab
// counts words by their lemma.

import { expect, test as base } from '../support/fixtures';
import { fixtureSpanishReader } from '../support/build';
import { msg } from '../support/messages';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`spanish-reader-w${workerInfo.workerIndex}`,
				{
					seed: fixtureSpanishReader
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const first = 'Dámelo, por favor.';
const second = 'Es difícil levantarse temprano.';
const third = 'Ayer fui a la playa y hablamos de su pelo.';

test('the words of a Spanish paragraph in the Reader open their lemma, a verb with its pronouns the verb', async ({
	page,
	learner
}) => {
	const bookId = await addBook(learner, 'es', 'Libros', [first, second, third]);
	await page.goto(`/reader/book/${bookId}/0`);
	const one = page.getByText(first);
	const two = page.getByText(second);
	const three = page.getByText(third);
	await expect(one).toBeVisible();

	// [text pointed at, the paragraph, the word matched, the first headword, the texts the popup shows, and must not]
	const words: [string, typeof one, string, string, string[], string[]][] = [
		[
			'Dámelo',
			one,
			'Dámelo',
			'dar',
			['to give', 'pronoun me', 'pronoun lo', 'imperative 2nd person singular', 'him, it', 'attached pronoun'],
			['the (neuter)']
		],
		['favor', one, 'favor', 'favor', ['favour'], []],
		[
			'levantarse',
			two,
			'levantarse',
			'levantar',
			['to get up', 'to lift', 'pronoun se', 'oneself', 'attached pronoun'],
			[]
		],
		['temprano', two, 'temprano', 'temprano', ['early'], []],
		['fui', three, 'fui', 'ir', ['to go', 'to be', 'preterite 1st person singular'], []],
		['playa', three, 'playa', 'playa', ['beach'], []],
		['hablamos', three, 'hablamos', 'hablar', ['to speak', 'present 1st person plural'], []],
		// A noun and a form of pelar, never pe + lo.
		['pelo', three, 'pelo', 'pelo', ['hair', 'to peel'], ['attached pronoun', 'him, it']]
	];
	for (const [text, paragraph, matched, headword, shown, hidden] of words) {
		await pointAt(page, paragraph, text);
		// The popup is named after the text matched; its first entry is the lemma's.
		const popup = page.getByRole('dialog', { name: `Dictionary: ${matched}` });
		await expect(popup, `${text} → ${headword}`).toBeVisible();
		await expect(popup.getByRole('link', { name: `Open the entry for ${headword}` }).first()).toBeVisible();
		for (const s of shown) await expect(popup, `${text}: ${s}`).toContainText(s);
		for (const s of hidden) await expect(popup, `${text}: not ${s}`).not.toContainText(s);
		if (text === 'Dámelo') {
			// The verb first, then the pronouns in the word's order.
			const heads = popup.getByRole('link', { name: /^Open the entry for / });
			await expect(heads).toHaveCount(3);
			await expect(heads.nth(0)).toHaveAccessibleName('Open the entry for dar');
			await expect(heads.nth(1)).toHaveAccessibleName('Open the entry for me');
			await expect(heads.nth(2)).toHaveAccessibleName('Open the entry for lo');
		}
		if (text === 'levantarse') {
			// Read with se, the reflexive sense comes first.
			const shownText = (await popup.textContent()) ?? '';
			expect(shownText.indexOf('to get up')).toBeLessThan(shownText.indexOf('to lift'));
		}
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();
	}
});

test('the Words tab of a Spanish book counts words by their dictionary form', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'es', 'Palabras', [third]);
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText(third)).toBeVisible();
	await page.getByRole('tab', { name: msg('reader.words.title') }).click();

	// None known; hablamos is listed as hablar.
	await expect(page.getByText(msg('reader.words.coverageChapter', { percent: '0%' }))).toBeVisible();
	const list = page.getByRole('group', { name: msg('reader.words.list') });
	for (const lemma of ['hablar', 'playa', 'ayer']) await expect(list.getByText(lemma, { exact: true })).toBeVisible();
	await expect(list.getByText('hablamos', { exact: true })).toHaveCount(0);
});
