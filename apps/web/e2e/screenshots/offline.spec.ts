// Screenshot baselines of the offline dictionary screens (#402, #455): with a dictionary kept on the device and the
// network off, the search page ("Offline results"), the entry page ("Offline copy") and the Reader's lookup ("Offline
// match"), and Settings → App's "Offline dictionaries" with the kept dictionary, in qinqin Day and Night at phone and
// desktop width. Compared with e2e/screenshots/baselines/<theme>/offline-<screen>.<width>.png like baselines.spec.ts.
//
// Deterministic the same way (baseline.ts: learner `mei`, the clock, the seed, the theme row), on a server that also
// holds the sample dictionaries (support/offline.ts) and one Chinese book per worker. Unlike baselines.spec.ts the
// service worker runs: an offline page load is served by it. Settings is shot as the "Offline dictionaries" region
// only, so the browser's storage estimate and the build details stay out of the picture.
//
// One offline state: the browser is offline before every offline shot, and the frame's note must say "You’re offline"
// (the note never shows the worker's saved-at time then, which the page clock does not reach). The Reader is shot as
// the viewport with the lookup open, once nothing in it is animating: a full-page capture reaches past the
// viewport-sized backdrop and the sheet anchored to it.

import type { Locator, Page } from '@playwright/test';
import { expect, seedRandom } from '../support/fixtures';
import {
	keepDictionary,
	offlineCatalogueReady,
	prepareOffline,
	startOfflineDictionaryServer,
	useWorkspace
} from '../support/offline';
import { pointAt, tapAt } from '../support/pointer';
import type { RunningServer } from '../support/server';
import { addBook } from '../support/study';
import { MAIN, NOW, SEED, WIDTHS, test as base, useTheme, type Theme, type Width } from './baseline';

const DICTIONARY = 'Mandarin mini dictionary (sample)';
const TEXT = '谢谢你。我去银行。';

const test = base.extend<object, { server: RunningServer; offlineBook: number }>({
	server: [
		async ({}, use, workerInfo) => {
			const server = await startOfflineDictionaryServer(workerInfo, `offline-shots-w${workerInfo.workerIndex}`);
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	],
	/** The worker's one Chinese book (a chapter of one paragraph), not kept offline. */
	offlineBook: [
		async ({ baselineLearner }, use) => {
			await use(await addBook(baselineLearner, 'zh', '银行的书', [TEXT]));
		},
		{ scope: 'worker' }
	]
});

// Offline page loads come from the service worker, which the rest of the project blocks.
test.use({ serviceWorkers: 'allow' });

/** What a shot takes: the whole page, the viewport, or one element. */
type Shot = 'page' | 'viewport' | Locator;

/** Waits for the theme, the network and the web font, then compares the shot with <theme>/<name>.<width>.png. */
async function capture(page: Page, t: Theme, name: string, width: Width, shot: Shot): Promise<void> {
	await expect(page.locator('html')).toHaveAttribute('data-scheme', t.scheme);
	await page.waitForLoadState('networkidle');
	await page.evaluate(() => document.fonts.ready.then(() => undefined));
	const file = [t.id, `${name}.${width}.png`];
	if (shot === 'page') await expect(page).toHaveScreenshot(file, { fullPage: true });
	else if (shot === 'viewport') await expect(page).toHaveScreenshot(file);
	else await expect(shot).toHaveScreenshot(file);
}

/** The frame's note says the one offline state: the browser is offline (not "Can’t reach the server"). */
async function expectOffline(page: Page): Promise<void> {
	await expect(page.locator('[data-offline-note]')).toContainText('You’re offline');
}

/** Nothing in the lookup animates any more (the sheet's slide-in, the popup's own transitions). */
async function settled(lookup: Locator): Promise<void> {
	await expect
		.poll(() =>
			lookup.evaluate((el) => el.getAnimations({ subtree: true }).filter((a) => a.playState === 'running').length)
		)
		.toBe(0);
}

for (const width of Object.keys(WIDTHS) as Width[]) {
	test.describe(width, () => {
		test.use(WIDTHS[width]);
		for (const t of MAIN) {
			test.describe(t.id, () => {
				test.beforeEach(async ({ page, context, learner }) => {
					await useTheme(learner, t);
					await page.clock.setSystemTime(NOW);
					await seedRandom(page, SEED);
					await useWorkspace(context, learner, 'zh');
					await offlineCatalogueReady(learner);
					await prepareOffline(page);
					await keepDictionary(page, DICTIONARY);
				});

				test(`${t.id} offline search`, async ({ page, context }) => {
					await context.setOffline(true);
					await page.goto(`/search?q=${encodeURIComponent('银行')}`);
					await expect(page.getByText('Offline results')).toBeVisible();
					await expectOffline(page);
					await capture(page, t, 'offline-search', width, 'page');
				});

				test(`${t.id} offline entry`, async ({ page, context, learner }) => {
					const id = await learner.entryId('zh', '银行');
					await context.setOffline(true);
					await page.goto(`/entry/${id}`);
					await expect(page.getByText('Offline copy')).toBeVisible();
					await expectOffline(page);
					await capture(page, t, 'offline-entry', width, 'page');
				});

				test(`${t.id} offline reader`, async ({ page, context, offlineBook }) => {
					await page.goto(`/reader/book/${offlineBook}/0`);
					const paragraph = page.getByText(TEXT);
					await expect(paragraph).toBeVisible();
					await context.setOffline(true);
					// The offline note pushes the page down when it appears; wait for it before aiming at 银.
					await expectOffline(page);
					if (width === 'phone') await tapAt(paragraph, '银');
					else await pointAt(page, paragraph, '银');
					const popup = page.getByRole('dialog', { name: /银行/ });
					await expect(popup).toBeVisible();
					await expect(popup).toContainText('Offline match');
					await expect(popup).toContainText('bank');
					await expectOffline(page);
					await settled(popup);
					await capture(page, t, 'offline-reader', width, 'viewport');
				});

				test(`${t.id} offline settings`, async ({ page }) => {
					await page.goto('/settings?tab=about');
					const region = page.getByRole('region', { name: 'Offline dictionaries', exact: true });
					await expect(region).toContainText(/Kept · /);
					await capture(page, t, 'offline-settings', width, region);
				});
			});
		}
	});
}
