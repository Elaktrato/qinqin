// Screenshot baselines of the photo lookup (#467; #402): Search's "Look up from a photo" before a photo is chosen, and
// the words of the Japanese sign fixture after the server's Tesseract read it, in qinqin Day and Night at phone and
// desktop width. Compared with e2e/screenshots/baselines/<theme>/photo-<screen>.<width>.png like baselines.spec.ts,
// deterministic the same way (baseline.ts). The read needs Tesseract with the Japanese model (CI installs it).

import type { Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import { MAIN, NOW, SEED, WIDTHS, test, useTheme, type Theme, type Width } from './baseline';

const sign = fileURLToPath(new URL('../fixtures/photo-lookup/ja-sign.jpg', import.meta.url));

async function capture(page: Page, t: Theme, name: string, width: Width): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, `photo-${name}.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} photo lookup`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await page.clock.setSystemTime(NOW);
				await seedRandom(page, SEED);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.ja
				);
				await page.goto('/search/photo');
				await expect(page.getByRole('heading', { level: 1, name: msg('search.photo.title') })).toBeVisible();
				await capture(page, t, 'pick', width);

				await page.getByLabel(msg('search.photo.choose')).setInputFiles(sign);
				await page.getByRole('button', { name: msg('search.photo.read') }).click();
				const words = page.getByRole('group', { name: msg('search.photo.wordsLabel') });
				await expect(words.getByRole('button')).toHaveText(['東京駅', '出口', 'こちら']);
				await expect(page.getByRole('img', { name: msg('search.photo.photoAlt') })).toBeVisible();
				await page
					.getByRole('img', { name: msg('search.photo.photoAlt') })
					.evaluate((img: HTMLImageElement) => img.decode());
				// The read button sat low on a phone: the shot starts at the top of the page, wherever the read left it.
				await page.evaluate(() => window.scrollTo(0, 0));
				await capture(page, t, 'words', width);
			});
		}
	});
}
