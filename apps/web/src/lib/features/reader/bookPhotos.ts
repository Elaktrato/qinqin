// The photo of a book sent from Search's photo lookup (#467): kept in this browser's IndexedDB only, beside the
// book's text on the server. It is never uploaded, synced or backed up; the server never keeps a lookup photo. It is
// deleted with its book from this device's library, and every photo of a person goes when they sign out here.

import { deviceFileStore, forgetDeviceFiles, type DeviceFileKind, type DeviceFileStore } from './deviceFiles';

export { deviceIndexedDB } from './deviceFiles';

/** At most this many photos per person on a device; the oldest go first. */
export const BOOK_PHOTOS_MAX = 50;

const PHOTOS: DeviceFileKind = {
	dbName: 'qinqin-book-photos',
	store: 'photos',
	max: BOOK_PHOTOS_MAX,
	type: 'image/jpeg'
};

export type BookPhotoStore = DeviceFileStore;

/** bookPhotoStore: one person's book photos in this browser. Without IndexedDB it keeps nothing. */
export function bookPhotoStore(deps: { indexedDB: IDBFactory | null; user: number }): BookPhotoStore {
	return deviceFileStore(PHOTOS, deps);
}

/** forgetBookPhotos: every book photo of `user` in this browser goes (an explicit sign-out). Never rejects. */
export function forgetBookPhotos(factory: IDBFactory | null, user: number): Promise<void> {
	return forgetDeviceFiles(PHOTOS, factory, user);
}
