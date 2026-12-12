// A page that breaks after the app has started (#490): the app's own error page inside the frame (no status, no
// message), Reload brings the page back (no loop), and the server log has one scrubbed `client error:` line with the
// route id and the client, never the address's ids or the account. The break is a page module that fails to load
// while navigating (the service worker blocked, so the request reaches the route).

import { readFileSync } from 'node:fs';
import { expect, test } from '../support/fixtures';
import { PHONE } from '../support/layout';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true, serviceWorkers: 'block' });

test('a broken page shows the app error page, reloads on Reload and leaves one line in the server log', async ({
	page,
	server,
	learner
}) => {
	await page.goto('/');
	await expect(page.locator('html')).toHaveAttribute('data-app-started', '');
	// Every page module requested from now on fails as a dropped connection would.
	let broken = true;
	await page.route(/\/_app\/immutable\/nodes\/[^/]+\.js$/, (route) =>
		broken ? route.abort('failed') : route.continue()
	);
	await page.getByRole('navigation').getByRole('link', { name: 'Dictionary' }).first().tap();

	await expect(page.getByRole('heading', { level: 1, name: 'Something went wrong on this page' })).toBeVisible();
	await expect(page.getByRole('alert')).toContainText('Reload it to try again, or go back to Home.');
	await expect(page.getByText(/^500$|Internal Error|dynamically imported/)).toHaveCount(0);
	// The frame stays.
	await expect(page.getByRole('banner').getByRole('link', { name: 'qinqin, home' })).toBeVisible();

	await expect
		.poll(
			() =>
				readFileSync(server.logFile, 'utf8')
					.split('\n')
					.filter((l) => l.includes('client error:')),
			{ timeout: 10_000 }
		)
		.toHaveLength(1);
	const line = readFileSync(server.logFile, 'utf8')
		.split('\n')
		.find((l) => l.includes('client error:'))!;
	expect(line).toMatch(
		/client error: TypeError on \/\S* \(web [A-Za-z0-9._+-]+\): "Failed to fetch dynamically imported module: <url>"$/
	);
	expect(line).not.toContain(learner.username);
	expect(line).not.toContain('127.0.0.1');

	// Reload, once the modules load again: the page, no loop.
	broken = false;
	await page.getByRole('button', { name: 'Reload' }).tap();
	await expect(page.getByRole('heading', { level: 1, name: 'Something went wrong on this page' })).toHaveCount(0);
	await expect(page.getByRole('searchbox').first()).toBeVisible();
});
