import { IDBFactory } from 'fake-indexeddb';
import fixture from '../../../../../docs/contracts/pwa/outbox-v3.json';
import { describe, expect, it } from 'vitest';
import { isRowItem, itemKey, type EventItem, type OutboxItem, type RowItem } from './outbox';
import fixtureV4 from '../../../../../docs/contracts/pwa/outbox-v4.json';
import { writePending } from '#lib/features/scripts/pending.ts';
import { setupCacheKey } from '#lib/features/flashcards/setup/setupStore.svelte.ts';
import {
	OUTBOX_DB,
	OUTBOX_KEY_V2,
	createOutboxStore,
	deviceOutboxSize,
	pendingElsewhere,
	reportingStore,
	type OutboxStore,
	type OutboxStoreKind
} from './outboxStore';

function item(id: string, userId: number | null = 1, queuedAt = '2026-11-25T08:00:00.000Z'): EventItem {
	return {
		userId,
		queuedAt,
		event: {
			id,
			workspaceId: 7,
			device: 'web',
			ts: queuedAt,
			type: 'review',
			payload: { cardId: 'c', mode: 'vocab', grade: 3 }
		}
	};
}

function memoryStorage(initial: Record<string, string> = {}): Storage {
	const data = new Map(Object.entries(initial));
	return {
		get length() {
			return data.size;
		},
		clear: () => data.clear(),
		getItem: (k) => data.get(k) ?? null,
		key: (i) => [...data.keys()][i] ?? null,
		removeItem: (k) => void data.delete(k),
		setItem: (k, v) => void data.set(k, String(v))
	};
}

/** Every record of the store, read through a second connection (what another tab sees). */
async function persisted(factory: IDBFactory): Promise<OutboxItem[]> {
	const db = await new Promise<IDBDatabase>((resolve, reject) => {
		const open = factory.open(OUTBOX_DB);
		open.onsuccess = () => resolve(open.result);
		open.onerror = () => reject(open.error);
	});
	const all = await new Promise<OutboxItem[]>((resolve, reject) => {
		const req = db.transaction('items').objectStore('items').getAll();
		req.onsuccess = () => resolve(req.result as OutboxItem[]);
		req.onerror = () => reject(req.error);
	});
	db.close();
	return all;
}

describe('IndexedDB outbox store', () => {
	it('put resolves only once the record is committed, and the mirror answers at once', async () => {
		const factory = new IDBFactory();
		const store = createOutboxStore({ indexedDB: factory, local: () => null });
		await store.load();
		const pending = store.put(item('A'));
		expect(store.items().map(itemKey)).toEqual(['A']);
		await pending;
		expect((await persisted(factory)).map(itemKey)).toEqual(['A']);
	});

	it('keeps one record per event id (a repeat put replaces)', async () => {
		const factory = new IDBFactory();
		const store = createOutboxStore({ indexedDB: factory, local: () => null });
		await store.load();
		await store.put(item('A', null));
		await store.put(item('A', 2));
		expect(store.items()).toHaveLength(1);
		expect((await persisted(factory)).map((i) => i.userId)).toEqual([2]);
	});

	it('remove deletes only the named records', async () => {
		const factory = new IDBFactory();
		const store = createOutboxStore({ indexedDB: factory, local: () => null });
		await store.load();
		await store.put(item('A'));
		await store.put(item('B'));
		await store.remove(['A']);
		expect(store.items().map(itemKey)).toEqual(['B']);
		expect((await persisted(factory)).map(itemKey)).toEqual(['B']);
	});

	it('a new instance (a restart) finds what an older one committed, oldest first', async () => {
		const factory = new IDBFactory();
		const first = createOutboxStore({ indexedDB: factory, local: () => null });
		await first.load();
		await first.put(item('B', 1, '2026-11-25T09:00:00.000Z'));
		await first.put(item('A', 1, '2026-11-25T08:00:00.000Z'));
		const second = createOutboxStore({ indexedDB: factory, local: () => null });
		await second.load();
		expect(second.items().map(itemKey)).toEqual(['A', 'B']);
	});

	it('two tabs add and remove per record: no lost update', async () => {
		const factory = new IDBFactory();
		const tab1 = createOutboxStore({ indexedDB: factory, local: () => null });
		const tab2 = createOutboxStore({ indexedDB: factory, local: () => null });
		await tab1.load();
		await tab2.load();
		await Promise.all([tab1.put(item('A')), tab2.put(item('B'))]);
		await tab1.remove(['A']);
		await tab2.load();
		expect(tab2.items().map(itemKey)).toEqual(['B']);
		await tab1.load();
		expect(tab1.items().map(itemKey)).toEqual(['B']);
	});

	it('a load racing a put keeps the put in the mirror', async () => {
		const factory = new IDBFactory();
		const store = createOutboxStore({ indexedDB: factory, local: () => null });
		await store.load();
		const loading = store.load();
		const putting = store.put(item('A'));
		await Promise.all([loading, putting]);
		expect(store.items().map(itemKey)).toEqual(['A']);
	});

	it('migrates the v2 localStorage queue once and removes the key', async () => {
		const factory = new IDBFactory();
		const local = memoryStorage({ [OUTBOX_KEY_V2]: JSON.stringify([item('A'), item('B', 2), { junk: true }]) });
		const store = createOutboxStore({ indexedDB: factory, local: () => local });
		await store.load();
		expect(store.items().map(itemKey)).toEqual(['A', 'B']);
		expect(local.getItem(OUTBOX_KEY_V2)).toBeNull();
		expect((await persisted(factory)).map(itemKey)).toEqual(['A', 'B']);
		// A second start finds nothing to migrate and changes nothing.
		const again = createOutboxStore({ indexedDB: factory, local: () => local });
		await again.load();
		expect(again.items()).toHaveLength(2);
	});

	it('falls back to localStorage when IndexedDB is missing', async () => {
		const local = memoryStorage();
		const store = createOutboxStore({ indexedDB: null, local: () => local });
		await store.load();
		await store.put(item('A'));
		expect(JSON.parse(local.getItem(OUTBOX_KEY_V2)!)).toHaveLength(1);
		await store.remove(['A']);
		expect(local.getItem(OUTBOX_KEY_V2)).toBeNull();
		expect(store.kind).toBe('localStorage');
	});

	it('falls back to localStorage when opening the database fails, keeping the queue', async () => {
		const broken = {
			open() {
				const req = {} as IDBOpenDBRequest;
				queueMicrotask(() => req.onerror?.(new Event('error')));
				return req;
			}
		} as unknown as IDBFactory;
		const local = memoryStorage({ [OUTBOX_KEY_V2]: JSON.stringify([item('A')]) });
		const store = createOutboxStore({ indexedDB: broken, local: () => local });
		await store.load();
		expect(store.items().map(itemKey)).toEqual(['A']);
		await store.put(item('B'));
		expect(JSON.parse(local.getItem(OUTBOX_KEY_V2)!)).toHaveLength(2);
		expect(store.kind).toBe('localStorage');
	});

	it('keeps the queue in memory when nothing can persist, and never rejects', async () => {
		const store = createOutboxStore({ indexedDB: null, local: () => null });
		await store.load();
		await store.put(item('A'));
		expect(store.items()).toHaveLength(1);
		await store.remove(['A']);
		expect(store.items()).toHaveLength(0);
	});
});

describe('the contract fixture (docs/contracts/pwa/outbox-v3.json)', () => {
	for (const c of fixture.migration) {
		it(`migration: ${c.name}`, async () => {
			const factory = new IDBFactory();
			const local = memoryStorage(c.v2 === null ? {} : { [OUTBOX_KEY_V2]: JSON.stringify(c.v2) });
			const seed = createOutboxStore({ indexedDB: factory, local: () => null });
			await seed.load();
			for (const existing of c.store) await seed.put(existing as OutboxItem);
			const store = createOutboxStore({ indexedDB: factory, local: () => local });
			await store.load();
			expect(store.items()).toEqual(c.expect.items);
			expect(local.getItem(OUTBOX_KEY_V2) === null).toBe(c.expect.v2KeyRemoved);
			expect(await persisted(factory)).toEqual(c.expect.items);
		});
	}
	for (const c of fixture.order.cases) {
		it(`order: ${c.name}`, async () => {
			const store = createOutboxStore({ indexedDB: new IDBFactory(), local: () => null });
			await store.load();
			for (const i of c.items) await store.put(i as OutboxItem);
			expect(store.items().map(itemKey)).toEqual(c.expect);
		});
	}
});

/** A v3 database as the previous version left it: version 1, store `items` keyed by `event.id`. */
async function v3Database(factory: IDBFactory, records: readonly unknown[]): Promise<void> {
	const db = await new Promise<IDBDatabase>((resolve, reject) => {
		const open = factory.open(OUTBOX_DB, 1);
		open.onupgradeneeded = () => open.result.createObjectStore('items', { keyPath: 'event.id' });
		open.onsuccess = () => resolve(open.result);
		open.onerror = () => reject(open.error);
	});
	await new Promise<void>((resolve, reject) => {
		const tx = db.transaction('items', 'readwrite');
		for (const record of records) tx.objectStore('items').put(record);
		tx.oncomplete = () => resolve();
		tx.onerror = () => reject(tx.error);
	});
	db.close();
}

describe('the contract fixture (docs/contracts/pwa/outbox-v4.json)', () => {
	for (const c of fixtureV4.migration) {
		it(`migration: ${c.name}`, async () => {
			const factory = new IDBFactory();
			await v3Database(factory, c.v3);
			const store = createOutboxStore({ indexedDB: factory, local: () => null });
			await store.load();
			expect(store.items().map(itemKey)).toEqual(c.expect.keys);
			expect(store.items()).toEqual(c.v3);
			expect(store.kind).toBe('indexedDB');
			// The records live on under their keys: a put of the same event id replaces, a remove deletes.
			if (c.v3.length > 0) {
				await store.remove([c.expect.keys[0]]);
				const again = createOutboxStore({ indexedDB: factory, local: () => null });
				await again.load();
				expect(again.items().map(itemKey)).toEqual(c.expect.keys.slice(1));
			}
		});
	}

	it('keeps a row item under its row key beside the events, and a restart finds both', async () => {
		const factory = new IDBFactory();
		const store = createOutboxStore({ indexedDB: factory, local: () => null });
		await store.load();
		const row = fixtureV4.order.cases[0].items[2] as unknown as RowItem;
		await store.put(item('E1'));
		await store.put(row);
		await store.put({ ...row, row: { ...row.row, mode: 'edit' } });
		const restarted = createOutboxStore({ indexedDB: factory, local: () => null });
		await restarted.load();
		expect(restarted.items().map(itemKey).sort()).toEqual(['E1', row.row.key].sort());
		expect((restarted.items().find(isRowItem) as RowItem).row.mode).toBe('edit');
		await restarted.remove([row.row.key]);
		expect(restarted.items().map(itemKey)).toEqual(['E1']);
	});

	it('the localStorage fallback keeps row items too', async () => {
		const local = memoryStorage();
		const store = createOutboxStore({ indexedDB: null, local: () => local });
		const row = fixtureV4.order.cases[0].items[2] as unknown as RowItem;
		await store.put(row);
		await store.put(item('E1'));
		expect(
			createOutboxStore({ indexedDB: null, local: () => local })
				.items()
				.map(itemKey)
		).toEqual([row.row.key, 'E1']);
	});
});

describe('the device outbox size for the Android shell (#456)', () => {
	it('counts every user and both stores, and only reads', async () => {
		const factory = new IDBFactory();
		const store = createOutboxStore({ indexedDB: factory, local: () => null });
		await store.load();
		await store.put(item('A', 1));
		await store.put(item('B', 2));
		const local = memoryStorage({ [OUTBOX_KEY_V2]: JSON.stringify([item('C')]) });
		expect(await deviceOutboxSize({ indexedDB: factory, local: () => local })).toBe(3);
		// Nothing migrated: the localStorage array is where it was.
		expect(local.getItem(OUTBOX_KEY_V2)).not.toBeNull();
		expect((await persisted(factory)).map(itemKey).sort()).toEqual(['A', 'B']);
		expect(await deviceOutboxSize({ indexedDB: null, local: () => local })).toBe(1);
	});

	it('rejects when the database cannot be read: an unknown count is not 0', async () => {
		const broken = {
			open: () => {
				throw new Error('blocked');
			}
		} as unknown as IDBFactory;
		await expect(deviceOutboxSize({ indexedDB: broken, local: () => null })).rejects.toThrow('blocked');
		// What waits elsewhere is a safe lower bound: a count above 0 is told even so.
		const local = memoryStorage({ [OUTBOX_KEY_V2]: JSON.stringify([item('C')]) });
		expect(await deviceOutboxSize({ indexedDB: broken, local: () => local })).toBe(1);
	});

	it('reportingStore, after falling back from IndexedDB, tells only a count above 0', async () => {
		const counts: number[] = [];
		let held: OutboxItem[] = [];
		let kind: OutboxStoreKind = 'indexedDB';
		const fallen: OutboxStore = {
			get kind() {
				return kind;
			},
			items: () => held,
			load: async () => {
				kind = 'localStorage';
			},
			put: async (i) => {
				held = [...held, i];
			},
			remove: async () => {
				held = [];
			}
		};
		const store = reportingStore(
			fallen,
			() => null,
			(n) => counts.push(n)
		);
		await store.load();
		expect(counts).toEqual([]);
		await store.put(item('A'));
		expect(counts).toEqual([1, 1]);
		await store.remove(['A']);
		expect(counts).toEqual([1, 1]);
	});

	it('reportingStore tells the count after every change, at once on a put', async () => {
		const counts: number[] = [];
		const store = reportingStore(
			createOutboxStore({ indexedDB: new IDBFactory(), local: () => null }),
			() => null,
			(n) => counts.push(n)
		);
		await store.load();
		const pending = store.put(item('A'));
		expect(counts).toEqual([0, 1]);
		await pending;
		await store.remove(['A']);
		expect(counts).toEqual([0, 1, 1, 0]);
		expect(store.kind).toBe('indexedDB');
	});
});

describe('what else waits to be sent (#456)', () => {
	it('counts offline script answers and an unsaved study setup, written by their own modules', () => {
		const local = memoryStorage();
		const event = item('S').event;
		writePending(local, 7, [
			{ ...event, type: 'script' },
			{ ...event, id: 'T', type: 'script' }
		]);
		local.setItem(setupCacheKey(1, 7), JSON.stringify({ raw: {}, pending: { newPerDay: 5 } }));
		local.setItem(setupCacheKey(1, 8), JSON.stringify({ raw: {}, pending: null }));
		local.setItem('qinqin.other', '[1,2,3]');
		expect(pendingElsewhere(local)).toBe(3);
		expect(pendingElsewhere(null)).toBe(0);
	});
});
