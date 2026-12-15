// The service worker's saved copies of the API, read by the page (#485). A start of the app (the Android app is opened,
// a reload) shows what this session's own partition holds at once — `me`, the workspaces, the feature switches, the
// study rows and the event log, each saved by the worker as it came from the server — and the live answers replace it
// when they arrive. Only the partition of the tab's own credential is read (lib/pwa/sw/partition.ts), so a copy is
// never another user's or another login's; a sign-out, a 401 and the next sign-in remove the partition
// (lib/pwa/partitions.ts), and a session without one simply reads nothing. Never writes: the worker alone saves.

import { getToken } from '#lib/api/client.ts';
import { normalizeUrl } from './sw/classify';
import { ownPartition } from './partitions';

export interface SavedCacheLike {
	match(request: string): Promise<Response | undefined>;
}

export interface SavedCachesLike {
	has(name: string): Promise<boolean>;
	open(name: string): Promise<SavedCacheLike>;
}

/** NotSaved: the path has no saved copy (a pager's `get` stops there). */
export class NotSaved extends Error {
	constructor(path: string) {
		super(`no saved copy of ${path}`);
		this.name = 'NotSaved';
	}
}

export interface SavedCopies {
	/** The saved answer of a GET `path` as JSON, or undefined (none saved, no worker, no session). Never rejects. */
	read<T = unknown>(path: string): Promise<T | undefined>;
	/** As `read`, but rejects with NotSaved: the `get` a pager (study pull, event log) walks the saved pages with. */
	get(path: string): Promise<unknown>;
}

export interface SavedCopiesEnv {
	caches: SavedCachesLike | null;
	/** The page's origin: the worker keys a copy by its absolute URL. */
	origin: string;
	/** The tab's session (a getToken() value), read at each call. */
	token: () => string | null;
	/** The partition of a token, as the worker names it (tests inject it). */
	partition?: (token: string) => Promise<string>;
}

/** savedCopies reads the saved copies of the tab's own partition. */
export function savedCopies(env: SavedCopiesEnv): SavedCopies {
	const partitionOf = env.partition ?? ownPartition;
	let opened: { token: string; cache: Promise<SavedCacheLike | null> } | null = null;

	function cacheFor(token: string): Promise<SavedCacheLike | null> {
		if (opened?.token !== token) {
			const caches = env.caches;
			// has() first: open() would create an empty partition for a session the worker never saved anything for.
			const cache =
				caches === null
					? Promise.resolve(null)
					: partitionOf(token).then(async (name) => ((await caches.has(name)) ? caches.open(name) : null));
			opened = { token, cache: cache.catch(() => null) };
		}
		return opened.cache;
	}

	async function read<T>(path: string): Promise<T | undefined> {
		const token = env.token();
		if (token === null || env.caches === null) return undefined;
		try {
			const cache = await cacheFor(token);
			if (cache === null) return undefined;
			const hit = await cache.match(new URL(normalizeUrl(path), env.origin).href);
			if (hit === undefined || !hit.ok) return undefined;
			const body = (await hit.json()) as T;
			// The session changed while the copy was read: it is not this session's.
			return env.token() === token ? body : undefined;
		} catch {
			return undefined;
		}
	}

	return {
		read,
		async get(path) {
			const body = await read(path);
			if (body === undefined) throw new NotSaved(path);
			return body;
		}
	};
}

/** browserSavedCopies: the page's reader (null without Cache Storage: plain HTTP, tests). */
export function browserSavedCopies(): SavedCopies | null {
	try {
		if (typeof caches === 'undefined' || typeof location === 'undefined') return null;
		return savedCopies({ caches: caches as unknown as SavedCachesLike, origin: location.origin, token: getToken });
	} catch {
		return null;
	}
}
