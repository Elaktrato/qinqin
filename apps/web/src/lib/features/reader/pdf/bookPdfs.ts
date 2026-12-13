// The PDF a Reader book was read from (#469): kept in this browser's IndexedDB only, beside the book's text on the
// server, so the book can show its pages (and the page a scanned page's text was read from). Never uploaded, synced
// or backed up; deleted with its book from this device's library and on sign-out (deviceFiles.ts).

import { deviceFileStore, forgetDeviceFiles, type DeviceFileKind, type DeviceFileStore } from '../deviceFiles';

/** At most this many PDFs per person on a device (each at most 20 MB); the oldest go first. */
export const BOOK_PDFS_MAX = 20;

const PDFS: DeviceFileKind = { dbName: 'qinqin-book-pdfs', store: 'pdfs', max: BOOK_PDFS_MAX, type: 'application/pdf' };

/** bookPdfStore: one person's book PDFs in this browser. Without IndexedDB it keeps nothing. */
export function bookPdfStore(deps: { indexedDB: IDBFactory | null; user: number }): DeviceFileStore {
	return deviceFileStore(PDFS, deps);
}

/** forgetBookPdfs: every book PDF of `user` in this browser goes (an explicit sign-out). Never rejects. */
export function forgetBookPdfs(factory: IDBFactory | null, user: number): Promise<void> {
	return forgetDeviceFiles(PDFS, factory, user);
}
