// Screenshot baselines of Russian stress in the Reader (#719, Russian plan R7): a Russian book with its stress drawn
// over the vowels and the lookup popup of an inflected word (книгами: кни́гами, instrumental plural), and the Display
// panel with Stress marks, in qinqin Day and Night at phone and desktop width in English, and both in Day at phone
// width with a German and a Japanese interface (the browser's language, which a fresh account follows). Compared with
// e2e/screenshots/baselines/<theme>/ru-reader-<screen>[.<lang>].<width>.png, on a server that also holds the two small
// Russian packs of the Russian Reader spec (e2e/fixtures/russian-reader) and the committed Cyrillic sans (pt-sans).
// Deterministic as baselines.spec.ts.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { fixtureRussianReader, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { pointAt, tapAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			// The committed Cyrillic sans (PT Sans, #713) beside the fixture packs, so Russian text and its stress marks
			// are drawn in the app's own face, never in a system font that differs between machines.
			const packs = join(scratchDir('qinqin-e2e-russian-reader-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data/pt-sans'), join(packs, 'pt-sans'), { recursive: true });
			cpSync(fixtureRussianReader, packs, { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`russian-reader-shots-w${workerInfo.workerIndex}`,
				{ seed: packs }
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

type Lang = 'en' | 'de' | 'ja';
type Screen = 'text' | 'display';

const PARAGRAPHS = ['Она пошла с детьми за книгами.', 'Дни стали лучше.', 'Руки.'];

async function shoot(
	page: Page,
	learner: Learner,
	t: Theme,
	screen: Screen,
	lang: Lang,
	width: Width,
	file: string
): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	// The worker's one learner keeps the book from an earlier shot (the server refuses the same book twice).
	const books = await learner.api.get<{ id: number; title: string }[]>('/api/library/books');
	const bookId = books.find((b) => b.title === 'Книги')?.id ?? (await addBook(learner, 'ru', 'Книги', PARAGRAPHS));
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	const first = page.locator('p[data-p="0"]');
	// The marks are drawn once the text's matches are in: Она́ пошла́ с детьми́ за кни́гами.
	await expect(first.locator('.stress-mark')).toHaveCount(4);
	if (screen === 'text') {
		if (width === 'phone') await tapAt(first, 'книгами');
		else await pointAt(page, first, 'книгами');
		const popup = page.getByRole('dialog', { name: /книгами/ });
		await expect(popup).toBeVisible();
		await expect(popup.locator('.inflected .stress-mark')).toHaveCount(1);
		await expect(popup).toContainText('instrumental plural');
	} else if (width === 'desktop') {
		await page.getByRole('tab', { name: text['reader.rail.display'] }).click();
		await expect(page.getByRole('radiogroup', { name: text['reader.display.stress'] })).toBeVisible();
		await page.mouse.move(0, 0);
	} else {
		await page.getByRole('button', { name: text['reader.rail.display'] }).click();
		await expect(page.getByRole('radiogroup', { name: text['reader.display.stress'] })).toBeVisible();
	}
	await expect(page.getByRole('tooltip').filter({ visible: true })).toHaveCount(0);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of ['text', 'display'] as const) {
				test(`${t.id} Russian reader ${screen}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', width, `ru-reader-${screen}.${width}.png`));
			}
		}
	});
}

for (const [lang, locale] of [
	['de', 'de-DE'],
	['ja', 'ja-JP']
] as const) {
	test.describe(`phone ${lang}`, () => {
		test.use({ ...WIDTHS.phone, locale });
		for (const screen of ['text', 'display'] as const) {
			test(`qinqin-day Russian reader ${screen} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, lang, 'phone', `ru-reader-${screen}.${lang}.phone.png`));
		}
	});
}
