import { describe, expect, it, vi } from 'vitest';
import { FakeCacheStorage } from '../../testing/fakeCaches';
import { writePushTexts } from './pushTexts';
import { readShellLanguages, recordShellLanguages } from './shellLanguages';
import { apiOriginOf, shellLists, startWorker, type FetchEv, type SwEv, type SwScope } from './worker';

const ORIGIN = 'https://qinqin.example';

type Listener = (e: never) => void;

function fakeScope(fetchImpl: (req: Request) => Promise<Response>) {
	const listeners = new Map<string, Listener[]>();
	const caches = new FakeCacheStorage();
	const scope: SwScope = {
		addEventListener: ((type: string, l: Listener) => {
			listeners.set(type, [...(listeners.get(type) ?? []), l]);
		}) as SwScope['addEventListener'],
		skipWaiting: vi.fn(async () => {}),
		clients: { claim: vi.fn(async () => {}), matchAll: vi.fn(async () => []), openWindow: vi.fn(async () => null) },
		registration: { showNotification: vi.fn(async () => {}) },
		caches,
		fetch: ((req: Request) => fetchImpl(req)) as SwScope['fetch'],
		location: { origin: ORIGIN }
	};
	const emit = (type: string, event: object) => listeners.get(type)?.forEach((l) => l(event as never));
	return { scope, caches, emit, listeners };
}

function waitable(): { waited: Promise<unknown>[]; ev: SwEv } {
	const waited: Promise<unknown>[] = [];
	return { waited, ev: { waitUntil: (p) => void waited.push(p) } };
}

function fetchEvent(req: Request): {
	ev: FetchEv;
	responded: () => Promise<Response> | undefined;
	kept: Promise<unknown>[];
} {
	let r: Promise<Response> | undefined;
	const kept: Promise<unknown>[] = [];
	return {
		ev: { request: req, waitUntil: (p) => void kept.push(p), respondWith: (p) => void (r = Promise.resolve(p)) },
		responded: () => r,
		kept
	};
}

const config = {
	version: 'v9',
	build: ['/_app/immutable/a.js'],
	files: ['/manifest.webmanifest', '/icons/icon-192.png']
};

describe('startWorker with a fake ServiceWorkerGlobalScope', () => {
	it('install precaches the whole shell and does NOT skip waiting by itself', async () => {
		const { scope, caches, emit } = fakeScope(async (req) => new Response(new URL(req.url).pathname));
		startWorker(scope, config);
		const { waited, ev } = waitable();
		emit('install', ev);
		await Promise.all(waited);
		expect((await caches.open('qinqin-shell-v9')).entries.size).toBe(4);
		expect(scope.skipWaiting).not.toHaveBeenCalled();
	});

	it('install fetches only the catalogues of the languages this device used', async () => {
		const fetched: string[] = [];
		const { scope, caches, emit } = fakeScope(async (req) => {
			fetched.push(new URL(req.url).pathname);
			return new Response(new URL(req.url).pathname, {
				headers: { 'Cache-Control': 'max-age=31536000, immutable' }
			});
		});
		await recordShellLanguages(caches, ['de'], Date.now());
		const de = '/_app/immutable/chunks/de.js';
		const ja = '/_app/immutable/chunks/ja.js';
		startWorker(scope, { ...config, build: [...config.build, de, ja], catalogues: { de, ja } });
		const { waited, ev } = waitable();
		emit('install', ev);
		await Promise.all(waited);
		expect(fetched).toContain(de);
		expect(fetched).not.toContain(ja);
		// The left-out catalogue is still a shell file: fetched once on demand, then kept.
		const shell = await caches.open('qinqin-shell-v9');
		const { ev: fev, responded, kept } = fetchEvent(new Request(`${ORIGIN}${ja}`));
		emit('fetch', fev);
		expect(await (await responded())!.text()).toBe(ja);
		// The copy is written under the event's waitUntil.
		expect(kept).toHaveLength(1);
		await Promise.all(kept);
		expect(shell.entries.has(`${ORIGIN}${ja}`)).toBe(true);
	});

	it('the record of languages survives an update: install and activate leave it', async () => {
		const { scope, caches, emit } = fakeScope(async (req) => new Response(new URL(req.url).pathname));
		await recordShellLanguages(caches, ['ja'], Date.now());
		await caches.open('qinqin-shell-old');
		startWorker(scope, config);
		for (const type of ['install', 'activate']) {
			const { waited, ev } = waitable();
			emit(type, ev);
			await Promise.all(waited);
		}
		expect(await readShellLanguages(caches, Date.now())).toEqual(new Set(['ja']));
		expect(await caches.keys()).not.toContain('qinqin-shell-old');
	});

	it('install keeps English when a used language lacks keys in the new build', async () => {
		const fetched: string[] = [];
		const { scope, caches, emit } = fakeScope(async (req) => {
			fetched.push(new URL(req.url).pathname);
			return new Response('x');
		});
		await recordShellLanguages(caches, ['de'], Date.now());
		const de = '/_app/immutable/chunks/de.js';
		const en = '/_app/immutable/chunks/en.js';
		startWorker(scope, {
			...config,
			build: [...config.build, de, en],
			catalogues: { de, en },
			incompleteCatalogues: ['de']
		});
		const { waited, ev } = waitable();
		emit('install', ev);
		await Promise.all(waited);
		expect(fetched).toEqual(expect.arrayContaining([de, en]));
	});

	it('a language recorded while the new version waited joins its shell at activate', async () => {
		const immutable = { headers: { 'Cache-Control': 'max-age=31536000, immutable' } };
		const { scope, caches, emit } = fakeScope(async (req) => new Response(new URL(req.url).pathname, immutable));
		await recordShellLanguages(caches, ['de'], Date.now());
		const de = '/_app/immutable/chunks/de.js';
		const ja = '/_app/immutable/chunks/ja.js';
		startWorker(scope, { ...config, build: [...config.build, de, ja], catalogues: { de, ja } });
		const install = waitable();
		emit('install', install.ev);
		await Promise.all(install.waited);
		const shell = await caches.open('qinqin-shell-v9');
		expect(shell.entries.has(`${ORIGIN}${ja}`)).toBe(false);
		await recordShellLanguages(caches, ['ja'], Date.now());
		const activate = waitable();
		emit('activate', activate.ev);
		await Promise.all(activate.waited);
		expect(shell.entries.has(`${ORIGIN}${ja}`)).toBe(true);
	});

	it('install keeps the catalogue of the device language too', async () => {
		const fetched: string[] = [];
		const { scope, caches, emit } = fakeScope(async (req) => {
			fetched.push(new URL(req.url).pathname);
			return new Response('x');
		});
		scope.navigator = { languages: ['ja-JP', 'en'] };
		await recordShellLanguages(caches, ['de'], Date.now());
		const de = '/_app/immutable/chunks/de.js';
		const ja = '/_app/immutable/chunks/ja.js';
		const en = '/_app/immutable/chunks/en.js';
		startWorker(scope, { ...config, build: [...config.build, de, ja, en], catalogues: { de, ja, en } });
		const { waited, ev } = waitable();
		emit('install', ev);
		await Promise.all(waited);
		expect(fetched).toEqual(expect.arrayContaining([de, ja]));
		expect(fetched).not.toContain(en);
	});

	it('install precaches every catalogue when no language is recorded', async () => {
		const { scope, caches, emit } = fakeScope(async (req) => new Response(new URL(req.url).pathname));
		const de = '/_app/immutable/chunks/de.js';
		startWorker(scope, { ...config, build: [...config.build, de], catalogues: { de } });
		const { waited, ev } = waitable();
		emit('install', ev);
		await Promise.all(waited);
		expect((await caches.open('qinqin-shell-v9')).entries.has(`${ORIGIN}${de}`)).toBe(true);
	});

	it('activate removes old shells and claims', async () => {
		const { scope, caches, emit } = fakeScope(async () => new Response(''));
		await caches.open('qinqin-shell-old');
		startWorker(scope, config);
		const { waited, ev } = waitable();
		emit('activate', ev);
		await Promise.all(waited);
		expect(await caches.keys()).toEqual([]);
		expect(scope.clients.claim).toHaveBeenCalled();
	});

	it('skipWaiting only on the skip-waiting message', () => {
		const { scope, emit } = fakeScope(async () => new Response(''));
		startWorker(scope, config);
		emit('message', { data: { type: 'noise' } });
		expect(scope.skipWaiting).not.toHaveBeenCalled();
		emit('message', { data: { type: 'skip-waiting' } });
		expect(scope.skipWaiting).toHaveBeenCalledTimes(1);
	});

	it('does not answer bypass requests (the browser handles them)', () => {
		const { scope, emit } = fakeScope(async () => new Response(''));
		startWorker(scope, config);
		for (const req of [
			new Request(`${ORIGIN}/api/admin/users`, { headers: { authorization: 'Bearer t' } }),
			new Request(`${ORIGIN}/api/workspaces`, {
				method: 'POST',
				headers: { authorization: 'Bearer t' },
				body: '{}'
			}),
			new Request(`${ORIGIN}/api/workspaces`),
			new Request('https://other.example/x.js')
		]) {
			const { ev, responded } = fetchEvent(req);
			emit('fetch', ev);
			expect(responded()).toBeUndefined();
		}
	});

	it('answers an allowlisted API read and saves it for that credential only', async () => {
		const { scope, caches, emit } = fakeScope(async () => new Response('[1]', { status: 200 }));
		startWorker(scope, config);
		const { ev, responded } = fetchEvent(
			new Request(`${ORIGIN}/api/workspaces`, { headers: { authorization: 'Bearer t' } })
		);
		emit('fetch', ev);
		expect(await (await responded()!).text()).toBe('[1]');
		const names = await caches.keys();
		expect(names).toHaveLength(1);
		expect(names[0]).toMatch(/^qinqin-api-v1-[0-9a-f]{32}$/);
	});

	it('serves a precached shell file without the network', async () => {
		const fetchMock = vi.fn(async (req: Request) => new Response(new URL(req.url).pathname));
		const { scope, emit } = fakeScope(fetchMock);
		startWorker(scope, config);
		const inst = waitable();
		emit('install', inst.ev);
		await Promise.all(inst.waited);
		fetchMock.mockClear();
		const { ev, responded } = fetchEvent(new Request(`${ORIGIN}/_app/immutable/a.js`));
		emit('fetch', ev);
		expect(await (await responded()!).text()).toBe('/_app/immutable/a.js');
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('shows a push notification through the registration and never fetches', async () => {
		const fetchImpl = vi.fn(async () => new Response('x'));
		const { scope, emit } = fakeScope(fetchImpl);
		startWorker(scope, config);
		const { waited, ev } = waitable();
		emit('push', { ...ev, data: { json: () => ({ v: 1, kind: 'due', count: 2, route: '/study' }) } });
		await Promise.all(waited);
		expect(scope.registration.showNotification).toHaveBeenCalledWith(
			'Time to study',
			expect.objectContaining({ body: '2 cards are due.', tag: 'due', data: { route: '/study' } })
		);
		expect(fetchImpl).not.toHaveBeenCalled();
	});

	it('uses the page-stored texts from the cache for a push', async () => {
		const { scope, caches, emit } = fakeScope(async () => new Response('x'));
		await writePushTexts(caches, {
			locale: 'en',
			messages: { 'settings.reminders.notify.goal.title': 'Stored title' }
		});
		startWorker(scope, config);
		const { waited, ev } = waitable();
		emit('push', { ...ev, data: { json: () => ({ kind: 'goal', count: null }) } });
		await Promise.all(waited);
		expect(scope.registration.showNotification).toHaveBeenCalledWith('Stored title', expect.anything());
	});

	it('a notification click closes it and opens the route in a new window', async () => {
		const { scope, emit } = fakeScope(async () => new Response('x'));
		startWorker(scope, config);
		const { waited, ev } = waitable();
		const close = vi.fn();
		emit('notificationclick', { ...ev, notification: { close, data: { route: '/study' } } });
		await Promise.all(waited);
		expect(close).toHaveBeenCalled();
		expect(scope.clients.openWindow).toHaveBeenCalledWith(`${ORIGIN}/study`);
	});
});

describe('shellLists from $app/manifest', () => {
	it('leaves pdf.js out of the shell (#469): its folder is loaded only when a PDF is opened', () => {
		const { build } = shellLists(
			[
				{ path: '_app/immutable/entry/start.Ab1.js' },
				{ path: '_app/immutable/pdfjs-6-5-438/pdf.min.js' },
				{ path: '_app/immutable/pdfjs-6-5-438/cmaps/UniJIS-UCS2-V.bcmap' }
			],
			[]
		);
		expect(build).toEqual(['/_app/immutable/entry/start.Ab1.js']);
	});
	it('makes the hashed files and the static files root-relative URLs', () => {
		const lists = shellLists(
			[{ path: '_app/immutable/entry/start.Ab1.js' }, { path: '_app/immutable/assets/0.Cd2.css' }],
			[{ path: 'manifest.webmanifest' }, { path: 'icons/icon-192.png' }]
		);
		expect(lists).toEqual({
			build: ['/_app/immutable/entry/start.Ab1.js', '/_app/immutable/assets/0.Cd2.css'],
			files: ['/manifest.webmanifest', '/icons/icon-192.png']
		});
	});
	it('leaves the licence texts and stray .DS_Store files out of the shell, in any case', () => {
		const { files } = shellLists(
			[],
			[
				{ path: 'ARPHICPL.TXT' },
				{ path: 'licences/OFL.txt' },
				{ path: '.DS_Store' },
				{ path: 'icons/.DS_Store' },
				{ path: 'favicon.png' }
			]
		);
		expect(files).toEqual(['/favicon.png']);
	});
	it('keeps a path that already starts with a slash as it is', () => {
		expect(shellLists([{ path: '/_app/immutable/a.js' }], [{ path: '/favicon.png' }])).toEqual({
			build: ['/_app/immutable/a.js'],
			files: ['/favicon.png']
		});
	});
});

describe('apiOriginOf: the server a bundled web app names in the script URL (#456)', () => {
	it('takes an exact http(s) origin other than the own', () => {
		expect(apiOriginOf('?api=http%3A%2F%2F192.168.1.20%3A8080', 'http://localhost')).toBe(
			'http://192.168.1.20:8080'
		);
	});

	it('is null without one, for a bad value, or for the own origin', () => {
		for (const search of [
			'',
			'?x=1',
			'?api=',
			'?api=http%3A%2F%2Fhost%2Fpath',
			'?api=javascript%3Ax',
			'?api=http%3A%2F%2Flocalhost'
		]) {
			expect(apiOriginOf(search, 'http://localhost')).toBeNull();
		}
	});
});
