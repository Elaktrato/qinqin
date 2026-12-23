// The real dependencies of offline preparation, and the one call the app
// shell makes. Kept out of prepareOffline.ts so that module stays pure.

import { INTERFACE_LANGUAGE_HEADER, api, apiBlob, getToken, languageHeaders } from '../api/client';
import { parseCatalogue } from '../api/packages';
import { readVisualAids } from '#lib/aids/visualAids.ts';
import { PackageStore, platformCaches } from '#lib/packages/store.ts';
import { syncImagePackages } from '#lib/packages/syncImages.ts';
import { getEntry } from '../api/entries';
import type { AppContext } from '../context/app.svelte';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { studyPullPages, loadStudyHistory } from '#lib/studycore/data.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { fetchStrokeData } from '#lib/writing/strokeData.ts';
import { ownPartition } from './partitions';
import { apiCacheKey } from './sw/classify';
import { prepareOffline } from './prepareOffline';

function controlled(): boolean {
	if (typeof navigator === 'undefined' || !('serviceWorker' in navigator)) return false;
	if (navigator.serviceWorker.controller === null) return false;
	if (navigator.onLine === false) return false;
	const connection = (navigator as { connection?: { saveData?: boolean } }).connection;
	return connection?.saveData !== true;
}

async function currentPartition(): Promise<string | null> {
	const token = getToken();
	return token === null ? null : ownPartition(token);
}

/** True when the worker's partition of this credential already holds `path`. */
async function cachedInPartition(path: string): Promise<boolean> {
	try {
		const name = await currentPartition();
		if (name === null || typeof caches === 'undefined' || !(await caches.has(name))) return false;
		const cache = await caches.open(name);
		// The key the worker saved the read under: with the interface language the client sends (sw/classify.ts).
		const key = apiCacheKey(path, languageHeaders(path)[INTERFACE_LANGUAGE_HEADER] ?? null);
		return (await cache.match(new URL(key, location.origin).href)) !== undefined;
	} catch {
		return false;
	}
}

/** prepareActiveWorkspace: best effort, never throws, never blocks the page. */
export async function prepareActiveWorkspace(app: AppContext): Promise<void> {
	const me = app.auth.user;
	const session = app.session;
	const ws = session?.workspaces.current ?? null;
	if (me === null || session === null || ws === null) return;
	// The offline dictionaries (#455): their own check, at most every five minutes, outside the 30-minute throttle
	// below. Online only; the check itself decides what a metered connection downloads.
	if (typeof navigator === 'undefined' || navigator.onLine !== false)
		void session.offlineDictionaries.check(me.id).catch(() => undefined);
	await prepareOffline(ws.id, {
		userId: me.id,
		// A full round: the worker saves full rounds for offline study, never a delta (#193).
		loadHistory: (id) => loadStudyHistory(session.study, id, { full: true }),
		// The synced setup, read again so another device's change counts (a failed read keeps the cached one).
		setup: async () => {
			await session.setups.refresh(ws.id);
			return session.setups.of(ws.id).setup;
		},
		language: ws.language,
		contextFor: (data, id, now) => contextForData(session.zone, data, id, now),
		weights: (data) => activeWeights(data),
		fetchEntry: (id) => getEntry(id),
		fetchStroke: (ch) => fetchStrokeData(session.caches.strokes, ch, undefined, ws.language),
		fetchApi: (path) => (session.alive ? api<unknown>(path) : Promise.reject(new Error('the session ended'))),
		pullPages: (id) => studyPullPages(session.study, id),
		// The images packages (#274): kept for offline pictures while the workspace shows pictures.
		syncPictures: async () => {
			const caches = platformCaches();
			if (caches === undefined || !readVisualAids(ws.settings).pictures || !session.alive) return;
			const result = await syncImagePackages({
				language: ws.language,
				catalogue: async () => parseCatalogue(await api<unknown>('/api/packages')),
				download: async (url) => new Uint8Array(await (await apiBlob(url)).arrayBuffer()),
				store: new PackageStore(caches, location.origin)
			});
			if (result.downloaded.length > 0 || result.removed.length > 0) session.caches.pictures.offline.reset();
		},
		storage: typeof localStorage === 'undefined' ? null : localStorage,
		now: () => Date.now(),
		canPrepare: () => session.alive && controlled(),
		partition: currentPartition,
		isCached: cachedInPartition,
		// The prepared count belongs to this session's banner, not the next one's.
		onPrepared: (prepared) => {
			if (app.session === session && session.alive) app.offline.setPrepared(prepared);
		}
	});
}
