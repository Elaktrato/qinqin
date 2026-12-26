// The single gate of the service worker: what a request is, and so what the
// worker may do with it. Everything not named here is `bypass` (the worker
// does not touch it), so a new route is never cached by accident.

import { requestCredential } from './partition';

export type Kind = 'shell' | 'navigate' | 'hanzi' | 'font' | 'api' | 'bypass';

export interface ReqLike {
	method: string;
	url: string;
	mode: string;
	headers: { get(name: string): string | null };
}

export interface ClassifyCtx {
	origin: string;
	/**
	 * The server origin of a web app bundled in the Android app (#456), whose API, stroke and font files the worker
	 * keeps as it keeps its own origin's (under its own origin's keys); null or absent: none.
	 */
	apiOrigin?: string | null;
	/** Pathnames of the precached build files (`$service-worker` build + files). */
	shellUrls: ReadonlySet<string>;
}

/** normalizeUrl: path plus query with the keys sorted - the cache key of an API request. */
export function normalizeUrl(url: string): string {
	const parsed = new URL(url, 'https://x.invalid');
	const pairs = [...parsed.searchParams.entries()].sort(([a, av], [b, bv]) =>
		a === b ? (av < bv ? -1 : av > bv ? 1 : 0) : a < b ? -1 : 1
	);
	if (pairs.length === 0) return parsed.pathname;
	return `${parsed.pathname}?${new URLSearchParams(pairs).toString()}`;
}

/**
 * The cached reads whose body depends on the interface language the request names (X-Qinqin-Interface-Language,
 * lib/api/client.ts): an entry's characters carry meanings in that language first. Their saved copy is kept under
 * the language it was asked in, one copy per read: a language's own copy answers it, and another language's copy only
 * while its own is missing (strategies.ts).
 */
const LANGUAGE_KEYED = /^\/api\/entries\/[0-9]+$/;
/** The request header naming the interface language (lib/api/client.ts INTERFACE_LANGUAGE_HEADER). */
export const LANGUAGE_HEADER = 'x-qinqin-interface-language';
/** The query key apiCacheKey adds; no route takes it (a leading underscore). */
export const LANGUAGE_KEY_PARAM = '_interfaceLanguage';

/**
 * apiCacheKey: the cache key of an API request (normalizeUrl), with the interface language it was asked in for the
 * reads that depend on it (LANGUAGE_KEYED; `language` null or empty: none sent).
 */
export function apiCacheKey(url: string, language: string | null): string {
	const parsed = new URL(url, 'https://x.invalid');
	if (language && LANGUAGE_KEYED.test(parsed.pathname)) {
		parsed.searchParams.set(LANGUAGE_KEY_PARAM, language);
		return normalizeUrl(parsed.href);
	}
	return normalizeUrl(url);
}

/** withoutLanguageKey: the cache key `url` (apiCacheKey) without the interface language it was kept under. */
export function withoutLanguageKey(url: string): string {
	const parsed = new URL(url, 'https://x.invalid');
	parsed.searchParams.delete(LANGUAGE_KEY_PARAM);
	return normalizeUrl(parsed.href);
}

/**
 * The pull collections an offline copy may hold: the keyed rows and the typed
 * study rows (docs/contracts/study/); never the dictionary.
 */
export const CACHEABLE_PULL_COLLECTIONS: readonly string[] = [
	'rows',
	'cards',
	'decks',
	'deckSettings',
	'limits',
	'fsrsSets',
	'fsrsActive'
];
const PULL_COLLECTIONS = new Set(CACHEABLE_PULL_COLLECTIONS);
const SEGMENT = '[^/]+';
const API_PATTERNS: RegExp[] = [
	/^\/api\/auth\/me$/,
	/^\/api\/workspaces$/,
	/^\/api\/features$/,
	/^\/api\/languages$/,
	// The installed dictionaries and their meaning languages: offline, glosses keep their `lang` and the default
	// dictionary order (the interface language's first) holds.
	/^\/api\/dictionaries$/,
	/^\/api\/me\/time-zone$/,
	/^\/api\/rows$/,
	new RegExp(`^/api/rows/${SEGMENT}$`),
	/^\/api\/entries\/[0-9]+$/,
	// Shared mnemonics (#332): kept with the entry, per credential, so a seen entry shows them offline.
	/^\/api\/entries\/[0-9]+\/shared-notes$/,
	// The learner's reported pictures (#274): the kept images packages pass them over offline.
	/^\/api\/images\/reports$/,
	/^\/api\/themes$/,
	// Your themes (#311): kept so a personal theme the appearance row names still paints offline.
	/^\/api\/themes\/own$/,
	// The installed font faces (#97): kept so the pack faces stay registered offline.
	/^\/api\/fonts$/,
	// The practice exam packs (#659): the list and each pack, kept so an exam starts without a connection.
	/^\/api\/exam-packs$/,
	new RegExp(`^/api/exam-packs/${SEGMENT}$`),
	// The phrasebook of a language (courses/phrasebook): the list and the whole book, so one opened online opens offline.
	/^\/api\/phrasebooks$/,
	new RegExp(`^/api/phrasebooks/${SEGMENT}$`)
];

const ROWS = '/api/rows';

/**
 * holdsLookups: a keyed row read that can return the lookup history rows
 * (`lookups`, `lookupcfg`, #72): the key route of such a key, or a list whose
 * prefix can match one. Never saved offline, so a Clear leaves no copy in
 * Cache Storage.
 */
export function holdsLookups(url: URL): boolean {
	const { searchParams } = url;
	let pathname: string;
	try {
		// An encoded path (%72ows, %6Cookups) names the same route.
		pathname = decodeURIComponent(url.pathname);
	} catch {
		return true;
	}
	if (pathname === ROWS) {
		const p = searchParams.get('prefix') ?? '';
		return 'lookups'.startsWith(p) || 'lookupcfg'.startsWith(p) || p.startsWith('lookup');
	}
	if (!pathname.startsWith(`${ROWS}/`)) return false;
	return pathname.slice(ROWS.length + 1).startsWith('lookup');
}

/**
 * v2PullAllowed: a paged study pull is offline data when it is one workspace's
 * first page (collections a subset of the study set, optionally `tombstones=1`,
 * no `since`: a delta is not offline data) or a continuation (`page=p2.…`, the token carries its filters
 * and the server validates them; the URL is the cache key). Nothing else.
 */
function v2PullAllowed(params: URLSearchParams): boolean {
	if (params.getAll('v').join() !== '2') return false;
	const keys = [...params.keys()];
	if (keys.length !== new Set(keys).size) return false;
	if (params.has('page')) return keys.length === 2 && /^p2\.[A-Za-z0-9_-]+$/.test(params.get('page') ?? '');
	if (!keys.every((k) => ['v', 'collections', 'workspace', 'limit', 'tombstones'].includes(k))) return false;
	if (!/^[0-9]+$/.test(params.get('workspace') ?? '')) return false;
	if (params.has('limit') && !/^[0-9]+$/.test(params.get('limit') ?? '')) return false;
	if (params.has('tombstones') && params.get('tombstones') !== '1') return false;
	const list = (params.get('collections') ?? '').split(',');
	return list.every((c) => PULL_COLLECTIONS.has(c));
}

/** True when the path and query are one of the allowlisted API reads. */
function apiAllowed(url: URL): boolean {
	const { pathname, searchParams } = url;
	if (holdsLookups(url)) return false;
	if (API_PATTERNS.some((re) => re.test(pathname))) return true;
	// Only the paged pull: the legacy form (no v=2) is gone (#198).
	if (pathname === '/api/sync/pull') return v2PullAllowed(searchParams);
	if (pathname === '/api/events') return eventsAllowed(searchParams);
	return false;
}

/**
 * An event log read of one workspace: the legacy form or a first page with
 * `workspace=`, or a continuation of exactly `page=e1.<token>&workspace=<id>`
 * (docs/contracts/events/, #110). The token holds no clock, so its URL is a
 * stable cache key.
 */
function eventsAllowed(params: URLSearchParams): boolean {
	if (!params.has('page')) return (params.get('workspace') ?? '') !== '';
	const keys = [...params.keys()];
	return (
		keys.length === 2 &&
		params.getAll('page').length === 1 &&
		/^[0-9]+$/.test(params.get('workspace') ?? '') &&
		/^e1\.[A-Za-z0-9_-]+$/.test(params.get('page') ?? '')
	);
}

const HANZI = /^\/hanzi\/U[0-9A-F]+\.json$/;
/** A font pack slice: named by the sha256 of its bytes, public (docs/contracts/fonts). */
const FONT = /^\/fonts\/[0-9a-f]{64}\.woff2$/;

/** What the service worker may do with a request; anything not named, and every non-GET, is `bypass`. */
export function classify(req: ReqLike, ctx: ClassifyCtx): Kind {
	if (req.method !== 'GET') return 'bypass';
	let url: URL;
	try {
		url = new URL(req.url);
	} catch {
		return 'bypass';
	}
	const fromServer = ctx.apiOrigin != null && url.origin === ctx.apiOrigin;
	if (url.origin !== ctx.origin && !fromServer) return 'bypass';
	const { pathname } = url;

	if (pathname.startsWith('/api/') || pathname === '/api') {
		// An API response is stored only for the credential that asked for it.
		if (req.mode === 'navigate' || requestCredential(req.headers) === null) return 'bypass';
		return apiAllowed(url) ? 'api' : 'bypass';
	}
	if (req.mode === 'navigate') return fromServer ? 'bypass' : 'navigate';
	if (HANZI.test(pathname)) return 'hanzi';
	if (FONT.test(pathname)) return 'font';
	// The bundled web app's pages and files are its own origin's; nothing else of the server is kept.
	if (fromServer) return 'bypass';
	if (
		ctx.shellUrls.has(pathname) ||
		pathname === '/' ||
		pathname === '/manifest.webmanifest' ||
		pathname === '/favicon.svg' ||
		pathname.startsWith('/icons/')
	) {
		return 'shell';
	}
	return 'bypass';
}
