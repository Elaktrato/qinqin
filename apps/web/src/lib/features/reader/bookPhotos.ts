// The photo of a book sent from Search's photo lookup (#467): kept in this browser's IndexedDB only, beside the
// book's text on the server. It is never uploaded, synced or backed up; the server never keeps a lookup photo. It is
// deleted with its book from this device's library, and every photo of a person goes when they sign out here.

/** At most this many photos per person on a device; the oldest go first. */
export const BOOK_PHOTOS_MAX = 50;

const DB_NAME = 'qinqin-book-photos';
const STORE = 'photos';

interface StoredPhoto {
	id: string;
	user: number;
	bookId: number;
	at: string;
	type: string;
	data: ArrayBuffer;
}

export interface BookPhotoStore {
	/** The book's photo, or null. Never rejects. */
	get(bookId: number): Promise<Blob | null>;
	/** Keeps the book's photo (replacing one), then drops the oldest over BOOK_PHOTOS_MAX. Never rejects. */
	put(bookId: number, photo: Blob, at: Date): Promise<void>;
	/** Deletes the book's photo. Never rejects. */
	delete(bookId: number): Promise<void>;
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

const key = (user: number, bookId: number): string => `${user}:${bookId}`;

async function photosOf(db: IDBDatabase, user: number): Promise<StoredPhoto[]> {
	const all = (await request(db.transaction(STORE, 'readonly').objectStore(STORE).getAll())) as StoredPhoto[];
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

/** bookPhotoStore: one person's book photos in this browser. Without IndexedDB it keeps nothing. */
export function bookPhotoStore(deps: { indexedDB: IDBFactory | null; user: number }): BookPhotoStore {
	const factory = deps.indexedDB;
	let db: Promise<IDBDatabase> | null = null;
	const open = (): Promise<IDBDatabase> => (db ??= openDb(factory as IDBFactory));
	return {
		async get(bookId) {
			if (!factory) return null;
			try {
				const row = (await request(
					(await open()).transaction(STORE, 'readonly').objectStore(STORE).get(key(deps.user, bookId))
				)) as StoredPhoto | undefined;
				return row ? new Blob([row.data], { type: row.type }) : null;
			} catch {
				return null;
			}
		},
		async put(bookId, photo, at) {
			if (!factory) return;
			try {
				const row: StoredPhoto = {
					id: key(deps.user, bookId),
					user: deps.user,
					bookId,
					at: at.toISOString(),
					type: photo.type || 'image/jpeg',
					data: await photo.arrayBuffer()
				};
				const base = await open();
				const others = (await photosOf(base, deps.user)).filter((p) => p.id !== row.id);
				others.sort((a, b) => (a.at < b.at ? -1 : a.at > b.at ? 1 : 0));
				const drop = others.slice(0, Math.max(0, others.length + 1 - BOOK_PHOTOS_MAX));
				const tx = base.transaction(STORE, 'readwrite');
				tx.objectStore(STORE).put(row);
				for (const p of drop) tx.objectStore(STORE).delete(p.id);
				await done(tx);
			} catch {
				// A full or blocked storage keeps no photo; the book's text is on the server either way.
			}
		},
		async delete(bookId) {
			if (!factory) return;
			try {
				const tx = (await open()).transaction(STORE, 'readwrite');
				tx.objectStore(STORE).delete(key(deps.user, bookId));
				await done(tx);
			} catch {
				// Nothing to delete where nothing could be kept.
			}
		}
	};
}

/** forgetBookPhotos: every book photo of `user` in this browser goes (an explicit sign-out). Never rejects. */
export async function forgetBookPhotos(factory: IDBFactory | null, user: number): Promise<void> {
	if (!factory) return;
	try {
		const db = await openDb(factory);
		const ids = (await photosOf(db, user)).map((p) => p.id);
		const tx = db.transaction(STORE, 'readwrite');
		for (const id of ids) tx.objectStore(STORE).delete(id);
		await done(tx);
		db.close();
	} catch {
		// Nothing kept, nothing to forget.
	}
}
