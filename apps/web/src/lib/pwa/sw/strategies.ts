// What the worker does with each class of request (see classify.ts). Pure:
// caches, fetch, the digest and the clock are injected, so every rule is
// tested with fakes (src/lib/testing/fakeCaches.ts).

import { LANGUAGE_HEADER, apiCacheKey, withoutLanguageKey, type Kind } from './classify';
import { scrubForCache } from './scrub';
import { immutableResponse } from './lifecycle';
import { REVOKED_CACHE, requestCredential, revokedKey } from './partition';

export const HANZI_CACHE = 'qinqin-hanzi-v1';
export const HANZI_CAP = 4000;
/** Font pack slices (#97): content-addressed and public, so one cache for everyone, kept on sign-out. */
export const FONT_CACHE = 'qinqin-fonts-v1';
export const FONT_CAP = 4000;
/** Set on a response served from a saved copy. */
export const OFFLINE_HEADER = 'X-Qinqin-Offline';
/** ISO time the served copy was saved. */
export const SAVED_AT_HEADER = 'X-Qinqin-Saved-At';

export interface CacheLike {
	match(request: Request | string): Promise<Response | undefined>;
	put(request: Request | string, response: Response): Promise<void>;
	delete(request: Request | string): Promise<boolean>;
	/** With a request and ignoreSearch: the keys of that path only (the Cache API's own filter). */
	keys(request?: Request | string, options?: { ignoreSearch?: boolean }): Promise<readonly Request[]>;
}

export interface CacheStorageLike {
	open(name: string): Promise<CacheLike>;
	delete(name: string): Promise<boolean>;
	keys(): Promise<string[]>;
}

export interface Deps {
	caches: CacheStorageLike;
	fetch: (request: Request, init?: { signal?: AbortSignal }) => Promise<Response>;
	/** The partition name of an Authorization header value. */
	digest: (authorization: string) => Promise<string>;
	now: () => number;
	/** `qinqin-shell-<version>`. */
	shellCache: string;
	origin: string;
	timeouts: { navigate: number; api: number };
	/** Keeps the worker alive for work that outlives the answer (the fetch event's waitUntil). */
	keep?(work: Promise<unknown>): void;
}

/** A gateway or availability failure: the server is unreachable in effect. */
const FALLBACK_STATUSES = new Set([502, 503, 504]);

type Outcome = { response: Response } | { timedOut: true; pending: Promise<Response> };

/** firstOf races the network with the timeout; the request itself keeps running on a timeout. */
async function firstOf(net: Promise<Response>, ms: number): Promise<Outcome> {
	let timer: ReturnType<typeof setTimeout> | undefined;
	const timeout = new Promise<'timeout'>((resolve) => {
		timer = setTimeout(() => resolve('timeout'), ms);
	});
	try {
		const winner = await Promise.race([net, timeout]);
		return winner === 'timeout' ? { timedOut: true, pending: net } : { response: winner };
	} finally {
		clearTimeout(timer);
	}
}

/**
 * networkFirst answers from the network unless it fails (error, timeout, a
 * gateway status), in which case `saved()` may answer. A timeout with nothing
 * saved keeps waiting for the network instead of failing a slow but working
 * connection. `onResponse` sees every network response first (store, purge).
 */
async function networkFirst(
	req: Request,
	d: Deps,
	ms: number,
	saved: () => Promise<Response | undefined>,
	onResponse: (res: Response) => Promise<void>
): Promise<Response> {
	const controller = new AbortController();
	const net = d.fetch(req, { signal: controller.signal });
	let outcome: Outcome;
	try {
		outcome = await firstOf(net, ms);
	} catch (err) {
		const hit = await saved();
		if (hit) return hit;
		throw err;
	}
	let response: Response;
	if ('timedOut' in outcome) {
		const hit = await saved();
		if (hit) {
			controller.abort();
			outcome.pending.catch(() => undefined);
			return hit;
		}
		response = await outcome.pending;
	} else {
		response = outcome.response;
	}
	await onResponse(response);
	if (FALLBACK_STATUSES.has(response.status)) return (await saved()) ?? response;
	return response;
}

/** revoked: whether the page marked partition `name` as signed out (REVOKED_CACHE). */
async function revoked(d: Deps, name: string): Promise<boolean> {
	if (!(await d.caches.keys()).includes(REVOKED_CACHE)) return false;
	const marks = await d.caches.open(REVOKED_CACHE);
	return (await marks.match(revokedKey(name))) !== undefined;
}

function marked(hit: Response): Response {
	const headers = new Headers(hit.headers);
	headers.set(OFFLINE_HEADER, '1');
	return new Response(hit.body, { status: hit.status, statusText: hit.statusText, headers });
}

/**
 * otherLanguageCopies: the keys of the copies of `plain`'s read saved under an interface language other than `key`'s
 * (apiCacheKey); none for a read not kept per language (`key` is `plain`).
 */
async function otherLanguageCopies(cache: CacheLike, key: string, plain: string, origin: string): Promise<string[]> {
	if (key === plain) return [];
	const keys = await cache.keys(plain, { ignoreSearch: true });
	return keys
		.map((k) => k.url)
		.filter((u) => u !== key && u !== plain && new URL(withoutLanguageKey(u), origin).href === plain);
}

async function apiRequest(req: Request, d: Deps): Promise<Response> {
	const credential = requestCredential(req.headers);
	// classify() never sends such a request here; stay safe if one arrives.
	if (credential === null) return d.fetch(req);
	const name = await d.digest(credential);
	const key = new URL(apiCacheKey(req.url, req.headers.get(LANGUAGE_HEADER)), d.origin).href;
	// The key without the language: a copy saved before the read was kept per language (an older worker), or under
	// another language, answers while the language's own copy is missing; one copy per read is kept.
	const plain = new URL(apiCacheKey(req.url, null), d.origin).href;
	// A session signed out on this device: open() would re-create its partition.
	if (await revoked(d, name)) return d.fetch(req);
	const cache = await d.caches.open(name);
	return networkFirst(
		req,
		d,
		d.timeouts.api,
		async () => {
			let hit = await cache.match(key);
			if (!hit && key !== plain) hit = await cache.match(plain);
			for (const other of hit ? [] : await otherLanguageCopies(cache, key, plain, d.origin)) {
				hit = await cache.match(other);
				if (hit) break;
			}
			return hit ? marked(hit) : undefined;
		},
		async (res) => {
			if (res.status === 401) {
				// The session is gone: nothing saved for it is reachable any more.
				await d.caches.delete(name);
				return;
			}
			if (res.status !== 200) return;
			// The server asked for this answer not to be kept.
			if (/no-store/i.test(res.headers.get('cache-control') ?? '')) return;
			try {
				const headers = new Headers(res.headers);
				headers.set(SAVED_AT_HEADER, new Date(d.now()).toISOString());
				const copy = res.clone();
				// The lookup history never reaches Cache Storage (scrub.ts).
				const body = scrubForCache(new URL(key).pathname, await copy.text());
				if (body === null) return;
				// Signed out while this read was answered: drop the partition the read may have re-created.
				if (await revoked(d, name)) {
					await d.caches.delete(name);
					return;
				}
				headers.delete('content-length');
				await cache.put(key, new Response(body, { status: 200, statusText: copy.statusText, headers }));
				if (key !== plain) {
					await cache.delete(plain);
					for (const other of await otherLanguageCopies(cache, key, plain, d.origin))
						await cache.delete(other);
				}
			} catch {
				// Quota or a closed cache: the live response is still returned.
			}
		}
	);
}

/** Paths the server answers itself, not the app: a navigation to one is asked of the network first. */
const SERVER_ROUTE = /^\/(api|hanzi|fonts|boot|healthz)(\/|$)/;

/** appRoute: a path the app's shell answers (a route of the SPA: no file name, not a server route). */
export function appRoute(pathname: string): boolean {
	return !pathname.slice(pathname.lastIndexOf('/') + 1).includes('.') && !SERVER_ROUTE.test(pathname);
}

/**
 * A navigation to an app route opens the precached shell of this worker's version at once (#485): it is the same
 * file for every route, its hashed files are in the same cache, and a new version is installed beside it and offered
 * with the update banner (lifecycle.ts), so waiting for the network gains nothing. Anything else, and a worker
 * without its shell, asks the network first with the shell as the fallback.
 */
async function navigateRequest(req: Request, d: Deps): Promise<Response> {
	const shell = async (): Promise<Response | undefined> => {
		// keys() first: open() would create an empty shell cache.
		if (!(await d.caches.keys()).includes(d.shellCache)) return undefined;
		const cache = await d.caches.open(d.shellCache);
		return cache.match(new URL('/', d.origin).href);
	};
	if (appRoute(new URL(req.url).pathname)) {
		const hit = await shell();
		if (hit) return hit;
	}
	return networkFirst(req, d, d.timeouts.navigate, shell, async () => undefined);
}

/**
 * A shell file from this version's shell cache, else from the network. A content-hashed file the install left out (an
 * interface catalogue of a language this device did not use, shellLanguages.ts) is kept once fetched, so it works
 * offline from then on.
 */
async function shellRequest(req: Request, d: Deps): Promise<Response> {
	const cache = await d.caches.open(d.shellCache);
	const pathname = new URL(req.url).pathname;
	const key = new URL(pathname, d.origin).href;
	const hit = await cache.match(key);
	if (hit) return hit;
	const res = await d.fetch(req);
	// Only a copy the server marked immutable: a server newer than this worker answers an unknown path with the SPA
	// entry, also a 200.
	if (res.status === 200 && IMMUTABLE_FILE.test(pathname) && immutableResponse(res)) {
		// Not awaited: the page's import need not wait for the copy to be written; the event waits for it instead.
		const put = cache.put(key, res.clone()).catch(() => undefined);
		d.keep?.(put);
	}
	return res;
}

/** SvelteKit's content-hashed build output: the same URL always holds the same bytes. */
const IMMUTABLE_FILE = /^\/_app\/immutable\//;

/** cacheFirst: a public, immutable file kept on demand in a shared cache of at most `cap` entries, oldest out first. */
async function cacheFirst(req: Request, d: Deps, name: string, cap: number, keepLang = false): Promise<Response> {
	const cache = await d.caches.open(name);
	const keyUrl = new URL(new URL(req.url).pathname, d.origin);
	if (keepLang) {
		// The shapes of a character depend on the language asked for (?lang=ja, docs/contracts/strokes): it is the one
		// query parameter that belongs to the key, and only when well formed.
		const lang = new URL(req.url).searchParams.get('lang');
		if (lang !== null && /^[a-z]{2,3}$/.test(lang)) keyUrl.searchParams.set('lang', lang);
	}
	const key = keyUrl.href;
	const hit = await cache.match(key);
	if (hit) return hit;
	const res = await d.fetch(req);
	if (res.status === 200) {
		try {
			await cache.put(key, res.clone());
			const keys = await cache.keys();
			for (const old of keys.slice(0, Math.max(0, keys.length - cap))) await cache.delete(old);
		} catch {
			// Not stored; the file is simply fetched again next time.
		}
	}
	return res;
}

/** handleFetch answers one non-bypass request. */
export function handleFetch(kind: Exclude<Kind, 'bypass'>, req: Request, d: Deps): Promise<Response> {
	switch (kind) {
		case 'api':
			return apiRequest(req, d);
		case 'navigate':
			return navigateRequest(req, d);
		case 'shell':
			return shellRequest(req, d);
		case 'hanzi':
			return cacheFirst(req, d, HANZI_CACHE, HANZI_CAP, true);
		case 'font':
			return cacheFirst(req, d, FONT_CACHE, FONT_CAP);
	}
}
