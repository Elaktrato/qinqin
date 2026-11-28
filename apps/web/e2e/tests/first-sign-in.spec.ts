// #352: the first sign-in on a fresh account must not keep the phone busy. The emulator job's steps right after it
// (the share-in lookup, a notification route, "Offline: ready") failed now and then; the profile in headless
// Chromium found no long block and no refresh loop (plan 2026-11-28-352-first-signin.md). This guard keeps it so:
// the emulator driver's first sign-in (a fresh learner with four Japanese cards, the token in storage, the service
// worker taking control after a reload) at the phone size with the CPU slowed down 4x, then Home must settle and
// stay quiet, a route change and offline preparation must answer quickly. The bounds have a wide margin over the
// numbers measured (in the plan): a failure here is a real regression, not a slow runner.

import { expect, test } from '../support/fixtures';
import { PHONE } from '../support/layout';
import { addCards } from '../support/study';

test.use({ viewport: PHONE, hasTouch: true, isMobile: true });

const WORDS = ['私', '学校', '行く', '飲む'];
/** CPU slowdown (Chrome DevTools): a mid-range phone's WebView. */
const THROTTLE = 4;
/** The longest main-thread task allowed (measured: 228 ms at 6x). */
const MAX_TASK_MS = 1500;
/** Home is quiet when no API request went out for this long (measured: none after the first 9 s for 140 s). */
const QUIET_MS = 10_000;
/** How long Home may take to go quiet after it shows. */
const SETTLE_MS = 45_000;
/** Page-side API requests from the first load to the quiet Home (measured: 88-96 over the two loads). */
const MAX_API_REQUESTS = 200;

test('the first sign-in settles: no long task, no request storm, a route change and offline preparation answer', async ({ page, context, learner }) => {
	// Up to 45 s to go quiet and 30 s for the receipt line on top of the sign-in: three times the default timeout.
	test.slow();
	await addCards(learner, 'ja', WORDS.map((written) => ({ kind: 'vocab' as const, written })));
	const cdp = await context.newCDPSession(page);
	await cdp.send('Emulation.setCPUThrottlingRate', { rate: THROTTLE });
	await page.addInitScript(() => {
		const w = window as unknown as { qqLongTasks: { at: string; start: number; ms: number }[] };
		w.qqLongTasks = [];
		try {
			new PerformanceObserver((list) => {
				for (const e of list.getEntries()) w.qqLongTasks.push({ at: location.pathname, start: Math.round(e.startTime), ms: Math.round(e.duration) });
			}).observe({ type: 'longtask', buffered: true });
		} catch {
			// No long task timing in this browser: nothing recorded.
		}
	});
	const api: { at: number; url: string }[] = [];
	page.on('request', (req) => {
		const url = new URL(req.url());
		if (url.pathname.startsWith('/api/')) api.push({ at: Date.now(), url: url.pathname + url.search });
	});
	const longTasks: { at: string; start: number; ms: number }[] = [];
	const collect = async () => longTasks.push(...(await page.evaluate(() => (window as unknown as { qqLongTasks: { at: string; start: number; ms: number }[] }).qqLongTasks)));

	// The driver's sign-in: the page with the token, the worker ready, a reload so it controls the page.
	await page.goto('/');
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
	});
	await collect();
	await page.reload();
	await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller !== null)).toBe(true);
	await expect(page.getByRole('heading', { level: 1, name: /^Good (morning|afternoon|evening)$/ })).toBeVisible({ timeout: 30_000 });
	const homeAt = Date.now();

	// Home goes quiet: no API request for QUIET_MS (a refresh loop never does).
	const quietFor = () => Date.now() - Math.max(homeAt, ...api.map((r) => r.at));
	try {
		await expect.poll(quietFor, { timeout: SETTLE_MS, intervals: [500] }).toBeGreaterThanOrEqual(QUIET_MS);
	} catch (err) {
		const recent = api.filter((r) => r.at > Date.now() - QUIET_MS).map((r) => r.url);
		throw new Error(`Home never went quiet: ${recent.length} API requests in the last ${QUIET_MS} ms: ${JSON.stringify(recent)}\n${String(err)}`);
	}
	await collect();
	expect(api.length, `API requests from the first load to a quiet Home: ${JSON.stringify(api.map((r) => r.url))}`).toBeLessThanOrEqual(MAX_API_REQUESTS);
	const longest = Math.max(0, ...longTasks.map((t) => t.ms));
	expect(longest, `the longest main-thread task (ms); all: ${JSON.stringify(longTasks)}`).toBeLessThan(MAX_TASK_MS);

	// A route change, as a shared text opens the lookup (a client-side navigation).
	const routeAt = Date.now();
	const search = page.getByTestId('home-search');
	await search.fill('学校');
	await search.press('Enter');
	await expect(page).toHaveURL(/\/search\?q=/, { timeout: 5000 });
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible({ timeout: 5000 });
	const routeMs = Date.now() - routeAt;

	// Offline preparation, as the driver checks it: the Account tab's receipt line.
	const offlineAt = Date.now();
	await page.goto('/settings?tab=account');
	await expect(page.getByText(new RegExp(`Offline: ready - ${WORDS.length} cards saved`))).toBeVisible({ timeout: 30_000 });
	test.info().annotations.push({
		type: 'first sign-in (#352)',
		description: JSON.stringify({ throttle: THROTTLE, apiRequests: api.length, longTasks: longTasks.length, longestTaskMs: longest, routeMs, offlineReadyMs: Date.now() - offlineAt })
	});
});
