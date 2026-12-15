// The README gallery (owner decision 2026-12-07): the 13 screens of README.md's "## Screenshots" in the house theme,
// qinqin Night with its default accent (cyan), written as PNGs to an output folder with page.screenshot. Nothing is
// compared: the images are the product. The Playwright project `readme` (playwright.config.ts) exists only with
// QINQIN_E2E_README=1, so `npm run e2e` and CI's e2e job never run it; the render-screenshots workflow does
// (docs/wiki/Development.md, "Rendering screenshots in CI").
//
// Stable the way the screenshot baselines are (e2e/screenshots/baselines.spec.ts): one learner per worker with a
// fixed name, the theme set through the appearance row, the page clock pinned and every seeded date counted back
// from it (demo.ts), Math.random seeded, reduced motion, no service worker, the web font awaited; at capture
// animations are stopped, the caret hidden and the CJK fallback fonts pinned (screenshots/capture.css).
//
// Demo data only (demo.ts): the bundled Chinese packs, the opening of Lu Xun's 故乡 (public domain) and a made-up
// learner with ten weeks of history.

import { mkdirSync, readFileSync, rmSync } from 'node:fs';
import { join } from 'node:path';
import type { Page } from '@playwright/test';
import { sessionState } from '../support/api';
import { scratchDir, webRoot } from '../support/build';
import { test as base, expect, seedRandom, type Learner } from '../support/fixtures';
import { centreOf, pointAt } from '../support/pointer';
import { startServer, type RunningServer } from '../support/server';
import { HOMETOWN, NOW, readmeTemplate, seedDemo } from './demo';

const SEED = 402;
const THEME = { id: 'qinqin-night', scheme: 'dark' } as const;

/** Where the PNGs go: QINQIN_README_OUT, or e2e/readme-output (git-ignored). */
const OUT = process.env.QINQIN_README_OUT || join(webRoot, 'e2e', 'readme-output');
const CAPTURE_CSS = readFileSync(join(webRoot, 'e2e', 'screenshots', 'capture.css'), 'utf8');

/** The sizes of today's gallery: desktop 1440 and 1024, the 360 px phone. */
const desktop = (width: number, height: number) => ({ viewport: { width, height }, isMobile: false, hasTouch: false });
const phone = (height: number) => ({ viewport: { width: 360, height }, isMobile: true, hasTouch: true });

interface Demo extends Learner {
	bookId: number;
	journalId: string;
}

/**
 * The page's clock, random numbers and workspace (Chinese), before the first navigation. Home's level-check note
 * is answered "Not now" through the old device key, which the app turns into the synced 30-day snooze of the
 * language (lib/placement/levelCheckOffer.ts, lib/home/homePrompts.ts).
 */
async function pin(page: Page, learner: Learner): Promise<void> {
	await page.clock.setSystemTime(new Date(NOW));
	await seedRandom(page, SEED);
	await page.addInitScript((id) => {
		localStorage.setItem('qinqin.workspace', String(id));
		localStorage.setItem(`qinqin.levelcheck.dismissed.${id}`, '1');
	}, learner.workspaces.zh);
}

/**
 * One learner per worker, always called `mei`, with the demo history, on a server that holds the bundled Chinese
 * packs and nothing of the suite's fixtures. The milestones the history reached are dismissed once, as a learner
 * would, so the card is not in the shots.
 */
const test = base.extend<Record<never, never>, { server: RunningServer; demo: Demo }>({
	server: [
		async ({}, use, workerInfo) => {
			const work = scratchDir('qinqin-readme-');
			try {
				const template = readmeTemplate(process.env.QINQIN_E2E_BIN!, work);
				const server = await startServer(workerInfo.project.outputDir, `readme-w${workerInfo.workerIndex}`, {
					template
				});
				await use(server);
				await server.stop();
			} finally {
				rmSync(work, { recursive: true, force: true });
			}
		},
		{ scope: 'worker', timeout: 240_000 }
	],
	demo: [
		async ({ server, admin, browser }, use) => {
			const username = 'mei';
			const password = 'readme-Passw0rd!';
			await admin.post('/api/auth/register', { username, password });
			const data = await seedDemo(server.url, username, password, THEME);
			const browserState = await sessionState(server.url, username, password);
			const demo: Demo = { username, password, browserState, ...data };

			const context = await browser.newContext({
				baseURL: server.url,
				storageState: browserState,
				colorScheme: THEME.scheme,
				timezoneId: 'UTC',
				locale: 'en-US',
				serviceWorkers: 'block'
			});
			try {
				const page = await context.newPage();
				await pin(page, demo);
				await page.goto('/');
				const dismiss = page.getByRole('button', { name: 'Dismiss' });
				await dismiss.click();
				await expect(dismiss).toHaveCount(0);
				await page.waitForLoadState('networkidle');
				await page.reload();
				await expect(page.getByRole('heading', { level: 1 }).first()).toBeAttached();
				await page.waitForLoadState('networkidle');
				await expect(page.getByRole('button', { name: 'Dismiss' })).toHaveCount(0);
			} finally {
				await context.close();
			}
			await use(demo);
		},
		{ scope: 'worker', timeout: 180_000 }
	],
	learner: async ({ demo }, use) => {
		await use(demo);
	}
});

// The dark scheme also for the signed-out sign-in page, which follows the device until someone signs in.
test.use({ colorScheme: THEME.scheme, reducedMotion: 'reduce' });

/** The phone's navigation for this shot: the bottom bar (the default), or the side menu for the drawer. */
async function usePhoneNavigation(learner: Learner, mode: 'bar' | 'drawer'): Promise<void> {
	await learner.api.call('PUT', '/api/rows/nav-layout', {
		version: 1,
		phone: mode,
		bar: ['study', 'reader', 'search', 'stats', 'community']
	});
}

/** The navigation row, the page's clock, random numbers and workspace (Chinese), before the first navigation. */
async function prepare(page: Page, learner: Learner, mode: 'bar' | 'drawer' = 'bar'): Promise<void> {
	await usePhoneNavigation(learner, mode);
	await pin(page, learner);
}

/** Waits for the theme, the network and the fonts, then writes `<name>-qinqin-night.png`. */
async function capture(page: Page, name: string): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', THEME.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	mkdirSync(OUT, { recursive: true });
	await page.screenshot({
		path: join(OUT, `${name}-${THEME.id}.png`),
		animations: 'disabled',
		caret: 'hide',
		scale: 'css',
		style: CAPTURE_CSS
	});
}

const heading = (page: Page) => page.getByRole('heading', { level: 1 }).first();

test.describe('1440', () => {
	test.use(desktop(1440, 1000));

	test('home: the garden heatmap, activity by type, the daily goal and the week', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'home-1440');
	});

	test('session: a flashcard after the answer, with the four grades and their intervals', async ({
		page,
		learner
	}) => {
		await prepare(page, learner);
		await page.goto('/study');
		await page
			.getByRole('dialog', { name: 'Study' })
			.getByRole('button', { name: /^Start · / })
			.click();
		await expect(page).toHaveURL(/\/study\/session$/);
		await expect(page.getByRole('article', { name: /^Recognise card$/ })).toBeVisible();
		await page.getByRole('button', { name: 'Show answer' }).click();
		await expect(page.getByRole('button', { name: /^Good\b/ })).toBeVisible();
		await capture(page, 'session-1440');
	});

	// 寒 (in 严寒，) is looked up on its own, since 寒， is no word: one character entry with three short glosses, no
	// traditional form and no card, so its popup fits under the 26rem cap without scrolling and the shot shows all of
	// it. 响 has a traditional form and eight glosses and scrolls inside; a two-character word (严寒) adds its first
	// character's entry below. A still picture shows either as an entry cut at the bottom edge.
	test('reader: a word of 故乡 with its lookup popup', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/reader/book/${(learner as Demo).bookId}/0`);
		const paragraph = page.getByText(HOMETOWN[0]);
		await expect(paragraph).toBeVisible();
		await pointAt(page, paragraph, '寒');
		const popup = page.getByRole('dialog', { name: /寒/ });
		await expect(popup).toContainText('to tremble');
		await page.waitForLoadState('networkidle');
		const fit = await popup.evaluate((el) => ({
			scroll: el.scrollHeight,
			client: el.clientHeight,
			bottom: el.getBoundingClientRect().bottom,
			viewport: innerHeight
		}));
		expect(fit.scroll, `the popup scrolls inside (${JSON.stringify(fit)})`).toBeLessThanOrEqual(fit.client + 1);
		expect(fit.bottom, `the popup leaves the viewport (${JSON.stringify(fit)})`).toBeLessThanOrEqual(fit.viewport);
		await capture(page, 'reader-1440');
	});

	test('journal: an entry reviewed, the corrections in the right margin', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/journal/e/${(learner as Demo).journalId}`);
		await expect(page.getByRole('complementary')).toContainText(/3 mistakes/);
		await capture(page, 'journal-1440');
	});

	// 故乡 holds the three sentences the learner saved from the book (demo.ts), so the entry shows them.
	test('search: the results with the selected entry beside them', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/search?q=${encodeURIComponent('故乡')}`);
		await expect(page.getByRole('list', { name: 'Words' }).getByRole('link', { name: /故乡/ })).toBeVisible();
		await expect(page.getByRole('heading', { level: 2, name: '故乡' })).toBeVisible();
		await expect(page.getByText('阿！这不是我二十年来时时记得的故乡？')).toBeVisible();
		await capture(page, 'search-entry-1440');
	});

	test('stats overview: the numbers and the activity widgets', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/stats');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'stats-overview-1440');
	});
});

test.describe('1024 × 1000', () => {
	test.use(desktop(1024, 1000));

	test('stats characters: the mastery map with the level filter', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/stats/characters');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'stats-characters-1024');
	});
});

test.describe('1024 × 900', () => {
	test.use(desktop(1024, 900));

	test('decks: the overall numbers and the deck list', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/flashcards');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'decks-1024');
	});
});

test.describe('360 × 900', () => {
	test.use(phone(900));

	test('reader sheet: the lookup as a phone bottom sheet', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto(`/reader/book/${(learner as Demo).bookId}/0`);
		const paragraph = page.getByText(HOMETOWN[0]);
		await expect(paragraph).toBeVisible();
		const word = await centreOf(paragraph, '严');
		const box = await paragraph.boundingBox();
		expect(box, 'the paragraph is rendered').not.toBeNull();
		await paragraph.tap({ position: { x: word.x - box!.x, y: word.y - box!.y } });
		await expect(page.getByRole('dialog', { name: /严寒/ })).toContainText('bitter cold');
		await capture(page, 'reader-sheet-360');
	});

	test('drawer: the side menu open', async ({ page, learner }) => {
		await prepare(page, learner, 'drawer');
		await page.goto('/');
		await expect(heading(page)).toBeAttached();
		await page.getByRole('button', { name: 'Open menu' }).click();
		await expect(page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Home' })).toBeVisible();
		// The drawer focuses its first control, the current workspace's flag, which also lies under the pointer that
		// opened it; either would show the flag's tooltip over the menu. The shot is of the menu at rest: once the
		// flag has focus, the pointer moves to the empty part of the drawer and the flag lets go of focus. Tips are
		// always in the page (aria-hidden), so the check is on the open one.
		const flag = page
			.getByRole('group', { name: 'Workspaces' })
			.getByRole('button', { name: 'Workspace: Chinese' });
		await expect(flag).toBeFocused();
		await page.mouse.move(150, 650);
		await flag.blur();
		await expect(flag).not.toBeFocused();
		await expect(page.locator('[role="tooltip"][data-open="true"]')).toHaveCount(0);
		await capture(page, 'drawer-360');
	});

	test('settings: Appearance on a phone, the qinqin themes first', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/settings?tab=appearance');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'settings-appearance-360');
	});

	test.describe('signed out', () => {
		test.use({ signedIn: false });

		test('sign in: the sign-in page', async ({ page, learner }) => {
			await prepare(page, learner);
			await page.goto('/login');
			await expect(page.getByRole('button', { name: 'Sign in' })).toBeVisible();
			await capture(page, 'sign-in-360');
		});
	});
});

test.describe('360 × 1200', () => {
	test.use(phone(1200));

	test('stats week: four numbers and the paired daily bars', async ({ page, learner }) => {
		await prepare(page, learner);
		await page.goto('/stats/week');
		await expect(heading(page)).toBeVisible();
		await capture(page, 'stats-week-360');
	});
});
