import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { gzipSync } from 'node:zlib';
import { createHash } from 'node:crypto';
import { describe, expect, it } from 'vitest';

import type { OfflineCatalogue, OfflineDictionaryRow } from '#lib/api/offline.ts';
import type { ConnectionLike } from './catalogue';
import { OfflineDB } from './db';
import { inThreadSink } from './install';
import { CHECK_EVERY_MS, OfflineDictionaries } from './offline.svelte';

function fileOf(rev: number, gloss: string) {
	const bytes = new Uint8Array(
		gzipSync(
			`["e",1,"word",0,false,{},[["好",[],0]],[["pinyin","hǎo","hao3",[],0]]]\n["s",1,0,[],[],["${gloss}"],[],""]\n`
		)
	);
	return { bytes, chunk: { sha256: createHash('sha256').update(bytes).digest('hex'), bytes: bytes.length } };
}

function row(
	rev: number,
	gloss: string,
	over: Partial<OfflineDictionaryRow> = {}
): { row: OfflineDictionaryRow; bytes: Uint8Array } {
	const f = fileOf(rev, gloss);
	return {
		bytes: f.bytes,
		row: {
			id: 7,
			packId: 'cedict',
			name: 'CC-CEDICT',
			version: '1',
			language: 'zh',
			glossLanguage: 'en',
			scope: 'server',
			state: 'ready',
			formatVersion: 1,
			revision: rev,
			contentHash: `sha256:${String(rev).repeat(64).slice(0, 64)}`,
			bytes: f.chunk.bytes,
			entries: 1,
			chunks: [f.chunk],
			builtAt: '2026-12-07T00:00:00Z',
			license: 'CC BY-SA 4.0',
			attribution: 'CC-CEDICT',
			notice: '',
			...over
		}
	};
}

function world(
	opts: {
		persist?: boolean;
		storage?: () => Promise<{ quota?: number; usage?: number }>;
		first?: ReturnType<typeof row>;
	} = {}
) {
	let current = opts.first ?? row(1, 'good');
	let instance = 'inst-1';
	let connection: ConnectionLike | undefined;
	let clock = 0;
	const fetched: string[] = [];
	const overlays: string[] = [];
	const persistCalls: number[] = [];
	const synced: string[] = [];
	const factory = new IDBFactory();
	const off = new OfflineDictionaries({
		factory,
		catalogue: async (): Promise<OfflineCatalogue> => ({
			format: 1,
			instanceId: instance,
			dictionaries: [current.row],
			strokes: []
		}),
		overlay: async (language) => {
			overlays.push(language);
			return { format: 1, language, corrections: [] };
		},
		fetchChunk: async (path) => {
			fetched.push(path);
			return current.bytes.slice();
		},
		sink: (db) => inThreadSink(db),
		connection: () => connection,
		persist:
			opts.persist === undefined
				? undefined
				: async () => {
						persistCalls.push(1);
						return opts.persist!;
					},
		storage: opts.storage,
		now: () => clock,
		rules: async () => null,
		syncRules: async (language) => {
			synced.push(language);
			if (language === 'fail') throw new Error('offline');
		}
	});
	return {
		off,
		db: new OfflineDB(factory),
		synced,
		fetched,
		overlays,
		persistCalls,
		publish: (r: ReturnType<typeof row>) => (current = r),
		setInstance: (i: string) => (instance = i),
		setConnection: (c: ConnectionLike | undefined) => (connection = c),
		tick: (ms: number) => (clock += ms)
	};
}

describe('OfflineDictionaries: what keeping costs on the device (#455)', () => {
	it('reads the free quota from the storage estimate, and none where the browser does not say', async () => {
		const w = world({ storage: async () => ({ quota: 500, usage: 120 }) });
		await w.off.load();
		expect(w.off.free).toBe(380);
		for (const storage of [undefined, async () => ({ quota: 500 }), async () => Promise.reject(new Error('no'))]) {
			const v = world({ storage });
			await v.off.load();
			expect(v.off.free).toBeNull();
		}
	});

	it('totals the kept dictionaries by their device estimate of the same revision, else the download', async () => {
		const w = world({ first: row(1, 'good', { deviceBytes: 900_000 }) });
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		expect(w.off.keptOnDevice).toEqual({ bytes: 900_000, estimated: true });
		w.publish(row(2, 'fine', { deviceBytes: 950_000 }));
		await w.off.refreshCatalogue(); // revision 2 is not installed yet: its estimate is not the device's
		expect(w.off.keptOnDevice).toEqual({ bytes: w.off.keptBytes, estimated: false });
	});
});

describe('OfflineDictionaries', () => {
	it('keeping a dictionary downloads it at once and asks for persistent storage once', async () => {
		const w = world({ persist: false });
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		expect(w.fetched).toEqual(['/api/offline/dictionaries/7/1/0']);
		expect(w.off.keptRecord(7)?.active?.revision).toBe(1);
		expect(w.off.persistRefused).toBe(true);
		expect(w.persistCalls).toHaveLength(1);
		expect(w.overlays).toEqual(['zh']);
		expect(w.off.keptBytes).toBe(w.off.row(7)!.bytes);
	});

	it('updates in the background on an unmetered connection, at most every five minutes', async () => {
		const w = world();
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		w.publish(row(2, 'fine'));
		w.tick(60_000);
		await w.off.check(5);
		expect(w.off.keptRecord(7)?.active?.revision).toBe(1); // throttled
		w.tick(CHECK_EVERY_MS);
		await w.off.check(5);
		expect(w.off.keptRecord(7)?.active?.revision).toBe(2);
	});

	it('offers the update on a metered connection and installs it on the button (owner ruling 3)', async () => {
		const w = world();
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		const next = row(2, 'fine');
		w.publish(next);
		w.setConnection({ type: 'cellular' });
		await w.off.check(5, { force: true });
		expect(w.off.keptRecord(7)).toMatchObject({
			active: { revision: 1 },
			updateAvailable: { revision: 2, bytes: next.row.bytes }
		});
		await w.off.updateNow(5);
		expect(w.off.keptRecord(7)).toMatchObject({ active: { revision: 2 }, updateAvailable: null });
	});

	it('updates automatically without the Network Information API', async () => {
		const w = world();
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		w.publish(row(2, 'fine'));
		w.setConnection(undefined);
		await w.off.check(5, { force: true });
		expect(w.off.keptRecord(7)?.active?.revision).toBe(2);
	});

	it('removing deletes the dictionary; a dictionary that left the catalogue goes at the next check', async () => {
		const w = world();
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		await w.off.remove(7);
		expect(w.off.kept).toEqual([]);
		await w.off.keep(w.off.row(7)!, 5);
		w.publish(row(1, 'good', { id: 8 }));
		await w.off.check(5, { force: true });
		expect(w.off.kept).toEqual([]);
	});

	it("puts the catalogue row's meaning language on a record kept before the catalogue named it (contract 191)", async () => {
		const w = world({ first: row(1, 'bueno', { glossLanguage: 'es' }) });
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		// The record as kept before 191: the same revision, no glossLanguage.
		const { glossLanguage: _, ...old } = (await w.db.dictionary(7))!;
		await w.db.putDictionary(old);
		await w.off.load();
		expect(w.off.keptRecord(7)?.glossLanguage).toBeUndefined();
		w.tick(CHECK_EVERY_MS);
		await w.off.check(5);
		expect(w.fetched).toHaveLength(1); // nothing downloaded again
		expect(w.off.keptRecord(7)).toMatchObject({ glossLanguage: 'es', active: { revision: 1 } });
		// A row whose meaning language changed at the same revision is followed too.
		w.publish(row(1, 'bueno', { glossLanguage: 'de' }));
		await w.off.check(5, { force: true });
		expect(w.off.keptRecord(7)?.glossLanguage).toBe('de');
	});

	it('another server instance deletes everything kept', async () => {
		const w = world();
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		w.setInstance('inst-2');
		await w.off.check(5, { force: true });
		expect(w.off.kept).toEqual([]);
	});

	it('a personal dictionary is deleted when another person checks', async () => {
		const w = world();
		w.publish(row(1, 'mine', { scope: 'personal', packId: '~u5.mine' }));
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		expect(w.off.keptRecord(7)?.userId).toBe(5);
		await w.off.check(6, { force: true });
		expect(w.off.kept).toEqual([]);
	});

	it('a disposed instance (the session ended) runs nothing more and forgets what it showed', async () => {
		const w = world();
		await w.off.refreshCatalogue();
		await w.off.keep(w.off.row(7)!, 5);
		w.off.dispose();
		expect(w.off.kept).toEqual([]);
		w.publish(row(2, 'fine'));
		await w.off.check(5, { force: true });
		expect(w.fetched).toHaveLength(1);
		expect(w.off.kept).toEqual([]);
	});

	it('is unsupported without IndexedDB', async () => {
		const off = new OfflineDictionaries({
			factory: null,
			catalogue: async () => {
				throw new Error('never');
			},
			overlay: async () => {
				throw new Error('never');
			},
			sink: () => {
				throw new Error('never');
			},
			connection: () => undefined,
			persist: undefined,
			now: () => 0
		});
		expect(off.supported).toBe(false);
		await off.check(1, { force: true });
		expect(off.kept).toEqual([]);
	});

	it('keeps the lemma-rules package of each kept language at every check (#455)', async () => {
		const w = world();
		await w.off.refreshCatalogue();
		expect(w.synced).toEqual([]);
		await w.off.keep(w.off.row(7)!, 5);
		expect(w.synced).toEqual(['zh']);
	});

	it("answers the Reader popup's lookup from the kept dictionaries, null for a language it does not keep (#455)", async () => {
		const w = world();
		await w.off.refreshCatalogue();
		expect(await w.off.lookup('zh', '好的', 0, undefined, 5)).toBeNull();
		await w.off.keep(w.off.row(7)!, 5);
		const found = await w.off.lookup('zh', '好的', 0, undefined, 5);
		expect(found?.map((r) => [r.entryId, r.matched, (r as { offline?: boolean }).offline])).toEqual([
			[1, '好', true]
		]);
		expect(await w.off.lookupFor(() => 5)('zh', '你好', 1)).toHaveLength(1);
		expect(await w.off.lookup('ja', '好', 0, undefined, 5)).toBeNull();
	});
});
