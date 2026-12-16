// Where the API is (#456, docs/contracts/app-origin/). In a browser, and in the Android app on an https server, the
// web app is served by the qinqin server itself and reaches its API with same-origin paths: the API origin is ''.
// On a plain-http server the Android app runs the web app built into the APK at its own origin (a name per server
// under localhost, http://s<hash>.localhost),
// because a plain-http origin gets no service worker; it then reaches the server cross-origin, and every server path
// the web app fetches (`/api/...`, `/fonts/...`, `/hanzi/...`) is made absolute with apiUrl. The origin is set once,
// before the app starts (hooks.client.ts `init`), from the shell (lib/native/bundled.ts), and never changes while
// the page lives: Change server restarts the app.

let origin = '';

/** The http(s) origin a value names exactly (no path, query, login or trailing slash), else null. */
export function exactOrigin(value: unknown): string | null {
	if (typeof value !== 'string' || value === '') return null;
	try {
		const url = new URL(value);
		if (url.protocol !== 'http:' && url.protocol !== 'https:') return null;
		return url.origin === value ? value : null;
	} catch {
		return null;
	}
}

/** setApiOrigin: the server's origin for a bundled web app ('' or null: the page's own origin). */
export function setApiOrigin(value: string | null): void {
	origin = value === null || value === '' ? '' : (exactOrigin(value) ?? '');
}

/** True when the web app runs from the APK and reaches its server cross-origin. */
export function isBundled(): boolean {
	return origin !== '';
}

/** The API origin: '' for the page's own origin, else the server's origin. */
export function apiOrigin(): string {
	return origin;
}

/**
 * apiUrl: the URL to fetch a server path (`/api/...`, `/fonts/...`, `/hanzi/...`) at. The path itself when the
 * server is the page's origin; the server's origin and the path for a bundled web app. Anything that is not a
 * root-relative path (an absolute URL, `//host`, a blob: URL) is returned as it is.
 */
export function apiUrl(path: string): string {
	if (origin === '' || !path.startsWith('/') || path.startsWith('//')) return path;
	return `${origin}${path}`;
}

/**
 * serverOrigin: the qinqin server's own address, for links a person shares or copies (an invite, a password reset
 * link, an example command): the page's origin, or the server's for a bundled web app (whose page is the phone's).
 */
export function serverOrigin(): string {
	if (origin !== '') return origin;
	return typeof location === 'undefined' ? '' : location.origin;
}

/** serverHost: the host (and port) of serverOrigin, as a person reads it (a TOTP label, the sign-in page). */
export function serverHost(): string {
	const o = serverOrigin();
	try {
		return o === '' ? '' : new URL(o).host;
	} catch {
		return '';
	}
}
