// The web app bundled in the Android app (#456, docs/contracts/app-origin/): on a plain-http server the shell runs
// this web app from the APK at a name of its own per server under localhost (`http://s<hash>.localhost`), and the
// page reaches the server cross-origin (lib/api/origin.ts).
// The shell names the server through its plugin, only to the bundled page; a browser, the server's own page and a
// shell before #456 all answer null.

import { exactOrigin } from '#lib/api/origin.ts';
import { shellPlugin } from './shell';

/**
 * isBundledPage: the page is served by Capacitor's local server with the http scheme at one name under localhost
 * (`http://s<hash>.localhost`; a port only in the browser suite, which serves the build itself). The first-run
 * screen's own `http://localhost` is not it. The shell answers only the bundled page anyway; this is the page's own
 * check.
 */
export function isBundledPage(here: string): boolean {
	try {
		const url = new URL(here);
		return url.protocol === 'http:' && /^[a-z0-9-]+\.localhost$/.test(url.hostname) && url.origin === here;
	} catch {
		return false;
	}
}

/** bundledServer: the server origin of the bundled web app, or null when this page is not it. */
export async function bundledServer(
	here: string = typeof location === 'undefined' ? '' : location.origin
): Promise<string | null> {
	if (!isBundledPage(here)) return null;
	const shell = shellPlugin();
	if (shell === null) return null;
	try {
		const answer = await shell.bundledServer();
		const server = exactOrigin(answer?.server);
		return server === null || server === here ? null : server;
	} catch {
		return null;
	}
}

/**
 * appOutdated: the bundled web app runs against a server whose contract is newer than the one it was built against
 * (the shell compares them after its /api/version check). It keeps working; Settings → About suggests an app update.
 */
export async function appOutdated(
	here: string = typeof location === 'undefined' ? '' : location.origin
): Promise<boolean> {
	if (!isBundledPage(here)) return false;
	const shell = shellPlugin();
	if (shell === null) return false;
	try {
		return (await shell.bundledServer())?.newerServer === true;
	} catch {
		return false;
	}
}
