// The space offline files take in the device database (#455 tests: deviceSize.test.ts against the server's estimate
// in docs/contracts/offline/device-size.json, deviceSize.real.test.ts on the real dictionaries).
//
// fake-indexeddb has no disk, so the bytes are estimated the way Chromium stores them: each value is V8's structured
// serialisation (node:v8 serialize, the serializer Chromium's IndexedDB writes), and each key, and each index entry
// of an entry (its index key and the record's primary key), in IndexedDB's key encoding (a number 9 bytes, a string
// 1 + 2 per UTF-16 unit, an array 1 + its members). LevelDB's per-entry overhead and its block compression (Snappy)
// are left out: the number is the uncompressed payload, an upper bound of what Snappy then writes for this text-heavy
// data. The server's estimate (server/internal/offlinedict/devicesize.go) counts the same way.
//
// Chromium serialises the value given to put(): the records writeLines builds, whose arrays are packed. fake-indexeddb
// hands back clones whose arrays V8 serialises as sparse (each element after its index), about a tenth more, so each
// value read back is rebuilt with packed arrays first (`packed`) and measured as Chromium would store it.
import { serialize } from 'node:v8';

import { STORES, type EntryRecord } from '#lib/offline/db.ts';

/** The estimated bytes of an IndexedDB key, the way Chromium stores it. */
export function keyBytes(k: unknown): number {
	if (typeof k === 'number') return 9;
	if (typeof k === 'string') return 1 + 2 * k.length;
	if (Array.isArray(k)) return 1 + k.reduce((n: number, x) => n + keyBytes(x), 0);
	return 0;
}

export interface StoreSize {
	values: number;
	keys: number;
	indexes: number;
	rows: number;
}

/** packed: a deep copy with packed arrays and the same property order, as the value writeLines put. */
export function packed(v: unknown): unknown {
	if (Array.isArray(v)) return Array.from(v, packed);
	if (typeof v === 'object' && v !== null) {
		const out: Record<string, unknown> = {};
		for (const k of Object.keys(v)) out[k] = packed((v as Record<string, unknown>)[k]);
		return out;
	}
	return v;
}

function all<T>(r: IDBRequest<T>): Promise<T> {
	return new Promise((resolve, reject) => {
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error);
	});
}

/** measureDevice adds up the records of the entries, senses, links and strokes stores. */
export async function measureDevice(raw: IDBDatabase): Promise<{ sizes: Record<string, StoreSize>; total: number }> {
	const sizes: Record<string, StoreSize> = {};
	for (const store of [STORES.entries, STORES.senses, STORES.links, STORES.strokes]) {
		const tx = raw.transaction(store, 'readonly');
		const values = await all(tx.objectStore(store).getAll());
		const keys = await all(tx.objectStore(store).getAllKeys());
		let valueBytes = 0;
		let indexes = 0;
		for (const v of values) valueBytes += serialize(packed(v)).length;
		if (store === STORES.entries) {
			for (const v of values as EntryRecord[]) {
				const pk = keyBytes([v.dict, v.rev, v.id]);
				for (const t of v.formTexts) indexes += keyBytes(t) + pk;
				for (const p of v.plains) indexes += keyBytes(p) + pk;
				for (const g of v.glossWords) indexes += keyBytes(g) + pk;
				indexes += keyBytes(v.id) + pk;
			}
		}
		sizes[store] = {
			values: valueBytes,
			keys: keys.reduce((n: number, k) => n + keyBytes(k), 0),
			indexes,
			rows: values.length
		};
	}
	const total = Object.values(sizes).reduce((n, s) => n + s.values + s.keys + s.indexes, 0);
	return { sizes, total };
}
