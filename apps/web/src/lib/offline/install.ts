// Installing an offline file (#455, docs/contracts/offline/README.md "Client rule"): the page fetches each chunk of
// the catalogue row, a sink (the install worker, or the page where no Worker exists) checks and writes it, and the
// record notes the resume point after every chunk. Once every chunk is written the record switches `active` to the
// new revision in one transaction and the old revision's rows are deleted, so readers never see a half-installed
// dictionary. A cancel (the switch turned off) or a vanished record stops at the next chunk and deletes the rows.

import { ApiError } from '#lib/api/client.ts';
import {
	dictionaryChunkPath,
	getChunk,
	strokesChunkPath,
	type OfflineDictionaryRow,
	type OfflineStrokesRow
} from '#lib/api/offline.ts';
import { processChunk, type Target } from './chunks';
import type { DictionaryRecord, InstallingRevision, OfflineDB, StrokeFileRecord } from './db';
import type { ChunkReply, ChunkRequest } from './install.worker';

/** Where a chunk's bytes are checked and written. */
export interface ChunkSink {
	write(target: Target, bytes: Uint8Array, sha256: string, index: number): Promise<number>;
	close(): void;
}

/** inThreadSink writes on the page (tests, and browsers without module workers). */
export function inThreadSink(db: OfflineDB): ChunkSink {
	return {
		write: async (target, bytes, sha256, index) => processChunk(await db.db(), target, bytes, sha256, index),
		close: () => undefined
	};
}

function defaultWorker(): Worker {
	return new Worker(new URL('./install.worker.ts', import.meta.url), { type: 'module' });
}

/** workerSink writes in the install worker; without a Worker (or when it cannot start) it falls back to the page. */
export function workerSink(db: OfflineDB, createWorker: () => Worker = defaultWorker): ChunkSink {
	let worker: Worker;
	try {
		if (typeof Worker === 'undefined') return inThreadSink(db);
		worker = createWorker();
	} catch {
		return inThreadSink(db);
	}
	let next = 0;
	const waiting = new Map<number, { resolve: (n: number) => void; reject: (e: Error) => void }>();
	worker.onmessage = (e: MessageEvent<ChunkReply>) => {
		const w = waiting.get(e.data.id);
		if (w === undefined) return;
		waiting.delete(e.data.id);
		if ('failed' in e.data) w.reject(new Error('the install worker could not write a chunk'));
		else w.resolve(e.data.items);
	};
	worker.onerror = (e) => {
		e.preventDefault?.();
		for (const w of waiting.values()) w.reject(new Error('the install worker failed'));
		waiting.clear();
	};
	return {
		write: (target, bytes, sha256, index) =>
			new Promise<number>((resolve, reject) => {
				const id = next++;
				waiting.set(id, { resolve, reject });
				worker.postMessage({ id, target, bytes, sha256, index } satisfies ChunkRequest, [bytes.buffer]);
			}),
		close: () => {
			worker.terminate();
			for (const w of waiting.values()) w.reject(new Error('cancelled'));
			waiting.clear();
		}
	};
}

export interface InstallDeps {
	sink: ChunkSink;
	fetchChunk?: (path: string) => Promise<Uint8Array>;
	/** Bytes written of the revision so far, and its total, after each chunk. */
	onProgress?: (done: number, total: number) => void;
	signal?: AbortSignal;
	now?: () => Date;
}

/**
 * The outcome of an install: `done` (active switched), `cancelled` (the switch went off, the signal fired or the
 * record vanished; the new rows are deleted), `gone` (410: the revision was replaced; the next check starts the
 * current one).
 */
export type InstallResult = 'done' | 'cancelled' | 'gone';

type FileRecord = DictionaryRecord | StrokeFileRecord;

interface FileAccess<R extends FileRecord> {
	target: (rev: number) => Target;
	path: (rev: number, n: number) => string;
	get: () => Promise<R | undefined>;
	put: (r: R) => Promise<void>;
	deleteRev: (rev: number) => Promise<void>;
}

type FileRow = Pick<OfflineDictionaryRow, 'revision' | 'contentHash' | 'formatVersion' | 'bytes' | 'chunks'>;

async function install<R extends FileRecord>(
	io: FileAccess<R>,
	row: FileRow,
	deps: InstallDeps
): Promise<InstallResult> {
	const fetchChunk = deps.fetchChunk ?? getChunk;
	const now = deps.now ?? (() => new Date());
	let rec = await io.get();
	if (rec === undefined) return 'cancelled';
	if (rec.active !== null && rec.active.revision === row.revision) {
		// The revision rule never reuses a revision for other content: an equal revision is installed already.
		return 'done';
	}
	let state: InstallingRevision;
	if (
		rec.installing !== null &&
		rec.installing.revision === row.revision &&
		rec.installing.contentHash === row.contentHash
	) {
		state = rec.installing;
	} else {
		if (rec.installing !== null && rec.installing.revision !== rec.active?.revision)
			await io.deleteRev(rec.installing.revision);
		await io.deleteRev(row.revision); // rows a cleared record may have left
		state = {
			revision: row.revision,
			contentHash: row.contentHash,
			formatVersion: row.formatVersion,
			bytes: row.bytes,
			chunks: row.chunks,
			chunksDone: 0,
			items: 0
		};
		rec = { ...rec, installing: state, error: null };
		await io.put(rec);
	}
	const total = state.chunks.reduce((n, c) => n + c.bytes, 0);
	const doneBytes = () => state.chunks.slice(0, state.chunksDone).reduce((n, c) => n + c.bytes, 0);
	deps.onProgress?.(doneBytes(), total);
	const cancel = async () => {
		await io.deleteRev(state.revision);
		const cur = await io.get();
		if (cur !== undefined && cur.installing?.revision === state.revision)
			await io.put({ ...cur, installing: null });
		return 'cancelled' as const;
	};
	for (let i = state.chunksDone; i < state.chunks.length; i++) {
		if (deps.signal?.aborted) return cancel();
		let bytes: Uint8Array;
		try {
			bytes = await fetchChunk(io.path(state.revision, i));
		} catch (err) {
			if (err instanceof ApiError && err.status === 410) {
				await cancel();
				return 'gone';
			}
			throw err;
		}
		const items = await deps.sink.write(io.target(state.revision), bytes, state.chunks[i].sha256, i);
		const cur = await io.get();
		if (cur === undefined || deps.signal?.aborted) return cancel();
		state = { ...state, chunksDone: i + 1, items: state.items + items };
		await io.put({ ...cur, installing: state });
		deps.onProgress?.(doneBytes(), total);
	}
	const cur = await io.get();
	if (cur === undefined) return cancel();
	const old = cur.active?.revision ?? null;
	await io.put({
		...cur,
		active: {
			revision: state.revision,
			contentHash: state.contentHash,
			formatVersion: state.formatVersion,
			bytes: state.bytes,
			items: state.items,
			installedAt: now().toISOString()
		},
		installing: null,
		updateAvailable: null,
		error: null
	});
	if (old !== null && old !== state.revision) await io.deleteRev(old);
	return 'done';
}

/** installDictionary downloads a dictionary's revision `row` into its kept record (see install above). */
export function installDictionary(db: OfflineDB, row: OfflineDictionaryRow, deps: InstallDeps): Promise<InstallResult> {
	return install<DictionaryRecord>(
		{
			target: (rev) => ({ kind: 'dictionary', id: row.id, rev, language: row.language }),
			path: (rev, n) => dictionaryChunkPath(row.id, rev, n),
			get: () => db.dictionary(row.id),
			// The catalogue row names the meaning language: a record kept before it learns it here.
			put: (r) => db.putDictionary({ ...r, glossLanguage: row.glossLanguage }),
			deleteRev: (rev) => db.deleteRevision(row.id, rev)
		},
		row,
		deps
	);
}

/** installStrokes downloads a language's stroke file revision `row`. */
export function installStrokes(db: OfflineDB, row: OfflineStrokesRow, deps: InstallDeps): Promise<InstallResult> {
	return install<StrokeFileRecord>(
		{
			target: (rev) => ({ kind: 'strokes', id: row.language, rev }),
			path: (rev, n) => strokesChunkPath(row.language, rev, n),
			get: () => db.strokeFile(row.language),
			put: (r) => db.putStrokeFile(r),
			deleteRev: (rev) => db.deleteStrokeRevision(row.language, rev)
		},
		row,
		deps
	);
}

/**
 * keepRecord is the record a "Keep on this device" switch creates (nothing downloaded yet). A group or personal
 * dictionary names its owner, so sign-out and another person's sign-in delete it (owner ruling 1); a server
 * dictionary names nobody and stays for the instance.
 */
export function keepRecord(row: OfflineDictionaryRow, userId: number, now: Date = new Date()): DictionaryRecord {
	return {
		id: row.id,
		packId: row.packId,
		name: row.name,
		version: row.version,
		language: row.language,
		scope: row.scope,
		groupId: row.groupId ?? null,
		groupName: row.groupName ?? null,
		userId: row.scope === 'server' ? null : userId,
		license: row.license,
		attribution: row.attribution,
		notice: row.notice,
		glossLanguage: row.glossLanguage,
		active: null,
		installing: null,
		updateAvailable: null,
		error: null,
		addedAt: now.toISOString()
	};
}

/** keepStrokesRecord is the record of a kept stroke file. */
export function keepStrokesRecord(language: string, now: Date = new Date()): StrokeFileRecord {
	return { language, active: null, installing: null, updateAvailable: null, error: null, addedAt: now.toISOString() };
}
