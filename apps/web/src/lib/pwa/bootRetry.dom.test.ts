// The boot retry (#352, static/boot/retry.js, loaded by app.html): the app's first imports (SvelteKit's entry, the
// root layout) can fail on a busy phone while the service worker answers (the e2e suite saw it under load: a blank page, "Failed to fetch dynamically
// imported module ... entry/app.js"). Nothing else would ever render that page, so the page reloads itself, at most
// twice a minute, and only before the app has started.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { beforeEach, describe, expect, it, vi } from 'vitest';

// A file of its own since #326 (no inline scripts); app.html loads it in <head>.
const script: string | undefined = readFileSync(resolve(__dirname, '../../../static/boot/retry.js'), 'utf8');

type Listener = (event: { reason: unknown }) => void;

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

/** Runs the script with its globals faked; returns a way to fire a rejection and what happened. */
function boot(opts: { storage?: Storage; started?: boolean; now?: () => number } = {}) {
	let listener: Listener | null = null;
	const reload = vi.fn();
	const win = { addEventListener: (type: string, fn: Listener) => (type === 'unhandledrejection' ? (listener = fn) : undefined) };
	const doc = { documentElement: { hasAttribute: (name: string) => name === 'data-app-started' && opts.started === true } };
	const storage = opts.storage ?? memory();
	const date = { now: opts.now ?? (() => 1_000_000) };
	new Function('window', 'document', 'sessionStorage', 'location', 'Date', script!)(win, doc, storage, { reload }, date);
	return {
		reload,
		storage,
		reject: (reason: unknown) => listener?.({ reason }),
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
		for (const reason of [chrome, new TypeError('error loading dynamically imported module: http://x/_app/immutable/nodes/0.B.js'), new TypeError('Importing a module script failed.')]) {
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
});
