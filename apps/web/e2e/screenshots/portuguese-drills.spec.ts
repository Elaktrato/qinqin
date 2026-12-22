// Screenshot baselines of the Portuguese grammar drills (#746, Portuguese plan P9): a question of each drill after a
// right answer (Noun gender: cão and o, drawn in its gender colour; Plurals: cão → cães among cões and cãos; Verb forms:
// falar's present for eu, the sentence Eu falo. filled in), in qinqin Day and Night at phone and desktop width in
// English, and each in Day at phone width with a German and a Japanese interface (the browser's language, which a
// fresh account follows). Compared with e2e/screenshots/baselines/<theme>/pt-drill-<screen>[.<lang>].<width>.png, on a
// server that holds the packs of e2e/fixtures/portuguese-words. Deterministic as baselines.spec.ts (baseline.ts), with
// one learner per test instead of per worker: a drill's answers are its schedule, so a learner shared by the tests
// would see the verb drill start at another person each run.

import { randomBytes } from 'node:crypto';
import { cpSync, mkdirSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { readLanguage } from '../../scripts/catalogue.mjs';
import { Api, login, sessionState } from '../support/api';
import { fixturePortugueseWords, scratchDir } from '../support/build';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

// The server holds the Portuguese packs of fixtures/portuguese-words.
const test = base.extend<object, { server: RunningServer }>({
	server: [
		async ({}, use, workerInfo) => {
			const packs = join(scratchDir('qinqin-e2e-portuguese-drills-'), 'packs');
			mkdirSync(packs, { recursive: true });
			for (const id of readdirSync(fixturePortugueseWords))
				cpSync(join(fixturePortugueseWords, id), join(packs, id), { recursive: true });
			const server = await startServer(
				workerInfo.project.outputDir,
				`portuguese-drills-shots-w${workerInfo.workerIndex}`,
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

const SCREENS: Screen[] = [
	{
		name: 'gender',
		drill: 'genders',
		answer: async (page, text) => {
			await page
				.getByRole('list', { name: text['practice.articles.choicesLabel'] })
				.getByRole('button', { name: 'o', exact: true })
				.click();
			await expect(page.locator('.prompt .gender.der')).toBeVisible();
		}
	},
	{
		name: 'plural',
		drill: 'plurals',
		answer: async (page, text) => {
			const list = page.getByRole('list', { name: text['practice.plurals.choicesLabel'] });
			await list.getByRole('button', { name: 'cães', exact: true }).click();
			await expect(list.getByRole('button', { disabled: true })).toHaveCount(3);
		}
	},
	{
		name: 'verb',
		drill: 'verb-forms',
		answer: async (page, text) => {
			await page
				.getByRole('list', { name: text['practice.caseEndings.choicesLabel'] })
				.getByRole('button', { name: 'falo', exact: true })
				.click();
			await expect(page.getByTestId('verb-frame').locator('strong')).toBeVisible();
		}
	}
];

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, lang: Lang, file: string): Promise<void> {
	const text = readLanguage(lang) as Record<string, string>;
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.pt);
	await addCards(learner, 'pt', [
		{ kind: 'vocab', written: 'cão', reviewedDaysAgo: 2 },
		{ kind: 'vocab', written: 'falar', reviewedDaysAgo: 2 }
	]);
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
				test(`${t.id} Portuguese drill ${screen.name}`, async ({ page, learner }) =>
					shoot(page, learner, t, screen, 'en', `pt-drill-${screen.name}.${width}.png`));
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
			test(`qinqin-day Portuguese drill ${screen.name} ${lang}`, async ({ page, learner }) =>
				shoot(page, learner, MAIN[0], screen, lang, `pt-drill-${screen.name}.${lang}.phone.png`));
		}
	});
}
