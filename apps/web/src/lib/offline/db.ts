// The device database of the offline dictionaries (#455, docs/contracts/offline/README.md): IndexedDB
// `qinqin-offline-v1`. It holds only what the person can already see: the server-wide dictionaries they keep, their
// own personal and group dictionaries, the corrections overlay and the stroke files.
//
// Records are keyed by (dictionary, revision): an update writes the new revision beside the active one, switches
// `active` in one transaction, then deletes the old rows, so a dictionary is never read half-installed. Readers
// (step 3 on: search, entries, the Reader popup) read only the active revisions (`activeRevisions`).
//
// Privacy (owner ruling 1, 2026-12-07): the meta record names the server instance. Signing out (or another user
// signing in) deletes the group and personal dictionaries, the overlay and everything personal (`clearPersonal`)
// and keeps the server-wide dictionaries and stroke files for the same instance; another instance and "Clear
// offline data" delete the whole database (`clearAll`).

export const OFFLINE_DB = 'qinqin-offline-v1';
export const OFFLINE_SCHEMA = 1;

/** The stores. */
export const STORES = {
	meta: 'meta',
	dictionaries: 'dictionaries',
	entries: 'entries',
	senses: 'senses',
	links: 'links',
	corrections: 'corrections',
	strokeFiles: 'strokeFiles',
	strokes: 'strokes'
} as const;

/** `meta` record `instance`: the server instance the database belongs to. */
export interface MetaRecord {
	key: 'instance';
	instanceId: string;
	schema: number;
}

/** An installed revision of a file (a dictionary or a stroke file). */
export interface InstalledRevision {
	revision: number;
	contentHash: string;
	formatVersion: number;
	/** Bytes downloaded (the catalogue's bytes of that revision). */
	bytes: number;
	/** Entry (or character) lines written. */
	items: number;
	installedAt: string;
}

/** A revision being written: the chunks of the catalogue row and how many are written (resume point). */
export interface InstallingRevision {
	revision: number;
	contentHash: string;
	formatVersion: number;
	bytes: number;
	chunks: { sha256: string; bytes: number }[];
	chunksDone: number;
	items: number;
}

/**
 * `dictionaries` record, key `id` (the server's dictionary id): one per dictionary the person switched to "Keep on
 * this device". `userId` is the owner for a group or personal dictionary (whose records are deleted at sign-out and
 * for any other user) and null for a server dictionary (kept for every user of the instance).
 */
export interface DictionaryRecord {
	id: number;
	packId: string;
	name: string;
	version: string;
	language: string;
	scope: 'server' | 'group' | 'personal';
	groupId: number | null;
	groupName: string | null;
	userId: number | null;
	license: string;
	attribution: string;
	notice: string;
	/**
	 * The language its meanings are written in (the catalogue row's glossLanguage); absent on a record kept before
	 * contract 191, whose glosses then carry no `lang`.
	 */
	glossLanguage?: string;
	/** The revision readers use; null until the first install completes. */
	active: InstalledRevision | null;
	/** A download in progress (or interrupted: it resumes at chunksDone). */
	installing: InstallingRevision | null;
	/**
	 * A newer revision the device did not download (a metered or save-data connection, owner ruling 3): the screen
	 * shows "Update available (size)" with a button.
	 */
	updateAvailable: { revision: number; bytes: number } | null;
	/** The last install failure ('download': the screen says it stopped; the cause is in the console), or null. */
	error: string | null;
	addedAt: string;
}

/** `strokeFiles` record, key `language`: a stroke file the person keeps (all fields as on a dictionary). */
export interface StrokeFileRecord {
	language: string;
	active: InstalledRevision | null;
	installing: InstallingRevision | null;
	updateAvailable: { revision: number; bytes: number } | null;
	error: string | null;
	addedAt: string;
}

export interface FormRecord {
	text: string;
	flags: string[];
	pri: number;
}

export interface ReadingRecord {
	type: string;
	value: string;
	plain: string;
	flags: string[];
	pri: number;
}

/**
 * `entries` record, key `[dict, rev, id]`: one entry line of a dictionary file. The multi-entry indexes `form`
 * (formTexts), `plain` (plains) and `gloss` (glossWords: the lower-case words of this dictionary's glosses on the
 * entry, for the whole-word prefix search of owner ruling 4) find entries across every revision; readers keep the
 * hits of the active revisions. The index `rev` (`[dict, rev]`) deletes a revision.
 */
export interface EntryRecord {
	dict: number;
	rev: number;
	id: number;
	kind: string;
	pri: number;
	uk: boolean;
	attrs: Record<string, string>;
	forms: FormRecord[];
	readings: ReadingRecord[];
	formTexts: string[];
	plains: string[];
	glossWords: string[];
}

/**
 * `senses` record, key `[dict, rev, entryId, ord, seq]`: in key order the senses of an entry are the server's order
 * (ord, then the line order), so a sense's position among them is the `ord` a sense correction names.
 */
export interface SenseRecord {
	dict: number;
	rev: number;
	entryId: number;
	ord: number;
	seq: number;
	pos: string[];
	tags: string[];
	glosses: string[];
	xrefs: string[];
	rich: string;
}

/** `links` record, key `[dict, rev, fromId, toId, type]`. */
export interface LinkRecord {
	dict: number;
	rev: number;
	fromId: number;
	toId: number;
	type: string;
}

/** `corrections` record, key `language`: the overlay the signed-in person sees (deleted at sign-out). */
export interface CorrectionsRecord {
	language: string;
	userId: number;
	/** The overlay JSON as received, compared whole to tell a change. */
	body: string;
	items: import('#lib/api/offline.ts').OverlayItem[];
	fetchedAt: string;
}

/** `strokes` record, key `[lang, rev, char]`. */
export interface StrokeRecord {
	lang: string;
	rev: number;
	char: string;
	data: unknown;
}

export type IDBLike = IDBFactory;

function req<T>(r: IDBRequest<T>): Promise<T> {
	return new Promise((resolve, reject) => {
		r.onsuccess = () => resolve(r.result);
		r.onerror = () => reject(r.error ?? new Error('IndexedDB request failed'));
	});
}

/** done resolves when a transaction commits. */
export function done(tx: IDBTransaction): Promise<void> {
	return new Promise((resolve, reject) => {
		tx.oncomplete = () => resolve();
		tx.onabort = () => reject(tx.error ?? new Error('IndexedDB transaction aborted'));
		tx.onerror = () => reject(tx.error ?? new Error('IndexedDB transaction failed'));
	});
}

function upgrade(db: IDBDatabase): void {
	db.createObjectStore(STORES.meta, { keyPath: 'key' });
	db.createObjectStore(STORES.dictionaries, { keyPath: 'id' });
	const entries = db.createObjectStore(STORES.entries, { keyPath: ['dict', 'rev', 'id'] });
	entries.createIndex('form', 'formTexts', { multiEntry: true });
	entries.createIndex('plain', 'plains', { multiEntry: true });
	entries.createIndex('gloss', 'glossWords', { multiEntry: true });
	entries.createIndex('id', 'id');
	db.createObjectStore(STORES.senses, { keyPath: ['dict', 'rev', 'entryId', 'ord', 'seq'] });
	db.createObjectStore(STORES.links, { keyPath: ['dict', 'rev', 'fromId', 'toId', 'type'] });
	db.createObjectStore(STORES.corrections, { keyPath: 'language' });
	db.createObjectStore(STORES.strokeFiles, { keyPath: 'language' });
	db.createObjectStore(STORES.strokes, { keyPath: ['lang', 'rev', 'char'] });
}

/** The database handle shared by the page's readers and writers. */
export class OfflineDB {
	readonly #factory: IDBLike;
	#open: Promise<IDBDatabase> | null = null;

	constructor(factory: IDBLike) {
		this.#factory = factory;
	}

	/** db opens (once) and returns the database. */
	db(): Promise<IDBDatabase> {
		if (this.#open === null) {
			this.#open = new Promise<IDBDatabase>((resolve, reject) => {
				const r = this.#factory.open(OFFLINE_DB, OFFLINE_SCHEMA);
				r.onupgradeneeded = () => upgrade(r.result);
				r.onsuccess = () => {
					const db = r.result;
					// Another tab deletes the database ("Clear offline data"): let it.
					db.onversionchange = () => {
						db.close();
						this.#open = null;
					};
					resolve(db);
				};
				r.onerror = () => reject(r.error ?? new Error('IndexedDB open failed'));
				r.onblocked = () => reject(new Error('IndexedDB open blocked'));
			});
			this.#open.catch(() => {
				this.#open = null;
			});
		}
		return this.#open;
	}

	/** close closes the handle (the next call opens again). */
	async close(): Promise<void> {
		const open = this.#open;
		this.#open = null;
		if (open !== null) (await open.catch(() => null))?.close();
	}

	async #read<T>(store: string, key: IDBValidKey): Promise<T | undefined> {
		const db = await this.db();
		return req(db.transaction(store, 'readonly').objectStore(store).get(key)) as Promise<T | undefined>;
	}

	async #all<T>(store: string): Promise<T[]> {
		const db = await this.db();
		return req(db.transaction(store, 'readonly').objectStore(store).getAll()) as Promise<T[]>;
	}

	async #put(store: string, value: unknown): Promise<void> {
		const db = await this.db();
		const tx = db.transaction(store, 'readwrite');
		tx.objectStore(store).put(value);
		await done(tx);
	}

	meta(): Promise<MetaRecord | undefined> {
		return this.#read<MetaRecord>(STORES.meta, 'instance');
	}

	dictionaries(): Promise<DictionaryRecord[]> {
		return this.#all<DictionaryRecord>(STORES.dictionaries);
	}

	dictionary(id: number): Promise<DictionaryRecord | undefined> {
		return this.#read<DictionaryRecord>(STORES.dictionaries, id);
	}

	putDictionary(record: DictionaryRecord): Promise<void> {
		return this.#put(STORES.dictionaries, record);
	}

	strokeFiles(): Promise<StrokeFileRecord[]> {
		return this.#all<StrokeFileRecord>(STORES.strokeFiles);
	}

	strokeFile(language: string): Promise<StrokeFileRecord | undefined> {
		return this.#read<StrokeFileRecord>(STORES.strokeFiles, language);
	}

	putStrokeFile(record: StrokeFileRecord): Promise<void> {
		return this.#put(STORES.strokeFiles, record);
	}

	corrections(language: string): Promise<CorrectionsRecord | undefined> {
		return this.#read<CorrectionsRecord>(STORES.corrections, language);
	}

	putCorrections(record: CorrectionsRecord): Promise<void> {
		return this.#put(STORES.corrections, record);
	}

	/**
	 * ensureInstance makes the database the instance's: a database of another instance is deleted whole first
	 * (packages rule: another instanceId means another database). Returns true when it deleted one.
	 */
	async ensureInstance(instanceId: string): Promise<boolean> {
		const meta = await this.meta();
		if (meta !== undefined && meta.instanceId === instanceId) return false;
		const reset = meta !== undefined;
		if (reset) await this.clearAll();
		await this.#put(STORES.meta, { key: 'instance', instanceId, schema: OFFLINE_SCHEMA } satisfies MetaRecord);
		return reset;
	}

	/**
	 * ensureUser deletes what belongs to another person: group and personal dictionaries and overlays whose userId is
	 * not `userId` (a sign-out that could not clear, such as a closed tab, never leaks to the next person).
	 */
	async ensureUser(userId: number): Promise<void> {
		for (const d of await this.dictionaries())
			if (d.userId !== null && d.userId !== userId) await this.deleteDictionary(d.id);
		const db = await this.db();
		const tx = db.transaction(STORES.corrections, 'readwrite');
		const store = tx.objectStore(STORES.corrections);
		for (const c of (await req(store.getAll())) as CorrectionsRecord[])
			if (c.userId !== userId) store.delete(c.language);
		await done(tx);
	}

	/** deleteRevision deletes the rows of one revision of a dictionary (after a swap, or a cancelled install). */
	async deleteRevision(dict: number, rev: number): Promise<void> {
		const db = await this.db();
		const tx = db.transaction([STORES.entries, STORES.senses, STORES.links], 'readwrite');
		const range = IDBKeyRange.bound([dict, rev], [dict, rev, []]);
		for (const s of [STORES.entries, STORES.senses, STORES.links]) tx.objectStore(s).delete(range);
		await done(tx);
	}

	/** deleteStrokeRevision deletes the characters of one revision of a stroke file. */
	async deleteStrokeRevision(lang: string, rev: number): Promise<void> {
		const db = await this.db();
		const tx = db.transaction(STORES.strokes, 'readwrite');
		tx.objectStore(STORES.strokes).delete(IDBKeyRange.bound([lang, rev], [lang, rev, []]));
		await done(tx);
	}

	/** deleteDictionary deletes a dictionary's record and every row of every revision. */
	async deleteDictionary(id: number): Promise<void> {
		const db = await this.db();
		const tx = db.transaction([STORES.dictionaries, STORES.entries, STORES.senses, STORES.links], 'readwrite');
		tx.objectStore(STORES.dictionaries).delete(id);
		const range = IDBKeyRange.bound([id], [id, []]);
		for (const s of [STORES.entries, STORES.senses, STORES.links]) tx.objectStore(s).delete(range);
		await done(tx);
	}

	/** deleteStrokeFile deletes a stroke file's record and its characters. */
	async deleteStrokeFile(language: string): Promise<void> {
		const db = await this.db();
		const tx = db.transaction([STORES.strokeFiles, STORES.strokes], 'readwrite');
		tx.objectStore(STORES.strokeFiles).delete(language);
		tx.objectStore(STORES.strokes).delete(IDBKeyRange.bound([language], [language, []]));
		await done(tx);
	}

	/**
	 * clearPersonal is sign-out (owner ruling 1): the group and personal dictionaries and the overlay go, the
	 * server-wide dictionaries and stroke files stay for the next person of the same instance.
	 */
	async clearPersonal(): Promise<void> {
		for (const d of await this.dictionaries())
			if (d.scope !== 'server' || d.userId !== null) await this.deleteDictionary(d.id);
		const db = await this.db();
		const tx = db.transaction(STORES.corrections, 'readwrite');
		tx.objectStore(STORES.corrections).clear();
		await done(tx);
	}

	/** clearAll deletes the whole database ("Clear offline data", another instance). */
	async clearAll(): Promise<void> {
		await this.close();
		await new Promise<void>((resolve, reject) => {
			const r = this.#factory.deleteDatabase(OFFLINE_DB);
			r.onsuccess = () => resolve();
			r.onerror = () => reject(r.error ?? new Error('IndexedDB delete failed'));
			// Another tab still holds it open: its onversionchange closes it, and the delete then completes.
			r.onblocked = () => undefined;
		});
	}

	// Readers for step 3 on (search, entries, the Reader popup): only the active revisions count.

	/** activeRevisions maps each installed dictionary id to its active revision. */
	async activeRevisions(): Promise<Map<number, number>> {
		const out = new Map<number, number>();
		for (const d of await this.dictionaries()) if (d.active !== null) out.set(d.id, d.active.revision);
		return out;
	}

	async #byIndex(
		index: 'form' | 'plain' | 'gloss' | 'id',
		query: IDBValidKey | IDBKeyRange,
		limit?: number
	): Promise<EntryRecord[]> {
		const active = await this.activeRevisions();
		if (active.size === 0) return [];
		const db = await this.db();
		const hits = (await req(
			db.transaction(STORES.entries, 'readonly').objectStore(STORES.entries).index(index).getAll(query, limit)
		)) as EntryRecord[];
		const seen = new Set<string>();
		return hits.filter((e) => {
			const key = `${e.dict}/${e.id}`;
			if (active.get(e.dict) !== e.rev || seen.has(key)) return false;
			seen.add(key);
			return true;
		});
	}

	/** entriesByForm: the active entries with a written form equal to `text`. */
	entriesByForm(text: string): Promise<EntryRecord[]> {
		return this.#byIndex('form', text);
	}

	/** entriesByFormPrefix: the active entries with a written form starting with `prefix` (at most `limit` index hits). */
	entriesByFormPrefix(prefix: string, limit = 200): Promise<EntryRecord[]> {
		return this.#byIndex('form', IDBKeyRange.bound(prefix, prefix + '￿'), limit);
	}

	/** entriesByPlain: the active entries with a plain reading equal to `plain`. */
	entriesByPlain(plain: string): Promise<EntryRecord[]> {
		return this.#byIndex('plain', plain);
	}

	/** entriesByPlainPrefix: the active entries with a plain reading starting with `prefix`. */
	entriesByPlainPrefix(prefix: string, limit = 200): Promise<EntryRecord[]> {
		return this.#byIndex('plain', IDBKeyRange.bound(prefix, prefix + '￿'), limit);
	}

	/** entriesByGlossWord: the active entries with a gloss word starting with `prefix` (lower case). */
	entriesByGlossWord(prefix: string, limit = 200): Promise<EntryRecord[]> {
		const p = prefix.toLowerCase();
		return this.#byIndex('gloss', IDBKeyRange.bound(p, p + '￿'), limit);
	}

	/** entriesById: an entry's record in every active dictionary that has it (the entry page merges them). */
	entriesById(id: number): Promise<EntryRecord[]> {
		return this.#byIndex('id', id);
	}

	/** sensesOf: the senses of an entry in one dictionary revision, in the server's order. */
	async sensesOf(dict: number, rev: number, entryId: number): Promise<SenseRecord[]> {
		const db = await this.db();
		const range = IDBKeyRange.bound([dict, rev, entryId], [dict, rev, entryId, []]);
		return (await req(
			db.transaction(STORES.senses, 'readonly').objectStore(STORES.senses).getAll(range)
		)) as SenseRecord[];
	}

	/** linksFrom: the links from an entry in one dictionary revision. */
	async linksFrom(dict: number, rev: number, fromId: number): Promise<LinkRecord[]> {
		const db = await this.db();
		const range = IDBKeyRange.bound([dict, rev, fromId], [dict, rev, fromId, []]);
		return (await req(
			db.transaction(STORES.links, 'readonly').objectStore(STORES.links).getAll(range)
		)) as LinkRecord[];
	}

	/** stroke: a character's stroke data from the active stroke file of a language. */
	async stroke(lang: string, char: string): Promise<unknown> {
		const file = await this.strokeFile(lang);
		if (!file?.active) return undefined;
		return (await this.#read<StrokeRecord>(STORES.strokes, [lang, file.active.revision, char]))?.data;
	}
}

/** platformIndexedDB is the browser's IndexedDB, or null where there is none (or it throws). */
export function platformIndexedDB(): IDBFactory | null {
	try {
		return typeof indexedDB === 'undefined' ? null : indexedDB;
	} catch {
		return null;
	}
}

/**
 * forgetPersonalOffline is sign-out (owner ruling 1): the group and personal dictionaries and the overlay of this
 * device go, the server-wide dictionaries and stroke files stay. Best effort: it never throws.
 */
export async function forgetPersonalOffline(factory: IDBFactory | null = platformIndexedDB()): Promise<void> {
	if (factory === null) return;
	const db = new OfflineDB(factory);
	try {
		await db.clearPersonal();
	} catch {
		// Storage denied: nothing was kept either.
	} finally {
		await db.close();
	}
}

/** forgetAllOffline deletes the whole offline database ("Clear offline data"). Best effort: it never throws. */
export async function forgetAllOffline(factory: IDBFactory | null = platformIndexedDB()): Promise<void> {
	if (factory === null) return;
	try {
		await new OfflineDB(factory).clearAll();
	} catch {
		// Storage denied: nothing was kept either.
	}
}
