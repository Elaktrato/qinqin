import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';

import { KeptRecordings } from './kept.svelte';
import { keepRecordingsKey } from './recordings';

function storage(): Storage {
	const m = new Map<string, string>();
	return {
		getItem: (k) => m.get(k) ?? null,
		setItem: (k, v) => void m.set(k, v),
		removeItem: (k) => void m.delete(k),
		clear: () => m.clear(),
		key: () => null,
		get length() {
			return m.size;
		}
	} as Storage;
}

const take = () => new Blob(['take'], { type: 'audio/webm' });

describe('KeptRecordings (#136)', () => {
	it('is off by default; turning it off deletes the kept takes', async () => {
		const local = storage();
		const kept = new KeptRecordings({ indexedDB: new IDBFactory(), local: () => local, user: () => 7 });
		expect(kept.on).toBe(false);
		await kept.setOn(true);
		expect(kept.on).toBe(true);
		await kept.store!.keep({ workspace: 1, entryId: 2 }, take(), new Date('2026-12-01T00:00:00Z'));
		expect(await kept.store!.count()).toBe(1);
		await kept.setOn(false);
		expect(kept.on).toBe(false);
		expect(await kept.store!.count()).toBe(0);
	});

	it('sign-out forgets the setting and the takes of that person only', async () => {
		const local = storage();
		const idb = new IDBFactory();
		const ann = new KeptRecordings({ indexedDB: idb, local: () => local, user: () => 7 });
		const bob = new KeptRecordings({ indexedDB: idb, local: () => local, user: () => 8 });
		await ann.setOn(true);
		await bob.setOn(true);
		await ann.store!.keep({ workspace: 1, entryId: 2 }, take(), new Date('2026-12-01T00:00:00Z'));
		await bob.store!.keep({ workspace: 1, entryId: 2 }, take(), new Date('2026-12-01T00:00:00Z'));
		await ann.forget();
		expect(local.getItem(keepRecordingsKey(7))).toBeNull();
		expect(await ann.store!.count()).toBe(0);
		expect(bob.on).toBe(true);
		expect(await bob.store!.count()).toBe(1);
	});

	it('does nothing before the user is known', async () => {
		const local = storage();
		const kept = new KeptRecordings({ indexedDB: new IDBFactory(), local: () => local, user: () => null });
		await kept.setOn(true);
		expect(kept.on).toBe(false);
		expect(kept.store).toBeNull();
	});
});
