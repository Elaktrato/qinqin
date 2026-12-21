// The boot retry (#352, static/boot/retry.js, loaded by app.html): the app's first imports (SvelteKit's entry, the
// root layout) can fail on a busy phone while the service worker answers (the e2e suite saw it under load: a blank page, "Failed to fetch dynamically
// imported module ... entry/app.js"). Nothing else would ever render that page, so the page reloads itself, at most
// twice a minute, and only before the app has started.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { beforeEach, describe, expect, it, vi } from 'vitest';

// A file of its own since #326 (no inline scripts); app.html loads it in <head>.
const script: string | undefined = readFileSync(resolve(__dirname, '../../../static/boot/retry.js'), 'utf8');

/** The part of a PromiseRejectionEvent the script uses. */
interface RejectionEvent {
	reason: unknown;
	readonly defaultPrevented: boolean;
	preventDefault(): void;
}

type Listener = (event: RejectionEvent) => void;

/** An unhandled rejection as the browser dispatches it (cancelable: preventDefault marks it handled). */
function rejection(reason: unknown): RejectionEvent {
	let prevented = false;
	return {
		reason,
		get defaultPrevented() {
			return prevented;
		},
		preventDefault: () => void (prevented = true)
	};
}

function memory(): Storage {
	const m = new Map<string, string>();
	return {
		get length() {
			return m.size;
		},
		clear: () => m.clear(),
		getItem: (k) => m.get(k) ?? null,
		key: (i) => [...m.keys()][i] ?? null,
		removeItem: (k) => void m.delete(k),
		setItem: (k, v) => void m.set(k, String(v))
	};
}

/** What the script puts on window for the app (src/hooks.client.ts, the root layout's onMount; lib/pwa/bootRetry.ts). */
interface BootWindow {
	addEventListener(type: string, fn: Listener): void;
	qqBootRetry?: (reason: unknown) => boolean;
	qqBootStarted?: () => void;
}

/** Runs the script with its globals faked (one page load); returns a way to fire a rejection and what happened. */
function boot(opts: { storage?: Storage; started?: boolean; now?: () => number } = {}) {
	let listener: Listener | null = null;
	const reload = vi.fn();
	const win: BootWindow = {
		addEventListener: (type, fn) => (type === 'unhandledrejection' ? (listener = fn) : undefined)
	};
	const attributes = new Set<string>(opts.started === true ? ['data-app-started'] : []);
	const doc = {
		documentElement: {
			hasAttribute: (name: string) => attributes.has(name),
			setAttribute: (name: string) => void attributes.add(name)
		}
	};
	const storage = opts.storage ?? memory();
	const date = { now: opts.now ?? (() => 1_000_000) };
	new Function('window', 'document', 'sessionStorage', 'location', 'Date', script!)(
		win,
		doc,
		storage,
		{ reload },
		date
	);
	return {
		reload,
		storage,
		win,
		attributes,
		/** Fires an unhandled rejection; returns its event (defaultPrevented: the script took it as handled). */
		reject: (reason: unknown) => {
			const event = rejection(reason);
			listener?.(event);
			return event;
		},
		listening: () => listener !== null
	};
}

const chrome = new TypeError('Failed to fetch dynamically imported module: http://x/_app/immutable/entry/app.A1.js');

describe('the boot retry (static/boot/retry.js)', () => {
	beforeEach(() => vi.restoreAllMocks());

	it('exists and listens for unhandled rejections', () => {
		expect(script).toBeDefined();
		expect(boot().listening()).toBe(true);
	});

	it('reloads once when a first import fails (Chrome, Firefox and Safari wording)', () => {
		for (const reason of [
			chrome,
			new TypeError('error loading dynamically imported module: http://x/_app/immutable/nodes/0.B.js'),
			new TypeError('Importing a module script failed.')
		]) {
			const b = boot();
			b.reject(reason);
			expect(b.reload, String(reason)).toHaveBeenCalledTimes(1);
		}
	});

	it('reloads at most twice a minute, then again after a minute', () => {
		const storage = memory();
		let t = 1_000_000;
		for (let i = 0; i < 3; i++) boot({ storage, now: () => t }).reject(chrome);
		const third = boot({ storage, now: () => t });
		third.reject(chrome);
		expect(third.reload).not.toHaveBeenCalled();
		t += 61_000;
		const later = boot({ storage, now: () => t });
		later.reject(chrome);
		expect(later.reload).toHaveBeenCalledTimes(1);
	});

	it('leaves a started app alone (a later chunk is the router’s business)', () => {
		const b = boot({ started: true });
		b.reject(chrome);
		expect(b.reload).not.toHaveBeenCalled();
	});

	it('ignores every other rejection', () => {
		const b = boot();
		b.reject(new Error('Network down'));
		b.reject(undefined);
		b.reject('Failed to fetch');
		expect(b.reload).not.toHaveBeenCalled();
	});

	it('does not reload when the count cannot be kept (storage blocked): it could loop', () => {
		const blocked = memory();
		blocked.setItem = () => {
			throw new Error('denied');
		};
		const b = boot({ storage: blocked });
		b.reject(chrome);
		expect(b.reload).not.toHaveBeenCalled();
	});

	// #444: the count is of failed starts in a row. In the phone-width spec's long tab two pages had recovered from a
	// failed start; the third page's failed start then found the count spent and stayed on the error page.
	it('a start that worked clears the count, so earlier pages that recovered leave a later page its retry', () => {
		const storage = memory();
		for (let i = 0; i < 2; i++) {
			const failed = boot({ storage });
			failed.reject(chrome);
			expect(failed.reload).toHaveBeenCalledTimes(1);
			// The reload starts the app: the root layout's onMount says so.
			boot({ storage }).win.qqBootStarted!();
		}
		const later = boot({ storage });
		later.reject(chrome);
		expect(later.reload).toHaveBeenCalledTimes(1);
	});

	it('qqBootStarted marks the app started: a later failing import is left to the router', () => {
		const b = boot();
		b.win.qqBootStarted!();
		expect(b.attributes.has('data-app-started')).toBe(true);
		b.reject(chrome);
		expect(b.reload).not.toHaveBeenCalled();
	});

	it('qqBootStarted works with storage blocked', () => {
		const blocked = memory();
		blocked.removeItem = () => {
			throw new Error('denied');
		};
		const b = boot({ storage: blocked });
		expect(() => b.win.qqBootStarted!()).not.toThrow();
		expect(b.attributes.has('data-app-started')).toBe(true);
	});

	it('qqBootRetry takes a failure SvelteKit caught (handleError) and says whether the page reloads', () => {
		const b = boot();
		expect(b.win.qqBootRetry!(new Error('Network down'))).toBe(false);
		expect(b.reload).not.toHaveBeenCalled();
		expect(b.win.qqBootRetry!(chrome)).toBe(true);
		expect(b.reload).toHaveBeenCalledTimes(1);
		expect(boot({ started: true }).win.qqBootRetry!(chrome)).toBe(false);
	});

	it('one failed start seen twice (handleError, then the rejection) reloads once and counts once', () => {
		const storage = memory();
		const b = boot({ storage });
		expect(b.win.qqBootRetry!(chrome)).toBe(true);
		b.reject(chrome);
		expect(b.reload).toHaveBeenCalledTimes(1);
		expect(JSON.parse(storage.getItem('qinqin.bootRetry')!).n).toBe(1);
	});

	// #786, PR #779's emulator run: a failed root layout import at start ("Failed to fetch dynamically imported module …
	// nodes/0.js"), the page reloaded and every later step passed, yet the check for uncaught page errors failed on
	// it. A rejection the script answers with the reload is handled; leaving it unhandled made the browser report a
	// failure the app had dealt with as an uncaught error (Chromium's "Uncaught (in promise)", DevTools'
	// Runtime.exceptionThrown).
	it('a failed start it reloads is handled: the browser does not report it as uncaught', () => {
		const b = boot();
		const event = b.reject(
			new TypeError('Failed to fetch dynamically imported module: http://x/_app/immutable/nodes/0.D0.js')
		);
		expect(b.reload).toHaveBeenCalledTimes(1);
		expect(event.defaultPrevented).toBe(true);
	});

	it('the same failed start seen again while the page reloads is handled too', () => {
		const b = boot();
		expect(b.win.qqBootRetry!(chrome)).toBe(true);
		expect(b.reject(chrome).defaultPrevented).toBe(true);
		expect(b.reload).toHaveBeenCalledTimes(1);
	});

	it('a rejection it does not answer with a reload stays uncaught (reported as before)', () => {
		// Another error.
		expect(boot().reject(new Error('Network down')).defaultPrevented).toBe(false);
		// The app has started: the router's business.
		expect(boot({ started: true }).reject(chrome).defaultPrevented).toBe(false);
		// The count is spent: no reload, so nothing handled it.
		const storage = memory();
		for (let i = 0; i < 2; i++) boot({ storage }).reject(chrome);
		const spent = boot({ storage });
		expect(spent.reject(chrome).defaultPrevented).toBe(false);
		expect(spent.reload).not.toHaveBeenCalled();
		// Storage blocked: no count, no reload.
		const blocked = memory();
		blocked.setItem = () => {
			throw new Error('denied');
		};
		expect(boot({ storage: blocked }).reject(chrome).defaultPrevented).toBe(false);
	});
});
