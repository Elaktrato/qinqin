// Screenshot baselines of Starter mode in a Russian workspace (#724): the first Starter card of the Russian set, its
// front at stage 1 (the picture and the word with its stress mark), in qinqin Day and Night at phone and desktop
// width. Compared with e2e/screenshots/baselines/<theme>/ru-starter-card.<width>.png, on a server that also holds two
// keyed words of the set and a small images pack for them (e2e/fixtures/russian-starter) and the committed Cyrillic
// sans (pt-sans). Deterministic as baselines.spec.ts (baseline.ts).

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { fixtureRussianStarter, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			// The committed Cyrillic sans (PT Sans, #713) beside the fixture packs, so the Russian word and its stress mark
			// are drawn in the app's own face, never in a system font that differs between machines.
			const packs = join(scratchDir('qinqin-e2e-russian-starter-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data/pt-sans'), join(packs, 'pt-sans'), { recursive: true });
			cpSync(fixtureRussianStarter, packs, { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`ru-starter-shots-w${workerInfo.workerIndex}`,
				{ seed: packs }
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
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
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
	await expect(page).toHaveScreenshot([t.id, `ru-starter-card.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} Russian Starter card`, async ({ page, learner }) => shoot(page, learner, t, width));
		}
	});
}
