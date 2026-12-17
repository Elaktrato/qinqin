import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { FakeCacheStorage } from '../../testing/fakeCaches';
import { classify } from './classify';
import {
	FONT_CACHE,
	FONT_CAP,
	HANZI_CACHE,
	HANZI_CAP,
	OFFLINE_HEADER,
	SAVED_AT_HEADER,
	handleFetch,
	type Deps
} from './strategies';
import { partitionName } from './partition';
import eventsPageFixture from '../../../../../../docs/contracts/events/page.json';
import pullPageFixture from '../../../../../../docs/contracts/sync/pull-page.json';

const ORIGIN = 'https://qinqin.example';
const SHELL = 'qinqin-shell-v1';
const shellUrls = new Set(['/_app/immutable/a.js', '/_app/immutable/chunks/ja.js', '/_app/immutable/chunks/old.js']);

function request(path: string, init: { auth?: string; mode?: string; language?: string } = {}): Request {
	const headers: Record<string, string> = {};
	if (init.auth) headers.authorization = init.auth;
	if (init.language) headers['x-qinqin-interface-language'] = init.language;
	const req = new Request(ORIGIN + path, { headers });
	if (init.mode === 'navigate') Object.defineProperty(req, 'mode', { value: 'navigate' });
	return req;
}

function json(body: unknown, status = 200): Response {
	return new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } });
}

let caches: FakeCacheStorage;
let fetchMock: ReturnType<typeof vi.fn>;
let now = Date.parse('2026-11-16T14:02:00Z');

function deps(): Deps {
	return {
		caches,
		fetch: fetchMock as unknown as Deps['fetch'],
		digest: (auth) => partitionName(auth),
		now: () => now,
		shellCache: SHELL,
		origin: ORIGIN,
		timeouts: { navigate: 4000, api: 8000 }
	};
}

async function run(req: Request): Promise<Response> {
	const kind = classify(req, { origin: ORIGIN, shellUrls });
	expect(kind).not.toBe('bypass');
	return handleFetch(kind as Exclude<typeof kind, 'bypass'>, req, deps());
}

beforeEach(() => {
	caches = new FakeCacheStorage();
	fetchMock = vi.fn();
	vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
});
afterEach(() => vi.useRealTimers());

describe('api: the lookup history never reaches Cache Storage (#72)', () => {
	it('a saved pull holds no lookups rows and a saved event log no lookup events; the live answers are whole', async () => {
		const pull = {
			format: 2,
			collections: {
				rows: [
					{ key: 'lookups', data: { items: [{ entryId: 5 }] } },
					{ key: 'known:5', data: {} }
				]
			}
		};
		fetchMock.mockResolvedValueOnce(json(pull));
		const live = await run(request('/api/sync/pull?v=2&collections=rows&workspace=3', { auth: 'Bearer a' }));
		expect((await live.json()).collections.rows).toHaveLength(2);
		const evs = [
			{ id: '1', type: 'lookup', payload: { query: 'ma' } },
			{ id: '2', type: 'review' }
		];
		fetchMock.mockResolvedValueOnce(json(evs));
		const liveEvents = await run(
			request('/api/events?since=1970-01-01T00:00:00Z&workspace=3', { auth: 'Bearer a' })
		);
		expect(await liveEvents.json()).toHaveLength(2);
		const cache = await caches.open(await partitionName('Bearer a'));
		const saved = [...cache.entries.values()];
		const texts = await Promise.all(saved.map((r) => r.clone().text()));
		expect(texts).toHaveLength(2);
		expect(texts.join('\n')).not.toContain('lookups');
		expect(texts.join('\n')).not.toContain('"lookup"');
		expect(texts.join('\n')).toContain('known:5');
		expect(texts.join('\n')).toContain('review');
	});
});

describe('api: an entry is kept per interface language', () => {
	it("a language's own copy answers it; a copy in another language replaces it and answers while offline", async () => {
		const cache = await caches.open(await partitionName('Bearer a'));
		fetchMock.mockResolvedValueOnce(json({ id: 7, meaning: 'school' }));
		await run(request('/api/entries/7', { auth: 'Bearer a', language: 'en' }));
		fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));
		const en = await run(request('/api/entries/7', { auth: 'Bearer a', language: 'en' }));
		expect(en.headers.get(OFFLINE_HEADER)).toBe('1');
		expect((await en.json()).meaning).toBe('school');
		// The interface language changed while offline: the English copy still answers.
		fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));
		const offlineEs = await run(request('/api/entries/7', { auth: 'Bearer a', language: 'es' }));
		expect(offlineEs.headers.get(OFFLINE_HEADER)).toBe('1');
		expect((await offlineEs.json()).meaning).toBe('school');
		// Online again: the Spanish copy replaces the English one (one copy per entry).
		fetchMock.mockResolvedValueOnce(json({ id: 7, meaning: 'escuela' }));
		await run(request('/api/entries/7', { auth: 'Bearer a', language: 'es' }));
		expect([...cache.entries.keys()]).toEqual([`${ORIGIN}/api/entries/7?_interfaceLanguage=es`]);
		fetchMock.mockRejectedValue(new TypeError('Failed to fetch'));
		const es = await run(request('/api/entries/7', { auth: 'Bearer a', language: 'es' }));
		expect((await es.json()).meaning).toBe('escuela');
		const backToEn = await run(request('/api/entries/7', { auth: 'Bearer a', language: 'en' }));
		expect((await backToEn.json()).meaning).toBe('escuela');
		// Another entry's copy never answers.
		await expect(run(request('/api/entries/70', { auth: 'Bearer a', language: 'en' }))).rejects.toThrow();
	});
});

describe('api: an entry saved before it was kept per language', () => {
	it('answers for any language until the language copy replaces it, then is gone', async () => {
		const cache = await caches.open(await partitionName('Bearer a'));
		// An older worker kept the entry under its plain key.
		fetchMock.mockResolvedValueOnce(json({ id: 7, meaning: 'school' }));
		await run(request('/api/entries/7', { auth: 'Bearer a' }));
		expect([...cache.entries.keys()]).toEqual([`${ORIGIN}/api/entries/7`]);
		fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));
		const old = await run(request('/api/entries/7', { auth: 'Bearer a', language: 'es' }));
		expect(old.headers.get(OFFLINE_HEADER)).toBe('1');
		expect((await old.json()).meaning).toBe('school');
		fetchMock.mockResolvedValueOnce(json({ id: 7, meaning: 'escuela' }));
		await run(request('/api/entries/7', { auth: 'Bearer a', language: 'es' }));
		expect([...cache.entries.keys()]).toEqual([`${ORIGIN}/api/entries/7?_interfaceLanguage=es`]);
		fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));
		const es = await run(request('/api/entries/7', { auth: 'Bearer a', language: 'es' }));
		expect((await es.json()).meaning).toBe('escuela');
	});
});

describe('api: network-first, partitioned by credential', () => {
	const URL1 = '/api/workspaces';

	it('stores a 200 in the partition of the requesting credential and returns it', async () => {
		fetchMock.mockResolvedValue(json([{ id: 1 }]));
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(res.status).toBe(200);
		expect(res.headers.get(OFFLINE_HEADER)).toBeNull();
		expect(await res.json()).toEqual([{ id: 1 }]);
		const name = await partitionName('Bearer a');
		expect([...(await caches.keys())]).toEqual([name]);
		expect((await caches.open(name)).entries.size).toBe(1);
	});

	it('serves the saved copy on a network error, marked offline with its save time', async () => {
		fetchMock.mockResolvedValueOnce(json([{ id: 1 }]));
		await run(request(URL1, { auth: 'Bearer a' }));
		fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));
		now += 60_000;
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(res.status).toBe(200);
		expect(res.headers.get(OFFLINE_HEADER)).toBe('1');
		expect(res.headers.get(SAVED_AT_HEADER)).toBe('2026-11-16T14:02:00.000Z');
		expect(await res.json()).toEqual([{ id: 1 }]);
	});

	it('rethrows the network error when nothing is saved', async () => {
		fetchMock.mockRejectedValue(new TypeError('Failed to fetch'));
		await expect(run(request(URL1, { auth: 'Bearer a' }))).rejects.toThrow('Failed to fetch');
	});

	it.each([502, 503, 504])('falls back to the saved copy on %i', async (status) => {
		fetchMock.mockResolvedValueOnce(json(['saved']));
		await run(request(URL1, { auth: 'Bearer a' }));
		fetchMock.mockResolvedValueOnce(new Response('bad gateway', { status }));
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(res.headers.get(OFFLINE_HEADER)).toBe('1');
		expect(await res.json()).toEqual(['saved']);
	});

	it('passes a 5xx through when nothing is saved', async () => {
		fetchMock.mockResolvedValue(new Response('down', { status: 503 }));
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(res.status).toBe(503);
	});

	it('a 404 and a 403 are the truth, never replaced by saved data', async () => {
		fetchMock.mockResolvedValueOnce(json(['saved']));
		await run(request(URL1, { auth: 'Bearer a' }));
		for (const status of [404, 403, 500]) {
			fetchMock.mockResolvedValueOnce(new Response('no', { status }));
			expect((await run(request(URL1, { auth: 'Bearer a' }))).status).toBe(status);
		}
		const cache = await caches.open(await partitionName('Bearer a'));
		expect(cache.entries.size).toBe(1);
	});

	it('does not store a response that says no-store, but still returns it', async () => {
		fetchMock.mockResolvedValue(
			new Response('["secret"]', { status: 200, headers: { 'cache-control': 'private, No-Store' } })
		);
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(await res.json()).toEqual(['secret']);
		expect((await (await caches.open(await partitionName('Bearer a'))).keys()).length).toBe(0);
	});

	it('only stores 200 responses', async () => {
		fetchMock.mockResolvedValue(new Response(null, { status: 204 }));
		await run(request(URL1, { auth: 'Bearer a' }));
		const cache = await caches.open(await partitionName('Bearer a'));
		expect(cache.entries.size).toBe(0);
	});

	it('a 401 deletes the partition and is returned (a revoked session keeps nothing)', async () => {
		fetchMock.mockResolvedValueOnce(json(['saved']));
		await run(request(URL1, { auth: 'Bearer a' }));
		fetchMock.mockResolvedValueOnce(new Response('unauthorized', { status: 401 }));
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(res.status).toBe(401);
		expect(await caches.keys()).toEqual([]);
	});

	it('a restricted session (403 body) is passed through, nothing replaced', async () => {
		fetchMock.mockResolvedValueOnce(json(['saved']));
		await run(request(URL1, { auth: 'Bearer a' }));
		fetchMock.mockResolvedValueOnce(json({ error: 'password_change_required' }, 403));
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(res.status).toBe(403);
	});

	it("two credentials get two partitions and never see each other's entries", async () => {
		fetchMock.mockResolvedValueOnce(json(['of-a']));
		await run(request(URL1, { auth: 'Bearer a' }));
		fetchMock.mockRejectedValueOnce(new TypeError('offline'));
		await expect(run(request(URL1, { auth: 'Bearer b' }))).rejects.toThrow();
		fetchMock.mockResolvedValueOnce(json(['of-b']));
		await run(request(URL1, { auth: 'Bearer b' }));
		fetchMock.mockRejectedValue(new TypeError('offline'));
		expect(await (await run(request(URL1, { auth: 'Bearer a' }))).json()).toEqual(['of-a']);
		expect(await (await run(request(URL1, { auth: 'Bearer b' }))).json()).toEqual(['of-b']);
		expect((await caches.keys()).length).toBe(2);
	});

	it('a walk of event log pages is served offline page by page (#110)', async () => {
		const first = '/api/events?limit=2000&since=1970-01-01T00%3A00%3A00Z&workspace=2';
		const second = '/api/events?page=e1.k&workspace=2';
		const p1 = {
			events: [
				{ id: '1', type: 'review' },
				{ id: '2', type: 'lookup' }
			],
			more: true,
			next: 'e1.k'
		};
		const p2 = { events: [{ id: '3', type: 'review' }], more: false, next: null };
		fetchMock.mockResolvedValueOnce(json(p1)).mockResolvedValueOnce(json(p2));
		await run(request(first, { auth: 'Bearer a' }));
		await run(request(second, { auth: 'Bearer a' }));
		fetchMock.mockRejectedValue(new TypeError('offline'));
		const o1 = await run(request(first, { auth: 'Bearer a' }));
		expect(o1.headers.get(OFFLINE_HEADER)).toBe('1');
		expect(await o1.json()).toEqual({ events: [{ id: '1', type: 'review' }], more: true, next: 'e1.k' });
		const o2 = await run(request(second, { auth: 'Bearer a' }));
		expect(await o2.json()).toEqual(p2);
	});

	// The headers the server really sends with a page (the contracts pin them): a page
	// that says no-store is never saved, and offline study would have no data.
	function withServerHeaders(body: unknown, cacheControl: string): Response {
		return new Response(JSON.stringify(body), {
			status: 200,
			headers: { 'content-type': 'application/json', 'cache-control': cacheControl }
		});
	}

	it("event log pages with the server's Cache-Control are saved and served offline (#110)", async () => {
		const first = '/api/events?limit=2000&since=1970-01-01T00%3A00%3A00Z&workspace=2';
		const second = '/api/events?page=e1.k&workspace=2';
		const p1 = { events: [{ id: '1', type: 'review' }], more: true, next: 'e1.k' };
		const p2 = { events: [{ id: '2', type: 'review' }], more: false, next: null };
		fetchMock
			.mockResolvedValueOnce(withServerHeaders(p1, eventsPageFixture.cacheControl))
			.mockResolvedValueOnce(withServerHeaders(p2, eventsPageFixture.cacheControl));
		await run(request(first, { auth: 'Bearer a' }));
		await run(request(second, { auth: 'Bearer a' }));
		fetchMock.mockRejectedValue(new TypeError('offline'));
		expect(await (await run(request(first, { auth: 'Bearer a' }))).json()).toEqual(p1);
		expect(await (await run(request(second, { auth: 'Bearer a' }))).json()).toEqual(p2);
	});

	it("pull v2 pages with the server's Cache-Control are saved and served offline", async () => {
		const first = '/api/sync/pull?collections=rows&tombstones=1&v=2&workspace=3';
		const second = '/api/sync/pull?page=p2.abc&v=2';
		const p1 = { format: 2, collections: { rows: [] }, more: true, next: 'p2.abc', cursor: null };
		const p2 = { format: 2, collections: { rows: [] }, more: false, next: null, cursor: 'c2.x' };
		fetchMock
			.mockResolvedValueOnce(withServerHeaders(p1, pullPageFixture.cacheControl))
			.mockResolvedValueOnce(withServerHeaders(p2, pullPageFixture.cacheControl));
		await run(request(first, { auth: 'Bearer a' }));
		await run(request(second, { auth: 'Bearer a' }));
		fetchMock.mockRejectedValue(new TypeError('offline'));
		expect(await (await run(request(first, { auth: 'Bearer a' }))).json()).toEqual(p1);
		expect(await (await run(request(second, { auth: 'Bearer a' }))).json()).toEqual(p2);
	});

	it('query order does not matter for the saved copy', async () => {
		fetchMock.mockResolvedValueOnce(json(['events']));
		await run(request('/api/events?workspace=2&since=1970-01-01T00:00:00Z', { auth: 'Bearer a' }));
		fetchMock.mockRejectedValue(new TypeError('offline'));
		const res = await run(request('/api/events?since=1970-01-01T00:00:00Z&workspace=2', { auth: 'Bearer a' }));
		expect(res.headers.get(OFFLINE_HEADER)).toBe('1');
	});

	it('after the timeout a saved copy is served; without one the slow network wins', async () => {
		fetchMock.mockResolvedValueOnce(json(['saved']));
		await run(request(URL1, { auth: 'Bearer a' }));

		fetchMock.mockImplementationOnce(() => new Promise(() => {}));
		const before = fetchMock.mock.calls.length;
		const slow = run(request(URL1, { auth: 'Bearer a' }));
		await vi.waitFor(() => expect(fetchMock.mock.calls.length).toBe(before + 1)); // the request has started
		await vi.advanceTimersByTimeAsync(8001);
		expect((await slow).headers.get(OFFLINE_HEADER)).toBe('1');

		let resolve: (r: Response) => void = () => {};
		fetchMock.mockImplementationOnce(() => new Promise<Response>((r) => (resolve = r)));
		const noCopy = run(request('/api/languages', { auth: 'Bearer a' }));
		await vi.waitFor(() => expect(fetchMock.mock.calls.length).toBe(3));
		await vi.advanceTimersByTimeAsync(20_000);
		resolve(json(['late']));
		expect(await (await noCopy).json()).toEqual(['late']);
	});

	it('a full cache (QuotaExceededError) still returns the response', async () => {
		const cache = await caches.open(await partitionName('Bearer a'));
		cache.putError = new DOMException('full', 'QuotaExceededError');
		fetchMock.mockResolvedValue(json(['x']));
		const res = await run(request(URL1, { auth: 'Bearer a' }));
		expect(await res.json()).toEqual(['x']);
	});
});

describe('navigate', () => {
	it('uses the network when it answers', async () => {
		fetchMock.mockResolvedValue(new Response('<html>net</html>', { headers: { 'content-type': 'text/html' } }));
		const res = await run(request('/study', { mode: 'navigate' }));
		expect(await res.text()).toBe('<html>net</html>');
	});

	it("an app route opens the precached / at once, without the network (#485: the app's start never waits for it)", async () => {
		await (await caches.open(SHELL)).put(ORIGIN + '/', new Response('<html>shell</html>'));
		fetchMock.mockImplementation(() => new Promise(() => {}));
		for (const path of ['/', '/study', '/stats/plan', '/entry/12?x=1']) {
			expect(await (await run(request(path, { mode: 'navigate' }))).text(), path).toBe('<html>shell</html>');
		}
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('a file or a server route is still asked of the network first, the precached / its fallback', async () => {
		await (await caches.open(SHELL)).put(ORIGIN + '/', new Response('<html>shell</html>'));
		fetchMock.mockImplementation(async () => new Response('licences'));
		for (const path of [
			'/third-party-licenses.txt',
			'/healthz',
			'/hanzi/U4E00.json',
			'/fonts/a',
			'/boot/retry.js',
			'/service-worker.js'
		]) {
			expect(await (await run(request(path, { mode: 'navigate' }))).text(), path).toBe('licences');
		}
		fetchMock.mockRejectedValueOnce(new TypeError('offline'));
		expect(await (await run(request('/notes.txt', { mode: 'navigate' }))).text()).toBe('<html>shell</html>');
		fetchMock.mockResolvedValueOnce(new Response('x', { status: 503 }));
		expect(await (await run(request('/notes.txt', { mode: 'navigate' }))).text()).toBe('<html>shell</html>');
		fetchMock.mockImplementationOnce(() => new Promise(() => {}));
		const before = fetchMock.mock.calls.length;
		const slow = run(request('/notes.txt', { mode: 'navigate' }));
		await vi.waitFor(() => expect(fetchMock.mock.calls.length).toBe(before + 1));
		await vi.advanceTimersByTimeAsync(4001);
		expect(await (await slow).text()).toBe('<html>shell</html>');
	});

	it('without a precached shell an app route goes to the network', async () => {
		fetchMock.mockResolvedValue(new Response('<html>net</html>'));
		expect(await (await run(request('/study', { mode: 'navigate' }))).text()).toBe('<html>net</html>');
	});

	it('a 404 or 500 page is shown as is', async () => {
		await (await caches.open(SHELL)).put(ORIGIN + '/', new Response('shell'));
		fetchMock.mockResolvedValue(new Response('boom', { status: 500 }));
		expect((await run(request('/x.txt', { mode: 'navigate' }))).status).toBe(500);
	});

	it('never stores a navigation or reads an API partition', async () => {
		fetchMock.mockResolvedValue(new Response('<html/>'));
		await run(request('/study', { mode: 'navigate' }));
		expect(await caches.keys()).toEqual([]);
	});
});

describe('shell', () => {
	it('is cache-first from the versioned shell cache', async () => {
		await (await caches.open(SHELL)).put(ORIGIN + '/_app/immutable/a.js', new Response('code'));
		const res = await run(request('/_app/immutable/a.js'));
		expect(await res.text()).toBe('code');
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('goes to the network on a miss, and keeps only a content-hashed file', async () => {
		fetchMock.mockResolvedValue(new Response('net'));
		expect(await (await run(request('/icons/icon-192.png'))).text()).toBe('net');
		expect((await caches.open(SHELL)).entries.size).toBe(0);
		// A server newer than this worker answers an unknown hashed path with the SPA entry: not kept.
		fetchMock.mockResolvedValue(new Response('<html>spa</html>'));
		await run(request('/_app/immutable/chunks/ja.js'));
		expect((await caches.open(SHELL)).entries.size).toBe(0);
		fetchMock.mockClear();
		fetchMock.mockResolvedValue(
			new Response('catalogue', { headers: { 'Cache-Control': 'public, max-age=31536000, immutable' } })
		);
		expect(await (await run(request('/_app/immutable/chunks/ja.js'))).text()).toBe('catalogue');
		expect(await (await run(request('/_app/immutable/chunks/ja.js'))).text()).toBe('catalogue');
		expect(fetchMock).toHaveBeenCalledTimes(1);
		fetchMock.mockResolvedValue(new Response('gone', { status: 404 }));
		await run(request('/_app/immutable/chunks/old.js'));
		expect([...(await caches.open(SHELL)).entries.keys()]).toEqual([ORIGIN + '/_app/immutable/chunks/ja.js']);
	});
});

describe('hanzi', () => {
	it('is cache-first and stored on demand', async () => {
		fetchMock.mockResolvedValue(json({ strokes: [] }));
		await run(request('/hanzi/U732B.json'));
		expect(fetchMock).toHaveBeenCalledTimes(1);
		await run(request('/hanzi/U732B.json'));
		expect(fetchMock).toHaveBeenCalledTimes(1);
		expect((await caches.open(HANZI_CACHE)).entries.size).toBe(1);
	});

	it('caps the cache by deleting the oldest entries', async () => {
		const cache = await caches.open(HANZI_CACHE);
		for (let i = 0; i < HANZI_CAP; i++)
			await cache.put(`${ORIGIN}/hanzi/U${(0x4e00 + i).toString(16).toUpperCase()}.json`, new Response('{}'));
		fetchMock.mockResolvedValue(json({}));
		await run(request('/hanzi/UFFFF.json'));
		expect(cache.entries.size).toBe(HANZI_CAP);
		expect(cache.entries.has(`${ORIGIN}/hanzi/U4E00.json`)).toBe(false);
		expect(cache.entries.has(`${ORIGIN}/hanzi/UFFFF.json`)).toBe(true);
	});

	it('keeps the shapes of each language apart: the language is part of the cache key, other parameters are not', async () => {
		const cache = await caches.open(HANZI_CACHE);
		fetchMock.mockImplementation(async (req: Request) => json({ lang: new URL(req.url).searchParams.get('lang') }));
		await run(request('/hanzi/U6D77.json'));
		await run(request('/hanzi/U6D77.json?lang=ja'));
		expect(fetchMock).toHaveBeenCalledTimes(2);
		expect([...cache.entries.keys()].sort()).toEqual([
			`${ORIGIN}/hanzi/U6D77.json`,
			`${ORIGIN}/hanzi/U6D77.json?lang=ja`
		]);
		// Served from the cache the second time, each its own data.
		expect(await (await run(request('/hanzi/U6D77.json?lang=ja'))).json()).toEqual({ lang: 'ja' });
		expect(await (await run(request('/hanzi/U6D77.json'))).json()).toEqual({ lang: null });
		expect(fetchMock).toHaveBeenCalledTimes(2);
		// Another parameter makes no new entry, and a malformed language is not part of the key (it falls back to the plain one).
		await run(request('/hanzi/U6D77.json?lang=ja&v=2'));
		await run(request('/hanzi/U6D77.json?lang=JA'));
		expect(fetchMock).toHaveBeenCalledTimes(2);
		expect(cache.entries.size).toBe(2);
	});

	it('does not store a failed fetch', async () => {
		fetchMock.mockResolvedValue(new Response('nope', { status: 404 }));
		await run(request('/hanzi/U1.json'));
		expect((await caches.open(HANZI_CACHE)).entries.size).toBe(0);
	});
});

describe('font', () => {
	const slice = (n: number) => `/fonts/${n.toString(16).padStart(64, '0')}.woff2`;
	const woff2 = () => new Response('wOF2…', { headers: { 'content-type': 'font/woff2' } });

	it('is cache-first from one shared cache, whoever asks (content-addressed and public)', async () => {
		expect(FONT_CACHE).toBe('qinqin-fonts-v1');
		fetchMock.mockResolvedValue(woff2());
		await run(request(slice(1)));
		const res = await run(request(slice(1), { auth: 'Bearer other' }));
		expect(await res.text()).toBe('wOF2…');
		expect(fetchMock).toHaveBeenCalledTimes(1);
		expect((await caches.open(FONT_CACHE)).entries.size).toBe(1);
		expect(await caches.keys()).toEqual([FONT_CACHE]);
	});

	it('caps the cache at 4,000 slices by deleting the oldest', async () => {
		expect(FONT_CAP).toBe(4000);
		const cache = await caches.open(FONT_CACHE);
		for (let i = 1; i <= FONT_CAP; i++) await cache.put(ORIGIN + slice(i), woff2());
		fetchMock.mockResolvedValue(woff2());
		await run(request(slice(FONT_CAP + 1)));
		expect(cache.entries.size).toBe(FONT_CAP);
		expect(cache.entries.has(ORIGIN + slice(1))).toBe(false);
		expect(cache.entries.has(ORIGIN + slice(FONT_CAP + 1))).toBe(true);
	});

	it('does not store a failed fetch (an uninstalled pack answers 404)', async () => {
		fetchMock.mockResolvedValue(new Response('nope', { status: 404 }));
		expect((await run(request(slice(2)))).status).toBe(404);
		expect((await caches.open(FONT_CACHE)).entries.size).toBe(0);
	});
});

describe('session cookie partitions (#377)', () => {
	const K1 = 'a'.repeat(32);
	const K2 = 'b'.repeat(32);
	function keyed(key: string): Request {
		return new Request(ORIGIN + '/api/workspaces', { headers: { 'x-qinqin-csrf': key } });
	}

	it('a cookie session is partitioned by its key, as the page names it', async () => {
		fetchMock.mockResolvedValueOnce(json(['of-1']));
		await run(keyed(K1));
		expect(await caches.keys()).toEqual([await partitionName(`Session ${K1}`)]);
		fetchMock.mockRejectedValue(new TypeError('offline'));
		expect(await (await run(keyed(K1))).json()).toEqual(['of-1']);
		await expect(run(keyed(K2))).rejects.toThrow();
	});

	it('a signed-out request ("-", or a key of the wrong shape) is never stored', () => {
		for (const key of ['-', '', 'A'.repeat(32), 'a'.repeat(31), 'a'.repeat(64)]) {
			expect(classify(keyed(key), { origin: ORIGIN, shellUrls })).toBe('bypass');
		}
	});
});
