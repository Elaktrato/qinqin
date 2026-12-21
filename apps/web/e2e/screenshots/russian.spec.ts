// Screenshot baselines of the Russian workspace's emblem (#709, plan ruling 8.8: the letter Я, not a state flag): the
// top bar of a Russian workspace on Search, in qinqin Day and Night at phone and desktop width. Compared with
// e2e/screenshots/baselines/<theme>/ru-header.<width>.png like baselines.spec.ts, on a server that also holds the
// two small Russian packs of the Russian workspace spec (e2e/fixtures/russian).
//
// And Search from a meaning (#789): "come" finds приходить by a plain meaning and кончать only by a vulgar one, which
// comes last with its label ("vulgar") before the meaning it was found by; ru-search-meaning.<width>.png.

import type { Page } from '@playwright/test';
import { fixtureRussian } from '../support/build';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `russian-shots-w${workerInfo.workerIndex}`, {
				seed: fixtureRussian
			});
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
	await expect(page.getByRole('banner')).toHaveScreenshot([t.id, `ru-header.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} Russian workspace header`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await prepare(page);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.ru
				);
				await page.goto('/search');
				await expect(page.getByRole('searchbox', { name: msg('search.input.label') })).toBeVisible();
				await expect(
					page.getByRole('banner').locator('svg.flag[data-flag="ya"]').filter({ visible: true })
				).toHaveCount(1);
				await capture(page, t, width);
			});
		}
	});
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} Russian search from a meaning, the rude one last and labelled`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await prepare(page);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.ru
				);
				await page.goto('/search?q=come');
				const words = page.getByRole('list', { name: msg('search.section.wordsList') });
				const rows = words.getByRole('link');
				await expect(rows).toHaveCount(2);
				await expect(rows.nth(0)).toHaveAccessibleName(/^приходить/);
				await expect(rows.nth(1)).toHaveAccessibleName(/^кончать .*vulgar \(vulgar, slang\) to come, to cum/);
				await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
				await page.waitForLoadState('networkidle');
				await page.evaluate(() => document.fonts.ready.then(() => undefined));
				await expect(words).toHaveScreenshot([t.id, `ru-search-meaning.${width}.png`]);
			});
		}
	});
}
