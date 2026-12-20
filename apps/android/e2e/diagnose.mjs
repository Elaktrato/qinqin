// What the emulator driver records when a step waits in vain for the page to change (#352): the page's own state
// and a timed probe through each path a request can take, so the next failure says which of these it was. Two of
// the failing runs of #352 had a page that answered every evaluation at once and still never navigated; their
// logs could not tell a stuck service worker from a page that was not signed in or a second page target.
//
// PAGE_STATE, WHERE and SW_STATE are evaluated in the page; diagnose() and errorPage() are pure (diagnose.test.mjs).

/** The probe timeout in the page, ms: a probe slower than this counts as not answering. */
export const PROBE_MS = 5000;

/**
 * PAGE_STATE: an expression for Runtime.evaluate. Probes: `shell` (a build file the page already loaded: the
 * worker answers it from its precache), `api` (`/api/auth/me`: the worker's network-first path), `bypass`
 * (`/healthz`: no worker involved). Each is `{status, ms}`, `{error, ms}` or `{timeout}`.
 */
export const PAGE_STATE = `(async () => {
	const probe = (url, init) => {
		const t0 = performance.now();
		const ms = () => Math.round(performance.now() - t0);
		return Promise.race([
			fetch(url, init).then((r) => ({ status: r.status, ms: ms() }), (e) => ({ error: String(e && e.message || e), ms: ms() })),
			new Promise((r) => setTimeout(() => r({ timeout: ${PROBE_MS} }), ${PROBE_MS}))
		]);
	};
	let token = null;
	try { token = localStorage.getItem('qinqin.token'); } catch {}
	const shellFile = performance.getEntriesByType('resource').map((e) => e.name).find((n) => n.startsWith(location.origin + '/_app/immutable/')) || null;
	let reg = null;
	try { reg = await navigator.serviceWorker.getRegistration(); } catch {}
	const [shell, api, bypass] = await Promise.all([
		shellFile ? probe(shellFile) : Promise.resolve(null),
		probe('/api/auth/me', token ? { headers: { authorization: 'Bearer ' + token } } : {}),
		probe('/healthz', { cache: 'no-store' })
	]);
	return {
		href: location.href,
		readyState: document.readyState,
		visibility: document.visibilityState,
		text: (document.body ? document.body.innerText : '').replace(/\\s+/g, ' ').slice(0, 200),
		token: !!token,
		controller: navigator.serviceWorker && navigator.serviceWorker.controller ? navigator.serviceWorker.controller.state : null,
		worker: reg ? { active: reg.active && reg.active.state, waiting: !!reg.waiting, installing: !!reg.installing } : null,
		probes: { shell, api, bypass }
	};
})()`;

/**
 * WHERE: an expression for Runtime.evaluate: where the page is. Chromium's own error page ("Webpage not available …
 * net::ERR_EMPTY_RESPONSE") sits at chrome-error://chromewebdata/ while the DevTools target keeps the failed address,
 * so the driver attaches to it as if it were the app, and its text passes a "the page has text" check.
 */
export const WHERE = `({ href: location.href, protocol: location.protocol, url: document.URL, secure: isSecureContext, serviceWorker: typeof navigator.serviceWorker !== 'undefined' })`;

const ERROR_SCHEME = 'chrome-error:';

/**
 * errorPage: for WHERE's value, the failure to report when the WebView shows Chromium's error page instead of the
 * app, else null. A load failure of the server origin (the worker did not answer it): one clear failure, not a
 * page that "rendered".
 */
export function errorPage(where) {
	if (where === null || typeof where !== 'object') return null;
	const at = [where.href, where.url].find((u) => typeof u === 'string' && u.startsWith(`${ERROR_SCHEME}//`));
	if (!at && where.protocol !== ERROR_SCHEME) return null;
	return `the WebView showed Chromium's error page instead of the app (${at ?? where.href}): not served by the service worker`;
}

/**
 * SW_STATE: an expression for Runtime.evaluate: the service worker registrations and the controller. A page without
 * the service worker API (Chromium's error page, any page that is not a secure context) answers with
 * `serviceWorker: false` and no registrations instead of throwing.
 */
export const SW_STATE = `(async () => {
	const api = typeof navigator.serviceWorker !== 'undefined';
	const regs = api ? await navigator.serviceWorker.getRegistrations() : [];
	return { serviceWorker: api, secure: isSecureContext, controller: api && !!navigator.serviceWorker.controller, registrations: regs.map((r) => ({ scope: r.scope, active: r.active && r.active.state })), ua: navigator.userAgent, onLine: navigator.onLine, href: location.href };
})()`;

const answered = (p) => p !== null && p !== undefined && typeof p.status === 'number';
const silent = (p) => p !== null && p !== undefined && p.timeout !== undefined;

/**
 * diagnose: one line for a page state (PAGE_STATE's value, plus `targets`: the URLs of the DevTools page targets on
 * the server origin). The first matching reading wins.
 */
export function diagnose(state) {
	if (state === null || typeof state !== 'object') return 'no page state';
	const path = (() => {
		try {
			return new URL(state.href).pathname;
		} catch {
			return '';
		}
	})();
	const p = state.probes || {};
	const error = errorPage({ href: state.href });
	if (error) return error;
	if (Array.isArray(state.targets) && state.targets.length > 1)
		return `${state.targets.length} page targets on the server origin: the driver may be attached to the wrong one`;
	if (!state.token || path === '/login') return 'not signed in (no token, or the sign-in page)';
	if (silent(p.shell) || silent(p.api)) {
		if (answered(p.bypass))
			return 'the service worker does not answer (a request it handles timed out; one it does not handle answered)';
		return 'nothing answers on the server origin (a request without the worker timed out too)';
	}
	if (state.controller === null) return 'the page is not controlled by the service worker';
	if (state.readyState !== 'complete') return `the document is still loading (${state.readyState})`;
	return 'the page and its worker answer: look at the text and the path';
}

/**
 * LOGCAT_NOISE: lines that name the app without saying anything about it: the package filter logs a line for every
 * other package at each start of the app (about 90 lines), which pushed the kill of #767 out of the job log's tail.
 */
const LOGCAT_NOISE = /\sI\/AppsFilter\(/;
const LOGCAT_RELEVANT = /chromium|Capacitor|qinqin|WebView|ServiceWorker|AndroidRuntime|FATAL/i;

/** relevantLogcat: the lines of `adb logcat -d -v time` text worth printing in the job log when a run fails. */
export function relevantLogcat(all) {
	return String(all ?? '')
		.split('\n')
		.filter((l) => LOGCAT_RELEVANT.test(l) && !LOGCAT_NOISE.test(l));
}

const escape = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

/**
 * killReasons: the logcat lines that tell how the app's process `pkg` went away (#767): the ActivityManager's
 * "Killing <pid>:<pkg>/... (adj n): <reason>", "Force removing ActivityRecord{... <pkg>/...}: app died, no saved
 * state", "Process <pkg> (pid n) has died", the low-memory killer's "Kill '<pkg>'", and a crash's "Process: <pkg>, PID".
 */
export function killReasons(logcat, pkg) {
	const p = escape(pkg);
	const patterns = [
		new RegExp(`Killing \\d+:${p}/\\S+ \\(adj -?\\d+\\): `),
		new RegExp(`Force removing ActivityRecord\\{[^}]* ${p}/[^}]*\\}: `),
		new RegExp(`Process ${p} \\(pid \\d+\\) has died`),
		new RegExp(`lowmemorykiller.*Kill '${p}'`),
		new RegExp(`AndroidRuntime.*Process: ${p}, PID`)
	];
	return String(logcat ?? '')
		.split('\n')
		.map((l) => l.replace(/\r$/, ''))
		.filter((l) => patterns.some((re) => re.test(l)))
		.map((l) => l.slice(0, 300));
}
