// Flow: Starter mode in a Spanish workspace (#207). This spec's server holds two keyed words of the Spanish Starter set
// and a small images pack that maps them (fixtures/spanish-starter; no other spec sees them). Settings → Study adds the
// Starter words (only the ones the installed dictionary has) and turns the mode on; a new word's front is its picture
// and the noun with its article (el agua, a feminine noun with a stressed initial a; las gafas, a plural-only noun),
// never the IPA; the answer shows the meaning.

import { test as base, expect } from '../support/fixtures';
import { fixtureSpanishStarter } from '../support/build';
import { PHONE, expectNoSidewaysScroll } from '../support/layout';
import { startServer, type RunningServer } from '../support/server';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `es-starter-w${workerInfo.workerIndex}`, {
				seed: fixtureSpanishStarter
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

test('a Spanish Starter word shows its picture and its article, then its meaning', async ({ page, learner }) => {
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.es);
	await page.goto('/settings?tab=studymore');
	const add = page.getByTestId('starter-add');
	await expect(add.getByTestId('starter-set-note')).toHaveText(
		/^151 everyday words with pictures\. Reviewed by agents acting as native-speaker teachers, not yet by a person\.$/
	);
	await add.getByRole('button', { name: 'Add the Starter words to my decks' }).click();
	await expect(add.getByRole('status')).toContainText('Added 2 Starter words. Starter mode is on.');

	await add.getByRole('link', { name: 'Open my copy' }).click();
	await page.getByRole('button', { name: 'Study this deck' }).click();
	await expect(page).toHaveURL(/\/study\/session$/);
	const starterFront = page.getByTestId('starter-front');
	// The word itself; its grammar mark (m, f) stands beside it.
	const front = starterFront.locator(':scope > span[lang]:not([data-testid="card-grammar"])');
	await expect(front).toHaveText(/^(el agua|las gafas)$/);
	await expect(starterFront).toHaveAttribute('data-placement', 'none');
	await expect(page.getByTestId('entry-picture')).toBeVisible();
	await expectNoSidewaysScroll(page, 'a Spanish Starter card');

	const word = (await front.textContent()) ?? '';
	const meaning = { 'el agua': 'water', 'las gafas': 'glasses' }[word.trim()] ?? '?';
	await page.getByRole('button', { name: 'Show answer' }).click();
	await expect(page.getByRole('region', { name: 'Answer' })).toContainText(meaning);
});
