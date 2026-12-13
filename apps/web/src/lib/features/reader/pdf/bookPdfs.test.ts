import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';
import { bookPhotoStore } from '../bookPhotos';
import { BOOK_PDFS_MAX, bookPdfStore, forgetBookPdfs } from './bookPdfs';

const pdf = (s: string) => new Blob([s]);

describe('the PDFs of Reader books (#469), kept on this device only', () => {
	it('keeps one PDF per book of a user, typed as a PDF, apart from the photos', async () => {
		const idb = new IDBFactory();
		const mine = bookPdfStore({ indexedDB: idb, user: 1 });
		await mine.put(5, pdf('%PDF-1'), new Date('2026-12-12T10:00:00Z'));
		const got = await mine.get(5);
		expect(await got?.text()).toBe('%PDF-1');
		expect(got?.type).toBe('application/pdf');
		expect(await bookPhotoStore({ indexedDB: idb, user: 1 }).get(5)).toBeNull();
		expect(await bookPdfStore({ indexedDB: idb, user: 2 }).get(5)).toBeNull();
	});

	it('keeps at most BOOK_PDFS_MAX, dropping the oldest, and forgets a user’s PDFs on sign-out', async () => {
		const idb = new IDBFactory();
		const mine = bookPdfStore({ indexedDB: idb, user: 1 });
		for (let i = 0; i <= BOOK_PDFS_MAX; i++) await mine.put(i, pdf(`${i}`), new Date(Date.UTC(2026, 0, 1, 0, i)));
		expect(await mine.get(0)).toBeNull();
		expect(await (await mine.get(BOOK_PDFS_MAX))?.text()).toBe(`${BOOK_PDFS_MAX}`);
		await bookPdfStore({ indexedDB: idb, user: 2 }).put(1, pdf('theirs'), new Date());
		await forgetBookPdfs(idb, 1);
		expect(await mine.get(BOOK_PDFS_MAX)).toBeNull();
		expect(await bookPdfStore({ indexedDB: idb, user: 2 }).get(1)).not.toBeNull();
	});

	it('keeps nothing without IndexedDB', async () => {
		const none = bookPdfStore({ indexedDB: null, user: 1 });
		await none.put(1, pdf('x'), new Date());
		expect(await none.get(1)).toBeNull();
		await forgetBookPdfs(null, 1);
	});
});
