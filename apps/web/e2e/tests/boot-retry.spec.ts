// #352: a first import that fails at start (seen under load in the phone-width spec: a blank page, "Failed to fetch
// dynamically imported module ... entry/app.js") must not leave the page blank: app.html's boot retry reloads it.

import { expect, test } from '../support/fixtures';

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
	// The retry handler (static/boot/retry.js) counts its reload in sessionStorage only after it matched the import
	// failure. The page error itself is not asserted: the handler reloads in the same tick, and the error event of
	// the page being torn down was sometimes not delivered to the test.
	const retry = await page.evaluate(() => JSON.parse(sessionStorage.getItem('qinqin.bootRetry') ?? 'null'));
	expect(retry?.n, 'the boot retry reloaded once').toBe(1);
});
