// Screenshot baselines of the theme decks (#726): Flashcards → Ready-made decks of a Russian workspace with a deck
// pack's section (its decks, how much of each is in the learner's decks, the licence), and a theme deck's page (its
// note and words), in qinqin Day and Night at phone and desktop width, and in German and Japanese at phone width.
// Compared with e2e/screenshots/baselines/<theme>/ru-ready-decks.<width>.png and ru-theme-deck.<width>.png, on a
// server that holds the theme decks spec's packs (e2e/fixtures/russian-decks) and the Cyrillic face PT Sans.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { fixtureRussianDecks, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-ru-decks-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data/pt-sans'), join(packs, 'pt-sans'), { recursive: true });
			cpSync(fixtureRussianDecks, packs, { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`ru-decks-shots-w${workerInfo.workerIndex}`,
				{
					seed: packs
				}
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

type Lang = 'en' | 'de' | 'ja';
type Screen = 'ready-decks' | 'theme-deck';

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, lang: Lang, file: string): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	if (screen === 'ready-decks') {
		await page.goto('/flashcards/ready');
		const section = page.getByRole('region', { name: 'Russian theme decks (test)' });
		await expect(section.getByRole('link')).toHaveCount(2);
		await expect(section.getByRole('link').first()).not.toContainText(text['common.loading']);
	} else {
		await page.goto('/flashcards/system/theme/e2e-ru-decks/ff-en');
		await expect(
			page.getByRole('region', { name: text['flashcards.system.notYet'] }).getByRole('link')
		).toHaveCount(3);
	}
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file]);
}

const SCREENS: Screen[] = ['ready-decks', 'theme-deck'];

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} Russian ${screen}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', `ru-${screen}.${width}.png`));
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
			test(`qinqin-day Russian ${screen} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, lang, `ru-${screen}.${lang}.phone.png`));
		}
	});
}
