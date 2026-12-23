// Kept recordings (#136, cards/README.md "Speaking"): with "Keep my recordings" on (a setting of this device, per
// user, off by default) the last take of a graded speaking card is kept in this browser's IndexedDB, so the card can
// play the learner's first try back. Per word the first take and the two latest are kept, at most KEEP_MAX_BYTES in
// all. Nothing here is uploaded, synced or backed up; turning the setting off or signing out deletes the takes.

import { reportDeviceFiles } from '#lib/native/index.ts';

/** All kept takes of a user together stay under this size. */
export const KEEP_MAX_BYTES = 40 * 1024 * 1024;
/** Per word: the first take and this many latest ones. */
const LATEST_PER_WORD = 2;

const DB_NAME = 'qinqin-recordings';
const STORE = 'takes';

/** What the keep plan reads of a take. */
export interface KeptMeta {
	id: string;
	workspace: number;
	entryId: number;
	/** ISO time it was recorded. */
	at: string;
	bytes: number;
}

const wordKey = (m: Pick<KeptMeta, 'workspace' | 'entryId'>): string => `${m.workspace}:${m.entryId}`;
const byTime = (a: KeptMeta, b: KeptMeta): number => (a.at < b.at ? -1 : a.at > b.at ? 1 : a.id < b.id ? -1 : 1);

/**
 * keepPlan: the ids to delete once `incoming` joins `kept` (one user's takes). Per word the earliest take and the
 * LATEST_PER_WORD latest stay; then, while the total is over `maxBytes`, whole words go, the least recently recorded
 * first, never the incoming take's word — unless the incoming take alone is over the limit, which is not kept.
 */
export function keepPlan(kept: readonly KeptMeta[], incoming: KeptMeta, maxBytes = KEEP_MAX_BYTES): string[] {
	if (incoming.bytes > maxBytes) return [incoming.id];
	const drop: string[] = [];
	const words = new Map<string, KeptMeta[]>();
	for (const m of [...kept, incoming]) {
		const list = words.get(wordKey(m)) ?? [];
		list.push(m);
		words.set(wordKey(m), list);
	}
	for (const [key, list] of words) {
		list.sort(byTime);
		if (list.length <= 1 + LATEST_PER_WORD) continue;
		const keep = new Set([list[0].id, ...list.slice(-LATEST_PER_WORD).map((m) => m.id)]);
		const stay = list.filter((m) => keep.has(m.id));
		for (const m of list) if (!keep.has(m.id)) drop.push(m.id);
		words.set(key, stay);
	}
	let total = [...words.values()].flat().reduce((sum, m) => sum + m.bytes, 0);
	const order = [...words.entries()]
		.filter(([key]) => key !== wordKey(incoming))
		.sort(([, a], [, b]) => byTime(a[a.length - 1], b[b.length - 1]));
	for (const [, list] of order) {
		if (total <= maxBytes) break;
		for (const m of list) {
			drop.push(m.id);
			total -= m.bytes;
		}
	}
	return drop;
}

/** The localStorage key of a user's keep setting on this device. */
export function keepRecordingsKey(user: number): string {
	return `qinqin.speaking.keep.${user}`;
}

/** readKeepRecordings: off unless this user turned it on on this device. */
export function readKeepRecordings(storage: Storage | null, user: number | null): boolean {
	if (storage === null || user === null) return false;
	try {
		return storage.getItem(keepRecordingsKey(user)) === '1';
	} catch {
		return false;
	}
}

/** Stores the person's "Keep my recordings" choice on this device; a storage failure leaves it off. */
export function writeKeepRecordings(storage: Storage | null, user: number, on: boolean): void {
	if (storage === null) return;
	try {
		if (on) storage.setItem(keepRecordingsKey(user), '1');
		else storage.removeItem(keepRecordingsKey(user));
	} catch {
		// A full or blocked storage keeps the setting off.
	}
}

interface StoredTake extends KeptMeta {
	user: number;
	type: string;
	data: ArrayBuffer;
}

export interface KeptTake {
	blob: Blob;
	at: string;
}

export interface RecordingStore {
	/** Whether takes can be kept on this device at all (IndexedDB exists). */
	readonly available: boolean;
	/** Keeps a take of a word, then prunes by keepPlan. Never rejects. */
	keep(word: { workspace: number; entryId: number }, blob: Blob, at: Date): Promise<void>;
	/** The first kept take of a word, or null. */
	first(word: { workspace: number; entryId: number }): Promise<KeptTake | null>;
	/** How many takes this user has kept here. */
	count(): Promise<number>;
	/** Deletes every take of this user on this device. */
	clear(): Promise<void>;
}

function request<T>(r: IDBRequest<T>): Promise<T> {
	return new Promise((resolve, reject) => {
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error);
	});
}

function done(tx: IDBTransaction): Promise<void> {
	return new Promise((resolve, reject) => {
		tx.oncomplete = () => resolve();
		tx.onerror = () => reject(tx.error);
		tx.onabort = () => reject(tx.error);
	});
}

function openDb(factory: IDBFactory): Promise<IDBDatabase> {
	return new Promise((resolve, reject) => {
		const r = factory.open(DB_NAME, 1);
		r.onupgradeneeded = () => {
			if (!r.result.objectStoreNames.contains(STORE)) r.result.createObjectStore(STORE, { keyPath: 'id' });
		};
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error);
	});
}

/** createRecordingStore: one user's kept takes in this browser. Without IndexedDB it keeps nothing. */
export function createRecordingStore(deps: { indexedDB: IDBFactory | null; user: number }): RecordingStore {
	const factory = deps.indexedDB;
	let db: Promise<IDBDatabase> | null = null;
	const open = (): Promise<IDBDatabase> => (db ??= openDb(factory as IDBFactory));

	async function mine(): Promise<StoredTake[]> {
		const all = (await request(
			(await open()).transaction(STORE, 'readonly').objectStore(STORE).getAll()
		)) as StoredTake[];
		return all.filter((t) => t.user === deps.user);
	}

	return {
		available: factory !== null,

		async keep(word, blob, at) {
			if (!factory) return;
			try {
				const data = await blob.arrayBuffer();
				const take: StoredTake = {
					id: `${deps.user}:${word.workspace}:${word.entryId}:${at.getTime()}:${globalThis.crypto.randomUUID()}`,
					user: deps.user,
					workspace: word.workspace,
					entryId: word.entryId,
					at: at.toISOString(),
					bytes: data.byteLength,
					type: blob.type,
					data
				};
				const drop = keepPlan(await mine(), take);
				const tx = (await open()).transaction(STORE, 'readwrite');
				const store = tx.objectStore(STORE);
				if (!drop.includes(take.id)) store.put(take);
				for (const id of drop) if (id !== take.id) store.delete(id);
				await done(tx);
				// A take only this phone has holds the Android app on this web app's origin (#456).
				void reportDeviceFiles({ kept: !drop.includes(take.id) });
			} catch {
				// A full or blocked storage keeps nothing; the take was only ever a convenience.
			}
		},

		async first(word) {
			if (!factory) return null;
			try {
				const takes = (await mine())
					.filter((t) => t.workspace === word.workspace && t.entryId === word.entryId)
					.sort(byTime);
				const t = takes[0];
				return t ? { blob: new Blob([t.data], { type: t.type }), at: t.at } : null;
			} catch {
				return null;
			}
		},

		async count() {
			if (!factory) return 0;
			try {
				return (await mine()).length;
			} catch {
				return 0;
			}
		},

		async clear() {
			if (!factory) return;
			try {
				const ids = (await mine()).map((t) => t.id);
				const tx = (await open()).transaction(STORE, 'readwrite');
				for (const id of ids) tx.objectStore(STORE).delete(id);
				await done(tx);
				void reportDeviceFiles();
			} catch {
				// Nothing to delete where nothing could be kept.
			}
		}
	};
}
