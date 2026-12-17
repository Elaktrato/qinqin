import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { gzipSync } from 'node:zlib';
import { createHash } from 'node:crypto';
import { describe, expect, it } from 'vitest';

import chunksFixture from '../../../../../docs/contracts/offline/chunks.json';
import { ApiError } from '#lib/api/client.ts';
import type { OfflineDictionaryRow } from '#lib/api/offline.ts';
import { glossWords, parseLine, processChunk } from './chunks';
import { OfflineDB } from './db';
import { inThreadSink, installDictionary, keepRecord } from './install';

describe('docs/contracts/offline/chunks.json (parseLine)', () => {
	for (const c of chunksFixture.valid) {
		it(`decodes ${c.name}`, () => {
			expect(parseLine(c.line)).toEqual(c.decoded);
		});
	}
	for (const c of chunksFixture.refused) {
		it(`refuses ${c.name}`, () => {
			expect(() => parseLine(c.line)).toThrow();
		});
	}
});

describe('glossWords', () => {
	it('splits glosses into distinct lower-case words of any script', () => {
		expect(glossWords(['To learn; to study', 'Lernen'])).toEqual(['to', 'learn', 'study', 'lernen']);
	});
});

const chunk = (lines: string[]) => {
	const bytes = new Uint8Array(gzipSync(lines.map((l) => l + '\n').join('')));
	return { bytes, sha256: createHash('sha256').update(bytes).digest('hex') };
};

const entry = (id: number, form: string, plain: string) =>
	JSON.stringify(['e', id, 'word', 0, false, {}, [[form, [], 0]], [['pinyin', plain, plain, [], 0]]]);
const sense = (id: number, ord: number, glosses: string[]) => JSON.stringify(['s', id, ord, [], [], glosses, [], '']);

/** A two-chunk file: the second chunk starts with a sense continuing the first chunk's last entry. */
function file(rev: number, extra = 'extra') {
	const a = chunk([
		entry(1, '学习', 'xue2xi2'),
		sense(1, 0, ['to learn']),
		entry(2, '你好', 'ni3hao3'),
		sense(2, 0, ['hello'])
	]);
	const b = chunk([sense(2, 1, [`${extra} greeting`]), entry(3, '好', 'hao3'), sense(3, 0, ['good'])]);
	const row: OfflineDictionaryRow = {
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
		bytes: a.bytes.length + b.bytes.length,
		entries: 3,
		chunks: [
			{ sha256: a.sha256, bytes: a.bytes.length },
			{ sha256: b.sha256, bytes: b.bytes.length }
		],
		builtAt: '2026-12-07T00:00:00Z',
		license: 'CC BY-SA 4.0',
		attribution: 'CC-CEDICT',
		notice: ''
	};
	const bodies = [a.bytes, b.bytes];
	return { row, bodies };
}

function served(bodies: Uint8Array[], fail?: (n: number) => Error | null) {
	const fetched: number[] = [];
	return {
		fetched,
		fetchChunk: async (path: string) => {
			const n = Number(path.split('/').pop());
			const err = fail?.(n) ?? null;
			if (err !== null) throw err;
			fetched.push(n);
			return bodies[n].slice();
		}
	};
}

async function fresh() {
	const db = new OfflineDB(new IDBFactory());
	return db;
}

describe('installDictionary', () => {
	it('writes every chunk, then switches active; readers see the active revision only', async () => {
		const db = await fresh();
		const { row, bodies } = file(1);
		await db.putDictionary(keepRecord(row, 5));
		const progress: number[] = [];
		const s = served(bodies);
		expect(
			await installDictionary(db, row, {
				sink: inThreadSink(db),
				fetchChunk: s.fetchChunk,
				onProgress: (d) => progress.push(d)
			})
		).toBe('done');
		const rec = await db.dictionary(7);
		expect(rec?.active).toMatchObject({ revision: 1, items: 3, bytes: row.bytes });
		expect(rec?.installing).toBeNull();
		expect(rec?.userId).toBeNull();
		expect(progress).toEqual([0, row.chunks[0].bytes, row.bytes]);
		expect((await db.entriesByForm('学习')).map((e) => e.id)).toEqual([1]);
		expect((await db.entriesByPlainPrefix('ni3')).map((e) => e.id)).toEqual([2]);
		// The continued sense's words reach the entry of the previous chunk (whole-word prefix, owner ruling 4).
		expect((await db.entriesByGlossWord('Gree')).map((e) => e.id)).toEqual([2]);
		expect((await db.sensesOf(7, 1, 2)).map((x) => x.glosses)).toEqual([['hello'], ['extra greeting']]);
	});

	it('an update writes beside the active revision and deletes the old rows after the switch', async () => {
		const db = await fresh();
		const one = file(1);
		await db.putDictionary(keepRecord(one.row, 5));
		await installDictionary(db, one.row, { sink: inThreadSink(db), fetchChunk: served(one.bodies).fetchChunk });
		const two = file(2, 'other');
		expect(
			await installDictionary(db, two.row, { sink: inThreadSink(db), fetchChunk: served(two.bodies).fetchChunk })
		).toBe('done');
		expect((await db.dictionary(7))?.active?.revision).toBe(2);
		expect(await db.sensesOf(7, 1, 2)).toEqual([]);
		expect((await db.entriesByGlossWord('other')).map((e) => e.rev)).toEqual([2]);
		expect(await db.entriesByGlossWord('extra')).toEqual([]);
	});

	it('resumes at the next chunk after a dropped connection', async () => {
		const db = await fresh();
		const { row, bodies } = file(1);
		await db.putDictionary(keepRecord(row, 5));
		const broken = served(bodies, (n) => (n === 1 ? new TypeError('Failed to fetch') : null));
		await expect(
			installDictionary(db, row, { sink: inThreadSink(db), fetchChunk: broken.fetchChunk })
		).rejects.toThrow('Failed to fetch');
		const half = await db.dictionary(7);
		expect(half?.active).toBeNull();
		expect(half?.installing?.chunksDone).toBe(1);
		expect(await db.entriesByForm('学习')).toEqual([]); // not active yet
		const again = served(bodies);
		expect(await installDictionary(db, row, { sink: inThreadSink(db), fetchChunk: again.fetchChunk })).toBe('done');
		expect(again.fetched).toEqual([1]);
		expect((await db.entriesByGlossWord('greeting')).map((e) => e.id)).toEqual([2]);
	});

	it('refuses a chunk whose checksum does not match and writes nothing of it', async () => {
		const db = await fresh();
		const { row, bodies } = file(1);
		await db.putDictionary(keepRecord(row, 5));
		const bad = { ...row, chunks: [{ ...row.chunks[0], sha256: '0'.repeat(64) }, row.chunks[1]] };
		await expect(
			installDictionary(db, bad, { sink: inThreadSink(db), fetchChunk: served(bodies).fetchChunk })
		).rejects.toThrow('checksum');
		const raw = await db.db();
		const count = await new Promise<number>((r) => {
			const q = raw.transaction('entries').objectStore('entries').count();
			q.onsuccess = () => r(q.result);
		});
		expect(count).toBe(0);
		expect((await db.dictionary(7))?.installing?.chunksDone).toBe(0);
	});

	it('a 410 drops the half-written revision and answers gone', async () => {
		const db = await fresh();
		const { row, bodies } = file(1);
		await db.putDictionary(keepRecord(row, 5));
		const gone = served(bodies, (n) => (n === 1 ? new ApiError(410, 'gone') : null));
		expect(await installDictionary(db, row, { sink: inThreadSink(db), fetchChunk: gone.fetchChunk })).toBe('gone');
		expect((await db.dictionary(7))?.installing).toBeNull();
		expect(await db.sensesOf(7, 1, 1)).toEqual([]);
	});

	it('the switch turned off stops at the next chunk and deletes the rows', async () => {
		const db = await fresh();
		const { row, bodies } = file(1);
		await db.putDictionary(keepRecord(row, 5));
		const abort = new AbortController();
		const s = served(bodies);
		const result = await installDictionary(db, row, {
			sink: inThreadSink(db),
			fetchChunk: async (p) => {
				const out = await s.fetchChunk(p);
				abort.abort();
				return out;
			},
			signal: abort.signal
		});
		expect(result).toBe('cancelled');
		expect(s.fetched).toEqual([0]);
		expect(await db.sensesOf(7, 1, 1)).toEqual([]);
	});

	it('a group or personal dictionary names its owner', () => {
		const { row } = file(1);
		expect(keepRecord({ ...row, scope: 'personal' }, 5).userId).toBe(5);
		expect(keepRecord({ ...row, scope: 'group', groupId: 3, groupName: 'Class' }, 5)).toMatchObject({
			userId: 5,
			groupId: 3,
			groupName: 'Class'
		});
	});
});

describe('processChunk', () => {
	it('refuses a chunk that does not end with a whole line', async () => {
		const db = await fresh();
		const bytes = new Uint8Array(gzipSync(entry(1, 'a', 'a')));
		const sha = createHash('sha256').update(bytes).digest('hex');
		await expect(processChunk(await db.db(), { kind: 'dictionary', id: 1, rev: 1 }, bytes, sha, 0)).rejects.toThrow(
			'whole line'
		);
	});
	it('accepts an empty chunk (a dictionary without entries)', async () => {
		const db = await fresh();
		const bytes = new Uint8Array(gzipSync(''));
		const sha = createHash('sha256').update(bytes).digest('hex');
		expect(await processChunk(await db.db(), { kind: 'dictionary', id: 1, rev: 1 }, bytes, sha, 0)).toBe(0);
	});
});
