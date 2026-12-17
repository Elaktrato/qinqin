// The service worker's wiring, with the global scope injected so a fake
// ServiceWorkerGlobalScope can drive it in tests. src/service-worker/index.ts
// (the SvelteKit entry) only passes the real scope and the build lists.

import { exactOrigin } from '#lib/api/origin.ts';
import { classify } from './classify';
import { onActivate, onInstall, onMessage, shellCacheName, topUpShell } from './lifecycle';
import { partitionName } from './partition';
import { onNotificationClick, onPush, type ClickEv, type ClientLike, type PushEv } from './push';
import { readPushTexts } from './pushTexts';
import { deviceLanguage, precacheList, readShellLanguages } from './shellLanguages';
import { handleFetch, type CacheStorageLike, type Deps } from './strategies';

export interface SwEv {
	waitUntil(promise: Promise<unknown>): void;
}
export interface FetchEv extends SwEv {
	request: Request;
	respondWith(response: Promise<Response> | Response): void;
}
export interface MessageEv extends SwEv {
	data: unknown;
}

/** The slice of ServiceWorkerGlobalScope the worker uses. */
export interface SwScope {
	addEventListener(type: 'install' | 'activate', listener: (event: SwEv) => void): void;
	addEventListener(type: 'fetch', listener: (event: FetchEv) => void): void;
	addEventListener(type: 'message', listener: (event: MessageEv) => void): void;
	addEventListener(type: 'push', listener: (event: PushEv) => void): void;
	addEventListener(type: 'notificationclick', listener: (event: ClickEv) => void): void;
	skipWaiting(): Promise<void>;
	clients: {
		claim(): Promise<void>;
		matchAll(options: { type: 'window'; includeUncontrolled: boolean }): Promise<readonly ClientLike[]>;
		openWindow(url: string): Promise<unknown>;
	};
	registration: {
		showNotification(
			title: string,
			options: { body: string; tag: string; icon: string; data: { route: string } }
		): Promise<void>;
	};
	caches: CacheStorageLike;
	fetch(request: Request, init?: { signal?: AbortSignal }): Promise<Response>;
	location: { origin: string; search?: string };
	navigator?: { languages?: readonly string[] };
}

export interface WorkerConfig {
	version: string;
	/** The app's hashed files (`$app/manifest` immutable, see shellLists). */
	build: readonly string[];
	/** Static files, already filtered (no hanzi/, no licence texts; see shellLists). */
	files: readonly string[];
	/**
	 * The catalogue chunk of each interface language (scripts/sw-catalogues.mjs), all of them in `build`: the install
	 * fetches only those of the languages this device used (shellLanguages.ts). Empty: every one.
	 */
	catalogues?: Readonly<Record<string, string>>;
	/** The languages whose catalogue lacks keys in this build, so the page loads English with it. */
	incompleteCatalogues?: readonly string[];
}

/** One `$app/manifest` entry: a path below the app's root. */
export interface ManifestFile {
	path: string;
}

/** Licence texts are not part of the precached shell, and neither is a stray `.DS_Store`. */
const NOT_IN_SHELL = /\.(txt|DS_Store)$/i;

/**
 * pdf.js (#469, scripts/pdfjs.mjs): about 3.5 MB the Reader loads only when a PDF is opened, so not every install
 * downloads it. Reading a PDF needs the server anyway (its text is stored there).
 */
const NOT_IN_BUILD = /^_app\/immutable\/pdfjs-[0-9-]+\//;

const rootRelative = (path: string): string => (path.startsWith('/') ? path : `/${path}`);

/**
 * The worker's build lists from SvelteKit's `$app/manifest`: the hashed app files (`immutable`) and the static files
 * (`assets`), as root-relative URLs, the licence texts, `.DS_Store` files and pdf.js's folder left out. (SvelteKit 2 filtered the
 * static files through `serviceWorker.files`, which SvelteKit 3 removed.)
 */
export function shellLists(
	immutable: readonly ManifestFile[],
	assets: readonly ManifestFile[]
): { build: string[]; files: string[] } {
	return {
		build: immutable.filter((f) => !NOT_IN_BUILD.test(f.path)).map((f) => rootRelative(f.path)),
		files: assets
			.map((f) => f.path)
			.filter((p) => !NOT_IN_SHELL.test(p))
			.map(rootRelative)
	};
}

/**
 * apiOriginOf: the server origin a bundled web app (#456) named in the worker's script URL (`?api=`, register.svelte.ts
 * `workerScript`), or null: none, not an exact http(s) origin, or the worker's own origin.
 */
export function apiOriginOf(search: string, own: string): string | null {
	const named = exactOrigin(new URLSearchParams(search).get('api'));
	return named === null || named === own ? null : named;
}

/** Wires the service worker's install, activate, fetch, message and push handlers on the scope. */
export function startWorker(scope: SwScope, config: WorkerConfig): void {
	const origin = scope.location.origin;
	const apiOrigin = apiOriginOf(scope.location.search ?? '', origin);
	const shellUrls = [...config.build, ...config.files];
	const shellSet = new Set(shellUrls);
	const catalogues = config.catalogues ?? {};
	/** The recorded languages plus the device's own (null: no record, keep every catalogue). */
	const usedLanguages = async (): Promise<ReadonlySet<string> | null> => {
		const used = await readShellLanguages(scope.caches, Date.now());
		if (used === null) return null;
		const device = deviceLanguage(scope.navigator?.languages ?? [], catalogues);
		return device === null ? used : new Set([...used, device]);
	};
	const deps: Deps = {
		caches: scope.caches,
		fetch: (req, init) => scope.fetch(req, init),
		digest: (authorization) => partitionName(authorization),
		now: () => Date.now(),
		shellCache: shellCacheName(config.version),
		origin,
		timeouts: { navigate: 4000, api: 8000 }
	};

	scope.addEventListener('install', (event) => {
		event.waitUntil(
			usedLanguages().then((used) =>
				onInstall(
					{ caches: scope.caches, fetch: (r) => scope.fetch(r), origin },
					config.version,
					precacheList(shellUrls, catalogues, used, config.incompleteCatalogues)
				)
			)
		);
	});
	scope.addEventListener('activate', (event) => {
		// A language recorded while this version waited (the page switched language) joins the shell before the old
		// shells, which may hold its only copy, are removed.
		event.waitUntil(
			usedLanguages()
				.then((used) =>
					topUpShell(
						{ caches: scope.caches, fetch: (r) => scope.fetch(r), origin },
						config.version,
						precacheList(Object.values(catalogues), catalogues, used, config.incompleteCatalogues)
					)
				)
				.then(() => onActivate({ caches: scope.caches, claim: () => scope.clients.claim() }, config.version))
		);
	});
	scope.addEventListener('message', (event) => {
		onMessage(event.data, () => void scope.skipWaiting());
	});
	scope.addEventListener('fetch', (event) => {
		const kind = classify(event.request, { origin, apiOrigin, shellUrls: shellSet });
		// Not ours: no respondWith, the browser does what it always did.
		if (kind === 'bypass') return;
		event.respondWith(handleFetch(kind, event.request, { ...deps, keep: (work) => event.waitUntil(work) }));
	});
	// Push (#139): the payload is text-free; the notification text is the page's stored map (pushTexts.ts).
	// Nothing here is cached, and no fetch is involved.
	scope.addEventListener('push', (event) => {
		onPush(event, {
			show: (title, options) => scope.registration.showNotification(title, options),
			texts: () => readPushTexts(scope.caches)
		});
	});
	scope.addEventListener('notificationclick', (event) => {
		onNotificationClick(event, { clients: scope.clients, origin });
	});
}
