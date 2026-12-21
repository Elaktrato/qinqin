// Screenshot baselines of the IPA face (#739): the IPA reading of a European Portuguese and a German word in the entry
// page's header and on the back of a study card, in qinqin Day and Night at phone and desktop width. Compared with
// e2e/screenshots/baselines/<theme>/ipa-<screen>.<width>.png like baselines.spec.ts.
//
// The server holds the committed IPA font pack (plugins/data/noto-sans-ipa; a fresh server seeds it as a real one does)
// and two small dictionaries whose words carry IPA as Wiktionary writes it (fixtures/ipa; no other spec sees them):
// ɐ̃ w̃ ɾ in coração, ˌ ɨ ɫ in telemóvel, ɪ̯ ɐ in Feuer, ː ç ə in Mädchen. Deterministic the same way as baseline.ts.

import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Locator, Page } from '@playwright/test';
import { repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-ipa-font-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data/noto-sans-ipa'), join(packs, 'noto-sans-ipa'), { recursive: true });
			cpSync(join(repoRoot, 'apps/web/e2e/fixtures/ipa'), packs, { recursive: true });
			const server = await startServer(workerInfo.project.outputDir, `ipa-font-w${workerInfo.workerIndex}`, {
				seed: packs
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

/** The word of each language on the entry page, and the one on a card. */
const WORDS = {
	pt: { entry: 'coração', card: 'telemóvel', name: 'Português' },
	de: { entry: 'Feuer', card: 'Mädchen', name: 'Deutsch' }
} as const;
type Language = keyof typeof WORDS;

async function workspace(learner: Learner, language: Language): Promise<number> {
	if (learner.workspaces[language] === undefined) {
		const ws = await learner.api.post<{ id: number }>('/api/workspaces', { language, name: WORDS[language].name });
		learner.workspaces[language] = ws.id;
	}
	return learner.workspaces[language];
}

async function prepare(page: Page, learner: Learner, t: Theme, language: Language): Promise<void> {
	const ws = await workspace(learner, language);
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
}

/** Waits until `reading` is drawn in the IPA face, then compares `region` with <theme>/ipa-<name>.<width>.png. */
async function capture(
	page: Page,
	t: Theme,
	name: string,
	width: Width,
	region: Locator,
	reading: Locator
): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await expect(reading).toHaveAttribute('lang', /-fonipa$/);
	await expect.poll(() => reading.evaluate((el) => getComputedStyle(el).fontFamily)).toMatch(/^"?qq-ipa-Latn"?,/);
	await page.waitForLoadState('networkidle');
	await expect.poll(() => page.evaluate(() => document.fonts.check('20px "qq-ipa-Latn"', 'ɐ̃ɨʎʁˈˌ'))).toBe(true);
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(region).toHaveScreenshot([t.id, `ipa-${name}.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const language of Object.keys(WORDS) as Language[]) {
				const { entry, card } = WORDS[language];

				test(`${t.id} ${language} IPA in the entry header`, async ({ page, learner }) => {
					await prepare(page, learner, t, language);
					await page.goto(`/entry/${await learner.entryId(language, entry)}`);
					await expect(page.getByRole('heading', { level: 1, name: entry })).toBeVisible();
					const header = page.locator('header.head');
					await capture(
						page,
						t,
						`entry-${language}`,
						width,
						header,
						header.locator('.readings .reading').first()
					);
				});

				test(`${t.id} ${language} IPA on a card`, async ({ page, learner }) => {
					await prepare(page, learner, t, language);
					await addCards(learner, language, [{ kind: 'vocab', written: card }]);
					await page.goto('/study');
					await page
						.getByRole('dialog', { name: 'Study' })
						.getByRole('button', { name: /^Start · / })
						.click();
					await expect(page).toHaveURL(/\/study\/session$/);
					await page.getByRole('button', { name: 'Show answer' }).click();
					await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
					const table = page.locator('.reading-table');
					await capture(
						page,
						t,
						`card-${language}`,
						width,
						page.locator('main'),
						table.locator('.fa-reading').first()
					);
				});
			}
		}
	});
}
