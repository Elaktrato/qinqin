// Recovery of the emulator driver from an unplanned activity relaunch.
//
// Found in the CI logs of the flaky runs (#35/#37): in a failing run the shell's MainActivity is destroyed and
// created again a second time, some seconds after the planned recreate that opens the server page (the first
// `Schedule relaunch` is the shell's own recreate(); the passing runs show exactly one destroy, the failing ones two).
// The system relaunches the activity (a configuration change nobody asked for, in a burst of package changes on the
// google_apis image) and the WebView of the first page is destroyed: the driver's DevTools socket then never answers
// ("Runtime.evaluate: no answer in 60 s") or closes ("DevTools socket closed"), and every later step fails the same
// way. A real phone user would see the web app reload; the driver has to attach to the new page.
//
// No adb or WebSocket in this file: the counting and the retry rule are pure and tested (recover.test.mjs).

/** `D/Capacitor( 4675): App destroyed`; the AppPlugin lines carry the tag Capacitor/AppPlugin and do not count. */
export const APP_DESTROYED = /[VDIWE]\/Capacitor\(\s*\d+\):\s+App destroyed\s*$/;

/**
 * `I/qinqin-shell( 4675): offline retry (error -1)`: the shell retried the server's first page once because it failed
 * to load (ShellWebViewClient; on an offline cold start, the service worker missed the first navigation).
 */
export const SHELL_RETRY = /[VDIWE]\/qinqin-shell\(\s*\d+\):\s+offline retry\b/;

/**
 * Counts the lines of chunks of `adb logcat -v time` text that match `pattern`: by default the "App destroyed" lines
 * that the Capacitor activity logs (tag Capacitor); with SHELL_RETRY, the shell's retries of the first page.
 */
export class RelaunchCounter {
	constructor(pattern = APP_DESTROYED) {
		this.pattern = pattern;
		this.count = 0;
		this.rest = '';
		this.listeners = [];
	}

	/** onRelaunch: calls fn(count) after every counted line. A listener that throws is ignored. */
	onRelaunch(fn) {
		this.listeners.push(fn);
	}

	feed(chunk) {
		const text = this.rest + String(chunk);
		const lines = text.split('\n');
		this.rest = lines.pop() ?? '';
		for (const raw of lines) {
			const line = raw.replace(/\r$/, '');
			if (!this.pattern.test(line)) continue;
			this.count++;
			for (const fn of this.listeners) {
				try {
					fn(this.count);
				} catch {
					// A broken listener must not stop the counting.
				}
			}
		}
	}
}

/** looksDead: an error that a destroyed or silent DevTools target produces (and a step timeout around one). */
export function looksDead(err) {
	return /socket closed|no answer in|timeout|target closed/i.test(String(err?.message ?? err ?? ''));
}

/**
 * withRecovery: runs `fn`; if it throws a dead-page error while the activity was relaunched, runs `recover()`
 * (attach to the new page) and `fn` once more. Anything else is thrown as it is. A step whose page died without a
 * relaunch stays a failure: this is not a general retry.
 *
 * `since` (a function) gives the relaunch count when the page in use was attached (#352). A relaunch after that
 * counts too, not only one during the step: one that came during an adb-only step leaves the next step on a dead
 * socket ("no answer in 60 s"). When the count is already past it before the step starts, the step re-attaches
 * first instead of waiting a minute for the dead socket.
 * Returns { value, retried } (and `reattached: true` after such a re-attach).
 */
export async function withRecovery(fn, { counter, recover, enabled = true, since }) {
	const before = counter.count;
	const attached = () => (typeof since === 'function' ? since() : before);
	let reattached = false;
	if (enabled && counter.count > attached()) {
		console.log(
			`the activity was relaunched since the page was attached; attaching to the new page before the step`
		);
		await recover();
		reattached = true;
	}
	const done = (value, retried) => (reattached ? { value, retried, reattached } : { value, retried });
	try {
		return done(await fn(), false);
	} catch (err) {
		if (!enabled || !looksDead(err) || counter.count <= Math.min(before, attached())) throw err;
		console.log(
			`the activity was relaunched (${err.message}); attaching to the new page and running the step again`
		);
		await recover();
		return done(await fn(), true);
	}
}

/**
 * pickTarget: the DevTools page target to attach to after a relaunch. `prefixes` are in order of preference (the page
 * that was in use, then the other start page: the first-run screen or the server); the first prefix with a page wins.
 * Returns the target or null.
 */
export function pickTarget(targets, prefixes) {
	const pages = (targets ?? []).filter((t) => t?.type === 'page' && typeof t.url === 'string');
	for (const prefix of prefixes) {
		const hit = pages.find((t) => t.url.startsWith(prefix));
		if (hit) return hit;
	}
	return null;
}
