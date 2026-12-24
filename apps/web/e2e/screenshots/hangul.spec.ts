// Screenshot baselines of the Hangul trainer (#209, Korean plan K20): the trainer's page as the Korean course's start
// units open it (the chart, the practice modes, the syllable builder's row), a letter's sheet (ㄱ, its sound, its key
// on the Korean keyboard and Write it), and the syllable builder (/scripts/hangul/build). In qinqin Day and Night at
// phone and desktop width in English, and in Day at phone width with a German and a Japanese interface (the browser's
// language, which a fresh account follows). Compared with
// e2e/screenshots/baselines/<theme>/hangul-<screen>[.<lang>].<width>.png.
//
// Deterministic as baselines.spec.ts (baseline.ts: learner `mei`, the clock, the seed, the theme row). The elements
// are found by structure, not by text, so one test serves every interface language. The trainer's data is the web
// app's own; the server holds only a small Korean dictionary (e2e/fixtures/korean-course) for the learner's Korean
// workspace.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { fixtureKoreanCourse, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-hangul-trainer-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(fixtureKoreanCourse, packs, { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`hangul-trainer-w${workerInfo.workerIndex}`,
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

interface Screen {
	name: string;
	path: string;
	/** What to do once the page is there. */
	act: (page: Page) => Promise<void>;
}

/** ㄱ's cell: a cell's name starts with its letter in every language. */
const CELL = 'button.cell[aria-label^="ㄱ"]';

const SCREENS: Screen[] = [
	{
		name: 'overview',
		path: '/scripts/hangul',
		act: async (page) => {
			await expect(page.locator(CELL)).toBeVisible();
			await expect(page.locator('section[aria-labelledby="scripts-more-modes"] a[href$="/build"]')).toBeVisible();
		}
	},
	{
		name: 'letter',
		path: '/scripts/hangul',
		act: async (page) => {
			await page.locator(CELL).click();
			await expect(page.getByRole('dialog').locator('.letter .big')).toBeVisible();
		}
	},
	{
		name: 'build',
		path: '/scripts/hangul/build',
		act: async (page) => {
			await expect(page.locator('.result .block')).not.toBeEmpty();
		}
	}
];

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, file: string): Promise<void> {
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ko);
	await page.goto(screen.path);
	await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await screen.act(page);
	await page.mouse.move(0, 0);
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} hangul ${screen.name}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, `hangul-${screen.name}.${width}.png`));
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
			test(`qinqin-day hangul ${screen.name} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, `hangul-${screen.name}.${lang}.phone.png`));
		}
	});
}
