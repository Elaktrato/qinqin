/* eslint-disable */
// TEMPORARY diagnostic (fix/boot-retry-flake): runs the flow of boot-retry.spec.ts:88 many times and prints a full
// trace of any run whose counting differs from failed {1,3,5} / 6 loads. Removed before the PR is ready.
import type { Page } from '@playwright/test';
import { expect, test } from '../support/fixtures';
import { readLanguage } from '../../scripts/catalogue.mjs';

test.use({ locale: 'ja-JP', serviceWorkers: 'block' });
const ja = readLanguage('ja');
const marker = ja['account.backup.countBooks'];
const N = Number(process.env.QQ_DIAG_N ?? 70);

async function run(page: Page, tag: string) {
	const t0 = Date.now();
	const lines: string[] = [];
	const log = (...a: unknown[]) => lines.push(`[${Date.now() - t0}] ${a.map((x) => (typeof x === 'string' ? x : JSON.stringify(x))).join(' ')}`);
	const state = { loads: 0, failed: [] as number[] };
	const cdp = await page.context().newCDPSession(page);
	await cdp.send('Network.enable');
	await cdp.send('Page.enable');
	cdp.on('Network.requestWillBeSent', (e: any) => {
		if (e.type === 'Document' || e.request.url.includes('/chunks/'))
			if (e.type === 'Document' || catalogueUrl === e.request.url)
				log('CDP-RWBS', e.type, e.request.url.replace(/^https?:\/\/[^/]+/, ''), 'loader', e.loaderId.slice(0, 8), 'req', e.requestId.slice(0, 12), 'frame', String(e.frameId).slice(0, 6), 'init', e.initiator.type, (e.initiator.stack?.callFrames ?? []).slice(0, 4).map((f: any) => `${f.url.split('/').pop()}:${f.functionName}:${f.lineNumber}`).join(' < '), e.redirectResponse ? `REDIRECT ${e.redirectResponse.status}` : '');
	});
	cdp.on('Network.loadingFailed', (e: any) => log('CDP-FAILED', e.requestId.slice(0, 12), e.type, e.errorText, e.canceled ? 'canceled' : ''));
	cdp.on('Page.frameRequestedNavigation', (e: any) => log('CDP-REQNAV', e.reason, e.disposition, e.url.replace(/^https?:\/\/[^/]+/, '')));
	cdp.on('Page.frameStartedNavigating', (e: any) => log('CDP-STARTNAV', e.navigationType, e.loaderId?.slice(0, 8), e.url.replace(/^https?:\/\/[^/]+/, '')));
	cdp.on('Page.frameNavigated', (e: any) => { if (!e.frame.parentId) log('CDP-NAVIGATED', e.frame.loaderId.slice(0, 8), e.frame.url.replace(/^https?:\/\/[^/]+/, ''), e.type); });
	cdp.on('Page.lifecycleEvent', (e: any) => { if (['init', 'load', 'DOMContentLoaded'].includes(e.name)) log('CDP-LIFE', e.name, e.loaderId.slice(0, 8)); });
	page.on('request', (r) => {
		if (r.isNavigationRequest()) log('PW-NAV', r.frame() === page.mainFrame() ? 'main' : 'sub', r.url().replace(/^https?:\/\/[^/]+/, ''), 'redirectedFrom', r.redirectedFrom()?.url() ?? '-', 'loads->', state.loads + 1);
		if (r.isNavigationRequest() && r.frame() === page.mainFrame()) state.loads++;
	});
	page.on('requestfailed', (r) => { if (r.url().includes('/chunks/') || r.isNavigationRequest()) log('PW-REQFAILED', r.url().replace(/^https?:\/\/[^/]+/, ''), r.failure()?.errorText); });
	page.on('pageerror', (e) => log('PAGEERROR', e.message.slice(0, 200)));
	page.on('console', (m) => { if (m.type() === 'error' || m.text().startsWith('DIAG')) log('CONSOLE', m.type(), m.text().slice(0, 200)); });
	await page.addInitScript(() => {
		const n = performance.getEntriesByType('navigation')[0] as PerformanceNavigationTiming | undefined;
		console.log('DIAG doc start', location.pathname, n?.type, sessionStorage.getItem('qinqin.bootRetry'));
	});
	let catalogueUrl = '';
	const isCatalogue = new Map<string, boolean>();
	const attempts = new Map<number, number>();
	await page.route(/\/_app\/immutable\/chunks\/[^/]+\.js$/, async (route) => {
		const url = route.request().url();
		const at = state.loads;
		const response = await route.fetch().catch((e) => { log('ROUTE-FETCH-ERR', String(e).slice(0, 100)); return null; });
		if (!response) return;
		const body = await response.text();
		if (!isCatalogue.has(url)) isCatalogue.set(url, body.includes('"account.backup.countBooks"') && body.includes(marker));
		if (isCatalogue.get(url)) {
			catalogueUrl = url;
			const load = state.loads;
			const attempt = (attempts.get(load) ?? 0) + 1;
			attempts.set(load, attempt);
			const fail = load % 2 === 1;
			log('ROUTE-CAT', 'loadAtHandlerStart', at, 'load', load, 'attempt', attempt, fail ? 'ABORT' : 'fulfil');
			if (fail) {
				state.failed.push(load);
				return route.abort('failed').catch((e) => log('ABORT-ERR', String(e).slice(0, 80)));
			}
		}
		return route.fulfill({ response, body }).catch((e) => log('FULFIL-ERR', String(e).slice(0, 80)));
	});
	const snap = async (what: string) => log(what, await page.evaluate(() => [location.pathname, document.documentElement.lang, document.documentElement.hasAttribute('data-app-started'), [...document.querySelectorAll('h1')].map((h) => (h.textContent ?? '').slice(0, 20)), performance.getEntriesByType('navigation')[0] && (performance.getEntriesByType('navigation')[0] as PerformanceNavigationTiming).type]).catch((e) => String(e).slice(0, 60)));
	let error: unknown = null;
	try {
		for (const path of ['/stats', '/practice']) {
			log('GOTO', path);
			await page.goto(path);
			await snap('GOTO-DONE');
			await expect(page.locator('html')).toHaveAttribute('lang', 'ja', { timeout: 20_000 });
			await snap('LANG-OK');
			await expect(page.getByRole('heading', { level: 1 }).first()).not.toHaveText(/^\d{3}$/);
			await snap('H1-OK');
		}
		log('GOTO', '/sources');
		await page.goto('/sources');
		await expect(page.getByRole('heading', { level: 1 }).first()).toBeVisible();
		await expect(page.locator('html')).toHaveAttribute('lang', 'ja');
		await expect(page.getByRole('heading', { level: 1 })).toHaveText(ja['sources.title']);
		await snap('SOURCES-OK');
	} catch (e) {
		error = e;
	}
	await page.waitForTimeout(500);
	await page.unrouteAll({ behavior: 'ignoreErrors' });
	const normal = !error && JSON.stringify([...new Set(state.failed)]) === '[1,3,5]' && state.loads === 6;
	console.log(`DIAGRESULT ${tag} ${normal ? 'normal' : 'ANOMALY'} failed=${JSON.stringify(state.failed)} loads=${state.loads}${error ? ' error=' + String(error).slice(0, 200) : ''}`);
	if (!normal) console.log(`DIAGTRACE ${tag}\n` + lines.map((l) => `DIAGTRACE ${tag} ${l}`).join('\n'));
}

for (let i = 0; i < N; i++) {
	test(`diag boot-retry flow b#${i}`, async ({ page }) => {
		await run(page, `b#${i}`);
	});
}
