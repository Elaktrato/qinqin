// The web app bundled in the Android app (#456, docs/contracts/app-origin/): on a plain-http server the app runs the
// web app from the APK at its own origin and reaches the server cross-origin with a bearer session. Here the build is
// served at http://localhost:<port> and the server at http://127.0.0.1:<port>, which allows that origin; a fake shell
// names the server. The learner signs in on the bundled page, the service worker of the bundled origin keeps the app
// and today's cards, the learner studies offline, and back online each review reaches the server once.

import { expect, test as base } from '../support/fixtures';
import { fakeShell, serveBundle, type BundledApp } from '../support/bundled';
import { startServer, type RunningServer } from '../support/server';
import { addCards } from '../support/study';

const test = base.extend<object, { bundle: BundledApp; server: RunningServer }>({
	bundle: [
		async ({}, use) => {
			const bundle = await serveBundle();
			await use(bundle);
			await bundle.stop();
		},
		{ scope: 'worker' }
	],
	server: [
		async ({ bundle }, use, workerInfo) => {
			const server = await startServer(workerInfo.project.outputDir, `bundled-w${workerInfo.workerIndex}`, {
				env: { QINQIN_APP_ORIGINS: bundle.origin }
			});
			await use(server);
			await server.stop();
		},
		{ scope: 'worker', timeout: 60_000 }
	]
});

test.use({ signedIn: false });

const WORDS = ['私', '学校'];

test('the bundled web app signs in cross-origin, studies offline and sends each review once', async ({
	page,
	context,
	learner,
	bundle,
	server
}) => {
	await addCards(
		learner,
		'ja',
		WORDS.map((written) => ({ kind: 'vocab' as const, written }))
	);
	const ws = learner.workspaces.ja;
	await context.addInitScript((id) => localStorage.setItem('qinqin.workspace', String(id)), ws);
	await fakeShell(context, server.url);

	// Every request of the page goes to the bundle or to the server, never elsewhere; nothing carries a cookie.
	const cookies: string[] = [];
	page.on('request', (r) => {
		const cookie = r.headers()['cookie'];
		if (cookie) cookies.push(`${r.method()} ${r.url()}`);
	});
	// The page runs under the bundled index.html's meta CSP: nothing it does may be refused by it.
	const refused: string[] = [];
	page.on('console', (m) => {
		if (/Content Security Policy/i.test(m.text())) refused.push(m.text());
	});

	await page.goto(`${bundle.origin}/login`);
	await page.getByLabel('Username').fill(learner.username);
	await page.getByLabel('Password', { exact: true }).fill(learner.password);
	await page.getByRole('button', { name: 'Sign in' }).click();
	await expect(page).not.toHaveURL(/\/login/);
	// The session is a bearer token in the bundled page's storage, never the cookie's session key.
	expect(await page.evaluate(() => localStorage.getItem('qinqin.token'))).toMatch(/.{20,}/);
	expect(await page.evaluate(() => localStorage.getItem('qinqin.sessionKey'))).toBeNull();
	expect(await context.cookies(server.url)).toEqual([]);

	// The worker of the bundled origin takes control, then the app saves today's cards.
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
	});
	expect(await page.evaluate(() => navigator.serviceWorker.getRegistration().then((r) => r?.active?.scriptURL))).toBe(
		`${bundle.origin}/service-worker.js?api=${encodeURIComponent(server.url)}`
	);
	await page.reload();
	await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller !== null)).toBe(true);
	await page.goto(`${bundle.origin}/settings?tab=about`);
	await expect(page.getByText(/Offline: ready - 2 cards saved/)).toBeVisible({ timeout: 30_000 });

	// Offline: the bundled app starts from its worker and studies the saved cards.
	await context.setOffline(true);
	await page.goto(`${bundle.origin}/study`);
	const modal = page.getByRole('dialog', { name: 'Study' });
	await expect(modal).toContainText('All due · 2');
	await modal.getByRole('button', { name: /^Start · / }).click();
	const done = page.getByText('Done for now');
	const showAnswer = page.getByRole('button', { name: 'Show answer' });
	for (let shown = 0; ; shown++) {
		await expect(done.or(showAnswer)).toBeVisible();
		if (await done.isVisible()) break;
		expect(shown, 'the session ends').toBeLessThan(6);
		await showAnswer.click();
		await page.getByRole('button', { name: /^Good\b/ }).click();
	}
	await expect(page.getByText('2 reviews are saved on this device')).toBeVisible();
	expect(await learner.api.reviews(ws)).toHaveLength(0);
	// The shell hears how many files only this phone keeps (none here) and the outbox size, which keeps it from
	// switching web apps while reviews wait.
	await expect.poll(() => page.evaluate(() => (window as unknown as { qinqinFiles?: number }).qinqinFiles)).toBe(0);
	await expect.poll(() => page.evaluate(() => (window as unknown as { qinqinOutbox?: number }).qinqinOutbox)).toBe(2);

	// Back online: the reviews leave once.
	await context.setOffline(false);
	await expect(page.getByText('Everything saved offline is sent.')).toBeVisible();
	await expect.poll(async () => (await learner.api.reviews(ws)).length).toBe(2);
	await expect.poll(() => page.evaluate(() => (window as unknown as { qinqinOutbox?: number }).qinqinOutbox)).toBe(0);
	await page.reload();
	await expect.poll(async () => (await learner.api.reviews(ws)).length).toBe(2);
	expect(cookies, 'requests that carried a cookie').toEqual([]);
	expect(refused, 'requests the bundled CSP refused').toEqual([]);
});
