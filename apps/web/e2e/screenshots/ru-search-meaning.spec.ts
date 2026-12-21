// Screenshot baselines of Search from a meaning in a Russian workspace (#789): "come" finds приходить by a plain meaning
// and кончать only by a vulgar one, which comes last with its tag ("vulgar") before the meaning it was found by, in
// qinqin Day and Night at phone and desktop width. Compared with e2e/screenshots/baselines/<theme>/
// ru-search-meaning.<width>.png like baselines.spec.ts.
//
// The server holds the two small Russian packs of the Russian workspace spec (e2e/fixtures/russian) and the committed
// Cyrillic sans pack (plugins/data/pt-sans), so the Russian words are drawn in the app's own Cyrillic face, not in a
// system font that differs between machines.

import { cpSync, mkdirSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { fixtureRussian, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-ru-search-meaning-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data/pt-sans'), join(packs, 'pt-sans'), { recursive: true });
			for (const id of readdirSync(fixtureRussian))
				cpSync(join(fixtureRussian, id), join(packs, id), { recursive: true });
			const server = await startServer(workerInfo.project.outputDir, `ru-meaning-w${workerInfo.workerIndex}`, {
				seed: packs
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
				// The words are drawn in the pack's Cyrillic sans (lib/fonts/hanzi.ts), loaded before the shot.
				await expect
					.poll(() =>
						rows
							.nth(1)
							.locator('.word')
							.evaluate((el) => getComputedStyle(el).fontFamily)
					)
					.toMatch(/^"?qq-sans-Cyrl"?,/);
				await expect
					.poll(() =>
						page.evaluate(
							async () => (await document.fonts.load('20px "qq-sans-Cyrl"', 'кончать')).length > 0
						)
					)
					.toBe(true);
				await page.evaluate(() => document.fonts.ready.then(() => undefined));
				await expect(words).toHaveScreenshot([t.id, `ru-search-meaning.${width}.png`]);
			});
		}
	});
}
