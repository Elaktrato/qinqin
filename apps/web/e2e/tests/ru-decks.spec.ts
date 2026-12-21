// Theme decks (#726): a deck pack's decks appear under Flashcards → Ready-made decks with the pack's licence, each
// opens with its note, and "Add the n to my decks" makes an ordinary deck that says where it came from. This spec's
// server holds a keyed Russian dictionary and a deck pack of two decks (fixtures/russian-decks; no other spec sees
// them). A word nothing resolves (нет) is left out. The decks are no level scheme: their titles never appear as a
// level badge on a word (plan ruling 8.7, R17.1). A German interface shows the German titles.

import { test as base, expect } from '../support/fixtures';
import { fixtureRussianDecks } from '../support/build';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `ru-decks-w${workerInfo.workerIndex}`, {
				seed: fixtureRussianDecks
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test('a theme deck is listed with its licence, opens with its note and is added as a deck of its own', async ({
	page,
	learner
}) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await page.goto('/flashcards/ready');

	const section = page.getByRole('region', { name: 'Russian theme decks (test)' });
	await expect(section).toBeVisible();
	await expect(section).toContainText('From Russian theme decks (test) · CC BY 4.0');
	const numbers = section.getByRole('link', { name: /^Numbers/ });
	await expect(numbers).toContainText('3 words');
	// The false friends deck lists four words; нет is in no installed dictionary, so three are shown.
	await expect(section.getByRole('link', { name: /^False friends for English speakers/ })).toContainText('3 words');

	await section.getByRole('link', { name: /^False friends for English speakers/ }).click();
	await expect(page).toHaveURL(/\/flashcards\/system\/theme\/e2e-ru-decks\/ff-en$/);
	await expect(
		page.getByRole('heading', { name: 'False friends for English speakers · Russian theme decks (test)' })
	).toBeVisible();
	await expect(page.getByText('Russian words that look like English words but mean something else.')).toBeVisible();
	const words = page.getByRole('region', { name: 'Not in your decks yet' });
	for (const word of ['магазин', 'фамилия', 'артист'])
		await expect(words.getByRole('link', { name: word })).toBeVisible();
	await expect(words.getByRole('link', { name: 'нет' })).toHaveCount(0);

	await page.getByRole('button', { name: 'Add the 3 to my decks' }).click();
	await expect(page.getByRole('status').filter({ hasText: 'Added 3 words' })).toBeVisible();
	await page.getByRole('link', { name: 'Open my copy' }).click();
	await expect(page).toHaveURL(/\/flashcards\/deck\/d-thm-e2e-ru-decks-[0-9a-f]{8}$/);
	await expect(page.getByText('Copied from e2e-ru-decks · False friends for English speakers')).toBeVisible();

	// No level badge: a word of the decks carries no "Numbers" or "False friends" level.
	const hits = await learner.api.get<{ written: string; levels: { scheme: string }[] }[]>(
		`/api/search?q=${encodeURIComponent('магазин')}&lang=ru`
	);
	const hit = hits.find((h) => h.written === 'магазин');
	expect(hit?.levels).toEqual([]);
});

test('a German interface shows the German deck titles', async ({ page, learner }) => {
	await learner.api.call('PUT', '/api/me/interface-language', { language: 'de' });
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await page.goto('/flashcards/ready');
	const section = page.getByRole('region', { name: 'Russian theme decks (test)' });
	await expect(section.getByRole('link', { name: /^Zahlen/ })).toBeVisible();
	await expect(section.getByRole('link', { name: /^Falsche Freunde für Englischsprachige/ })).toBeVisible();
});
