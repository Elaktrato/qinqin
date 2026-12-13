// Screenshot baselines of a PDF in the Reader (#469; #402): the scanned pages of the scanned Chinese fixture after the
// server's Tesseract read them (each page's picture beside its text), and the Reader with the first page shown from
// the PDF kept on this device, in qinqin Day and Night at phone and desktop width. Compared with
// e2e/screenshots/baselines/<theme>/pdf-<screen>.<width>.png like baselines.spec.ts, deterministic the same way
// (baseline.ts). The read needs Tesseract with the Chinese models (CI installs it).

import type { Page } from '@playwright/test';
import { fileURLToPath } from 'node:url';
import { expect, seedRandom } from '../support/fixtures';
import { msg } from '../support/messages';
import { MAIN, NOW, SEED, WIDTHS, test, useTheme, type Theme, type Width } from './baseline';

const scanned = fileURLToPath(new URL('../fixtures/pdf/zh-scanned.pdf', import.meta.url));

async function capture(page: Page, t: Theme, name: string, width: Width): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await page.evaluate(() => window.scrollTo(0, 0));
	await expect(page).toHaveScreenshot([t.id, `pdf-${name}.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} PDF import`, async ({ page, learner }) => {
				await useTheme(learner, t);
				await page.clock.setSystemTime(NOW);
				await seedRandom(page, SEED);
				await page.addInitScript(
					(id) => localStorage.setItem('qinqin.workspace', String(id)),
					learner.workspaces.zh
				);
				await page.goto('/reader/import');
				await page.getByRole('tab', { name: msg('reader.import.tab.file') }).click();
				await page.getByLabel(msg('reader.import.fileLabel')).setInputFiles(scanned);
				await page.getByRole('button', { name: msg('reader.import.next') }).click();
				await page.getByRole('button', { name: msg('reader.pdf.readPages', { count: 2 }) }).click();
				const scans = page.getByRole('list', { name: msg('reader.pdf.scansLabel') });
				await expect(scans.getByRole('img')).toHaveCount(2);
				await expect(scans.getByLabel(msg('reader.pdf.pageText', { page: 2 }))).toHaveValue(/茶/);
				// The texts as a person checks them against the pictures: the shot does not depend on how this runner's
				// Tesseract version reads the scans.
				await scans.getByLabel(msg('reader.pdf.pageText', { page: 1 })).fill('你好！\n我在中国学习。');
				await scans
					.getByLabel(msg('reader.pdf.pageText', { page: 2 }))
					.fill('我每天早上喝茶。\n我在中国学习中文。');
				for (const img of await scans.getByRole('img').all())
					await img.evaluate((el: HTMLImageElement) => el.decode());
				await capture(page, t, 'scanned', width);

				await page.getByRole('button', { name: msg('reader.import.next') }).click();
				await page.getByRole('button', { name: msg('reader.import.import') }).click();
				await page.getByRole('link', { name: msg('reader.import.read') }).click();
				await page.getByRole('button', { name: msg('reader.pdf.showPage') }).click();
				const image = page.getByRole('img', { name: msg('reader.pdf.pageAlt', { page: 1 }) });
				await expect(image).toBeVisible();
				await image.evaluate((el: HTMLImageElement) => el.decode());
				await capture(page, t, 'page', width);

				// The next theme or width adds the same PDF again (the learner is shared).
				const id = Number(new URL(page.url()).pathname.split('/')[3]);
				await learner.api.call('DELETE', `/api/library/books/${id}`);
			});
		}
	});
}
