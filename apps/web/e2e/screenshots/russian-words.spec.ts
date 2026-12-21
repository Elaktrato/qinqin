// Screenshot baselines of the Russian word page and cards (#721, Russian plan R8): a noun's page (книга: its gender
// in colour, animacy, meaning, example, and its declension opened, six case colours), a verb's page (говорить: its
// aspect and partner link, its conjugation opened with the notes on the past and the compound future), and a vocab
// card with its answer (the gender mark beside the word), in qinqin Day and Night at phone and desktop width in English,
// and each in Day at phone width with a German and a Japanese interface (the browser's language, which a fresh account
// follows). The pages are whole-page shots, so the opened tables are in them. Russian text is set in PT Sans, as on a
// real server. Compared with
// e2e/screenshots/baselines/<theme>/ru-word-<screen>[.<lang>].<width>.png, on a server that holds the packs of
// e2e/fixtures/russian-words. Deterministic as baselines.spec.ts (baseline.ts).

import { cpSync, mkdirSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { fixtureRussianWords, repoRoot, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

// The server holds the Russian packs of fixtures/russian-words and the committed PT Sans pack, which sets Russian
// study text on a real server (#713): the stress marks are shot in the face that places them.
const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-russian-words-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(join(repoRoot, 'plugins/data', 'pt-sans'), join(packs, 'pt-sans'), { recursive: true });
			for (const id of readdirSync(fixtureRussianWords))
				cpSync(join(fixtureRussianWords, id), join(packs, id), { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`russian-words-shots-w${workerInfo.workerIndex}`,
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

/** A word's page with its forms opened. */
const wordPage = (written: string) => async (page: Page, learner: Learner, text: Record<string, string>) => {
	await page.goto(`/entry/${await learner.entryId('ru', written)}`);
	await expect(page.getByTestId('word-facts')).toBeVisible();
	await page.getByRole('button', { name: text['entry.inflection.show'] }).click();
	await expect(page.getByRole('table').first()).toBeVisible();
	// The pointer leaves the button, so no hover state is in the shot.
	await page.mouse.move(0, 0);
};

const SCREENS: Screen[] = [
	{ name: 'noun', fullPage: true, open: wordPage('книга') },
	{
		name: 'verb',
		fullPage: true,
		open: async (page, learner, text) => {
			await wordPage('говорить')(page, learner, text);
			// The partner's link has found its entry.
			await expect(page.getByTestId('word-facts').getByRole('link').first()).toHaveAttribute(
				'href',
				/^\/entry\/\d+$/
			);
		}
	},
	{
		name: 'card',
		fullPage: false,
		open: async (page, learner, text, lang) => {
			await addCards(learner, 'ru', [{ kind: 'vocab', written: 'книга' }]);
			await page.goto('/study');
			const modal = page.getByRole('dialog', { name: text['study.start.title'] });
			await expect(modal).toBeVisible();
			await modal.locator('[data-start]').click();
			await expect(page.getByTestId('card-grammar')).toBeVisible();
			const show = page.getByRole('button', { name: text['flashcards.card.showAnswer'] });
			await show.click();
			await expect(show).toBeHidden();
			await expect(page.getByText(lang === 'de' ? 'Buch' : 'book', { exact: true })).toBeVisible();
		}
	}
];

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, lang: Lang, file: string): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ru);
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
				test(`${t.id} Russian ${screen.name}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', `ru-word-${screen.name}.${width}.png`));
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
			test(`qinqin-day Russian ${screen.name} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, lang, `ru-word-${screen.name}.${lang}.phone.png`));
		}
	});
}
