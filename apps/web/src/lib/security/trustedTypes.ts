// Trusted Types (#326, docs/contracts/headers/README.md). The content security policy requires them for every script
// sink (`require-trusted-types-for 'script'`) and allows two policies: Svelte's own `svelte-trusted-html` (its
// compiled templates) and this `default` one, which the browser asks whenever a plain string reaches a sink:
// - HTML: only the empty string (Hanzi Writer clears its <defs> with `innerHTML = ''`) and SvelteKit's last-resort
//   error page (src/error.html with a status and an escaped message, parsed when the app cannot start at all);
//   anything else is refused;
// - script URLs: only this origin's built scripts (`/_app/immutable/…/*.js`: the FSRS optimizer worker) and
//   `/service-worker.js` (its registration), with no query, fragment or login; the one query allowed is the worker's
//   `?api=<origin>` of the web app bundled in the Android app (#456, pwa/register.svelte.ts `workerScript`), whose
//   value must be a bare http(s) origin written exactly as encodeURIComponent writes it;
// - script text: no rule, so always refused (no eval, no inline script, no string timers).
// The app has no {@html} and no innerHTML of its own; a new sink is refused until it is added here on purpose.

import errorHtml from '../../error.html?raw';

export const POLICY_NAME = 'default';

/** src/error.html as SvelteKit fills it: a three-digit status and a message with &, < and > escaped. */
const ERROR_PAGE = new RegExp(
	'^' +
		errorHtml
			.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
			.replaceAll('%sveltekit\\.status%', '\\d{3}')
			.replaceAll('%sveltekit\\.error\\.message%', '[^<>]*') +
		'$'
);

const SCRIPT_PATH = /^\/(?:_app\/immutable\/(?:[A-Za-z0-9_-]+\/)*[A-Za-z0-9_.-]+\.js|service-worker\.js)$/;

/** allowedHtml is the default policy's createHTML: the empty string or the error page, else null (refused). */
export function allowedHtml(input: string): string | null {
	return input === '' || ERROR_PAGE.test(input) ? input : null;
}

const WORKER_WITH_API = /^\/service-worker\.js\?api=([A-Za-z0-9%._~-]+)$/;

/** workerWithApi: `/service-worker.js?api=<encoded origin>` exactly as workerScript writes it, else null. */
function workerWithApi(input: string, origin: string): string | null {
	const match = WORKER_WITH_API.exec(input);
	if (match === null) return null;
	let api: string;
	try {
		api = decodeURIComponent(match[1]);
		const url = new URL(api);
		if ((url.protocol !== 'http:' && url.protocol !== 'https:') || url.origin !== api) return null;
	} catch {
		return null;
	}
	return encodeURIComponent(api) === match[1] ? new URL(input, origin).href : null;
}

/** allowedScriptUrl is the default policy's createScriptURL for a page on `origin`: the absolute URL, else null. */
export function allowedScriptUrl(input: string, origin: string): string | null {
	const worker = workerWithApi(input, origin);
	if (worker !== null) return worker;
	let url: URL;
	try {
		url = new URL(input, origin);
	} catch {
		return null;
	}
	if (input === '' || url.origin !== origin || url.username !== '' || url.password !== '') return null;
	if (url.search !== '' || url.hash !== '' || /[?#]/.test(input)) return null;
	if (/%2e/i.test(input) || !SCRIPT_PATH.test(url.pathname)) return null;
	return url.href;
}

/** The slice of `window.trustedTypes` used here. */
export interface TrustedTypesLike {
	defaultPolicy?: unknown;
	createPolicy(name: string, rules: Record<string, unknown>): unknown;
}

/**
 * installDefaultPolicy creates the default policy once, before any sink is used (hooks.client.ts). It reports whether
 * it did: false without Trusted Types (the browser then has no sinks to guard), when a default policy exists already,
 * or when the page's policy does not allow it.
 */
export function installDefaultPolicy(
	tt: TrustedTypesLike | undefined = (globalThis as { trustedTypes?: TrustedTypesLike }).trustedTypes,
	origin: string = globalThis.location?.origin ?? ''
): boolean {
	if (!tt || tt.defaultPolicy) return false;
	try {
		tt.createPolicy(POLICY_NAME, {
			createHTML: allowedHtml,
			createScriptURL: (input: string) => allowedScriptUrl(input, origin)
		});
		return true;
	} catch {
		return false;
	}
}

/**
 * The policy for markup that is only *parsed*, never inserted: `DOMParser.parseFromString` is an HTML sink too, but
 * its document runs nothing, and its one user (lib/api/svg.ts, pack pictures) walks the result against an allowlist
 * and builds new nodes. Use it for nothing that reaches the page.
 */
export const INERT_POLICY_NAME = 'qinqin-inert-parse';

/** The trusted form of markup for an inert parse; the plain string without Trusted Types. */
export type InertMarkup = (markup: string) => string;

/** inertMarkupWith makes the inert-parse policy on `tt` once (lazily) and returns the function that applies it. */
export function inertMarkupWith(tt: TrustedTypesLike | undefined): InertMarkup {
	let policy: { createHTML(markup: string): unknown } | null | undefined;
	return (markup) => {
		if (policy === undefined) {
			try {
				policy = tt
					? (tt.createPolicy(INERT_POLICY_NAME, { createHTML: (s: string) => s }) as typeof policy)
					: null;
			} catch {
				policy = null;
			}
		}
		// A TrustedHTML where the browser has Trusted Types; typed as the string the DOM APIs are declared with.
		return (policy ? policy.createHTML(markup) : markup) as string;
	};
}

/** inertMarkup is inertMarkupWith on this page's Trusted Types. */
export const inertMarkup: InertMarkup = inertMarkupWith(
	(globalThis as { trustedTypes?: TrustedTypesLike }).trustedTypes
);
