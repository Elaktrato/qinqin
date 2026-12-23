// Screenshot baselines of the Portuguese word page and cards (#745, Portuguese plan P8): a noun's page (casa: its
// gender in colour, plural, IPA, meaning, example), a verb's page (falar: its conjugation opened, vós folded), a
// Brazilian word's page (ônibus: its Brazil label, and the Brazil label of its meaning) and a vocab card with its answer
// (the gender mark beside the word, the IPA with the answer), in qinqin Day and Night at phone and desktop width in
// English, and each in Day at phone width with a German and a Japanese interface (the browser's language, which a fresh
// account follows). The pages are whole-page shots, so the opened tables are in them. IPA is set in the committed IPA
// face (noto-sans-ipa), as on a real server. Compared with
// e2e/screenshots/baselines/<theme>/pt-word-<screen>[.<lang>].<width>.png, on a server that holds the packs of
// e2e/fixtures/portuguese-words. Deterministic as baselines.spec.ts (baseline.ts).

import { cpSync, mkdirSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { fixturePortugueseWords, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

// The server holds the Portuguese packs of fixtures/portuguese-words and the committed IPA face pack (#739), which sets
// IPA readings on a real server.
const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-portuguese-words-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data', 'noto-sans-ipa'), join(packs, 'noto-sans-ipa'), { recursive: true });
			for (const id of readdirSync(fixturePortugueseWords))
				cpSync(join(fixturePortugueseWords, id), join(packs, id), { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-words-shots-w${workerInfo.workerIndex}`,
				{ seed: packs }
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

type Lang = 'en' | 'de' | 'ja';

interface Screen {
	name: string;
	fullPage: boolean;
	open: (page: Page, learner: Learner, text: Record<string, string>, lang: Lang) => Promise<void>;
}

/** A word's page, its forms opened when it has them, its IPA drawn in the IPA face. */
const wordPage =
	(written: string, forms: boolean) => async (page: Page, learner: Learner, text: Record<string, string>) => {
		await page.goto(`/entry/${await learner.entryId('pt', written)}`);
		await expect(page.getByRole('heading', { level: 1, name: written })).toBeVisible();
		if (forms) {
			await page.getByRole('button', { name: text['entry.inflection.show'] }).click();
			await expect(page.getByRole('table').first()).toBeVisible();
		}
		const ipa = page.locator('header.head .readings .reading').first();
		if ((await ipa.count()) > 0)
			await expect.poll(() => ipa.evaluate((el) => getComputedStyle(el).fontFamily)).toMatch(/^"?qq-ipa-Latn"?,/);
		// The pointer leaves the button, so no hover state is in the shot.
		await page.mouse.move(0, 0);
	};

const SCREENS: Screen[] = [
	{ name: 'noun', fullPage: true, open: wordPage('casa', false) },
	{ name: 'verb', fullPage: true, open: wordPage('falar', true) },
	{ name: 'brazil', fullPage: true, open: wordPage('ônibus', false) },
	{
		name: 'card',
		fullPage: false,
		open: async (page, learner, text, lang) => {
			await addCards(learner, 'pt', [{ kind: 'vocab', written: 'casa' }]);
			await page.goto('/study');
			const modal = page.getByRole('dialog', { name: text['study.start.title'] });
			await expect(modal).toBeVisible();
			await modal.locator('[data-start]').click();
			await expect(page.getByTestId('card-grammar')).toBeVisible();
			const show = page.getByRole('button', { name: text['flashcards.card.showAnswer'] });
			await show.click();
			await expect(show).toBeHidden();
			await expect(page.getByText(lang === 'de' ? 'Haus' : 'house', { exact: true })).toBeVisible();
			const ipa = page.locator('.reading-table .fa-reading').first();
			await expect.poll(() => ipa.evaluate((el) => getComputedStyle(el).fontFamily)).toMatch(/^"?qq-ipa-Latn"?,/);
		}
	}
];

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, lang: Lang, file: string): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	await screen.open(page, learner, text, lang);
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file], { fullPage: screen.fullPage });
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} Portuguese ${screen.name}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', `pt-word-${screen.name}.${width}.png`));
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
		for (const screen of SCREENS) {
			test(`qinqin-day Portuguese ${screen.name} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, lang, `pt-word-${screen.name}.${lang}.phone.png`));
		}
	});
}
