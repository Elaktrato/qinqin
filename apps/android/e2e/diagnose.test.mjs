// The driver's reading of a page that never navigated (#352).
import { describe, expect, it } from 'vitest';
import { diagnose, errorPage, killReasons, PAGE_STATE, relevantLogcat, SW_STATE, WHERE } from './diagnose.mjs';

const ok = { status: 200, ms: 12 };
const base = {
	href: 'http://localhost:8085/',
	readyState: 'complete',
	visibility: 'visible',
	text: 'Good evening',
	token: true,
	controller: 'activated',
	worker: { active: 'activated', waiting: false, installing: false },
	probes: { shell: ok, api: ok, bypass: ok },
	targets: ['http://localhost:8085/']
};

describe('diagnose', () => {
	it('names a second page target first', () => {
		expect(diagnose({ ...base, targets: ['http://localhost:8085/', 'http://localhost:8085/login'] })).toMatch(
			/2 page targets/
		);
	});

	it('names a page that is not signed in', () => {
		expect(diagnose({ ...base, token: false })).toMatch(/not signed in/);
		expect(diagnose({ ...base, href: 'http://localhost:8085/login' })).toMatch(/not signed in/);
	});

	it('tells a stuck worker from a stuck origin by the bypassed probe', () => {
		expect(diagnose({ ...base, probes: { shell: { timeout: 5000 }, api: ok, bypass: ok } })).toMatch(
			/service worker does not answer/
		);
		expect(diagnose({ ...base, probes: { shell: ok, api: { timeout: 5000 }, bypass: ok } })).toMatch(
			/service worker does not answer/
		);
		expect(
			diagnose({
				...base,
				probes: { shell: { timeout: 5000 }, api: { timeout: 5000 }, bypass: { timeout: 5000 } }
			})
		).toMatch(/nothing answers/);
	});

	it('names an uncontrolled page and a document that is still loading', () => {
		expect(diagnose({ ...base, controller: null })).toMatch(/not controlled/);
		expect(diagnose({ ...base, readyState: 'interactive' })).toMatch(/still loading \(interactive\)/);
	});

	it('says when everything answers, and copes with no state', () => {
		expect(diagnose(base)).toMatch(/answer: look at the text/);
		expect(diagnose(null)).toBe('no page state');
		expect(diagnose({ ...base, probes: { shell: null, api: ok, bypass: ok } })).toMatch(/answer: look at the text/);
	});
});

describe('PAGE_STATE', () => {
	it('is one expression that parses', () => {
		expect(() => new Function(`return ${PAGE_STATE};`)).not.toThrow();
	});
});

// Chromium's own error page ("Webpage not available … net::ERR_EMPTY_RESPONSE"): the WebView shows it at
// chrome-error://chromewebdata/ when the page could not be loaded, with the failed address still the DevTools target's
// URL. It has enough text to pass a "the page has text" check and no service worker API (not a secure context).
const ERROR_HREF = 'chrome-error://chromewebdata/';
const errorWhere = {
	href: ERROR_HREF,
	protocol: 'chrome-error:',
	url: ERROR_HREF,
	secure: false,
	serviceWorker: false
};
const appWhere = {
	href: 'http://localhost:8085/',
	protocol: 'http:',
	url: 'http://localhost:8085/',
	secure: true,
	serviceWorker: true
};

/** Evaluates a page expression against stub globals, as Runtime.evaluate would in the page. */
function inPage(expression, { location, document, navigator, isSecureContext }) {
	return new Function('location', 'document', 'navigator', 'isSecureContext', `return ${expression};`)(
		location,
		document,
		navigator,
		isSecureContext
	);
}
const errorGlobals = {
	location: { href: ERROR_HREF, protocol: 'chrome-error:', pathname: '/' },
	document: {
		URL: ERROR_HREF,
		readyState: 'complete',
		visibilityState: 'visible',
		body: { innerText: 'Webpage not available net::ERR_EMPTY_RESPONSE' }
	},
	navigator: { userAgent: 'test', onLine: true },
	isSecureContext: false
};

describe('errorPage', () => {
	it('names Chromium error page by its address, protocol or document URL', () => {
		const message =
			"the WebView showed Chromium's error page instead of the app (chrome-error://chromewebdata/): not served by the service worker";
		expect(errorPage(errorWhere)).toBe(message);
		expect(errorPage({ ...appWhere, protocol: 'chrome-error:' })).toMatch(/Chromium's error page/);
		expect(errorPage({ ...appWhere, url: ERROR_HREF })).toMatch(
			/Chromium's error page instead of the app \(chrome-error:\/\/chromewebdata\/\)/
		);
	});

	it('says nothing for the app on the server origin or the bundled first-run page', () => {
		expect(errorPage(appWhere)).toBeNull();
		expect(
			errorPage({ ...appWhere, href: 'https://localhost/', protocol: 'https:', url: 'https://localhost/' })
		).toBeNull();
		expect(errorPage(null)).toBeNull();
	});

	it('reads the page through WHERE, also where there is no service worker API', () => {
		expect(errorPage(inPage(WHERE, errorGlobals))).toMatch(/Chromium's error page/);
		const app = inPage(WHERE, {
			...errorGlobals,
			location: { href: appWhere.href, protocol: 'http:' },
			document: { URL: appWhere.href },
			navigator: { serviceWorker: {} },
			isSecureContext: true
		});
		expect(app).toEqual(appWhere);
	});
});

describe('diagnose on the error page', () => {
	it('names the error page before anything else', () => {
		expect(diagnose({ ...base, href: ERROR_HREF, token: false, controller: null })).toMatch(
			/Chromium's error page instead of the app \(chrome-error:/
		);
	});
});

describe('SW_STATE', () => {
	it('answers on Chromium error page instead of throwing on the missing service worker API', async () => {
		const sw = await inPage(SW_STATE, errorGlobals);
		expect(sw).toMatchObject({
			serviceWorker: false,
			secure: false,
			controller: false,
			registrations: [],
			href: ERROR_HREF
		});
	});

	it('lists the registrations and the controller of the app', async () => {
		const serviceWorker = {
			controller: {},
			getRegistrations: async () => [{ scope: 'http://localhost:8085/', active: { state: 'activated' } }]
		};
		const sw = await inPage(SW_STATE, {
			...errorGlobals,
			location: { href: appWhere.href },
			navigator: { serviceWorker, userAgent: 'ua', onLine: false },
			isSecureContext: true
		});
		expect(sw).toEqual({
			serviceWorker: true,
			secure: true,
			controller: true,
			registrations: [{ scope: 'http://localhost:8085/', active: 'activated' }],
			ua: 'ua',
			onLine: false,
			href: appWhere.href
		});
	});
});

describe('PAGE_STATE on the error page', () => {
	it('answers without the service worker API', async () => {
		const fetch = async () => ({ status: 200 });
		const performance = { now: () => 0, getEntriesByType: () => [] };
		const localStorage = { getItem: () => null };
		const state = await new Function(
			'location',
			'document',
			'navigator',
			'fetch',
			'performance',
			'localStorage',
			'setTimeout',
			`return ${PAGE_STATE};`
		)(
			errorGlobals.location,
			errorGlobals.document,
			errorGlobals.navigator,
			fetch,
			performance,
			localStorage,
			() => 0
		);
		expect(state).toMatchObject({ href: ERROR_HREF, controller: null, worker: null });
		expect(diagnose(state)).toMatch(/Chromium's error page/);
	});
});

// #767: the job log's logcat tail is for finding why the app went away; the package filter's spam must not push the
// kill out of it.
describe('relevantLogcat and killReasons', () => {
	const PKG = 'io.github.elaktrato.qinqin';
	const log = [
		'12-15 23:09:34.079 D/Capacitor( 5355): App destroyed',
		`12-15 23:09:35.922 I/ActivityManager(  521): Killing 5355:${PKG}/u0a192 (adj 0): depends on provider com.google.android.gms/.fonts.provider.FontsProvider in dying proc com.google.android.gms.persistent (adj -10000)`,
		`12-15 23:09:35.985 W/ActivityTaskManager(  521): Force removing ActivityRecord{8d6d24a u0 ${PKG}/qinqin.shell.MainActivity t9}: app died, no saved state`,
		`12-15 23:09:36.000 I/ActivityManager(  521): Process ${PKG} (pid 5355) has died: fg  TOP`,
		`12-20 17:20:17.853 I/AppsFilter(  517): interaction: PackageSetting{f46bc53 ${PKG}/10192} -> PackageSetting{eaa528b com.google.android.apps.docs/10155} BLOCKED`,
		`12-15 23:09:37.000 I/lowmemorykiller(  300): Kill '${PKG}' (6000), uid 10192, oom_score_adj 0 to free 100000kB`,
		'12-15 23:09:37.100 I/ActivityManager(  521): Killing 7000:com.other.app/u0a100 (adj 900): empty',
		`12-15 23:09:38.000 E/AndroidRuntime( 7100): Process: ${PKG}, PID: 7100`,
		''
	].join('\n');

	it('keeps the app and WebView lines and the kill, and leaves out the package filter lines', () => {
		const lines = relevantLogcat(log);
		expect(lines.some((l) => l.includes('AppsFilter'))).toBe(false);
		expect(lines.some((l) => l.includes('depends on provider'))).toBe(true);
		expect(lines.some((l) => l.includes('App destroyed'))).toBe(true);
		expect(lines.some((l) => l.includes('com.other.app'))).toBe(false);
	});

	it('names every way the app process went: a kill, a death, a low-memory kill, a crash', () => {
		const r = killReasons(log, PKG);
		expect(r).toHaveLength(5);
		expect(r[0]).toMatch(/depends on provider .*FontsProvider in dying proc/);
		expect(r[1]).toMatch(/app died, no saved state/);
		expect(r[2]).toMatch(/has died/);
		expect(r[3]).toMatch(/lowmemorykiller/);
		expect(r[4]).toMatch(/AndroidRuntime/);
		expect(killReasons('', PKG)).toEqual([]);
		expect(killReasons(undefined, PKG)).toEqual([]);
	});
});
