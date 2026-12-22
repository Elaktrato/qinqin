// Screenshot baselines of the Cyrillic trainer (#711, Russian plan R10): the trainer's page (#729), a letter's sheet
// with its italic form (т drawn as m) and phonetic key, a reading rule's sheet with its stressed examples, an Italic
// round, and a Type round with the phonetic layout chosen and its key shown. In qinqin Day and Night at phone and desktop width in
// English, and in Day at phone width with a German and a Japanese interface (the browser's language, which a fresh
// account follows). Compared with e2e/screenshots/baselines/<theme>/cyrillic-<screen>[.<lang>].<width>.png.
//
// Deterministic as baselines.spec.ts (baseline.ts: learner `mei`, the clock, the seed, the theme row). The elements
// are found by structure, not by text, so one test serves every interface language. The server holds the committed
// Cyrillic font packs (#713: PT Serif's italic, the handwriting face Marck Script; plugins/data, seeded as a real
// server does), and every shot waits until both faces are drawn.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import type { Api } from '../support/api';
import { repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { russianWorkspace } from '../support/russian';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const PACKS = ['pt-sans', 'pt-serif', 'marck-script'];

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-cyrillic-trainer-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const id of PACKS) cpSync(join(repoRoot, 'plugins/data', id), join(packs, id), { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`cyrillic-trainer-w${workerInfo.workerIndex}`,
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
	/** What to do once the page is there; returns what to shoot (the page's viewport when nothing). */
	act: (page: Page) => Promise<void>;
}

const SCREENS: Screen[] = [
	{
		// The trainer's page as the course's letter units open it (#729): the chart, the practice modes, the reading rules.
		name: 'overview',
		path: '/scripts/cyrillic',
		act: async (page) => {
			await expect(page.locator('button.cell[aria-label^="Т"]')).toBeVisible();
			await expect(page.locator('section[aria-labelledby="scripts-rules"] button').first()).toBeVisible();
		}
	},
	{
		name: 'letter',
		path: '/scripts/cyrillic',
		act: async (page) => {
			// Т: its italic form looks like m. A cell's name starts with its letter in every language ("Т, t, …", "Т、t、…").
			await page.locator('button.cell[aria-label^="Т"]').click();
			await expect(page.getByRole('dialog').locator('.italic')).toBeVisible();
		}
	},
	{
		name: 'rule',
		path: '/scripts/cyrillic',
		act: async (page) => {
			// The third reading rule: unstressed о and а.
			await page.locator('section[aria-labelledby="scripts-rules"] button').nth(2).click();
			await expect(page.getByRole('dialog').locator('.examples li').first()).toBeVisible();
		}
	},
	{
		name: 'italic',
		path: '/scripts/cyrillic/practice/forms',
		act: async (page) => {
			await expect(page.locator('.shown.italic, .shown.hand')).toBeVisible();
		}
	},
	{
		name: 'type',
		path: '/scripts/cyrillic/practice/type',
		act: async (page) => {
			await page.getByRole('radiogroup').getByRole('radio').nth(1).click();
			await expect(page.getByRole('radiogroup').getByRole('radio').nth(1)).toBeChecked();
			await page.getByTestId('show-key').click();
			await expect(page.locator('.typed .hint.keys')).toBeVisible();
		}
	}
];

async function shoot(page: Page, admin: Api, learner: Learner, t: Theme, screen: Screen, file: string): Promise<void> {
	// Made once per worker (the baseline learner is the worker's).
	const ws = await russianWorkspace(admin, learner);
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await page.goto(screen.path);
	await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await screen.act(page);
	// The trainer's faces are registered (#713) before the shot waits for whatever is loading.
	const registered = (family: string) =>
		page.evaluate((f) => [...document.fonts].some((face) => face.family.replaceAll('"', '') === f), family);
	for (const family of ['qq-serif-Cyrl', 'qq-hand-Cyrl']) await expect.poll(() => registered(family)).toBe(true);
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} cyrillic ${screen.name}`, async ({ page, admin, learner }) =>
					shoot(page, admin, learner, t, screen, `cyrillic-${screen.name}.${width}.png`));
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
			test(`qinqin-day cyrillic ${screen.name} ${lang}`, async ({ page, admin, learner }) =>
				shoot(page, admin, learner, MAIN[0], screen, `cyrillic-${screen.name}.${lang}.phone.png`));
		}
	});
}
