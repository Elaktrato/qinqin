// Screenshot baselines of Starter mode in a European Portuguese workspace (#748): the first Starter card of the
// Portuguese set, its front at stage 1 (the picture and the noun with its article), in qinqin Day and Night at phone
// and desktop width. Compared with e2e/screenshots/baselines/<theme>/pt-starter-card.<width>.png, on a server that also
// holds two keyed words of the set and a small images pack for them (e2e/fixtures/portuguese-starter). The words are
// Latin letters, drawn in the app's own interface face. Deterministic as baselines.spec.ts (baseline.ts).

import type { Page } from '@playwright/test';
import { fixturePortugueseStarter } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`pt-starter-shots-w${workerInfo.workerIndex}`,
				{
					seed: fixturePortugueseStarter
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

async function shoot(page: Page, learner: Learner, t: Theme, width: Width): Promise<void> {
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	await page.goto('/settings?tab=studymore');
	const add = page.getByTestId('starter-add');
	await add.getByRole('button', { name: 'Add the Starter words to my decks' }).click();
	await expect(add.getByRole('status')).toContainText('Starter mode is on.');
	await add.getByRole('link', { name: 'Open my copy' }).click();
	await page.getByRole('button', { name: 'Study this deck' }).click();
	await expect(page.getByTestId('starter-front')).toBeVisible();
	await expect(page.getByTestId('entry-picture')).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.mouse.move(0, 0);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, `pt-starter-card.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} Portuguese Starter card`, async ({ page, learner }) => shoot(page, learner, t, width));
		}
	});
}
