// Phrase audio kept on the device (docs/contracts/phrasebooks/README.md, "Audio offline"): "Keep audio offline" asks
// the server's natural voice for every phrase of a situation once and keeps the clips here, in this browser's
// IndexedDB, keyed by language and text; a play then uses the kept clip first, also with no connection. The clips are
// not the learner's data (the server makes them again on request), so they stay at sign-out and need no handover to
// another origin (lib/native/handover.test.ts lists the database as such).

const DB = 'qinqin-phrasebook-audio';
const STORE = 'clips';

/** The phrases of one situation hold far less; a bound on what one keep run asks for. */
const MAX_PER_RUN = 60;

interface ClipRecord {
	id: string;
	lang: string;
	type: string;
	data: ArrayBuffer;
}

export interface PhraseClipStore {
	/** The kept clips of these texts of a language, by text. Never rejects. */
	getMany(lang: string, texts: readonly string[]): Promise<Map<string, Blob>>;
	/** Keeps a phrase's clip (replacing one); false when it could not. Never rejects. */
	put(lang: string, text: string, clip: Blob): Promise<boolean>;
	/** Removes the kept clips of these texts of a language. Never rejects. */
	remove(lang: string, texts: readonly string[]): Promise<void>;
}

const key = (lang: string, text: string): string => `${lang}\u0000${text}`;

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
		const r = factory.open(DB, 1);
		r.onupgradeneeded = () => {
			if (!r.result.objectStoreNames.contains(STORE)) r.result.createObjectStore(STORE, { keyPath: 'id' });
		};
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error);
	});
}

/** phraseClipStore: the kept phrase clips of this origin; with no IndexedDB it keeps nothing and finds nothing. */
export function phraseClipStore(factory: IDBFactory | null): PhraseClipStore {
	let opened: Promise<IDBDatabase> | null = null;
	const db = (): Promise<IDBDatabase> => {
		if (factory === null) return Promise.reject(new Error('no IndexedDB'));
		opened ??= openDb(factory).catch((err: unknown) => {
			opened = null;
			throw err;
		});
		return opened;
	};
	return {
		async getMany(lang, texts) {
			const out = new Map<string, Blob>();
			try {
				const store = (await db()).transaction(STORE, 'readonly').objectStore(STORE);
				const found = await Promise.all(
					texts.map((t) => request(store.get(key(lang, t)) as IDBRequest<ClipRecord | undefined>))
				);
				found.forEach((rec, i) => {
					if (rec && rec.data instanceof ArrayBuffer)
						out.set(texts[i], new Blob([rec.data], { type: rec.type }));
				});
			} catch {
				// Nothing kept, or storage denied: the phrases play with a voice.
			}
			return out;
		},
		async put(lang, text, clip) {
			try {
				const rec: ClipRecord = { id: key(lang, text), lang, type: clip.type, data: await clip.arrayBuffer() };
				const tx = (await db()).transaction(STORE, 'readwrite');
				tx.objectStore(STORE).put(rec);
				await done(tx);
				return true;
			} catch {
				return false;
			}
		},
		async remove(lang, texts) {
			try {
				const tx = (await db()).transaction(STORE, 'readwrite');
				for (const t of texts) tx.objectStore(STORE).delete(key(lang, t));
				await done(tx);
			} catch {
				// Nothing to remove.
			}
		}
	};
}

/** How a keep run ended: every clip kept, stopped by the voice (offline, a limit) or by the learner. */
export type KeepEnd = 'done' | 'stopped' | 'cancelled';

export interface KeepResult {
	end: KeepEnd;
	/** The texts kept now or before. */
	kept: number;
}

/**
 * keepClips asks `speak` for each text not kept yet, one at a time, and keeps each clip; the first text the voice
 * cannot speak stops the run (it is offline or at its limit, and the rest would fail too). `progress` hears the
 * count kept after each clip; `cancelled` is asked before each request.
 */
export async function keepClips(
	store: PhraseClipStore,
	lang: string,
	texts: readonly string[],
	speak: (text: string) => Promise<Blob | null>,
	progress: (kept: number) => void = () => undefined,
	cancelled: () => boolean = () => false
): Promise<KeepResult> {
	const unique = [...new Set(texts)].slice(0, MAX_PER_RUN);
	const have = await store.getMany(lang, unique);
	let kept = have.size;
	progress(kept);
	for (const text of unique) {
		if (have.has(text)) continue;
		if (cancelled()) return { end: 'cancelled', kept };
		const clip = await speak(text);
		if (clip === null || !(await store.put(lang, text, clip))) return { end: 'stopped', kept };
		kept++;
		progress(kept);
	}
	return { end: 'done', kept };
}
