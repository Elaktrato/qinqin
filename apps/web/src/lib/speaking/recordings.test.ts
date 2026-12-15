import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';

import {
	KEEP_MAX_BYTES,
	createRecordingStore,
	keepPlan,
	keepRecordingsKey,
	readKeepRecordings,
	writeKeepRecordings,
	type KeptMeta
} from './recordings';

const meta = (id: string, entryId: number, at: string, bytes = 10, workspace = 1): KeptMeta => ({
	id,
	workspace,
	entryId,
	at,
	bytes
});

describe('keepPlan', () => {
	it('keeps the first take of a word and its two latest', () => {
		const kept = [
			meta('a', 1, '2026-12-01T00:00:00Z'),
			meta('b', 1, '2026-12-02T00:00:00Z'),
			meta('c', 1, '2026-12-03T00:00:00Z')
		];
		expect(keepPlan(kept, meta('d', 1, '2026-12-04T00:00:00Z'))).toEqual(['b']);
	});

	it('keeps everything while a word has three takes or fewer', () => {
		const kept = [meta('a', 1, '2026-12-01T00:00:00Z'), meta('b', 1, '2026-12-02T00:00:00Z')];
		expect(keepPlan(kept, meta('c', 1, '2026-12-03T00:00:00Z'))).toEqual([]);
	});

	it('counts the same word in another workspace apart', () => {
		const kept = [
			meta('a', 1, '2026-12-01T00:00:00Z', 10, 2),
			meta('b', 1, '2026-12-02T00:00:00Z', 10, 2),
			meta('c', 1, '2026-12-03T00:00:00Z', 10, 2)
		];
		expect(keepPlan(kept, meta('d', 1, '2026-12-04T00:00:00Z'))).toEqual([]);
	});

	it('over the size limit drops whole words, the least recently recorded first, never the new take', () => {
		const kept = [
			meta('old1', 1, '2026-11-01T00:00:00Z', 40),
			meta('old2', 1, '2026-11-02T00:00:00Z', 40),
			meta('mid', 2, '2026-11-20T00:00:00Z', 40),
			meta('new2', 3, '2026-12-01T00:00:00Z', 10)
		];
		expect(keepPlan(kept, meta('in', 3, '2026-12-05T00:00:00Z', 30), 130)).toEqual(['old1', 'old2']);
	});

	it('a take larger than the whole limit is not kept at all', () => {
		expect(
			keepPlan([meta('a', 1, '2026-12-01T00:00:00Z')], meta('big', 2, '2026-12-05T00:00:00Z', KEEP_MAX_BYTES + 1))
		).toEqual(['big']);
	});
});

describe('the keep setting (this device, per user)', () => {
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

	it('is off by default and per user', () => {
		const s = storage();
		expect(readKeepRecordings(s, 7)).toBe(false);
		writeKeepRecordings(s, 7, true);
		expect(readKeepRecordings(s, 7)).toBe(true);
		expect(readKeepRecordings(s, 8)).toBe(false);
		expect(s.getItem(keepRecordingsKey(7))).toBe('1');
		writeKeepRecordings(s, 7, false);
		expect(s.getItem(keepRecordingsKey(7))).toBeNull();
	});

	it('is off without storage or a user', () => {
		expect(readKeepRecordings(null, 7)).toBe(false);
		expect(readKeepRecordings(storage(), null)).toBe(false);
	});
});

describe('the recording store (IndexedDB on this device)', () => {
	const take = (text: string) => new Blob([text], { type: 'audio/webm' });

	it('keeps takes per user, plays the first one back and prunes by the plan', async () => {
		const idb = new IDBFactory();
		const store = createRecordingStore({ indexedDB: idb, user: 7 });
		await store.keep({ workspace: 1, entryId: 5 }, take('one'), new Date('2026-12-01T00:00:00Z'));
		await store.keep({ workspace: 1, entryId: 5 }, take('two'), new Date('2026-12-02T00:00:00Z'));
		await store.keep({ workspace: 1, entryId: 5 }, take('three'), new Date('2026-12-03T00:00:00Z'));
		await store.keep({ workspace: 1, entryId: 5 }, take('four'), new Date('2026-12-04T00:00:00Z'));
		expect(await store.count()).toBe(3);
		const first = await store.first({ workspace: 1, entryId: 5 });
		expect(first?.at).toBe('2026-12-01T00:00:00.000Z');
		expect(await first?.blob.text()).toBe('one');
		expect(first?.blob.type).toBe('audio/webm');
		expect(await store.first({ workspace: 1, entryId: 6 })).toBeNull();

		const other = createRecordingStore({ indexedDB: idb, user: 8 });
		expect(await other.count()).toBe(0);
		expect(await other.first({ workspace: 1, entryId: 5 })).toBeNull();
	});

	it('clear deletes every take of the user and no one else’s', async () => {
		const idb = new IDBFactory();
		const mine = createRecordingStore({ indexedDB: idb, user: 7 });
		const theirs = createRecordingStore({ indexedDB: idb, user: 8 });
		await mine.keep({ workspace: 1, entryId: 5 }, take('a'), new Date('2026-12-01T00:00:00Z'));
		await theirs.keep({ workspace: 1, entryId: 5 }, take('b'), new Date('2026-12-01T00:00:00Z'));
		await mine.clear();
		expect(await mine.count()).toBe(0);
		expect(await theirs.count()).toBe(1);
	});

	it('without IndexedDB nothing is kept and nothing throws', async () => {
		const store = createRecordingStore({ indexedDB: null, user: 7 });
		await store.keep({ workspace: 1, entryId: 5 }, take('a'), new Date());
		expect(await store.count()).toBe(0);
		expect(await store.first({ workspace: 1, entryId: 5 })).toBeNull();
		await store.clear();
		expect(store.available).toBe(false);
	});
});
