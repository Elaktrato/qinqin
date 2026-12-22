// Screenshot baselines of European Portuguese in the Reader (#741, #753, Portuguese plan P3 and P20): a Portuguese book
// and the lookup popup of a verb with a pronoun inside it (dar-lhe-ei: dar, future 1st person singular, and the
// pronoun lhe), in qinqin Day and Night at phone and desktop width in English, and in Day at phone width with a German
// and a Japanese interface (the browser's language, which a fresh account follows). Compared with
// e2e/screenshots/baselines/<theme>/pt-reader-<screen>[.<lang>].<width>.png, on a server that also holds the two small
// Portuguese packs of the Portuguese Reader spec (e2e/fixtures/portuguese-reader) and the bundled clitic rules
// (pt-lemma). Deterministic as baselines.spec.ts.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { fixturePortugueseReader, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { pointAt, tapAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { addBook } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-portuguese-reader-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data/pt-lemma'), join(packs, 'pt-lemma'), { recursive: true });
			cpSync(fixturePortugueseReader, packs, { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-reader-shots-w${workerInfo.workerIndex}`,
				{ seed: packs }
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

type Lang = 'en' | 'de' | 'ja';

const PARAGRAPHS = ['A minha irmã chama-se como a avó.', 'Amanhã dar-lhe-ei o livro do pai, porque ela quer lê-lo.'];

async function shoot(page: Page, learner: Learner, t: Theme, lang: Lang, width: Width, file: string): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	// The worker's one learner keeps the book from an earlier shot (the server refuses the same book twice).
	const books = await learner.api.get<{ id: number; title: string }[]>('/api/library/books');
	const bookId = books.find((b) => b.title === 'Livros')?.id ?? (await addBook(learner, 'pt', 'Livros', PARAGRAPHS));
	await page.goto(`/reader/book/${bookId}/0`);
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	const second = page.locator('p[data-p="1"]');
	await expect(second).toHaveText(PARAGRAPHS[1]);
	if (width === 'phone') await tapAt(second, 'dar-lhe-ei');
	else await pointAt(page, second, 'dar-lhe-ei');
	const popup = page.getByRole('dialog', { name: text['reader.popup.label'].replace('{text}', 'dar-lhe-ei') });
	const open = text['reader.entry.openNamed'].replace('{term}', 'dar');
	await expect(popup.getByRole('link', { name: open }).first()).toBeVisible();
	await expect(popup).toContainText('to him, to her');
	await expect(page.getByRole('tooltip').filter({ visible: true })).toHaveCount(0);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test(`${t.id} Portuguese reader clitic`, async ({ page, learner }) =>
				shoot(page, learner, t, 'en', width, `pt-reader-clitic.${width}.png`));
		}
	});
}

for (const [lang, locale] of [
	['de', 'de-DE'],
	['ja', 'ja-JP']
] as const) {
	test.describe(`phone ${lang}`, () => {
		test.use({ ...WIDTHS.phone, locale });
		test(`qinqin-day Portuguese reader clitic ${lang}`, async ({ page, learner }) =>
			shoot(page, learner, MAIN[0], lang, 'phone', `pt-reader-clitic.${lang}.phone.png`));
	});
}
