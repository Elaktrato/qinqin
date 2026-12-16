// Files kept beside a Reader book in this browser's IndexedDB only (#467, #469): the photo a text was read from
// (bookPhotos.ts) and the PDF a book was read from (pdf/bookPdfs.ts). They are never uploaded, synced or backed up;
// one goes with its book from this device's library, and every file of a person goes when they sign out here.

import { reportDeviceFiles } from '#lib/native/index.ts';

/** Which files: the database and store they live in, how many a person keeps, the type of a file without one. */
export interface DeviceFileKind {
	dbName: string;
	store: string;
	/** At most this many per person on a device; the oldest go first. */
	max: number;
	type: string;
}

interface StoredFile {
	id: string;
	user: number;
	bookId: number;
	at: string;
	type: string;
	data: ArrayBuffer;
}

export interface DeviceFileStore {
	/** The book's file, or null. Never rejects. */
	get(bookId: number): Promise<Blob | null>;
	/** Keeps the book's file (replacing one), then drops the oldest over the kind's max. Never rejects. */
	put(bookId: number, file: Blob, at: Date): Promise<void>;
	/** Deletes the book's file. Never rejects. */
	delete(bookId: number): Promise<void>;
}

/** request: an IndexedDB request as a promise. */
export function request<T>(r: IDBRequest<T>): Promise<T> {
	return new Promise((resolve, reject) => {
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error);
	});
}

/** done: resolves when the transaction has committed, rejects when it fails or aborts. */
export function done(tx: IDBTransaction): Promise<void> {
	return new Promise((resolve, reject) => {
		tx.oncomplete = () => resolve();
		tx.onerror = () => reject(tx.error);
		tx.onabort = () => reject(tx.error);
	});
}

function openDb(kind: DeviceFileKind, factory: IDBFactory): Promise<IDBDatabase> {
	return new Promise((resolve, reject) => {
		const r = factory.open(kind.dbName, 1);
		r.onupgradeneeded = () => {
			if (!r.result.objectStoreNames.contains(kind.store))
				r.result.createObjectStore(kind.store, { keyPath: 'id' });
		};
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error);
	});
}

const key = (user: number, bookId: number): string => `${user}:${bookId}`;

async function filesOf(kind: DeviceFileKind, db: IDBDatabase, user: number): Promise<StoredFile[]> {
	const all = (await request(
		db.transaction(kind.store, 'readonly').objectStore(kind.store).getAll()
	)) as StoredFile[];
	return all.filter((p) => p.user === user);
}

/** The browser's IndexedDB, or null where there is none (a test, an old browser, a blocked storage). */
export function deviceIndexedDB(): IDBFactory | null {
	try {
		return typeof indexedDB === 'undefined' ? null : indexedDB;
	} catch {
		return null;
	}
}

/** deviceFileStore: one person's files of a kind in this browser. Without IndexedDB it keeps nothing. */
export function deviceFileStore(
	kind: DeviceFileKind,
	deps: { indexedDB: IDBFactory | null; user: number }
): DeviceFileStore {
	const factory = deps.indexedDB;
	let db: Promise<IDBDatabase> | null = null;
	const open = (): Promise<IDBDatabase> => (db ??= openDb(kind, factory as IDBFactory));
	return {
		async get(bookId) {
			if (!factory) return null;
			try {
				const row = (await request(
					(await open())
						.transaction(kind.store, 'readonly')
						.objectStore(kind.store)
						.get(key(deps.user, bookId))
				)) as StoredFile | undefined;
				return row ? new Blob([row.data], { type: row.type }) : null;
			} catch {
				return null;
			}
		},
		async put(bookId, file, at) {
			if (!factory) return;
			try {
				const row: StoredFile = {
					id: key(deps.user, bookId),
					user: deps.user,
					bookId,
					at: at.toISOString(),
					type: file.type || kind.type,
					data: await file.arrayBuffer()
				};
				const base = await open();
				const others = (await filesOf(kind, base, deps.user)).filter((p) => p.id !== row.id);
				others.sort((a, b) => (a.at < b.at ? -1 : a.at > b.at ? 1 : 0));
				const drop = others.slice(0, Math.max(0, others.length + 1 - kind.max));
				const tx = base.transaction(kind.store, 'readwrite');
				tx.objectStore(kind.store).put(row);
				for (const p of drop) tx.objectStore(kind.store).delete(p.id);
				await done(tx);
				// A file only this phone has holds the Android app on this web app's origin (#456).
				void reportDeviceFiles({ kept: true });
			} catch {
				// A full or blocked storage keeps no file; the book's text is on the server either way.
			}
		},
		async delete(bookId) {
			if (!factory) return;
			try {
				const tx = (await open()).transaction(kind.store, 'readwrite');
				tx.objectStore(kind.store).delete(key(deps.user, bookId));
				await done(tx);
				void reportDeviceFiles();
			} catch {
				// Nothing to delete where nothing could be kept.
			}
		}
	};
}

/** forgetDeviceFiles: every file of the kind of `user` in this browser goes (an explicit sign-out). Never rejects. */
export async function forgetDeviceFiles(kind: DeviceFileKind, factory: IDBFactory | null, user: number): Promise<void> {
	if (!factory) return;
	try {
		const db = await openDb(kind, factory);
		const ids = (await filesOf(kind, db, user)).map((p) => p.id);
		const tx = db.transaction(kind.store, 'readwrite');
		for (const id of ids) tx.objectStore(kind.store).delete(id);
		await done(tx);
		db.close();
		void reportDeviceFiles();
	} catch {
		// Nothing kept, nothing to forget.
	}
}
