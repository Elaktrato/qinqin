// Install, activate and message handling of the worker, with injected
// dependencies. A new build is a new worker (its bytes embed `version`): it
// precaches its shell into a cache of its own name and WAITS - it never takes
// over by itself, only when the page asks (the update banner's Reload).

import { API_CACHE_FAMILY, API_CACHE_PREFIX } from './partition';
import type { CacheLike, CacheStorageLike } from './strategies';

export const SHELL_PREFIX = 'qinqin-shell-';

/** The name of a build's shell cache. */
export function shellCacheName(version: string): string {
	return `${SHELL_PREFIX}${version}`;
}

/**
 * SvelteKit's content-hashed build output: the same URL always holds the same bytes. A copy kept from an older shell
 * keeps the headers of the response it was first fetched with.
 */
const IMMUTABLE = /^\/_app\/immutable\//;

/**
 * onInstall fills this version's shell cache with every shell URL (and `/`,
 * the SPA entry the offline navigation falls back to). A content-hashed file
 * (`/_app/immutable/...`) an older shell cache already holds is copied from
 * there, if the server marked that copy immutable (an unknown path is answered
 * with the SPA entry, which is not); everything else is fetched bypassing the
 * HTTP cache. Any failure
 * rejects, so the browser keeps the old worker; the half-filled cache is
 * removed.
 */
export async function onInstall(
	d: { caches: CacheStorageLike; fetch: (request: Request) => Promise<Response>; origin: string },
	version: string,
	urls: readonly string[]
): Promise<void> {
	const name = shellCacheName(version);
	await d.caches.delete(name);
	const previous = await previousShells(d.caches, name);
	const cache = await d.caches.open(name);
	const all = [...new Set(['/', ...urls])];
	try {
		await Promise.all(
			all.map(async (path) => {
				const url = new URL(path, d.origin).href;
				const kept = IMMUTABLE.test(path) ? await firstMatch(previous, url) : undefined;
				const res = kept ?? (await d.fetch(new Request(url, { cache: 'reload' })));
				if (!res.ok) throw new Error(`precache ${path}: HTTP ${res.status}`);
				await cache.put(url, res);
			})
		);
	} catch (err) {
		await d.caches.delete(name);
		throw err;
	}
}

/** The Reload that activates a version waits for the top-up: a stalled network may hold it this long at most. */
const TOP_UP_TIMEOUT_MS = 3000;

/**
 * topUpShell: before this version takes over, adds to its shell cache the files of `urls` it lacks (interface
 * catalogues of a language the page recorded after the install, shellLanguages.ts): a copy an older shell holds, else
 * the network. Best effort: a file that cannot be had now is fetched on demand later; never rejects.
 */
export async function topUpShell(
	d: { caches: CacheStorageLike; fetch: (request: Request) => Promise<Response>; origin: string },
	version: string,
	urls: readonly string[]
): Promise<void> {
	try {
		const name = shellCacheName(version);
		// keys() first: open() would create an empty shell cache.
		if (urls.length === 0 || !(await d.caches.keys()).includes(name)) return;
		const cache = await d.caches.open(name);
		const previous = await previousShells(d.caches, name);
		await Promise.all(
			urls
				.map(async (path) => {
					const url = new URL(path, d.origin).href;
					if (await cache.match(url)) return;
					const res =
						(await firstMatch(previous, url)) ??
						(await d.fetch(
							new Request(url, { cache: 'reload', signal: AbortSignal.timeout(TOP_UP_TIMEOUT_MS) })
						));
					if (res.ok && immutableResponse(res)) await cache.put(url, res);
				})
				.map((p) => p.catch(() => undefined))
		);
	} catch {
		// Fetched on demand later.
	}
}

/**
 * The other shell caches, newest first (CacheStorage keys keep creation order). A cache removed between keys() and
 * open() comes back empty, so every lookup in it misses; onActivate removes it with the other old shells.
 */
async function previousShells(caches: CacheStorageLike, current: string): Promise<CacheLike[]> {
	const names = (await caches.keys()).filter((n) => n.startsWith(SHELL_PREFIX) && n !== current).reverse();
	return Promise.all(names.map((n) => caches.open(n)));
}

/**
 * A stored copy of url the server marked immutable, or undefined. Any other copy, and a cache that cannot be read,
 * counts as a miss.
 */
async function firstMatch(previous: readonly CacheLike[], url: string): Promise<Response | undefined> {
	for (const cache of previous) {
		const hit = await cache.match(url).catch(() => undefined);
		if (hit?.ok && immutableResponse(hit)) return hit;
	}
	return undefined;
}

/** Whether the response's Cache-Control says immutable. */
export function immutableResponse(res: Response): boolean {
	return /(^|,)\s*immutable\s*(,|$)/i.test(res.headers.get('Cache-Control') ?? '');
}

/**
 * onActivate removes what this version no longer needs: other shells and API
 * partitions of an older generation. The current shell, the current API
 * partitions (other generations are not ours to judge: keep newer) and the
 * stroke cache stay. Then it takes control of open pages.
 */
export async function onActivate(
	d: { caches: CacheStorageLike; claim: () => Promise<void> },
	version: string
): Promise<void> {
	const current = shellCacheName(version);
	for (const name of await d.caches.keys()) {
		const oldShell = name.startsWith(SHELL_PREFIX) && name !== current;
		const oldApi =
			name.startsWith(API_CACHE_FAMILY) &&
			!name.startsWith(API_CACHE_PREFIX) &&
			generation(name) < generation(API_CACHE_PREFIX);
		if (oldShell || oldApi) await d.caches.delete(name);
	}
	await d.claim();
}

function generation(name: string): number {
	const n = Number.parseInt(name.slice(API_CACHE_FAMILY.length), 10);
	return Number.isFinite(n) ? n : 0;
}

/** onMessage: the only way a waiting worker takes over is the page asking. */
export function onMessage(data: unknown, skipWaiting: () => void): void {
	if (typeof data === 'object' && data !== null && (data as { type?: unknown }).type === 'skip-waiting') {
		skipWaiting();
	}
}
