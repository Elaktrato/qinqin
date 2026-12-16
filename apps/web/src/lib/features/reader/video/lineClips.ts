// The clips of video lines (#554 stage 3): when a card is made on the video page, the sound of its line is cut on
// this device (cutClip.ts) and kept here, in this browser's IndexedDB, keyed by the line's place in the video text
// (book, chapter, paragraph: the place its sentence's source names). The word's page and the study cards play it from
// here. A clip is never uploaded, synced or backed up; it goes with its text from this device's library and on
// sign-out, as the second subtitles and the Reader's photos and PDFs do (deviceFiles.ts). Where a clip is not here
// (another device, cleared), nothing is shown and the card does what it did before.
import { reportDeviceFiles } from '#lib/native/index.ts';
import { done, request } from '../deviceFiles';

/** The longest clip: a line longer than this keeps its first 15 seconds. */
export const CLIP_MAX_MS = 15_000;
/** A clip larger than this is not kept (15 s at the recorder's 48 kbit/s is about 90 kB). */
export const CLIP_MAX_BYTES = 1024 * 1024;
/** At most this much of clips per person on a device; the oldest go first. */
export const CLIPS_MAX_BYTES = 50 * 1024 * 1024;

const DB = 'qinqin-video-clips';
/** What a clip is (its size and age, read for the limit without its sound) and the sound itself, apart. */
const META = 'meta';
const DATA = 'data';

/** A line's place in a video text: the place a saved sentence's source names. */
export interface LinePlace {
	bookId: number;
	chapter: number;
	paragraph: number;
}

interface ClipMeta {
	id: string;
	user: number;
	bookId: number;
	at: string;
	size: number;
}

interface ClipData {
	id: string;
	type: string;
	data: ArrayBuffer;
}

export interface LineClipStore {
	/** The line's clip, or null. Never rejects. */
	get(at: LinePlace): Promise<Blob | null>;
	/** Whether the line's clip is kept. Never rejects. */
	has(at: LinePlace): Promise<boolean>;
	/** Keeps the line's clip (replacing one), then drops the oldest over the size limit; false: not kept. Never rejects. */
	put(at: LinePlace, clip: Blob, when: Date): Promise<boolean>;
	/** Deletes every clip of a video text. Never rejects. */
	deleteBook(bookId: number): Promise<void>;
}

function openDb(factory: IDBFactory): Promise<IDBDatabase> {
	return new Promise((resolve, reject) => {
		const r = factory.open(DB, 1);
		r.onupgradeneeded = () => {
			for (const name of [META, DATA])
				if (!r.result.objectStoreNames.contains(name)) r.result.createObjectStore(name, { keyPath: 'id' });
		};
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error);
	});
}

const key = (user: number, at: LinePlace): string => `${user}:${at.bookId}:${at.chapter}:${at.paragraph}`;

async function metaOf(db: IDBDatabase, user: number): Promise<ClipMeta[]> {
	const all = (await request(db.transaction(META, 'readonly').objectStore(META).getAll())) as ClipMeta[];
	return all.filter((m) => m.user === user);
}

async function remove(db: IDBDatabase, ids: readonly string[]): Promise<void> {
	if (ids.length === 0) return;
	const tx = db.transaction([META, DATA], 'readwrite');
	for (const id of ids) {
		tx.objectStore(META).delete(id);
		tx.objectStore(DATA).delete(id);
	}
	await done(tx);
}

/** lineClipStore: one person's line clips in this browser. Without IndexedDB it keeps nothing. */
export function lineClipStore(deps: { indexedDB: IDBFactory | null; user: number; maxBytes?: number }): LineClipStore {
	const factory = deps.indexedDB;
	const maxBytes = deps.maxBytes ?? CLIPS_MAX_BYTES;
	let db: Promise<IDBDatabase> | null = null;
	const open = (): Promise<IDBDatabase> => (db ??= openDb(factory as IDBFactory));
	const store = {
		async get(at: LinePlace): Promise<Blob | null> {
			if (!factory) return null;
			try {
				const row = (await request(
					(await open()).transaction(DATA, 'readonly').objectStore(DATA).get(key(deps.user, at))
				)) as ClipData | undefined;
				return row ? new Blob([row.data], { type: row.type }) : null;
			} catch {
				return null;
			}
		},
		async has(at: LinePlace): Promise<boolean> {
			if (!factory) return false;
			try {
				const id = key(deps.user, at);
				return (await request((await open()).transaction(META, 'readonly').objectStore(META).count(id))) > 0;
			} catch {
				return false;
			}
		},
		async put(at: LinePlace, clip: Blob, when: Date): Promise<boolean> {
			if (!factory || clip.size === 0 || clip.size > CLIP_MAX_BYTES) return false;
			try {
				const id = key(deps.user, at);
				const data = await clip.arrayBuffer();
				const base = await open();
				const others = (await metaOf(base, deps.user)).filter((m) => m.id !== id);
				others.sort((a, b) => (a.at < b.at ? -1 : a.at > b.at ? 1 : 0));
				let total = clip.size + others.reduce((n, m) => n + m.size, 0);
				const drop: string[] = [];
				for (const m of others) {
					if (total <= maxBytes) break;
					drop.push(m.id);
					total -= m.size;
				}
				const tx = base.transaction([META, DATA], 'readwrite');
				const meta: ClipMeta = {
					id,
					user: deps.user,
					bookId: at.bookId,
					at: when.toISOString(),
					size: clip.size
				};
				const row: ClipData = { id, type: clip.type || 'audio/webm', data };
				tx.objectStore(META).put(meta);
				tx.objectStore(DATA).put(row);
				for (const d of drop) {
					tx.objectStore(META).delete(d);
					tx.objectStore(DATA).delete(d);
				}
				await done(tx);
				// A clip only this phone has holds the Android app on this web app's origin (#456).
				void reportDeviceFiles({ kept: true });
				return true;
			} catch {
				// A full or blocked storage keeps no clip; the card plays as it did before.
				return false;
			}
		},
		async deleteBook(bookId: number): Promise<void> {
			if (!factory) return;
			try {
				const base = await open();
				await remove(
					base,
					(await metaOf(base, deps.user)).filter((m) => m.bookId === bookId).map((m) => m.id)
				);
				void reportDeviceFiles();
			} catch {
				// Nothing to delete where nothing could be kept.
			}
		}
	};
	return store;
}

/** forgetLineClips: every line clip of `user` in this browser goes (an explicit sign-out). Never rejects. */
export async function forgetLineClips(factory: IDBFactory | null, user: number): Promise<void> {
	if (!factory) return;
	try {
		const db = await openDb(factory);
		await remove(
			db,
			(await metaOf(db, user)).map((m) => m.id)
		);
		db.close();
		void reportDeviceFiles();
	} catch {
		// Nothing kept, nothing to forget.
	}
}
