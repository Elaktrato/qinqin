import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';
import { BOOK_PHOTOS_MAX, bookPhotoStore, forgetBookPhotos } from './bookPhotos';

const photo = (s: string) => new Blob([s], { type: 'image/jpeg' });
const text = (b: Blob | null) => (b ? b.text() : Promise.resolve(null));

describe('the photos of books sent from a photo lookup (#467), kept on this device only', () => {
	it('keeps one photo per book of a user and gives it back', async () => {
		const idb = new IDBFactory();
		const mine = bookPhotoStore({ indexedDB: idb, user: 1 });
		await mine.put(5, photo('sign'), new Date('2026-12-12T10:00:00Z'));
		expect(await text(await mine.get(5))).toBe('sign');
		expect((await mine.get(5))?.type).toBe('image/jpeg');
		await mine.put(5, photo('again'), new Date('2026-12-12T11:00:00Z'));
		expect(await text(await mine.get(5))).toBe('again');
		expect(await mine.get(6)).toBeNull();
	});

	it("never shows another user's photo", async () => {
		const idb = new IDBFactory();
		await bookPhotoStore({ indexedDB: idb, user: 1 }).put(5, photo('mine'), new Date());
		expect(await bookPhotoStore({ indexedDB: idb, user: 2 }).get(5)).toBeNull();
	});

	it('deletes a book’s photo, and every photo of a user on sign-out', async () => {
		const idb = new IDBFactory();
		const mine = bookPhotoStore({ indexedDB: idb, user: 1 });
		const theirs = bookPhotoStore({ indexedDB: idb, user: 2 });
		await mine.put(5, photo('a'), new Date());
		await mine.put(6, photo('b'), new Date());
		await theirs.put(7, photo('c'), new Date());
		await mine.delete(5);
		expect(await mine.get(5)).toBeNull();
		await forgetBookPhotos(idb, 1);
		expect(await mine.get(6)).toBeNull();
		expect(await text(await theirs.get(7))).toBe('c');
	});

	it('keeps at most BOOK_PHOTOS_MAX photos per user, dropping the oldest', async () => {
		const idb = new IDBFactory();
		const mine = bookPhotoStore({ indexedDB: idb, user: 1 });
		for (let i = 0; i <= BOOK_PHOTOS_MAX; i++)
			await mine.put(i + 1, photo(`p${i}`), new Date(Date.UTC(2026, 0, 1, 0, i)));
		expect(await mine.get(1)).toBeNull();
		expect(await text(await mine.get(BOOK_PHOTOS_MAX + 1))).toBe(`p${BOOK_PHOTOS_MAX}`);
	});

	it('keeps nothing without IndexedDB and never rejects', async () => {
		const none = bookPhotoStore({ indexedDB: null, user: 1 });
		await none.put(5, photo('a'), new Date());
		expect(await none.get(5)).toBeNull();
		await none.delete(5);
		await forgetBookPhotos(null, 1);
	});
});
