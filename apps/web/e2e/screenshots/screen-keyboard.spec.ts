// Screenshot baselines of the on-screen Cyrillic keyboard (#712, Russian plan R11): a Russian reverse card (книга) with
// the keyboard open under its answer field, and Search with the keyboard open, in qinqin Day and Night at phone and
// desktop width in English, and the card in Day at phone width with a German and a Japanese interface (the browser's
// language, which a fresh account follows). Compared with
// e2e/screenshots/baselines/<theme>/ru-keyboard-<screen>[.<lang>].<width>.png, on a server that also holds the two
// small Russian packs (e2e/fixtures/russian). Deterministic as baselines.spec.ts (baseline.ts).

import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { fixtureRussian } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startServer(
				workerInfo.project.outputDir,
				`keyboard-shots-w${workerInfo.workerIndex}`,
				{
					seed: fixtureRussian
				}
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
	open: (page: Page, learner: Learner, text: Record<string, string>) => Promise<void>;
}

const SCREENS: Screen[] = [
	{
		name: 'card',
		open: async (page, learner, text) => {
			// A reverse card is offered once its word has been studied (the vocab card is not due).
			await addCards(
				learner,
				'ru',
				[
					{ kind: 'reverse', written: 'книга' },
					{ kind: 'vocab', written: 'книга', reviewedDaysAgo: 3 }
				],
				['reverse']
			);
			await page.goto('/study');
			const modal = page.getByRole('dialog', { name: text['study.start.title'] });
			await expect(modal).toBeVisible();
			await modal.locator('[data-start]').click();
			await expect(page.getByRole('textbox', { name: text['flashcards.card.typeWord'] })).toBeVisible();
		}
	},
	{
		name: 'search',
		open: async (page, _learner, text) => {
			await page.goto('/search');
			await expect(page.getByRole('searchbox', { name: text['search.input.label'] })).toBeEnabled();
		}
	}
];

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, lang: Lang, file: string): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
	await screen.open(page, learner, text);
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.getByRole('button', { name: text['common.keyboard.show'] }).click();
	await expect(page.getByTestId('screen-keyboard')).toBeVisible();
	// The pointer leaves the button, so its tooltip is not in the shot.
	await page.mouse.move(0, 0);
	await expect(page.getByRole('tooltip')).toHaveCount(0);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	// The field keeps the focus; its ring is part of the shot, the caret is hidden (capture.css).
	await expect(page).toHaveScreenshot([t.id, file]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} keyboard ${screen.name}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', `ru-keyboard-${screen.name}.${width}.png`));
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
		test(`qinqin-day keyboard card ${lang}`, async ({ page, learner }) =>
			shoot(page, learner, MAIN[0], SCREENS[0], lang, `ru-keyboard-card.${lang}.phone.png`));
	});
}
