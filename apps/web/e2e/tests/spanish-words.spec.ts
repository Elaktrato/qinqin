// The Spanish word page and cards (#207, Spanish plan S8). This spec's server holds the packs of fixtures/spanish-words
// (no other spec sees them): words of Spain in the shape of es-words (grammar, variety, IPA and tables, no meanings),
// their English and their German meanings as one meaning pack each, and an English example. A noun's page names its
// gender in its colour and its plural, with the IPA of Spain in the IPA face; a verb's tables are folded and, unfolded,
// show vosotros (taught in Spain, never folded again); a Latin American word and a Latin American spelling are
// labelled, the spelling linking the word of Spain. A Spanish deck goes through a study session.

import type { Page } from '@playwright/test';
import { expect, seedRandom, test as base } from '../support/fixtures';
import { fixtureSpanishWords } from '../support/build';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `spanish-words-w${workerInfo.workerIndex}`, {
				seed: fixtureSpanishWords
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

const open = async (page: Page, id: number) => {
	await page.addInitScript((ws) => localStorage.setItem('qinqin.workspace', String(ws)), id);
};

test('a Spanish noun page: gender in its colour, plural, IPA, meaning and example', async ({ page, learner }) => {
	await open(page, learner.workspaces.es);
	await page.goto(`/entry/${await learner.entryId('es', 'casa')}`);
	const heading = page.getByRole('heading', { level: 1 });
	await expect(heading).toContainText('casa');
	await expect(heading.locator('.gender.die')).toBeVisible();

	const facts = page.getByTestId('word-facts');
	await expect(facts).toHaveText(`${msg('entry.word.gender.feminine')} · plural casas`);
	await expect(facts.locator('[data-gender="die"]')).toHaveClass(/coloured/);
	await expect(facts.getByText('casas', { exact: true })).toHaveAttribute('lang', 'es-ES');

	// The IPA of Spain in the header, set in the IPA face.
	const ipa = page.locator('header.head .readings .reading').first();
	await expect(ipa).toHaveText('/ˈkasa/');
	await expect(ipa).toHaveAttribute('lang', 'es-ES-fonipa');

	await expect(page.getByText('house', { exact: true })).toBeVisible();
	await expect(page.getByText('My house is small.')).toBeVisible();
});

test('a Spanish verb page folds its tables, and shows vosotros in them', async ({ page, learner }) => {
	await open(page, learner.workspaces.es);
	await page.goto(`/entry/${await learner.entryId('es', 'hablar')}`);
	await expect(page.getByRole('table')).toHaveCount(0);
	await page.getByRole('button', { name: msg('entry.inflection.show') }).click();
	const present = page.getByRole('table', { name: msg('entry.inflection.tense.presentEs') });
	await expect(present).toBeVisible();
	await expect(page.getByRole('table', { name: msg('entry.inflection.tense.preteriteEs') })).toBeVisible();
	await expect(page.getByRole('table', { name: msg('entry.inflection.tense.futureSubjunctiveEs') })).toBeVisible();
	// vosotros is taught in Spain: six rows, no button folds it.
	await expect(present.locator('tr')).toHaveCount(6);
	await expect(present.getByRole('rowheader', { name: 'vosotros/vosotras' })).toBeVisible();
	await expect(present).toContainText('habláis');
	await expect(page.getByRole('button', { name: /vosotros/ })).toHaveCount(0);
	// The imperative of usted.
	await expect(page.getByText('hable (usted)')).toBeVisible();
});

test('a Latin American word, and a Latin American spelling linking the word of Spain, are labelled', async ({
	page,
	learner
}) => {
	await open(page, learner.workspaces.es);
	await page.goto(`/entry/${await learner.entryId('es', 'computadora')}`);
	await expect(page.getByTestId('word-facts')).toHaveText(
		`${msg('entry.word.variety.latinAmerica')} · ${msg('entry.word.gender.feminine')} · plural computadoras`
	);
	// The word of Spain carries no label.
	await page.goto(`/entry/${await learner.entryId('es', 'ordenador')}`);
	await expect(page.getByTestId('word-facts')).toHaveText(
		`${msg('entry.word.gender.masculine')} · plural ordenadores`
	);

	await page.goto(`/entry/${await learner.entryId('es', 'video')}`);
	const facts = page.getByTestId('word-facts');
	const link = facts.getByRole('link', { name: 'vídeo' });
	await expect(link).toHaveAttribute('href', `/entry/${await learner.entryId('es', 'vídeo')}`);
	await expect(facts).toHaveText(`${msg('entry.word.variety.latinAmericanSpelling')} · in Spain: vídeo`);
	await link.click();
	await expect(page.getByRole('heading', { level: 1 })).toContainText('vídeo');
	await expect(page.getByTestId('word-facts')).toHaveText(`${msg('entry.word.gender.masculine')} · plural vídeos`);
});

test('a Spanish deck goes through a study session', async ({ page, learner }) => {
	await addCards(learner, 'es', [
		{ kind: 'vocab', written: 'casa' },
		{ kind: 'vocab', written: 'hablar' }
	]);
	await seedRandom(page, 207);
	const ws = learner.workspaces.es;
	const before = (await learner.api.reviews(ws)).length;
	await open(page, ws);
	await page.goto('/study');
	const modal = page.getByRole('dialog', { name: msg('study.start.title') });
	await expect(modal).toBeVisible();
	await modal.locator('[data-start]').click();
	await expect(page).toHaveURL(/\/study\/session$/);

	const seen: string[] = [];
	for (let n = 1; n <= 2; n++) {
		await expect(page.getByText(new RegExp(`^${n} / 2$`))).toBeVisible();
		const card = page.getByRole('article', { name: /card$/ });
		const word = card.locator('.fp-word');
		// The counter shows before the card's word has loaded: wait for the front, then read it.
		await expect(word).toHaveText(/casa|hablar/);
		const written = ((await word.textContent()) ?? '').trim();
		// No IPA on the front; it comes with the answer.
		await expect(card.locator('.reading-table')).toHaveCount(0);
		if (written.includes('casa'))
			await expect(card.getByTestId('card-grammar')).toHaveAttribute('title', msg('entry.word.gender.feminine'));
		await page.getByRole('button', { name: msg('flashcards.card.showAnswer') }).click();
		const answer = page.getByRole('region', { name: 'Answer' });
		if (written.includes('casa')) {
			await expect(answer).toContainText('house');
			await expect(card.locator('.reading-table')).toContainText('/ˈkasa/');
			seen.push('casa');
		} else {
			await expect(answer).toContainText('to speak');
			await expect(card.locator('.reading-table')).toContainText('/aˈβlaɾ/');
			seen.push('hablar');
		}
		await page.getByRole('button', { name: /^Good\b/ }).click();
	}
	await expect(page.getByText(msg('study.done.title'))).toBeVisible();
	expect(seen.sort()).toEqual(['casa', 'hablar']);
	await expect.poll(async () => (await learner.api.reviews(ws)).length - before).toBe(2);
});
