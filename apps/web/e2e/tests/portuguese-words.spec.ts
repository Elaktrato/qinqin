// The Portuguese word page and cards (#745, Portuguese plan P8). This spec's server holds the packs of
// fixtures/portuguese-words (no other spec sees them): European Portuguese words in the shape of pt-words (grammar,
// variety, IPA and tables, no meanings), their English and their German meanings as one meaning pack each, and an
// English example. A noun's page names its gender in its colour and its plural, with the IPA in the IPA face; a verb's
// tables are folded, vós folded again as archaic or regional; a Brazilian word and a Brazilian spelling are labelled,
// the spelling linking the word of Portugal, and a Brazilian meaning carries a label. A Portuguese deck goes through a
// study session with typed answers: avo for avó is wrong (avô is another word), acao for ação is right and corrected.

import type { Page } from '@playwright/test';
import { expect, seedRandom, test as base } from '../support/fixtures';
import { fixturePortugueseWords } from '../support/build';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-words-w${workerInfo.workerIndex}`,
				{
					seed: fixturePortugueseWords
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const text = async (page: Page, selector: string) =>
	((await page.locator(selector).first().textContent()) ?? '').replace(/\s+/g, ' ').trim();

test('a Portuguese noun page: gender in its colour, plural, IPA, meaning, example and folded forms', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	await page.goto(`/entry/${await learner.entryId('pt', 'casa')}`);
	const heading = page.getByRole('heading', { level: 1 });
	await expect(heading).toContainText('casa');
	await expect(heading.locator('.gender.die')).toBeVisible();

	const facts = page.getByTestId('word-facts');
	await expect(facts).toHaveText(`${msg('entry.word.gender.feminine')} · plural casas`);
	await expect(facts.locator('[data-gender="die"]')).toHaveClass(/coloured/);
	await expect(facts.getByText('casas', { exact: true })).toHaveAttribute('lang', 'pt-PT');

	// The IPA of Portugal in the header, set in the IPA face.
	const ipa = page.locator('header.head .readings .reading').first();
	await expect(ipa).toHaveText('[ˈka.zɐ]');
	await expect(ipa).toHaveAttribute('lang', 'pt-PT-fonipa');

	await expect(page.getByText('house', { exact: true })).toBeVisible();
	await expect(page.getByText('My house is small.')).toBeVisible();
});

test('a Portuguese verb page folds its forms, and vós in them', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	await page.goto(`/entry/${await learner.entryId('pt', 'falar')}`);
	await expect(page.getByRole('table')).toHaveCount(0);
	await page.getByRole('button', { name: msg('entry.inflection.show') }).click();
	await expect(page.getByRole('table', { name: msg('entry.inflection.tense.personalInfinitive') })).toBeVisible();
	await expect(page.getByRole('table', { name: msg('entry.inflection.tense.futureSubjunctive') })).toBeVisible();
	const present = page.getByRole('table', { name: msg('entry.inflection.tense.presentPt') });
	await expect(present.locator('tr')).toHaveCount(5);
	await expect(present).not.toContainText('vós');
	await expect(page.getByText(msg('entry.inflection.negativeImperative'))).toBeVisible();

	await page.getByRole('button', { name: 'Show vós (archaic or regional)' }).click();
	await expect(present.locator('tr')).toHaveCount(6);
	await expect(present.getByRole('rowheader', { name: 'vós' })).toBeVisible();
	await expect(present).toContainText('falais');
});

test('a Brazilian word, a Brazilian spelling linking the word of Portugal, and a Brazilian meaning are labelled', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	await page.goto(`/entry/${await learner.entryId('pt', 'ônibus')}`);
	await expect(page.getByTestId('word-facts')).toHaveText(
		`${msg('entry.word.variety.brazil')} · ${msg('entry.word.gender.masculine')} · plural ônibus`
	);

	await page.goto(`/entry/${await learner.entryId('pt', 'econômico')}`);
	const facts = page.getByTestId('word-facts');
	const link = facts.getByRole('link', { name: 'económico' });
	await expect(link).toHaveAttribute('href', `/entry/${await learner.entryId('pt', 'económico')}`);
	await expect(facts).toHaveText(`${msg('entry.word.variety.brazilianSpelling')} · in Portugal: económico`);
	await link.click();
	await expect(page.getByRole('heading', { level: 1 })).toContainText('económico');
	await expect(page.getByTestId('word-facts')).toHaveText(
		'feminine económica · plural económicos · feminine plural económicas'
	);

	await page.goto(`/entry/${await learner.entryId('pt', 'rapariga')}`);
	const meanings = page.locator('ol.glosses li');
	await expect(meanings.first()).toHaveText(/^\s*\(Portugal\) girl; young woman\s*$/);
	// The Brazilian, derogatory meaning: last, with its marks.
	await expect(meanings.last().locator('.mark')).toHaveText([
		msg('entry.senses.mark.derog'),
		msg('entry.word.variety.brazil')
	]);
});

test('a Portuguese deck goes through a study session with typed answers', async ({ page, learner }) => {
	await addCards(
		learner,
		'pt',
		[
			{ kind: 'vocab', written: 'casa' },
			{ kind: 'vocab', written: 'avó', reviewedDaysAgo: 3 },
			{ kind: 'reverse', written: 'avó' },
			{ kind: 'vocab', written: 'ação', reviewedDaysAgo: 3 },
			{ kind: 'reverse', written: 'ação' }
		],
		['reverse']
	);
	await seedRandom(page, 745);
	const ws = learner.workspaces.pt;
	const before = (await learner.api.reviews(ws)).length;
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: msg('study.start.title') });
	await expect(modal).toBeVisible();
	await modal.locator('[data-start]').click();
	await expect(page).toHaveURL(/\/study\/session$/);

	// avó answered wrong is shown once more in the session (Again's re-show, #486), then answered right; the re-show
	// stores no review of its own, so three cards make three reviews.
	const seen: string[] = [];
	const done = page.getByText(msg('study.done.title'));
	for (let n = 1; n <= 4; n++) {
		await expect(page.getByText(new RegExp(`^${n} / [34]$`))).toBeVisible();
		const card = page.getByRole('article', { name: /card$/ });
		const box = card.getByRole('textbox', { name: msg('flashcards.card.typeWord') });
		// The counter shows before the card's word has loaded: wait for the front, a word or a field, then read it.
		await expect(box.or(card.locator('.fp-word'))).toBeVisible();
		if ((await box.count()) > 0) {
			const meaning = await text(page, '.front');
			const status = card.getByRole('status');
			if (meaning.includes('grandmother') && !seen.includes('avó')) {
				// avo: no marks at all, and avô is another word: wrong.
				await box.fill('avo');
				await page.getByRole('button', { name: msg('flashcards.card.check') }).click();
				await expect(status).toHaveText(msg('flashcards.card.notQuite'));
				await expect(card.locator('.fa-word')).toContainText('avó');
				seen.push('avó');
				await page.getByRole('button', { name: /^Again\b/ }).click();
			} else if (meaning.includes('grandmother')) {
				await box.fill('avó');
				await page.getByRole('button', { name: msg('flashcards.card.check') }).click();
				await expect(status).toHaveText(msg('flashcards.card.correct'));
				seen.push('avó again');
				await page.getByRole('button', { name: /^Good\b/ }).click();
			} else {
				expect(meaning).toContain('action');
				// acao: the accent and the cedilla slipped, and no other word is spelled so: right, corrected.
				await box.fill('acao');
				await page.getByRole('button', { name: msg('flashcards.card.check') }).click();
				await expect(status).toHaveText(
					`${msg('flashcards.card.correct')} ${msg('flashcards.card.slip.marks')}`
				);
				await expect(card.locator('.fa-word')).toContainText('ação');
				// The IPA comes with the answer.
				await expect(card.locator('.reading-table')).toContainText('[aˈsɐ̃w̃]');
				seen.push('ação');
				await page.getByRole('button', { name: /^Good\b/ }).click();
			}
		} else {
			// A vocab card: the word with its gender mark, no IPA and no reading hint on the front.
			await expect(card.locator('.fp-word')).toContainText('casa');
			await expect(card.getByTestId('card-grammar')).toHaveAttribute('title', msg('entry.word.gender.feminine'));
			await expect(card.locator('.reading-table')).toHaveCount(0);
			await expect(page.getByRole('button', { name: msg('flashcards.hint.button') })).toHaveCount(0);
			await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
			await expect(card.locator('.reading-table')).toContainText('[ˈka.zɐ]');
			seen.push('casa');
			await page.getByRole('button', { name: /^Good\b/ }).click();
		}
	}
	await expect(done).toBeVisible();
	expect(seen.sort()).toEqual(['avó', 'avó again', 'ação', 'casa'].sort());
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(3);
});
