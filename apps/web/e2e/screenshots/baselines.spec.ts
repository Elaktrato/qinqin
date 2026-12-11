// Screenshot baselines per theme (#402): the core screens in qinqin Day and Night, and Home in the other bundled
// themes, at phone and desktop width, so a v0.11.0 screen PR shows exactly which screens it changes. A difference
// fails the `screenshots` project (playwright.config.ts); a PR that changes a screen on purpose updates its
// baselines with `npm run e2e:baselines` and commits the PNGs (docs/wiki/Development.md, "Screenshot baselines").
//
// Deterministic: one learner per worker with a fixed name, the theme set through the appearance row, the page's
// clock started at a fixed instant, Math.random seeded, reduced motion, no service worker, the web font awaited;
// at capture animations are stopped, the caret hidden and the CJK fallback fonts pinned (capture.css).

import type { Page } from '@playwright/test';
import { expect, seedRandom, type Learner } from '../support/fixtures';
import { MAIN, NOW, PACKS, SEED, WIDTHS, test, useTheme, type Theme, type Width } from './baseline';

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
