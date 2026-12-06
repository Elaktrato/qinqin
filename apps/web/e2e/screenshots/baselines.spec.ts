// Screenshot baselines per theme (#402): the core screens in qinqin Day and Night, and Home in the other bundled
// themes, at phone and desktop width, so a v0.11.0 screen PR shows exactly which screens it changes. A difference
// fails the `screenshots` project (playwright.config.ts); a PR that changes a screen on purpose updates its
// baselines with `npm run e2e:baselines` and commits the PNGs (docs/wiki/Development.md, "Screenshot baselines").
//
// Deterministic: one learner per worker with a fixed name, the theme set through the appearance row, the page's
// clock started at a fixed instant, Math.random seeded, reduced motion, no service worker, the web font awaited;
// at capture animations are stopped, the caret hidden and the CJK fallback fonts pinned (capture.css).

import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { Api, login, sessionState } from '../support/api';
import { repoRoot } from '../support/build';
import { test as base, expect, seedRandom, type Learner } from '../support/fixtures';
import { PHONE } from '../support/layout';

/** The instant every page's clock starts at (a Tuesday morning in UTC, the suite's time zone). */
const NOW = new Date('2026-12-01T09:30:00Z');
const SEED = 402;

/** The widths: the phone the suite guards (360 px) and a desktop. */
const WIDTHS = {
	phone: { viewport: PHONE, isMobile: true, hasTouch: true },
	desktop: { viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false }
} as const;
type Width = keyof typeof WIDTHS;

interface Theme {
	id: string;
	scheme: 'light' | 'dark';
}

/** The bundled themes (server/internal/themes/builtin/<pack>/themes.json), pack by pack in name order. */
function bundledPacks(): { pack: string; themes: Theme[] }[] {
	const dir = join(repoRoot, 'server', 'internal', 'themes', 'builtin');
	return readdirSync(dir, { withFileTypes: true })
		.filter((d) => d.isDirectory())
		.map((d) => d.name)
		.sort()
		.map((pack) => ({ pack, themes: JSON.parse(readFileSync(join(dir, pack, 'themes.json'), 'utf8')) as Theme[] }));
}

const packs = bundledPacks();
const all = packs.flatMap((p) => p.themes);
const theme = (id: string): Theme => {
	const t = all.find((x) => x.id === id);
	if (!t) throw new Error(`no bundled theme ${id}`);
	return t;
};
/** qinqin Day and Night: every core screen. */
const MAIN = [theme('qinqin-day'), theme('qinqin-night')];
/** Home only: the qinqin pack's other themes, and the first theme of every other bundled pack. */
const PACKS = packs.flatMap((p) => (p.pack === 'qinqin' ? p.themes.filter((t) => !MAIN.includes(t)) : p.themes.slice(0, 1)));

interface Screen {
	name: string;
	path: (learner: Learner) => Promise<string>;
}

/** The core screens: the main routes of the five places and Settings. */
const SCREENS: Screen[] = [
	{ name: 'home', path: async () => '/' },
	{ name: 'study', path: async () => '/study' },
	{ name: 'cards', path: async () => '/flashcards' },
	{ name: 'read', path: async () => '/reader' },
	{ name: 'search', path: async () => `/search?q=${encodeURIComponent('学校')}` },
	{ name: 'entry', path: async (l) => `/entry/${await l.entryId('ja', '学校')}` },
	{ name: 'journal', path: async () => '/journal' },
	{ name: 'progress', path: async () => '/stats' },
	{ name: 'community', path: async () => '/community' },
	{ name: 'progress-characters', path: async () => '/stats/characters' },
	{ name: 'progress-forecast', path: async () => '/stats/forecast' },
	{ name: 'progress-goals', path: async () => '/stats/goals' },
	{ name: 'settings', path: async () => '/settings?tab=appearance' }
];

/** One learner per worker, always called `mei`: a name on screen is the same in every run. */
const test = base.extend<{}, { baselineLearner: Learner }>({
	baselineLearner: [
		async ({ server, admin }, use) => {
			const username = 'mei';
			const password = 'baseline-Passw0rd!';
			await admin.post('/api/auth/register', { username, password });
			const api = new Api(server.url, await login(server.url, username, password));
			const list = await api.get<{ id: number; language: string }[]>('/api/workspaces');
			const workspaces = Object.fromEntries(list.map((w) => [w.language, w.id]));
			const entryId = async (language: string, written: string) => {
				const hits = await api.get<{ id: number; written: string }[]>(`/api/search?q=${encodeURIComponent(written)}&lang=${language}`);
				const hit = hits.find((h) => h.written === written);
				if (!hit) throw new Error(`no ${language} entry ${written} in the fixture packs`);
				return hit.id;
			};
			const browserState = await sessionState(server.url, username, password);
			await use({ username, password, api, workspaces, entryId, browserState });
		},
		{ scope: 'worker' }
	],
	learner: async ({ baselineLearner }, use) => {
		await use(baselineLearner);
	}
});

/** Paints `t` through the person's appearance row: its scheme's slot holds it and the mode follows the scheme. */
async function useTheme(learner: Learner, t: Theme): Promise<void> {
	await learner.api.call('PUT', '/api/rows/appearance', { version: 1, mode: t.scheme, [t.scheme]: { theme: t.id, accent: null } });
}

async function shoot(page: Page, learner: Learner, t: Theme, screen: Screen, width: Width): Promise<void> {
	await useTheme(learner, t);
	await page.clock.setSystemTime(NOW);
	await seedRandom(page, SEED);
	await page.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), learner.workspaces.ja);
	await page.goto(await screen.path(learner));
	await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	await expect(page).toHaveScreenshot([t.id, `${screen.name}.${width}.png`]);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			for (const screen of SCREENS) {
				test(`${t.id} ${screen.name}`, async ({ page, learner }) => shoot(page, learner, t, screen, width));
			}
		}
		for (const t of PACKS) {
			test(`${t.id} home`, async ({ page, learner }) => shoot(page, learner, t, SCREENS[0], width));
		}
	});
}
