// Screenshot baselines of the Portuguese workspace's emblem (#735, Portuguese plan ruling 8.8: the flag of Portugal,
// the variety taught): the top bar of a Portuguese workspace on Search, in qinqin Day and Night at phone and desktop
// width. Compared with e2e/screenshots/baselines/<theme>/pt-header.<width>.png like baselines.spec.ts, on a server that
// also holds the two small Portuguese packs of the Portuguese workspace spec (e2e/fixtures/portuguese).

import type { Page } from '@playwright/test';
import { fixturePortuguese } from '../support/build';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-shots-w${workerInfo.workerIndex}`,
				{
					seed: fixturePortuguese
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

async function prepare(page: Page): Promise<void> {
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
}

async function capture(page: Page, t: Theme, width: Width): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page.getByRole('banner')).toHaveScreenshot([t.id, `pt-header.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} Portuguese workspace header`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await prepare(page);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.pt
				);
				await page.goto('/search');
				await expect(page.getByRole('searchbox', { name: msg('search.input.label') })).toBeVisible();
				await expect(
					page.getByRole('banner').locator('svg.flag[data-flag="pt"]').filter({ visible: true })
				).toHaveCount(1);
				await capture(page, t, width);
			});
		}
	});
}
