// Where the review outbox keeps its items (docs/contracts/pwa/outbox-v3.json, v4: outbox-v4.json).
//
// IndexedDB, one record per item: a review under its event id, a queued card write (#455) under its row key, so that (1) an item
// is committed to disk when `put` resolves (`durability: 'strict'`; the old
// localStorage copy was flushed by Chromium late, and a force-stop within
// seconds of a grade lost reviews the UI had shown as saved) and (2) two tabs
// add and remove records without rewriting each other's (no whole-array lost
// update). The synchronous readers (pending counts, the offline banner, the
// study history) read an in-memory mirror, which `load` refreshes from the
// store.
//
// Where IndexedDB is missing or refuses (private mode, a blocked database) the
// store falls back to the v2 localStorage array and, with no storage at all, to
// memory for this session: reviews are still queued and retried, just not as
// durable. Nothing here ever rejects: a store that cannot persist keeps the
// mirror and says so through `kind`.

import { byQueue, itemKey, type OutboxItem, type QueuedRow } from './outbox';
import { STUDY_COLLECTIONS } from './rows';
import type { StudyEventBody } from '#lib/api/types.ts';

/** The pre-v3 queue: a JSON array in localStorage. Migrated once, then removed. */
export const OUTBOX_KEY_V2 = 'qinqin.study.pending.v2';
export const OUTBOX_DB = 'qinqin-outbox';
const OUTBOX_STORE = 'items';
/** Version 1 (v3): keyPath 'event.id'. Version 2 (v4): out-of-line keys (an event id or a row key). */
export const OUTBOX_DB_VERSION = 2;

export type OutboxStoreKind = 'indexedDB' | 'localStorage';

export interface OutboxStore {
	readonly kind: OutboxStoreKind;
	/** The queue, oldest first. Synchronous: the mirror. */
	items(): readonly OutboxItem[];
	/** Re-reads the persistent copy into the mirror (another tab's changes; the first call also migrates v2). */
	load(): Promise<void>;
	/** Adds or replaces the item by its key (itemKey); resolves once it is committed (or cannot be). */
	put(item: OutboxItem): Promise<void>;
	/** Removes the items with these keys (event ids, row keys). */
	remove(ids: readonly string[]): Promise<void>;
}

export interface OutboxStoreDeps {
	/** The IndexedDB factory; null where there is none. */
	indexedDB: IDBFactory | null;
	local(): Storage | null;
}

function isEventBody(value: unknown): value is StudyEventBody {
	if (typeof value !== 'object' || value === null) return false;
	const event = value as Record<string, unknown>;
	return (
		typeof event.id === 'string' &&
		typeof event.workspaceId === 'number' &&
		typeof event.ts === 'string' &&
		typeof event.type === 'string'
	);
}

function isQueuedRow(value: unknown): value is QueuedRow {
	if (typeof value !== 'object' || value === null) return false;
	const row = value as Record<string, unknown>;
	return (
		typeof row.key === 'string' &&
		typeof row.workspaceId === 'number' &&
		(STUDY_COLLECTIONS as readonly unknown[]).includes(row.collection) &&
		(row.mode === 'add' || row.mode === 'edit') &&
		typeof row.body === 'object' &&
		row.body !== null &&
		typeof row.stamp === 'string' &&
		(row.knownAt === undefined || typeof row.knownAt === 'string')
	);
}

/** Whether a stored value is a well-formed outbox item (an event or a row write with its owner and queue time). */
export function isOutboxItem(value: unknown): value is OutboxItem {
	if (typeof value !== 'object' || value === null) return false;
	const item = value as Record<string, unknown>;
	return (
		(item.userId === null || typeof item.userId === 'number') &&
		typeof item.queuedAt === 'string' &&
		(isEventBody(item.event) || isQueuedRow(item.row))
	);
}

function sorted(items: Iterable<OutboxItem>): OutboxItem[] {
	return [...items].sort(byQueue);
}

/** The localStorage array of the v2 contract; with no usable storage, memory. */
class LocalStore implements OutboxStore {
	readonly kind = 'localStorage';
	readonly #local: () => Storage | null;
	#memory: OutboxItem[] = [];

	constructor(local: () => Storage | null) {
		this.#local = local;
	}

	/** Adds the items whose event ids the queue does not hold yet. */
	adopt(items: readonly OutboxItem[]): void {
		const all = [...this.items()];
		const known = new Set(all.map(itemKey));
		const fresh = items.filter((item) => !known.has(itemKey(item)));
		if (fresh.length > 0) this.#write([...all, ...fresh]);
	}

	items(): readonly OutboxItem[] {
		const read = this.#read();
		if (read !== null) this.#memory = read;
		return this.#memory;
	}

	async load(): Promise<void> {
		this.items();
	}

	put(item: OutboxItem): Promise<void> {
		const all = [...this.items()];
		const at = all.findIndex((existing) => itemKey(existing) === itemKey(item));
		if (at >= 0) all[at] = item;
		else all.push(item);
		this.#write(all);
		return Promise.resolve();
	}

	remove(ids: readonly string[]): Promise<void> {
		const drop = new Set(ids);
		const all = this.items();
		const kept = all.filter((item) => !drop.has(itemKey(item)));
		if (kept.length !== all.length) this.#write(kept);
		return Promise.resolve();
	}

	/** null: no readable storage (the memory copy is the queue). */
	#read(): OutboxItem[] | null {
		try {
			const store = this.#local();
			if (store === null) return null;
			const raw = store.getItem(OUTBOX_KEY_V2);
			if (raw === null) return [];
			const parsed: unknown = JSON.parse(raw);
			return Array.isArray(parsed) ? parsed.filter(isOutboxItem) : [];
		} catch {
			return null;
		}
	}

	#write(items: OutboxItem[]): void {
		this.#memory = items;
		try {
			const store = this.#local();
			if (store === null) return;
			if (items.length === 0) store.removeItem(OUTBOX_KEY_V2);
			else store.setItem(OUTBOX_KEY_V2, JSON.stringify(items));
		} catch {
			// Storage unavailable (private mode): the queue lives in memory.
		}
	}
}

function request<T>(req: IDBRequest<T>): Promise<T> {
	return new Promise((resolve, reject) => {
		req.onsuccess = () => resolve(req.result);
		req.onerror = () => reject(req.error ?? new Error('indexedDB request failed'));
	});
}

/** Resolves when the transaction is committed to disk; rejects when it aborts. */
function committed(tx: IDBTransaction): Promise<void> {
	return new Promise((resolve, reject) => {
		tx.oncomplete = () => resolve();
		tx.onerror = () => reject(tx.error ?? new Error('indexedDB transaction failed'));
		tx.onabort = () => reject(tx.error ?? new Error('indexedDB transaction aborted'));
	});
}

function open(factory: IDBFactory): Promise<IDBDatabase> {
	return new Promise((resolve, reject) => {
		const req = factory.open(OUTBOX_DB, OUTBOX_DB_VERSION);
		req.onupgradeneeded = (e) => {
			const db = req.result;
			// v4: out-of-line keys, an event id (the server's idempotency key) or a row key.
			if (e.oldVersion < 1 || !db.objectStoreNames.contains(OUTBOX_STORE)) {
				db.createObjectStore(OUTBOX_STORE);
				return;
			}
			// v3 -> v4: the records move into a store with out-of-line keys under their event ids, in the upgrade's
			// own transaction (all or nothing).
			const tx = req.transaction!;
			const read = tx.objectStore(OUTBOX_STORE).getAll();
			read.onsuccess = () => {
				db.deleteObjectStore(OUTBOX_STORE);
				const store = db.createObjectStore(OUTBOX_STORE);
				for (const value of read.result as unknown[]) if (isOutboxItem(value)) store.put(value, itemKey(value));
			};
		};
		req.onsuccess = () => resolve(req.result);
		req.onerror = () => reject(req.error ?? new Error('indexedDB open failed'));
		req.onblocked = () => reject(new Error('indexedDB open blocked'));
	});
}

class IdbStore implements OutboxStore {
	readonly #factory: IDBFactory;
	readonly #local: () => Storage | null;
	#db: Promise<IDBDatabase> | null = null;
	#mirror = new Map<string, OutboxItem>();
	// Changes made to the mirror whose transaction has not completed: a load
	// that read the store earlier must not undo them.
	readonly #inFlight = new Map<string, { item: OutboxItem | null }>();
	#fallback: LocalStore | null = null;
	#migrated = false;

	constructor(factory: IDBFactory, local: () => Storage | null) {
		this.#factory = factory;
		this.#local = local;
	}

	get kind(): OutboxStoreKind {
		return this.#fallback === null ? 'indexedDB' : 'localStorage';
	}

	items(): readonly OutboxItem[] {
		return this.#fallback !== null ? this.#fallback.items() : sorted(this.#mirror.values());
	}

	async load(): Promise<void> {
		if (this.#fallback !== null) return this.#fallback.load();
		try {
			const db = await this.#connect();
			if (!this.#migrated) {
				this.#migrated = true;
				await this.#migrate(db);
			}
			const read = await request(db.transaction(OUTBOX_STORE).objectStore(OUTBOX_STORE).getAll());
			const next = new Map<string, OutboxItem>();
			for (const value of read as unknown[]) if (isOutboxItem(value)) next.set(itemKey(value), value);
			for (const [id, change] of this.#inFlight) {
				if (change.item === null) next.delete(id);
				else next.set(id, change.item);
			}
			this.#mirror = next;
		} catch (err) {
			this.#degrade(err);
		}
	}

	put(item: OutboxItem): Promise<void> {
		if (this.#fallback !== null) return this.#fallback.put(item);
		const key = itemKey(item);
		return this.#change(key, item, (store) => void store.put(item, key));
	}

	async remove(ids: readonly string[]): Promise<void> {
		if (this.#fallback !== null) return this.#fallback.remove(ids);
		const present = ids.filter((id) => this.#mirror.has(id) || this.#inFlight.has(id));
		if (present.length === 0) return;
		await Promise.all(present.map((id) => this.#change(id, null, (store) => void store.delete(id))));
	}

	#connect(): Promise<IDBDatabase> {
		this.#db ??= open(this.#factory);
		return this.#db;
	}

	async #change(id: string, item: OutboxItem | null, apply: (store: IDBObjectStore) => void): Promise<void> {
		const change = { item };
		this.#inFlight.set(id, change);
		if (item === null) this.#mirror.delete(id);
		else this.#mirror.set(id, item);
		try {
			const db = await this.#connect();
			const tx = db.transaction(OUTBOX_STORE, 'readwrite', { durability: 'strict' });
			apply(tx.objectStore(OUTBOX_STORE));
			await committed(tx);
		} catch (err) {
			this.#degrade(err);
		} finally {
			if (this.#inFlight.get(id) === change) this.#inFlight.delete(id);
		}
	}

	/** v2 localStorage items move into the store in one committed transaction; then the key goes. */
	async #migrate(db: IDBDatabase): Promise<void> {
		let raw: string | null;
		try {
			raw = this.#local()?.getItem(OUTBOX_KEY_V2) ?? null;
		} catch {
			return;
		}
		if (raw === null) return;
		let old: OutboxItem[] = [];
		try {
			const parsed: unknown = JSON.parse(raw);
			if (Array.isArray(parsed)) old = parsed.filter(isOutboxItem);
		} catch {
			// Corrupt: nothing can be retried; the key is removed below.
		}
		if (old.length > 0) {
			const tx = db.transaction(OUTBOX_STORE, 'readwrite', { durability: 'strict' });
			const store = tx.objectStore(OUTBOX_STORE);
			for (const item of old) {
				// An id already in the store is the newer copy.
				const existing = await request(store.getKey(itemKey(item)));
				if (existing === undefined) store.put(item, itemKey(item));
			}
			await committed(tx);
		}
		try {
			this.#local()?.removeItem(OUTBOX_KEY_V2);
		} catch {
			// Left behind: the next start migrates the same ids again, harmlessly.
		}
	}

	/** The database failed: the queue goes on in the localStorage array, seeded with the mirror. */
	#degrade(err: unknown): void {
		if (this.#fallback !== null) return;
		console.warn('review outbox: IndexedDB unavailable; using localStorage', err);
		const fallback = new LocalStore(this.#local);
		fallback.adopt(sorted(this.#mirror.values()));
		this.#fallback = fallback;
	}
}

/** The outbox's storage: IndexedDB when the browser has it, localStorage otherwise. */
export function createOutboxStore(deps: OutboxStoreDeps): OutboxStore {
	return deps.indexedDB === null ? new LocalStore(deps.local) : new IdbStore(deps.indexedDB, deps.local);
}

// What else waits in this origin's localStorage to be sent (#456): offline script answers
// (features/scripts/pending.ts, one list per workspace) and a study setup change not saved yet
// (features/flashcards/setup/setupStore.svelte.ts, `pending` in its cache). outboxStore.test.ts writes both through
// their own modules, so a change of their keys fails it.
const SCRIPTS_PENDING_PREFIX = 'qinqin.scripts.pending.';
const SETUP_CACHE_PREFIX = 'qinqin.study.setup.';

/** storageOf: the storage `local` gives, or null when asking for it throws (blocked storage). */
function storageOf(local: () => Storage | null): Storage | null {
	try {
		return local();
	} catch {
		return null;
	}
}

/** pendingElsewhere counts the script answers and unsaved setup changes waiting in `local`. */
export function pendingElsewhere(local: Storage | null): number {
	if (local === null) return 0;
	let n = 0;
	try {
		for (let i = 0; i < local.length; i++) {
			const k = local.key(i);
			if (k === null) continue;
			const scripts = k.startsWith(SCRIPTS_PENDING_PREFIX);
			if (!scripts && !k.startsWith(SETUP_CACHE_PREFIX)) continue;
			let value: unknown = null;
			try {
				value = JSON.parse(local.getItem(k) ?? 'null');
			} catch {
				continue;
			}
			if (scripts) n += Array.isArray(value) ? value.length : 0;
			else if (typeof value === 'object' && value !== null && (value as { pending?: unknown }).pending) n += 1;
		}
	} catch {
		// Unreadable storage holds nothing we could send either.
	}
	return n;
}

/**
 * deviceOutboxSize: how many items wait in this origin's outbox, for every user (not only the signed-in one), and
 * what else waits to be sent (pendingElsewhere). The
 * Android app moves a plain-http server between its own web app and the one built into the APK, whose data live in
 * different origins, only while this is 0 (#456, lib/native/handover.ts). It only reads: no migration, and the
 * database connection is closed again. An item in both the database and the localStorage array counts twice, which
 * errs on the side of waiting.
 */
export async function deviceOutboxSize(deps: OutboxStoreDeps): Promise<number> {
	const local = new LocalStore(deps.local).items().length + pendingElsewhere(storageOf(deps.local));
	if (deps.indexedDB === null) return local;
	// A database that cannot be read rejects when nothing else waits: an unknown count must not pass for 0 (the caller
	// keeps the last one). When something else waits, that is a safe lower bound: any count above 0 holds the switch.
	try {
		const db = await open(deps.indexedDB);
		try {
			return local + (await request(db.transaction(OUTBOX_STORE).objectStore(OUTBOX_STORE).count()));
		} finally {
			db.close();
		}
	} catch (err) {
		if (local > 0) return local;
		throw err;
	}
}

/**
 * reportingStore: `store`, telling `report` how many items it holds (plus pendingElsewhere) after every load, put and
 * remove, so the
 * Android shell's count (#456) never lags behind a review written to the outbox, even one still being sent.
 */
export function reportingStore(
	store: OutboxStore,
	local: () => Storage | null,
	report: (count: number) => void
): OutboxStore {
	// A store that wanted IndexedDB but fell back to localStorage cannot see what an earlier session left in the
	// database: it tells only a count above 0 (a safe lower bound), never 0, and otherwise the shell keeps its last one.
	const wanted = store.kind;
	const tell = () => {
		const n = store.items().length + pendingElsewhere(storageOf(local));
		if (store.kind === wanted || n > 0) report(n);
	};
	return {
		get kind() {
			return store.kind;
		},
		items: () => store.items(),
		load: () => store.load().finally(tell),
		put: (item) => {
			const done = store.put(item);
			tell();
			return done.finally(tell);
		},
		remove: (ids) => store.remove(ids).finally(tell)
	};
}
