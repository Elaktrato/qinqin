// European Portuguese in the Reader (#741): the form index and the clitic rules. This spec's server also holds two small
// Portuguese packs (fixtures/portuguese-reader: e2e-pt-reader, words with their parts of speech and English meanings,
// and e2e-pt-forms, a lemma-forms pack; no other spec sees them) and the repository's clitic rules (plugins/data/pt-lemma).
// Pointing at each word of a Portuguese paragraph opens its dictionary entry: an inflected word its lemma's (meus → meu,
// amigos → amigo) with the form named, an ambiguous form (fui) every lemma it can be, a verb with its pronouns joined by
// hyphens (chama-se, dar-lhe-ei) the verb with the pronoun named and the pronoun's entry, and a contraction (à, do)
// itself and its parts. The Words tab counts words by their lemma, and a word written before the spelling reforms opens
// the word of today (#752).

import { cpSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test as base } from '../support/fixtures';
import { bundledPacks, fixturePortugueseReader, scratchDir } from '../support/build';
import { pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { msg } from '../support/messages';
import { addBook } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			// The real pt-lemma pack, alone in a directory of its own.
			const rules = scratchDir('qinqin-e2e-pt-lemma-');
			cpSync(join(bundledPacks, 'pt-lemma'), join(rules, 'pt-lemma'), { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-reader-w${workerInfo.workerIndex}`,
				{
					seed: [fixturePortugueseReader, rules]
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const first = 'Ontem fui à praia com os meus amigos.';
const second = 'A minha irmã chama-se como a avó.';
const third = 'Amanhã dar-lhe-ei o livro do pai, porque ela quer lê-lo.';

test('each word of a Portuguese paragraph in the Reader opens its lemma', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'pt', 'Livros', [first, second, third]);
	await page.goto(`/reader/book/${bookId}/0`);
	const one = page.getByText(first);
	const two = page.getByText(second);
	const three = page.getByText(third);
	await expect(one).toBeVisible();

	// [text pointed at, the paragraph, the word matched, the first headword, the texts the popup shows, and must not]
	const words: [string, typeof one, string, string, string[], string[]][] = [
		['Ontem', one, 'Ontem', 'ontem', ['yesterday'], []],
		['fui', one, 'fui', 'ir', ['to go', 'to be', 'preterite 1st person singular'], []],
		[' à ', one, 'à', 'à', ['to the, at the (feminine)', 'to, at', 'the (feminine)', 'part of a contraction'], []],
		['praia', one, 'praia', 'praia', ['beach'], []],
		[' com ', one, 'com', 'com', ['with'], []],
		[' os ', one, 'os', 'os', ['the (masculine plural)'], []],
		['meus', one, 'meus', 'meu', ['my', 'masculine plural'], []],
		['amigos', one, 'amigos', 'amigo', ['friend', 'plural'], []],
		['A ', two, 'A', 'a', ['the (feminine)'], []],
		['minha', two, 'minha', 'meu', ['my', 'feminine singular'], []],
		['irmã', two, 'irmã', 'irmã', ['sister'], []],
		// The verb and the pronoun, never the noun chama (flame).
		[
			'chama-se',
			two,
			'chama-se',
			'chamar',
			['to call', 'pronoun se', 'oneself, himself, herself', 'attached pronoun'],
			['flame']
		],
		['como', two, 'como', 'como', ['like, as; how', 'to eat'], []],
		[' a ', two, 'a', 'a', ['to, at'], []],
		['avó', two, 'avó', 'avó', ['grandmother'], ['grandfather']],
		['Amanhã', three, 'Amanhã', 'amanhã', ['tomorrow'], []],
		['dar-lhe-ei', three, 'dar-lhe-ei', 'dar', ['to give', 'future 1st person singular', 'to him, to her'], []],
		[' o ', three, 'o', 'o', ['the (masculine)'], []],
		['livro', three, 'livro', 'livro', ['book'], []],
		[' do ', three, 'do', 'do', ['of the, from the', 'of, from', 'the (masculine)'], []],
		['pai', three, 'pai', 'pai', ['father'], []],
		['porque', three, 'porque', 'porque', ['because'], []],
		['ela', three, 'ela', 'ela', ['she'], []],
		['quer', three, 'quer', 'querer', ['to want', 'present 3rd person singular'], []],
		// The pointer on lê (the centre of lê-lo is its hyphen, which opens nothing).
		['lê', three, 'lê-lo', 'ler', ['to read', 'pronoun o (written lo)', 'him, it'], []]
	];
	for (const [text, paragraph, matched, headword, shown, hidden] of words) {
		await pointAt(page, paragraph, text);
		// The popup is named after the text matched (the whole hyphenated word); its first entry is the lemma's.
		const popup = page.getByRole('dialog', { name: `Dictionary: ${matched}` });
		await expect(popup, `${text} → ${headword}`).toBeVisible();
		await expect(popup.getByRole('link', { name: `Open the entry for ${headword}` }).first()).toBeVisible();
		for (const s of shown) await expect(popup, `${text}: ${s}`).toContainText(s);
		for (const s of hidden) await expect(popup, `${text}: not ${s}`).not.toContainText(s);
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();
	}
});

test('the Words tab of a Portuguese book counts words by their dictionary form (#752)', async ({ page, learner }) => {
	const bookId = await addBook(learner, 'pt', 'Palavras', [first]);
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.getByText(first)).toBeVisible();
	await page.getByRole('tab', { name: msg('reader.words.title') }).click();

	// None known; meus and amigos are listed as meu and amigo.
	await expect(page.getByText(msg('reader.words.coverageChapter', { percent: '0%' }))).toBeVisible();
	const list = page.getByRole('group', { name: msg('reader.words.list') });
	for (const lemma of ['meu', 'amigo', 'praia']) await expect(list.getByText(lemma, { exact: true })).toBeVisible();
	await expect(list.getByText('amigos', { exact: true })).toHaveCount(0);
});

test('a word of an older Portuguese spelling opens the word of today (#752)', async ({ page, learner }) => {
	const older = 'Ella quer lêr o livro.';
	const bookId = await addBook(learner, 'pt', 'Livro antigo', [older]);
	await page.goto(`/reader/book/${bookId}/0`);
	const paragraph = page.getByText(older);
	await expect(paragraph).toBeVisible();
	// [text pointed at, the word matched, the headword of today, the reason]: a doubled consonant, an accent written then.
	for (const [text, matched, headword, reason] of [
		['Ella', 'Ella', 'ela', 'older spelling'],
		['lêr', 'lêr', 'ler', 'other accents']
	]) {
		await pointAt(page, paragraph, text);
		const popup = page.getByRole('dialog', { name: `Dictionary: ${matched}` });
		await expect(popup, `${text} → ${headword}`).toBeVisible();
		await expect(popup.getByRole('link', { name: `Open the entry for ${headword}` }).first()).toBeVisible();
		await expect(popup).toContainText(reason);
		await page.keyboard.press('Escape');
		await expect(popup).toBeHidden();
	}
});
