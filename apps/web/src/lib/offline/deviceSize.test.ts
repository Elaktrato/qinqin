import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/offline/device-size.json';
import { measureDevice } from '#lib/testing/offlineDeviceSize.ts';
import { decodeChunk, writeLines, type Target } from './chunks';
import { OfflineDB } from './db';

// docs/contracts/offline/device-size.json: the server's estimate of the space a file takes on the device (the
// catalogue's deviceBytes) equals the measure of the same chunks written by the real writer, byte for byte.
describe('docs/contracts/offline/device-size.json (deviceBytes = the measured device database)', () => {
	for (const f of fixture.files) {
		it(f.name, async () => {
			const db = new OfflineDB(new IDBFactory());
			const raw = await db.db();
			const target: Target =
				f.kind === 'strokes'
					? { kind: 'strokes', id: String(f.id), rev: 1 }
					: { kind: 'dictionary', id: Number(f.id), rev: 1 };
			for (let i = 0; i < f.chunks.length; i++)
				await writeLines(raw, target, decodeChunk(f.chunks[i].map((l) => l + '\n').join('')), i);
			const { total } = await measureDevice(raw);
			await db.close();
			expect(total).toBe(f.deviceBytes);
		});
	}
});
