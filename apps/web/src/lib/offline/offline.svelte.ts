// The offline dictionaries of this device (#455) as one runes object the screens read: what is kept, the catalogue
// (sizes, states), the download progress, and the actions behind the "Keep on this device" switches and the
// Settings → App section. Every action runs in one queue, so two checks never install the same file twice.
//
// A background check (`check`, from prepareRuntime at most every five minutes) reads the catalogue, makes the
// database this instance's and this person's, applies planChecks (owner ruling 3: an update on a metered or
// save-data connection becomes "Update available (size)") and refreshes the corrections overlay of the kept
// languages.

import {
	getOfflineCatalogue,
	getOverlay,
	type OfflineCatalogue,
	type OfflineDictionaryRow,
	type Overlay
} from '#lib/api/offline.ts';
import { glossLanguageUpdates, metered, planChecks, type ConnectionLike, type PlanStep } from './catalogue';
import { KNOWN_FORMATS } from './chunks';
import { refreshOverlay } from './corrections';
import { OfflineDB, type DictionaryRecord, type InstalledRevision, type StrokeFileRecord } from './db';
import type { Entry, LookupResult, OfflineMarked, SearchHit } from '#lib/api/types.ts';
import { api, apiBlob } from '#lib/api/client.ts';
import { lookupStart } from '#lib/api/lookupWindow.ts';
import { parseCatalogue } from '#lib/api/packages.ts';
import { keptLemmaTable, type LemmaTableCache } from '#lib/packages/lemmaRules.ts';
import { PackageStore, platformCaches } from '#lib/packages/store.ts';
import { syncLemmaRulesPackages } from '#lib/packages/syncImages.ts';
import type { LemmaTable } from './lemma';
import { offlineLookup } from './longestMatch';
import { offlineEntry } from './entry';
import { offlineSearch } from './search';
import { offlineStroke } from './strokes';
import {
	installDictionary,
	installStrokes,
	keepRecord,
	keepStrokesRecord,
	workerSink,
	type ChunkSink,
	type InstallResult
} from './install';

/** CHECK_EVERY_MS: a background check runs at most this often (the plan: every five minutes). */
export const CHECK_EVERY_MS = 5 * 60 * 1000;

export interface OfflineDeps {
	factory: IDBFactory | null;
	catalogue: () => Promise<OfflineCatalogue>;
	overlay: (language: string) => Promise<Overlay>;
	fetchChunk?: (path: string) => Promise<Uint8Array>;
	sink: (db: OfflineDB) => ChunkSink;
	connection: () => ConnectionLike | undefined;
	/** navigator.storage.persist; undefined where there is none. */
	persist: (() => Promise<boolean>) | undefined;
	/** navigator.storage.estimate; undefined where there is none (the screens then warn about nothing). */
	storage?: () => Promise<{ quota?: number; usage?: number }>;
	now: () => number;
	/** The lemmatizer table of a language from the kept lemma-rules package (the Reader popup's offline match); null: none. */
	rules?: (language: string) => Promise<LemmaTable | null>;
	/** Keeps the lemma-rules package of a kept dictionary's language up to date (the packages catalogue). */
	syncRules?: (language: string) => Promise<unknown>;
	/** The interface language: a word's character meanings prefer it, as the server's do. */
	language?: () => string;
}

/** Progress of a download in bytes, keyed `d<id>` or `s<language>`. */
export interface Progress {
	done: number;
	total: number;
}

/** The progress key of a dictionary's download. */
export const dictionaryKey = (id: number) => `d${id}`;
/** The progress key of a language's stroke file download. */
export const strokesKey = (language: string) => `s${language}`;

/**
 * The dictionaries kept on this device (#455): what is kept, the catalogue, progress and the actions, run one at a
 * time.
 */
export class OfflineDictionaries {
	/** False where the browser has no IndexedDB: the screens hide the switches. */
	readonly supported: boolean;
	catalogue = $state<OfflineCatalogue | null>(null);
	kept = $state<DictionaryRecord[]>([]);
	strokes = $state<StrokeFileRecord[]>([]);
	progress = $state<Record<string, Progress>>({});
	/** The browser refused persistent storage: the screen says the files may be evicted. */
	persistRefused = $state(false);
	/** The last check could not reach the server or read the catalogue. */
	failed = $state(false);
	/**
	 * The bytes the browser still lets this site store (navigator.storage.estimate: quota minus usage), or null when
	 * it does not say. A dictionary whose size on the device is larger gets a calm note before it is kept.
	 */
	free = $state<number | null>(null);

	readonly #deps: OfflineDeps;
	readonly #db: OfflineDB | null;
	#queue: Promise<unknown> = Promise.resolve();
	#lastCheck = -Infinity;
	#running: { key: string; abort: AbortController } | null = null;
	#disposed = false;

	constructor(deps: OfflineDeps) {
		this.#deps = deps;
		this.#db = deps.factory === null ? null : new OfflineDB(deps.factory);
		this.supported = this.#db !== null;
	}

	#enqueue<T>(job: () => Promise<T>): Promise<T | undefined> {
		const guarded = () => (this.#disposed ? Promise.resolve(undefined) : job());
		const run = this.#queue.then(guarded, guarded);
		this.#queue = run.catch(() => undefined);
		return run;
	}

	/** load reads what this device keeps (no network). */
	async load(): Promise<void> {
		if (this.#db === null) return;
		try {
			this.kept = await this.#db.dictionaries();
			this.strokes = await this.#db.strokeFiles();
		} catch {
			this.kept = [];
			this.strokes = [];
		}
		await this.#refreshFree();
	}

	async #refreshFree(): Promise<void> {
		try {
			const e = await this.#deps.storage?.();
			const ok = (n: unknown): n is number => typeof n === 'number' && Number.isFinite(n) && n >= 0;
			this.free = e !== undefined && ok(e.quota) && ok(e.usage) ? Math.max(0, e.quota - e.usage) : null;
		} catch {
			this.free = null;
		}
	}

	/** keptRecord: the device's record of a dictionary, if kept. */
	keptRecord(id: number): DictionaryRecord | undefined {
		return this.kept.find((d) => d.id === id);
	}

	/** row: the catalogue row of a dictionary, once the catalogue is read. */
	row(id: number): OfflineDictionaryRow | undefined {
		return this.catalogue?.dictionaries.find((d) => d.id === id);
	}

	/** refreshCatalogue reads the catalogue for the screens (sizes); a failure keeps the previous one. */
	async refreshCatalogue(): Promise<void> {
		if (this.#db === null) return;
		try {
			this.catalogue = await this.#deps.catalogue();
			this.failed = false;
		} catch {
			this.failed = true;
		}
	}

	/**
	 * check is the background check (see the file comment). It runs at most every CHECK_EVERY_MS unless `force`;
	 * `manual` installs updates a metered connection would only offer ("Update available": the person pressed it).
	 */
	check(userId: number, opts: { force?: boolean; manual?: boolean } = {}): Promise<void> {
		const db = this.#db;
		if (db === null) return Promise.resolve();
		const now = this.#deps.now();
		if (!opts.force && now - this.#lastCheck < CHECK_EVERY_MS) return Promise.resolve();
		this.#lastCheck = now;
		return this.#enqueue(async () => {
			await db.ensureUser(userId);
			await this.load();
			if (this.kept.length === 0 && this.strokes.length === 0) {
				await this.refreshCatalogue();
				return;
			}
			let cat: OfflineCatalogue;
			try {
				cat = await this.#deps.catalogue();
				this.catalogue = cat;
				this.failed = false;
			} catch {
				this.failed = true;
				return;
			}
			const local = (await db.meta())?.instanceId ?? null;
			const steps = planChecks(cat, this.kept, this.strokes, local, {
				metered: metered(this.#deps.connection()),
				manual: opts.manual,
				knownFormats: KNOWN_FORMATS
			});
			for (const step of steps) await this.#apply(db, step);
			if (local === null) await db.ensureInstance(cat.instanceId);
			if (steps.every((s) => s.kind !== 'reset'))
				for (const rec of glossLanguageUpdates(cat, await db.dictionaries())) await db.putDictionary(rec);
			await this.load();
			await this.#refreshOverlays(db, userId);
			await this.#syncRules();
		});
	}

	/** The lemma-rules package of each kept language, for the Reader popup's offline match. Best effort. */
	async #syncRules(): Promise<void> {
		if (this.#deps.syncRules === undefined) return;
		for (const language of new Set(this.kept.filter((d) => d.active !== null).map((d) => d.language))) {
			try {
				await this.#deps.syncRules(language);
			} catch {
				// No package now (offline, none on the server): the next check tries again; surface forms still match.
			}
		}
	}

	async #apply(db: OfflineDB, step: PlanStep): Promise<void> {
		switch (step.kind) {
			case 'reset':
				// Another instance: nothing of it is kept (packages rule). The person switches again for this one.
				await db.clearAll();
				return;
			case 'delete':
				if (step.target === 'dictionary') await db.deleteDictionary(step.id);
				else await db.deleteStrokeFile(step.language);
				return;
			case 'offer':
				if (step.target === 'dictionary') {
					const rec = await db.dictionary(step.id);
					if (rec !== undefined)
						await db.putDictionary({
							...rec,
							updateAvailable: { revision: step.revision, bytes: step.bytes }
						});
				} else {
					const rec = await db.strokeFile(step.language);
					if (rec !== undefined)
						await db.putStrokeFile({
							...rec,
							updateAvailable: { revision: step.revision, bytes: step.bytes }
						});
				}
				return;
			case 'install':
				if (step.target === 'dictionary')
					await this.#install(
						dictionaryKey(step.row.id),
						(deps) => installDictionary(db, step.row, deps),
						db,
						{ dict: step.row.id }
					);
				else
					await this.#install(
						strokesKey(step.row.language),
						(deps) => installStrokes(db, step.row, deps),
						db,
						{ lang: step.row.language }
					);
		}
	}

	async #install(
		key: string,
		run: (deps: Parameters<typeof installDictionary>[2]) => Promise<InstallResult>,
		db: OfflineDB,
		who: { dict?: number; lang?: string }
	): Promise<void> {
		const abort = new AbortController();
		this.#running = { key, abort };
		const sink = this.#deps.sink(db);
		try {
			await run({
				sink,
				fetchChunk: this.#deps.fetchChunk,
				signal: abort.signal,
				onProgress: (done, total) => {
					this.progress = { ...this.progress, [key]: { done, total } };
				}
			});
		} catch (err) {
			// The screen says only that the download stopped; the cause goes to the console.
			console.warn('offline: the download stopped', err);
			if (who.dict !== undefined) {
				const rec = await db.dictionary(who.dict);
				if (rec !== undefined) await db.putDictionary({ ...rec, error: 'download' });
			} else if (who.lang !== undefined) {
				const rec = await db.strokeFile(who.lang);
				if (rec !== undefined) await db.putStrokeFile({ ...rec, error: 'download' });
			}
		} finally {
			sink.close();
			this.#running = null;
			const { [key]: _, ...rest } = this.progress;
			this.progress = rest;
		}
	}

	async #refreshOverlays(db: OfflineDB, userId: number): Promise<void> {
		const languages = new Set(this.kept.filter((d) => d.active !== null).map((d) => d.language));
		for (const language of languages) {
			try {
				await refreshOverlay(db, language, userId, this.#deps.overlay);
			} catch {
				// Offline or refused: the stored overlay stays until the next check.
			}
		}
	}

	/** #askPersist asks once per page for persistent storage when the first file is kept. */
	async #askPersist(): Promise<void> {
		if (this.#deps.persist === undefined) return;
		try {
			this.persistRefused = !(await this.#deps.persist());
		} catch {
			this.persistRefused = true;
		}
	}

	/** keep is the "Keep on this device" switch turned on: the record, then the download at once. */
	keep(row: OfflineDictionaryRow, userId: number): Promise<void> {
		const db = this.#db;
		if (db === null) return Promise.resolve();
		const first = this.kept.length === 0 && this.strokes.length === 0;
		return this.#enqueue(async () => {
			const meta = await db.meta();
			if (meta === undefined && this.catalogue !== null) await db.ensureInstance(this.catalogue.instanceId);
			await db.ensureUser(userId);
			if ((await db.dictionary(row.id)) === undefined) await db.putDictionary(keepRecord(row, userId));
			await this.load();
			if (first) await this.#askPersist();
			this.#lastCheck = -Infinity;
		}).then(() => this.check(userId, { force: true }));
	}

	/** keepStrokes keeps a language's stroke file (offered beside its dictionaries). */
	keepStrokes(language: string, userId: number): Promise<void> {
		const db = this.#db;
		if (db === null) return Promise.resolve();
		return this.#enqueue(async () => {
			if (this.catalogue !== null && (await db.meta()) === undefined)
				await db.ensureInstance(this.catalogue.instanceId);
			if ((await db.strokeFile(language)) === undefined) await db.putStrokeFile(keepStrokesRecord(language));
			await this.load();
		}).then(() => this.check(userId, { force: true }));
	}

	/** remove is the switch turned off: a running download stops at the next chunk, then everything of it goes. */
	remove(id: number): Promise<void> {
		const db = this.#db;
		if (db === null) return Promise.resolve();
		if (this.#running?.key === dictionaryKey(id)) this.#running.abort.abort();
		this.kept = this.kept.filter((d) => d.id !== id);
		return this.#enqueue(async () => {
			await db.deleteDictionary(id);
			await this.load();
		});
	}

	/** removeStrokes stops keeping a language's stroke file. */
	removeStrokes(language: string): Promise<void> {
		const db = this.#db;
		if (db === null) return Promise.resolve();
		if (this.#running?.key === strokesKey(language)) this.#running.abort.abort();
		this.strokes = this.strokes.filter((s) => s.language !== language);
		return this.#enqueue(async () => {
			await db.deleteStrokeFile(language);
			await this.load();
		});
	}

	/** updateNow is the "Update available" button: the offered updates install now, metered or not. */
	updateNow(userId: number): Promise<void> {
		return this.check(userId, { force: true, manual: true });
	}

	/**
	 * dispose ends the session's use (sign-out, another person): a running download stops at the next chunk and no
	 * queued action runs any more. What sign-out deletes is deleted by the auth (forgetPersonalOffline).
	 */
	dispose(): void {
		this.#disposed = true;
		this.#running?.abort.abort();
		this.kept = [];
		this.strokes = [];
		this.catalogue = null;
		this.progress = {};
	}

	// --- reading the kept dictionaries (step 3 on: the fallbacks when the server cannot be reached) ---

	/** keepsLanguage: some kept dictionary of `language` is installed (reads the device, not the screen state). */
	async keepsLanguage(language: string): Promise<boolean> {
		if (this.#db === null) return false;
		const lang = language.toLowerCase();
		try {
			return (await this.#db.dictionaries()).some((d) => d.active !== null && d.language === lang);
		} catch {
			return false;
		}
	}

	/** search: the kept dictionaries' hits; null when none of the language is kept or the query needs the server. */
	async search(
		lang: string,
		text: string,
		opts: { kind?: string; scheme?: string; level?: string; dicts?: readonly number[] } = {}
	): Promise<SearchHit[] | null> {
		if (this.#db === null || this.#disposed || !(await this.keepsLanguage(lang))) return null;
		return offlineSearch(this.#db, {
			lang,
			text,
			kind: opts.kind,
			scheme: opts.scheme,
			level: opts.level,
			dicts: opts.dicts
		});
	}

	/** entry: an entry from the kept dictionaries with the person's overlay, marked offline; null when none keeps it. */
	async entry(id: number, userId: number | null): Promise<OfflineMarked<Entry> | null> {
		if (this.#db === null || this.#disposed) return null;
		return offlineEntry(this.#db, id, userId, this.#deps.language?.());
	}

	/** stroke: a character's stroke data from the kept stroke files; null when none has it. */
	async stroke(char: string, lang?: string): Promise<unknown> {
		if (this.#db === null || this.#disposed) return null;
		try {
			return await offlineStroke(this.#db, char, lang);
		} catch {
			return null;
		}
	}

	/**
	 * lookup: the Reader popup's match from the kept dictionaries (longestMatch.ts) with the language's kept rule
	 * table and the person's overlay, marked offline; null when no dictionary of the language is kept.
	 */
	async lookup(
		lang: string,
		text: string,
		offset: number,
		kinds: readonly string[] | undefined,
		userId: number | null
	): Promise<LookupResult[] | null> {
		if (this.#db === null || this.#disposed || !(await this.keepsLanguage(lang))) return null;
		let rules: LemmaTable | null = null;
		try {
			rules = (await this.#deps.rules?.(lang)) ?? null;
		} catch {
			// No readable table: surface forms only.
		}
		// A Korean word is read from its first syllable, as online (lookupWindow.ts).
		return offlineLookup(this.#db, { lang, text, offset: lookupStart(lang, text, offset), kinds, rules, userId });
	}

	/** lookupFor: `lookup` as a LookupController's offline option, for the person signed in when it runs. */
	lookupFor(
		userId: () => number | null
	): (lang: string, text: string, offset: number, kinds?: string[]) => Promise<LookupResult[] | null> {
		return (lang, text, offset, kinds) => this.lookup(lang, text, offset, kinds, userId());
	}

	/** keptBytes: the download size of everything kept (the active revisions). */
	get keptBytes(): number {
		return [...this.kept, ...this.strokes].reduce((n, r) => n + (r.active?.bytes ?? 0), 0);
	}

	/**
	 * keptOnDevice: about how much everything kept takes on the device: each active revision's device estimate from
	 * the catalogue (same revision), else its download size. `estimated` is false when no estimate was known.
	 */
	get keptOnDevice(): { bytes: number; estimated: boolean } {
		let bytes = 0;
		let estimated = false;
		const add = (active: InstalledRevision | null, row: { revision: number; deviceBytes?: number } | undefined) => {
			if (active === null) return;
			const device = row !== undefined && row.revision === active.revision ? row.deviceBytes : undefined;
			if (device !== undefined) estimated = true;
			bytes += device ?? active.bytes;
		};
		for (const d of this.kept) add(d.active, this.row(d.id));
		for (const s of this.strokes)
			add(
				s.active,
				this.catalogue?.strokes.find((r) => r.language === s.language)
			);
		return { bytes, estimated };
	}
}

function browserConnection(): ConnectionLike | undefined {
	return typeof navigator === 'undefined' ? undefined : (navigator as { connection?: ConnectionLike }).connection;
}

function browserPersist(): (() => Promise<boolean>) | undefined {
	if (typeof navigator === 'undefined' || navigator.storage?.persist === undefined) return undefined;
	return () => navigator.storage.persist();
}

function browserStorage(): (() => Promise<{ quota?: number; usage?: number }>) | undefined {
	if (typeof navigator === 'undefined' || navigator.storage?.estimate === undefined) return undefined;
	return () => navigator.storage.estimate();
}

function browserPackageStore(): PackageStore | null {
	const caches = platformCaches();
	return caches === undefined || typeof location === 'undefined' ? null : new PackageStore(caches, location.origin);
}

/** browserOfflineDeps: the real dependencies over an IndexedDB factory (the session creates its instance with them). */
export function browserOfflineDeps(factory: IDBFactory | null): OfflineDeps {
	// The parsed rule tables of this session's kept lemma-rules packages.
	const tables: LemmaTableCache = new Map();
	return {
		factory,
		catalogue: getOfflineCatalogue,
		overlay: getOverlay,
		sink: (db) => workerSink(db),
		connection: browserConnection,
		persist: browserPersist(),
		storage: browserStorage(),
		now: () => Date.now(),
		rules: (language) => keptLemmaTable(browserPackageStore(), language, tables),
		syncRules: async (language) => {
			const store = browserPackageStore();
			if (store === null) return;
			await syncLemmaRulesPackages({
				language,
				catalogue: async () => parseCatalogue(await api<unknown>('/api/packages')),
				download: async (url) => new Uint8Array(await (await apiBlob(url)).arrayBuffer()),
				store
			});
		}
	};
}
