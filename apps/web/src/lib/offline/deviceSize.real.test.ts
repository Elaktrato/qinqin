import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

import { measureDevice } from '#lib/testing/offlineDeviceSize.ts';
import { processChunk } from './chunks';
import { OfflineDB } from './db';

// The space the real offline files take in the device database (#455, the plan's sizes table), when
// QINQIN_OFFLINE_FILES names a directory the Go test TestRealPackSizes wrote with QINQIN_OFFLINE_FILES_OUT. Skipped
// without it (the files are built, not committed). The measure is lib/testing/offlineDeviceSize.ts (V8's structured
// serialisation of each record plus its keys and index entries, uncompressed). The server's estimate of it, the
// catalogue's deviceBytes, must come within DEVICE_TOLERANCE of the measure (the screens say "about").
const dir = process.env.QINQIN_OFFLINE_FILES ?? '';

/** DEVICE_TOLERANCE: the largest relative difference between the catalogue's deviceBytes and the measure. */
const DEVICE_TOLERANCE = 0.01;

async function measure(pack: string) {
	const meta = JSON.parse(readFileSync(join(dir, pack, 'chunks.json'), 'utf8')) as {
		entries: number;
		bytes: number;
		deviceBytes: number;
		chunks: { sha256: string }[];
	};
	const db = new OfflineDB(new IDBFactory());
	const raw = await db.db();
	for (let i = 0; i < meta.chunks.length; i++) {
		const bytes = new Uint8Array(readFileSync(join(dir, pack, `${i}.ndjson.gz`)));
		await processChunk(raw, { kind: 'dictionary', id: 1, rev: 1 }, bytes, meta.chunks[i].sha256, i);
	}
	const { sizes, total } = await measureDevice(raw);
	await db.close();
	return { meta, sizes, total };
}

describe.skipIf(dir === '' || !existsSync(dir))('the real offline files in the device database', () => {
	for (const pack of dir === '' || !existsSync(dir) ? [] : readdirSync(dir).sort()) {
		it(pack, { timeout: 900_000 }, async () => {
			const { meta, sizes, total } = await measure(pack);
			console.log(
				`${pack}: ${meta.entries} entries, download ${meta.bytes} B; device ${total} B, server estimate ${meta.deviceBytes} B ` +
					`(${(((meta.deviceBytes - total) / total) * 100).toFixed(3)} %) ` +
					`(${Object.entries(sizes)
						.map(
							([s, v]) =>
								`${s}: ${v.rows} rows, values ${v.values} B, keys ${v.keys} B, indexes ${v.indexes} B`
						)
						.join('; ')})`
			);
			expect(sizes.entries.rows).toBe(meta.entries);
			expect(total).toBeGreaterThan(meta.bytes);
			expect(Math.abs(meta.deviceBytes - total) / total).toBeLessThanOrEqual(DEVICE_TOLERANCE);
		});
	}
});
