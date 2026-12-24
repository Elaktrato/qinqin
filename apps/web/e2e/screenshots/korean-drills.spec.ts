// Screenshot baselines of the Korean grammar drills (#209, Korean plan K19/K20): a question of each drill after a right
// answer (Particles: a short frame with the noun and its particle filled in; Polite forms: a verb and its polite form
// among the choices; Korean numbers: a number with its counter and its reading), in qinqin Day and Night at phone and
// desktop width in English, and each in Day at phone width with a German and a Japanese interface (the browser's
// language, which a fresh account follows). The drills ask from their own data (grammarData/ko.json), not the
// learner's cards, so the server holds only a small Korean dictionary (e2e/fixtures/korean-course) for the learner's
// Korean workspace. Compared with e2e/screenshots/baselines/<theme>/ko-drill-<screen>[.<lang>].<width>.png.
// Deterministic as baselines.spec.ts (baseline.ts), with one learner per test instead of per worker: a drill's
// answers are its schedule, so a learner shared by the tests would see a drill start at another item each run.

import { randomBytes } from 'node:crypto';
import { cpSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { Api, login, sessionState } from '../support/api';
import { fixtureKoreanCourse, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

// The server holds the small Korean dictionary of fixtures/korean-course: the learner's Korean workspace.
const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-korean-drills-'), 'packs');
			mkdirSync(packs, { recursive: true });
			cpSync(fixtureKoreanCourse, packs, { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`korean-drills-shots-w${workerInfo.workerIndex}`,
				{ seed: packs }
			);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	],
	// A learner of its own per test, whose avatar looks like baseline.ts's mei's: an M in mei's tint.
	learner: async ({ server, admin }, use) => {
		let username: string;
		do username = `mei-${randomBytes(4).toString('hex')}`;
		while (tint(username) !== tint('mei'));
		const password = 'baseline-Passw0rd!';
		await admin.post('/api/auth/register', { username, password });
		const api = new Api(server.url, await login(server.url, username, password));
		const list = await api.get<{ id: number; language: string }[]>('/api/workspaces');
		const workspaces = Object.fromEntries(list.map((w) => [w.language, w.id]));
		const entryId = async (language: string, written: string) => {
			const hits = await api.get<{ id: number; written: string }[]>(
				`/api/search?q=${encodeURIComponent(written)}&lang=${language}`
			);
			const hit = hits.find((h) => h.written === written);
			if (!hit) throw new Error(`no ${language} entry ${written} in the fixture packs`);
			return hit.id;
		};
		const browserState = await sessionState(server.url, username, password);
		await use({ username, password, api, workspaces, entryId, browserState });
	}
});

/** The avatar's tint of a name, as src/lib/ui/faceTint.ts. */
function tint(name: string): number {
	let h = 0;
	for (const ch of name.trim().toLocaleLowerCase()) h = (h * 31 + (ch.codePointAt(0) ?? 0)) >>> 0;
	return h % 4;
}

type Lang = 'en' | 'de' | 'ja';

interface Screen {
	name: string;
	drill: string;
	/** Answers the question right; the screen is shot after it. */
	answer: (page: Page, text: Record<string, string>) => Promise<void>;
}

/**
 * Answers the question on screen right: a fresh learner and the seed give each drill the same first item every run
 * (`shown` in `prompt`), answered by `right`; `done` is visible once the answer is shown.
 */
function answerWith(list: string, prompt: string, shown: string, right: string, done: string) {
	return async (page: Page, text: Record<string, string>) => {
		await expect(page.locator(prompt)).toContainText(shown);
		await page.getByRole('list', { name: text[list] }).getByRole('button', { name: right, exact: true }).click();
		await expect(page.locator(done)).toBeVisible();
	};
}

const FRAME = '[data-testid="particle-frame"]';
const ANSWERED = '.choice-grid button.right:disabled';

const SCREENS: Screen[] = [
	{
		// 누가 왔어요? — 친구가 왔어요.: the subject particle after a vowel.
		name: 'particle',
		drill: 'particles',
		answer: answerWith('practice.particles.choicesLabel', FRAME, '친구', '친구가', `${FRAME} strong`)
	},
	{
		// 먹다 in the polite present: 먹어요.
		name: 'polite',
		drill: 'polite-forms',
		answer: answerWith('practice.politeForms.choicesLabel', '.question .prompt', '먹다', '먹어요', ANSWERED)
	},
	{
		// 사과 1개: a native Korean number before the counter 개, 한 개.
		name: 'number',
		drill: 'number-readings',
		answer: answerWith(
			'practice.numberReadings.choicesLabel',
			'[data-testid="number-shown"]',
			'사과 1개',
			'한 개',
			ANSWERED
		)
	}
];

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, lang: Lang, file: string): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ko);
	await page.goto(`/practice/${screen.drill}`);
	await screen.answer(page, text);
	// The pointer leaves the button, so no hover state is in the shot.
	await page.mouse.move(0, 0);
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, file]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} Korean drill ${screen.name}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', `ko-drill-${screen.name}.${width}.png`));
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
			test(`qinqin-day Korean drill ${screen.name} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, lang, `ko-drill-${screen.name}.${lang}.phone.png`));
		}
	});
}
