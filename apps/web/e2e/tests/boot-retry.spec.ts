// #352: a first import that fails at start (seen under load in the phone-width spec: a blank page, "Failed to fetch
// dynamically imported module ... entry/app.js") must not leave the page blank: app.html's boot retry reloads it.

import { expect, test } from '../support/fixtures';

test('a failed first import of the app reloads the page instead of leaving it blank', async ({ page }) => {
	let failed = 0;
	const errors: string[] = [];
	page.on('pageerror', (e) => errors.push(String(e)));
	// The first request for SvelteKit's app entry fails as a dropped connection would; the reload gets it.
	await page.route(/\/_app\/immutable\/entry\/app\.[^/]+\.js$/, (route) => {
		if (failed === 0) {
			failed++;
			return route.abort('failed');
		}
		return route.continue();
	});
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1, name: /^Good (morning|afternoon|evening)$/ })).toBeVisible({ timeout: 20_000 });
	expect(failed, 'the entry failed once').toBe(1);
	expect(errors.join('\n')).toMatch(/dynamically imported module/);
});
