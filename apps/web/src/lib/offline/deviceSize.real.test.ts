import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { serialize } from 'node:v8';
import { describe, expect, it } from 'vitest';

import { processChunk } from './chunks';
import { OfflineDB, STORES, type EntryRecord } from './db';

// The space the real offline files take in the device database (#455, the plan's sizes table), when
// QINQIN_OFFLINE_FILES names a directory the Go test TestRealPackSizes wrote with QINQIN_OFFLINE_FILES_OUT. Skipped
// without it (the files are built, not committed).
//
// fake-indexeddb has no disk, so the bytes are estimated the way Chromium stores them: each value is V8's structured
// serialisation (node:v8 serialize, the serializer Chromium's IndexedDB writes), and each index entry holds its key
// and the record's primary key in IndexedDB's key encoding (a number 9 bytes, a string 1 + 2 per UTF-16 unit, an
// array 1 + its members). LevelDB's per-entry overhead and its block compression (Snappy) are left out: the number
// is the uncompressed payload, an upper bound of what Snappy then writes for this text-heavy data.
const dir = process.env.QINQIN_OFFLINE_FILES ?? '';

function keyBytes(k: unknown): number {
	if (typeof k === 'number') return 9;
	if (typeof k === 'string') return 1 + 2 * k.length;
	if (Array.isArray(k)) return 1 + k.reduce((n: number, x) => n + keyBytes(x), 0);
	return 0;
}

async function measure(pack: string) {
	const meta = JSON.parse(readFileSync(join(dir, pack, 'chunks.json'), 'utf8')) as { entries: number; bytes: number; chunks: { sha256: string }[] };
	const db = new OfflineDB(new IDBFactory());
	const raw = await db.db();
	const started = performance.now();
	for (let i = 0; i < meta.chunks.length; i++) {
		const bytes = new Uint8Array(readFileSync(join(dir, pack, `${i}.ndjson.gz`)));
		await processChunk(raw, { kind: 'dictionary', id: 1, rev: 1 }, bytes, meta.chunks[i].sha256, i);
	}
	const installMs = performance.now() - started;
	const sizes: Record<string, { values: number; keys: number; indexes: number; rows: number }> = {};
	for (const store of [STORES.entries, STORES.senses, STORES.links]) {
		const tx = raw.transaction(store, 'readonly');
		const all = await new Promise<unknown[]>((resolve) => {
			const r = tx.objectStore(store).getAll();
			r.onsuccess = () => resolve(r.result);
		});
		const keys = await new Promise<IDBValidKey[]>((resolve) => {
			const r = tx.objectStore(store).getAllKeys();
			r.onsuccess = () => resolve(r.result);
		});
		let values = 0;
		let indexes = 0;
		for (const v of all) values += serialize(v).length;
		const keyTotal = keys.reduce((n: number, k) => n + keyBytes(k), 0);
		if (store === STORES.entries) {
			for (const v of all as EntryRecord[]) {
				const pk = keyBytes([v.dict, v.rev, v.id]);
				for (const t of v.formTexts) indexes += keyBytes(t) + pk;
				for (const p of v.plains) indexes += keyBytes(p) + pk;
				for (const g of v.glossWords) indexes += keyBytes(g) + pk;
				indexes += keyBytes(v.id) + pk;
			}
		}
		sizes[store] = { values, keys: keyTotal, indexes, rows: all.length };
	}
	await db.close();
	const total = Object.values(sizes).reduce((n, s) => n + s.values + s.keys + s.indexes, 0);
	return { meta, sizes, total, installMs };
}

describe.skipIf(dir === '' || !existsSync(dir))('the real offline files in the device database', () => {
	for (const pack of dir === '' || !existsSync(dir) ? [] : readdirSync(dir).sort()) {
		it(pack, { timeout: 900_000 }, async () => {
			const { meta, sizes, total, installMs } = await measure(pack);
			console.log(
				`${pack}: ${meta.entries} entries, download ${meta.bytes} B; device ${total} B ` +
					`(${Object.entries(sizes)
						.map(([s, v]) => `${s}: ${v.rows} rows, values ${v.values} B, keys ${v.keys} B, indexes ${v.indexes} B`)
						.join('; ')}); install in Node ${Math.round(installMs)} ms`
			);
			expect(sizes.entries.rows).toBe(meta.entries);
			expect(total).toBeGreaterThan(meta.bytes);
		});
	}
});
