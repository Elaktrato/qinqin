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

test('the first sign-in settles: no long task, no request storm, a route change and offline preparation answer', async ({
	page,
	context,
	learner
}) => {
	// Up to 45 s to go quiet and 30 s for the receipt line on top of the sign-in: three times the default timeout.
	test.slow();
	await addCards(
		learner,
		'ja',
		WORDS.map((written) => ({ kind: 'vocab' as const, written }))
	);
	const cdp = await context.newCDPSession(page);
	await cdp.send('Emulation.setCPUThrottlingRate', { rate: THROTTLE });
	await page.addInitScript(() => {
		const w = window as unknown as { qqLongTasks: { at: string; start: number; ms: number }[] };
		w.qqLongTasks = [];
		try {
			new PerformanceObserver((list) => {
				for (const e of list.getEntries())
					w.qqLongTasks.push({
						at: location.pathname,
						start: Math.round(e.startTime),
						ms: Math.round(e.duration)
					});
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
	const collect = async () =>
		longTasks.push(
			...(await page.evaluate(
				() => (window as unknown as { qqLongTasks: { at: string; start: number; ms: number }[] }).qqLongTasks
			))
		);

	// The driver's sign-in: the page with the token, the worker ready, a reload so it controls the page.
	await page.goto('/');
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
	});
	await collect();
	await page.reload();
	await expect.poll(() => page.evaluate(() => navigator.serviceWorker.controller !== null)).toBe(true);
	await expect(page.getByRole('region', { name: 'Your streak' })).toBeVisible({ timeout: 30_000 });
	const homeAt = Date.now();

	// Home goes quiet: no API request for QUIET_MS (a refresh loop never does).
	const quietFor = () => Date.now() - Math.max(homeAt, ...api.map((r) => r.at));
	try {
		await expect.poll(quietFor, { timeout: SETTLE_MS, intervals: [500] }).toBeGreaterThanOrEqual(QUIET_MS);
	} catch (err) {
		const recent = api.filter((r) => r.at > Date.now() - QUIET_MS).map((r) => r.url);
		throw new Error(
			`Home never went quiet: ${recent.length} API requests in the last ${QUIET_MS} ms: ${JSON.stringify(recent)}\n${String(err)}`,
			{ cause: err }
		);
	}
	await collect();
	expect(
		api.length,
		`API requests from the first load to a quiet Home: ${JSON.stringify(api.map((r) => r.url))}`
	).toBeLessThanOrEqual(MAX_API_REQUESTS);
	const longest = Math.max(0, ...longTasks.map((t) => t.ms));
	expect(longest, `the longest main-thread task (ms); all: ${JSON.stringify(longTasks)}`).toBeLessThan(MAX_TASK_MS);

	// A route change (a client-side navigation): the date under Home's 28-day strip opens that week in Progress.
	const routeAt = Date.now();
	await page.getByRole('link', { name: /: see that week in Progress$/ }).click();
	await expect(page).toHaveURL(/\/stats\/week$/, { timeout: 5000 });
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible({ timeout: 5000 });
	const routeMs = Date.now() - routeAt;

	// Offline preparation, as the driver checks it: Settings → About's receipt line.
	const offlineAt = Date.now();
	await page.goto('/settings?tab=about');
	await expect(page.getByText(new RegExp(`Offline: ready - ${WORDS.length} cards saved`))).toBeVisible({
		timeout: 30_000
	});
	test.info().annotations.push({
		type: 'first sign-in (#352)',
		description: JSON.stringify({
			throttle: THROTTLE,
			apiRequests: api.length,
			longTasks: longTasks.length,
			longestTaskMs: longest,
			routeMs,
			offlineReadyMs: Date.now() - offlineAt
		})
	});
});

/** A long session: route after route in one page (client-side navigations), as a learner uses the app for a while. */
const ROUTES = [
	'/flashcards',
	'/reader',
	'/search?q=学校',
	'/lookups',
	'/journal',
	'/grammar',
	'/notebook',
	'/plan',
	'/practice',
	'/stats',
	'/courses',
	'/settings?tab=study',
	'/settings?tab=notifications',
	'/'
];
/** Rounds over ROUTES. */
const ROUNDS = 4;
/**
 * Event listeners the last rounds may hold beyond the first (after a garbage collection; measured: 144 after every
 * round, once 203 when the collection left a page behind). One listener left per visit is 28 or more by round 3.
 */
const LISTENER_GROWTH = 20;

test('a long session at 4x CPU: route changes answer, nothing piles up, Home goes quiet after it', async ({
	page,
	context,
	learner
}) => {
	test.slow();
	await addCards(
		learner,
		'ja',
		WORDS.map((written) => ({ kind: 'vocab' as const, written }))
	);
	const cdp = await context.newCDPSession(page);
	await cdp.send('Emulation.setCPUThrottlingRate', { rate: THROTTLE });
	await cdp.send('Performance.enable');
	// Live intervals and long timeouts, so a poll or retry loop that each visit starts again shows up.
	await page.addInitScript(() => {
		const live = new Set<number>();
		const w = window as unknown as { qqLiveTimers: () => number };
		const setI = window.setInterval.bind(window);
		const clearI = window.clearInterval.bind(window);
		const setT = window.setTimeout.bind(window);
		const clearT = window.clearTimeout.bind(window);
		window.setInterval = ((fn: TimerHandler, ms?: number, ...a: unknown[]) => {
			const id = setI(fn, ms, ...a);
			live.add(id);
			return id;
		}) as typeof window.setInterval;
		window.clearInterval = ((id?: number) => {
			if (id !== undefined) live.delete(id);
			clearI(id);
		}) as typeof window.clearInterval;
		window.setTimeout = ((fn: TimerHandler, ms?: number, ...a: unknown[]) => {
			let id = 0;
			const run =
				typeof fn === 'function'
					? (...b: unknown[]) => (live.delete(id), (fn as (...x: unknown[]) => unknown)(...b))
					: fn;
			id = setT(run, ms, ...a);
			if ((ms ?? 0) >= 1000) live.add(id);
			return id;
		}) as typeof window.setTimeout;
		window.clearTimeout = ((id?: number) => {
			if (id !== undefined) live.delete(id);
			clearT(id);
		}) as typeof window.clearTimeout;
		w.qqLiveTimers = () => live.size;
	});
	const api: number[] = [];
	page.on('request', (req) => {
		if (new URL(req.url()).pathname.startsWith('/api/')) api.push(Date.now());
	});

	await page.goto('/');
	await expect(page.getByRole('region', { name: 'Your streak' })).toBeVisible({ timeout: 30_000 });
	// After a garbage collection: listeners of pages that were left only count while something still holds them.
	const listeners = async () => {
		await cdp.send('HeapProfiler.collectGarbage');
		await cdp.send('HeapProfiler.collectGarbage');
		return (
			(await cdp.send('Performance.getMetrics')).metrics.find((m) => m.name === 'JSEventListeners')?.value ?? 0
		);
	};
	const rounds: { listeners: number; timers: number; slowestMs: number; slowest: string }[] = [];
	for (let round = 0; round < ROUNDS; round++) {
		let slowestMs = 0;
		let slowest = '';
		for (const href of ROUTES) {
			const at = Date.now();
			// A client-side navigation, as a link in the app makes (the share-in lookup and a notification route too).
			await page.evaluate((h) => {
				const a = document.createElement('a');
				a.href = h;
				document.body.append(a);
				a.click();
				a.remove();
			}, href);
			const want = new URL(href, 'http://x');
			await expect
				.poll(() => page.evaluate(() => location.pathname + location.search), { timeout: 5000 })
				.toBe(want.pathname + want.search);
			await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible({ timeout: 5000 });
			if (Date.now() - at > slowestMs) [slowestMs, slowest] = [Date.now() - at, href];
		}
		rounds.push({
			listeners: await listeners(),
			timers: await page.evaluate(() => (window as unknown as { qqLiveTimers: () => number }).qqLiveTimers()),
			slowestMs,
			slowest
		});
	}
	// The last two rounds against the first: a pile-up grows every round, a page the collector kept once does not.
	const first = rounds[0];
	const settled = Math.min(...rounds.slice(-2).map((r) => r.listeners));
	expect(settled, `event listeners after each round: ${JSON.stringify(rounds)}`).toBeLessThanOrEqual(
		first.listeners + LISTENER_GROWTH
	);
	for (const r of rounds.slice(1))
		expect(
			r.timers,
			`live intervals and long timeouts after each round: ${JSON.stringify(rounds)}`
		).toBeLessThanOrEqual(first.timers);
	// Back on Home after the session: it goes quiet as after the first sign-in.
	const homeAt = Date.now();
	const quietFor = () => Date.now() - Math.max(homeAt, ...api);
	try {
		await expect.poll(quietFor, { timeout: SETTLE_MS, intervals: [500] }).toBeGreaterThanOrEqual(QUIET_MS);
	} catch (err) {
		throw new Error(
			`Home never went quiet after the session: ${api.filter((t) => t > Date.now() - QUIET_MS).length} API requests in the last ${QUIET_MS} ms\n${String(err)}`,
			{ cause: err }
		);
	}
	test.info().annotations.push({ type: 'long session (#352)', description: JSON.stringify(rounds) });
});
