import { describe, expect, it, vi } from 'vitest';
import { FakeCacheStorage } from '../../testing/fakeCaches';
import { onActivate, onInstall, onMessage, shellCacheName } from './lifecycle';

const ORIGIN = 'https://qinqin.example';

/** A hashed file as the server answers it (webdist: cached for a year as immutable). */
const hashed = (body: string) =>
	new Response(body, { headers: { 'Cache-Control': 'public, max-age=31536000, immutable' } });

function okFetch() {
	return vi.fn<(req: Request) => Promise<Response>>(
		async (req) => new Response(`body of ${new URL(req.url).pathname}`)
	);
}

describe('onInstall', () => {
	it('precaches every shell URL plus / into the versioned cache, bypassing the HTTP cache', async () => {
		const caches = new FakeCacheStorage();
		const fetchMock = okFetch();
		await onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v7', [
			'/_app/immutable/a.js',
			'/manifest.webmanifest'
		]);
		const cache = await caches.open(shellCacheName('v7'));
		expect([...cache.entries.keys()].sort()).toEqual(
			[`${ORIGIN}/`, `${ORIGIN}/_app/immutable/a.js`, `${ORIGIN}/manifest.webmanifest`].sort()
		);
		for (const [req] of fetchMock.mock.calls) expect((req as Request).cache).toBe('reload');
	});

	it('does not duplicate / when the list already has it', async () => {
		const caches = new FakeCacheStorage();
		await onInstall({ caches, fetch: okFetch(), origin: ORIGIN }, 'v1', ['/', '/a.js']);
		expect((await caches.open(shellCacheName('v1'))).entries.size).toBe(2);
	});

	it('a failed precache rejects install and leaves no half-filled cache behind', async () => {
		const caches = new FakeCacheStorage();
		const fetchMock = vi.fn(async (req: Request) =>
			new URL(req.url).pathname === '/b.js' ? new Response('gone', { status: 404 }) : new Response('ok')
		);
		await expect(onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', ['/a.js', '/b.js'])).rejects.toThrow(
			/b\.js/
		);
		expect(await caches.keys()).toEqual([]);
	});

	it('a network error rejects install too', async () => {
		const caches = new FakeCacheStorage();
		const fetchMock = vi.fn(async () => {
			throw new TypeError('offline');
		});
		await expect(onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', ['/a.js'])).rejects.toThrow();
	});
});

describe('onInstall on an update (an older shell cache exists)', () => {
	const OLD = shellCacheName('v1');
	const NEW = shellCacheName('v2');

	async function seedOld(caches: FakeCacheStorage, paths: readonly string[]) {
		const old = await caches.open(OLD);
		for (const p of paths) await old.put(`${ORIGIN}${p}`, hashed(`old ${p}`));
		return old;
	}

	const fetched = (fetchMock: ReturnType<typeof okFetch>) =>
		fetchMock.mock.calls.map(([req]) => new URL((req as Request).url).pathname).sort();

	it('copies content-hashed files the old shell holds and fetches only the new ones', async () => {
		const caches = new FakeCacheStorage();
		await seedOld(caches, ['/_app/immutable/kept.js', '/_app/immutable/old-only.js']);
		const fetchMock = okFetch();
		await onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', [
			'/_app/immutable/kept.js',
			'/_app/immutable/changed.js'
		]);
		expect(fetched(fetchMock)).toEqual(['/', '/_app/immutable/changed.js']);
		const cache = await caches.open(NEW);
		expect(await (await cache.match(`${ORIGIN}/_app/immutable/kept.js`))?.text()).toBe(
			'old /_app/immutable/kept.js'
		);
		expect(await (await cache.match(`${ORIGIN}/_app/immutable/changed.js`))?.text()).toBe(
			'body of /_app/immutable/changed.js'
		);
		expect([...cache.entries.keys()].sort()).toEqual(
			[`${ORIGIN}/`, `${ORIGIN}/_app/immutable/changed.js`, `${ORIGIN}/_app/immutable/kept.js`].sort()
		);
		// The old shell is left to onActivate.
		expect((await caches.keys()).sort()).toEqual([OLD, NEW].sort());
	});

	it('always refetches / and files without a content hash, even when the old shell holds them', async () => {
		const caches = new FakeCacheStorage();
		await seedOld(caches, ['/', '/manifest.webmanifest', '/_app/version.json', '/icons/icon.png']);
		const fetchMock = okFetch();
		await onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', [
			'/manifest.webmanifest',
			'/_app/version.json',
			'/icons/icon.png'
		]);
		expect(fetched(fetchMock)).toEqual(['/', '/_app/version.json', '/icons/icon.png', '/manifest.webmanifest']);
		for (const [req] of fetchMock.mock.calls) expect((req as Request).cache).toBe('reload');
		const cache = await caches.open(NEW);
		expect(await (await cache.match(`${ORIGIN}/manifest.webmanifest`))?.text()).toBe(
			'body of /manifest.webmanifest'
		);
	});

	it('does not copy from caches that are not shells, nor from its own leftover cache', async () => {
		const caches = new FakeCacheStorage();
		const stray = await caches.open('qinqin-api-v1-abc');
		await stray.put(`${ORIGIN}/_app/immutable/a.js`, hashed('api copy'));
		const own = await caches.open(NEW);
		await own.put(`${ORIGIN}/_app/immutable/a.js`, hashed('half-filled'));
		const fetchMock = okFetch();
		await onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', ['/_app/immutable/a.js']);
		expect(fetched(fetchMock)).toEqual(['/', '/_app/immutable/a.js']);
	});

	it('prefers the newest older shell and falls through to earlier ones', async () => {
		const caches = new FakeCacheStorage();
		const oldest = await caches.open(shellCacheName('v0'));
		await oldest.put(`${ORIGIN}/_app/immutable/a.js`, hashed('from v0'));
		await oldest.put(`${ORIGIN}/_app/immutable/b.js`, hashed('from v0'));
		const newer = await caches.open(OLD);
		await newer.put(`${ORIGIN}/_app/immutable/a.js`, hashed('from v1'));
		const fetchMock = okFetch();
		await onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', [
			'/_app/immutable/a.js',
			'/_app/immutable/b.js'
		]);
		expect(fetched(fetchMock)).toEqual(['/']);
		const cache = await caches.open(NEW);
		expect(await (await cache.match(`${ORIGIN}/_app/immutable/a.js`))?.text()).toBe('from v1');
		expect(await (await cache.match(`${ORIGIN}/_app/immutable/b.js`))?.text()).toBe('from v0');
	});

	it('refetches an old copy the server did not mark immutable (an unknown path answered with the SPA entry)', async () => {
		const caches = new FakeCacheStorage();
		const old = await caches.open(OLD);
		await old.put(
			`${ORIGIN}/_app/immutable/a.js`,
			new Response('<!doctype html>', { headers: { 'Cache-Control': 'no-store' } })
		);
		await old.put(`${ORIGIN}/_app/immutable/b.js`, new Response('no header'));
		const fetchMock = okFetch();
		await onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', [
			'/_app/immutable/a.js',
			'/_app/immutable/b.js'
		]);
		expect(fetched(fetchMock)).toEqual(['/', '/_app/immutable/a.js', '/_app/immutable/b.js']);
		const cache = await caches.open(NEW);
		expect(await (await cache.match(`${ORIGIN}/_app/immutable/a.js`))?.text()).toBe('body of /_app/immutable/a.js');
	});

	it('treats an unreadable old cache as a miss and fetches', async () => {
		const caches = new FakeCacheStorage();
		const old = await seedOld(caches, ['/_app/immutable/a.js']);
		old.match = async () => {
			throw new Error('broken');
		};
		const fetchMock = okFetch();
		await onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', ['/_app/immutable/a.js']);
		expect(fetched(fetchMock)).toEqual(['/', '/_app/immutable/a.js']);
	});

	it('a failed fetch still rejects install, removes the new cache and keeps the old shell intact', async () => {
		const caches = new FakeCacheStorage();
		await seedOld(caches, ['/_app/immutable/kept.js']);
		const fetchMock = vi.fn(async (req: Request) =>
			new URL(req.url).pathname === '/_app/immutable/new.js'
				? new Response('gone', { status: 404 })
				: new Response('ok')
		);
		await expect(
			onInstall({ caches, fetch: fetchMock, origin: ORIGIN }, 'v2', [
				'/_app/immutable/kept.js',
				'/_app/immutable/new.js'
			])
		).rejects.toThrow(/new\.js/);
		expect(await caches.keys()).toEqual([OLD]);
		expect((await caches.open(OLD)).entries.size).toBe(1);
	});

	it('a failed write of a copied file rejects install too', async () => {
		const caches = new FakeCacheStorage();
		await seedOld(caches, ['/_app/immutable/kept.js']);
		const original = caches.open.bind(caches);
		caches.open = async (name: string) => {
			const c = await original(name);
			if (name === NEW) c.putError = new Error('quota');
			return c;
		};
		await expect(
			onInstall({ caches, fetch: okFetch(), origin: ORIGIN }, 'v2', ['/_app/immutable/kept.js'])
		).rejects.toThrow(/quota/);
		expect(await caches.keys()).toEqual([OLD]);
	});
});

describe('onActivate', () => {
	it('keeps the current shell, hanzi, fonts and the current API partitions; removes old generations; claims', async () => {
		const caches = new FakeCacheStorage();
		for (const name of [
			'qinqin-shell-old',
			'qinqin-shell-v7',
			'qinqin-api-v1-abc',
			'qinqin-api-v0-legacy',
			'qinqin-api-v2-future',
			'qinqin-hanzi-v1',
			'qinqin-fonts-v1',
			'unrelated'
		]) {
			await caches.open(name);
		}
		const claim = vi.fn(async () => {});
		await onActivate({ caches, claim }, 'v7');
		expect((await caches.keys()).sort()).toEqual([
			'qinqin-api-v1-abc',
			'qinqin-api-v2-future',
			'qinqin-fonts-v1',
			'qinqin-hanzi-v1',
			'qinqin-shell-v7',
			'unrelated'
		]);
		expect(claim).toHaveBeenCalledTimes(1);
	});
});

describe('onMessage', () => {
	it('skip-waiting calls skipWaiting; anything else does nothing', () => {
		const skip = vi.fn();
		onMessage({ type: 'skip-waiting' }, skip);
		expect(skip).toHaveBeenCalledTimes(1);
		for (const data of [null, undefined, 'skip-waiting', { type: 'other' }, 7]) onMessage(data, skip);
		expect(skip).toHaveBeenCalledTimes(1);
	});
});
