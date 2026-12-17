// The add-on frame's transport (#58). The frame runs the web app's own lookup code, whose API client fetches
// same-origin `/api/...` paths; in the frame those go to the learner's server instead, with the add-on's personal
// access token, and ONLY on the routes of docs/contracts/addon/routes.json. Anything else (another route, an
// absolute URL, a non-API path) is refused before a request is made, so no web module can send page text or call a
// session-only route from the add-on.

/** The [method, path] of each route the add-on may call (docs/contracts/addon/routes.json). */
const ROUTES: readonly (readonly [string, string])[] = [
	['DELETE', '/api/rows/{key}'],
	['GET', '/api/entries/{id}'],
	['GET', '/api/entries/{id}/pitch'],
	['GET', '/api/events'],
	['GET', '/api/features'],
	['GET', '/api/lookup'],
	['GET', '/api/me/time-zone'],
	['GET', '/api/rows'],
	['GET', '/api/rows/{key}'],
	['GET', '/api/sync/pull'],
	['GET', '/api/workspaces'],
	['POST', '/api/entries/{id}/sentences'],
	['POST', '/api/sync/push'],
	['PUT', '/api/rows/{key}']
];

/** The route patterns (`METHOD /path`), as the server's route table and routes.json write them. */
export const ADDON_ROUTES: readonly string[] = ROUTES.map(([method, path]) => `${method} ${path}`);

/** A request the add-on does not make (not one of its routes, or no server or token set). */
export class AddonBlockedError extends Error {
	constructor(what: string) {
		super(`the add-on does not send ${what}`);
		this.name = 'AddonBlockedError';
	}
}

const PATTERNS = ROUTES.map(([method, path]) => ({ pattern: `${method} ${path}`, method, segments: path.split('/') }));

/** routeOf: the add-on route a request matches (`{name}` matches one non-empty segment), or null. */
export function routeOf(method: string, pathname: string): string | null {
	const m = method.toUpperCase();
	const segments = pathname.split('/');
	for (const p of PATTERNS) {
		if (p.method !== m || p.segments.length !== segments.length) continue;
		const fits = p.segments.every((s, i) => (s.startsWith('{') ? segments[i] !== '' : s === segments[i]));
		if (fits) return p.pattern;
	}
	return null;
}

/** What the transport needs to know at each request: the server's origin and the token ('' while unset). */
export type Credentials = () => { server: string; token: string };

/**
 * addonFetch wraps the frame's fetch: a request for an add-on route, given as a same-origin `/api/` path, goes to
 * the server with `Authorization: Bearer <token>`, no cookies and no session header; every other request rejects with
 * AddonBlockedError.
 */
export function addonFetch(base: typeof fetch, credentials: Credentials): typeof fetch {
	return (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
		const path = typeof input === 'string' ? input : null;
		const method = init?.method ?? 'GET';
		if (path === null || !path.startsWith('/api/') || path.includes('\\'))
			return Promise.reject(new AddonBlockedError('this URL'));
		const pathname = path.split(/[?#]/, 1)[0];
		// The path the browser will request must be the path checked: a dot segment, plain or percent-encoded (%2e), is
		// resolved by the URL parser into another route, so a path the parser changes at all is refused.
		if (new URL(pathname, 'https://addon.invalid').pathname !== pathname)
			return Promise.reject(new AddonBlockedError('this URL'));
		if (routeOf(method, pathname) === null) return Promise.reject(new AddonBlockedError(`${method} ${pathname}`));
		const { server, token } = credentials();
		if (server === '' || token === '') return Promise.reject(new AddonBlockedError('requests before sign-in'));
		const headers = new Headers(init?.headers);
		headers.set('authorization', `Bearer ${token}`);
		// The web app's cookie-session header (#377): the add-on signs in with its token only, and CORS refuses it.
		headers.delete('x-qinqin-csrf');
		// The web app's interface-language header goes to its own origin only: CORS refuses it too.
		headers.delete('x-qinqin-interface-language');
		return base(`${server}${path}`, { ...init, headers, credentials: 'omit' });
	};
}
