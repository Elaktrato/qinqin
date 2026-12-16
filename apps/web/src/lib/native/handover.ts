// The Android app runs a plain-http server's own web app or the one built into the APK (#456, BundleMode.java in
// apps/android). The two keep their data in different origins, so the shell changes between them only once the running
// one says nothing waits in its outbox and it keeps no file of its own on the phone (a Reader book's photo or PDF, a
// second subtitle, a video line's clip, a kept recording: never uploaded, they would stay behind in the old origin). This page tells it,
// at start and whenever either changes. A browser has no shell: nothing happens.

import { webIndexedDB, webStorage } from '#lib/context/deps.ts';
import { deviceOutboxSize } from '#lib/studycore/outboxStore.ts';
import { isShell, shellPlugin } from './shell';

/**
 * The databases of the files kept only on this device (features/reader/bookPhotos.ts, pdf/bookPdfs.ts,
 * video/secondSubtitle.ts, speaking/recordings.ts, video/lineClips.ts; handover.test.ts holds them to those modules
 * and every other IndexedDB database of the web app to a list of what the server holds). Only whether the count is
 * above 0 matters: a database with two stores per file counts each twice.
 */
export const DEVICE_FILE_DATABASES = [
	'qinqin-book-photos',
	'qinqin-book-pdfs',
	'qinqin-video-subtitles',
	'qinqin-recordings',
	'qinqin-video-clips'
] as const;

function valid(n: number | undefined): boolean {
	return n === undefined || (Number.isInteger(n) && n >= 0);
}

async function tell(options: { count?: number; files?: number }): Promise<void> {
	if (!isShell() || !valid(options.count) || !valid(options.files)) return;
	try {
		await shellPlugin()?.reportOutbox(options);
	} catch {
		// A shell before #456 has no such method; it never changes the web app it runs.
	}
}

/** reportOutbox tells the shell how many items wait in this origin's outbox (any user's). */
export async function reportOutbox(count: number): Promise<void> {
	await tell({ count });
}

/**
 * deviceFileCount: how many files this origin keeps only on the device (every user's), without creating a database
 * that is not there (a database opened with no store would break its own module's first open). Rejects when it cannot
 * tell: an unknown count must not pass for 0.
 */
export async function deviceFileCount(factory: IDBFactory): Promise<number> {
	const present = new Set((await factory.databases()).map((d) => d.name));
	let n = 0;
	for (const name of DEVICE_FILE_DATABASES) {
		if (!present.has(name)) continue;
		const db = await new Promise<IDBDatabase>((resolve, reject) => {
			const r = factory.open(name);
			r.onsuccess = () => resolve(r.result);
			r.onerror = () => reject(r.error);
		});
		try {
			for (const store of Array.from(db.objectStoreNames)) {
				n += await new Promise<number>((resolve, reject) => {
					const r = db.transaction(store, 'readonly').objectStore(store).count();
					r.onsuccess = () => resolve(r.result);
					r.onerror = () => reject(r.error);
				});
			}
		} finally {
			db.close();
		}
	}
	return n;
}

/**
 * reportDeviceFiles tells the shell how many files this origin keeps only on the phone; after each one kept (`kept`:
 * a count that fails then still reports 1, a safe lower bound) and each one deleted.
 */
export async function reportDeviceFiles(options: { kept?: boolean } = {}): Promise<void> {
	if (!isShell()) return;
	const factory = webIndexedDB();
	if (factory === null) return tell({ files: options.kept ? 1 : 0 }); // no database: nothing can be kept
	try {
		await tell({ files: await deviceFileCount(factory) });
	} catch {
		// Not counted: the shell keeps the last count, unless a file was just kept.
		if (options.kept) await tell({ files: 1 });
	}
}

/**
 * reportDeviceOutbox counts what waits on this device (deviceOutboxSize: the review outbox, script answers, an unsaved
 * study setup) and tells the shell. For the waiting lists outside the review outbox, after each change of them.
 */
export async function reportDeviceOutbox(): Promise<void> {
	if (!isShell()) return;
	try {
		await reportOutbox(
			await deviceOutboxSize({ indexedDB: webIndexedDB(), local: () => webStorage('localStorage') })
		);
	} catch {
		// Nothing counted: the shell keeps the last count, which keeps the mode.
	}
}

/** reportDeviceState: both counts, once at start (routes/+layout.svelte). */
export async function reportDeviceState(): Promise<void> {
	await Promise.all([reportDeviceOutbox(), reportDeviceFiles()]);
}
