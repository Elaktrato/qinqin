// #352: a first import that fails at start (seen under load in the phone-width spec: a blank page, "Failed to fetch
// dynamically imported module ... entry/app.js") must not leave the page blank: app.html's boot retry reloads it.

import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { readLanguage } from '../../scripts/catalogue.mjs';

test('a failed first import of the app reloads the page instead of leaving it blank', async ({ page }) => {
	// Every request for SvelteKit's app entry during the first document load fails as a dropped connection would;
	// the reload gets it. Failing only the first request is not enough since Chromium 159 (#428): a module whose
	// <link rel="modulepreload"> failed is fetched again by the import() (a failed fetch no longer stays in the
	// module map), so that import succeeds and nothing needs retrying.
	let loads = 0;
	page.on('request', (request) => {
		if (request.isNavigationRequest() && request.frame() === page.mainFrame()) loads++;
	});
	const failedInLoad: number[] = [];
	await page.route(/\/_app\/immutable\/entry\/app\.[^/]+\.js$/, (route) => {
		if (loads <= 1) {
			failedInLoad.push(loads);
			return route.abort('failed');
		}
		return route.continue();
	});
	await page.goto('/');
	await expect(page.getByRole('region', { name: 'Your streak' })).toBeVisible({ timeout: 20_000 });
	expect(failedInLoad.length, 'the entry failed in the first load').toBeGreaterThan(0);
	expect(new Set(failedInLoad), 'the entry failed only in the first load').toEqual(new Set([1]));
	expect(loads, 'the page loaded twice: the first load and the one reload').toBe(2);
	// The page error itself is not asserted: the handler reloads in the same tick, and the error event of the page
	// being torn down was sometimes not delivered to the test. The retry counts failed starts in a row (#444): the
	// start that worked has ended the count, so a later page of this tab has its own retries.
	const retry = await page.evaluate(() => sessionStorage.getItem('qinqin.bootRetry'));
	expect(retry, 'the start that worked ended the count of failed starts').toBeNull();
});

// #786, PR #779's emulator run: the root layout (nodes/0) failed to load at start, the boot retry reloaded the page and every
// later step passed, but the check for uncaught page errors failed on "Failed to fetch dynamically imported module:
// …/nodes/0.js". SvelteKit's start imports the root layout outside its own error handling, so the failure reaches the
// boot retry as an unhandled rejection; the retry reloads, and a rejection it answers that way is handled, not an
// uncaught error of the page.
test.describe('a failed root layout import at start', () => {
	test.use({ serviceWorkers: 'block' });

	test('reloads the page and is not reported as an uncaught page error', async ({ page }) => {
		let loads = 0;
		page.on('request', (request) => {
			if (request.isNavigationRequest() && request.frame() === page.mainFrame()) loads++;
		});
		const pageErrors: string[] = [];
		page.on('pageerror', (error) => pageErrors.push(error.message));
		// Every request for the root layout during the first document load fails as a dropped connection would (its
		// modulepreload and the import), the reload gets it.
		const failedInLoad: number[] = [];
		await page.route(/\/_app\/immutable\/nodes\/0\.[^/]+\.js$/, (route) => {
			if (loads <= 1) {
				failedInLoad.push(loads);
				return route.abort('failed');
			}
			return route.continue();
		});
		await page.goto('/');
		await expect(page.getByRole('region', { name: 'Your streak' })).toBeVisible({ timeout: 20_000 });
		expect(failedInLoad.length, 'the root layout failed in the first load').toBeGreaterThan(0);
		expect(new Set(failedInLoad), 'the root layout failed only in the first load').toEqual(new Set([1]));
		expect(loads, 'the page loaded twice: the first load and the one reload').toBe(2);
		expect(pageErrors, 'no uncaught page error for the failed start the reload answered').toEqual([]);
	});
});

// #444: in chromium-ja the phone-width spec once found `/sources` with an <h1> and <html lang="en"> for 10 s. The
// interface language is set by the root layout's load, after it imported the catalogue; a start whose catalogue import
// fails shows SvelteKit's error page (an <h1> with the status) under app.html's lang="en". Two ways it stayed there:
// the boot retry's count (at most two reloads a minute) was spent by earlier pages of the same tab that had
// recovered, and an import that fails once and works when SvelteKit tries again was caught by SvelteKit (an error
// page in the interface language, no rejection for the boot retry to see).
test.describe('a failed catalogue import at start (#444)', () => {
	test.use({ locale: 'ja-JP', serviceWorkers: 'block' });

	const ja = readLanguage('ja');
	// A message only the Japanese catalogue holds, to tell its chunk from the others by content (chunk names are hashes).
	const marker = ja['account.backup.countBooks'];

	/**
	 * Counts the page's document loads and fails the Japanese catalogue's chunk as a dropped connection would whenever
	 * `fail(load, attempt)` says so (`attempt`: the how-manyth request for it in that load, from 1).
	 */
	async function failCatalogue(page: Page, fail: (load: number, attempt: number) => boolean) {
		const state = { loads: 0, failed: [] as number[] };
		const attempts = new Map<number, number>();
		page.on('request', (request) => {
			if (request.isNavigationRequest() && request.frame() === page.mainFrame()) state.loads++;
		});
		const isCatalogue = new Map<string, boolean>();
		await page.route(/\/_app\/immutable\/chunks\/[^/]+\.js$/, async (route) => {
			const url = route.request().url();
			const response = await route.fetch();
			const body = await response.text();
			if (!isCatalogue.has(url))
				isCatalogue.set(url, body.includes('"account.backup.countBooks"') && body.includes(marker));
			if (isCatalogue.get(url)) {
				const load = state.loads;
				const attempt = (attempts.get(load) ?? 0) + 1;
				attempts.set(load, attempt);
				if (fail(load, attempt)) {
					state.failed.push(load);
					return route.abort('failed');
				}
			}
			return route.fulfill({ response, body });
		});
		return state;
	}

	/** What the phone-width spec's open() checks (a heading, then the language), and then that it is the page asked for. */
	async function expectSourcesInJapanese(page: Page) {
		await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
		await expect(page.locator('html')).toHaveAttribute('lang', 'ja');
		await expect(page.getByRole('heading', { level: 1 })).toHaveText(ja['sources.title']);
	}

	test('pages of the same tab that recovered from a failed start do not use up the retry of a later one', async ({
		page
	}) => {
		// Every request for the catalogue fails in the first load of each of three pages (both the root layout's
		// import and SvelteKit's second try with the root error page); the reload after it works.
		const state = await failCatalogue(page, (load) => load % 2 === 1);
		for (const path of ['/stats', '/practice']) {
			await page.goto(path);
			await expect(page.locator('html')).toHaveAttribute('lang', 'ja', { timeout: 20_000 });
			await expect(page.getByRole('heading', { level: 1 }).first()).not.toHaveText(/^\d{3}$/);
		}
		await page.goto('/sources');
		await expectSourcesInJapanese(page);
		expect(new Set(state.failed), 'the catalogue failed in the first load of each page').toEqual(
			new Set([1, 3, 5])
		);
		expect(state.loads, 'each page loaded twice: the failed start and the one reload').toBe(6);
	});

	test('a catalogue import that fails once at start reloads the page instead of leaving an error page', async ({
		page
	}) => {
		// Only the root layout's own import fails; SvelteKit's second try (for its error page) gets the file.
		const state = await failCatalogue(page, (load, attempt) => load === 1 && attempt === 1);
		await page.goto('/sources');
		await expectSourcesInJapanese(page);
		expect(state.failed, 'the first import of the first load failed').toEqual([1]);
		expect(state.loads, 'the failed start and the one reload').toBe(2);
	});
});
