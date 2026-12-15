import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';

import { forgetAllOffline, forgetPersonalOffline, OfflineDB, type DictionaryRecord } from './db';

function record(id: number, scope: DictionaryRecord['scope'], userId: number | null): DictionaryRecord {
	return {
		id,
		packId: `p${id}`,
		name: `D${id}`,
		version: '1',
		language: 'zh',
		scope,
		groupId: scope === 'group' ? 3 : null,
		groupName: scope === 'group' ? 'Class' : null,
		userId,
		license: 'CC0',
		attribution: '',
		notice: '',
		active: {
			revision: 1,
			contentHash: 'sha256:x',
			formatVersion: 1,
			bytes: 1,
			items: 1,
			installedAt: '2026-12-07T00:00:00Z'
		},
		installing: null,
		updateAvailable: null,
		error: null,
		addedAt: '2026-12-07T00:00:00Z'
	};
}

async function seeded(factory: IDBFactory) {
	const db = new OfflineDB(factory);
	await db.ensureInstance('inst-1');
	await db.putDictionary(record(1, 'server', null));
	await db.putDictionary(record(2, 'personal', 5));
	await db.putDictionary(record(3, 'group', 5));
	const raw = await db.db();
	await new Promise<void>((r) => {
		const tx = raw.transaction(['entries', 'strokeFiles', 'strokes'], 'readwrite');
		for (const d of [1, 2, 3])
			tx.objectStore('entries').put({
				dict: d,
				rev: 1,
				id: 10 + d,
				kind: 'word',
				pri: 0,
				uk: false,
				attrs: {},
				forms: [],
				readings: [],
				formTexts: ['好'],
				plains: [],
				glossWords: []
			});
		tx.objectStore('strokeFiles').put({
			language: 'zh',
			active: { revision: 1, contentHash: 'h', formatVersion: 1, bytes: 1, items: 1, installedAt: '' },
			installing: null,
			updateAvailable: null,
			error: null,
			addedAt: ''
		});
		tx.objectStore('strokes').put({ lang: 'zh', rev: 1, char: '好', data: { strokes: [] } });
		tx.oncomplete = () => r();
	});
	await db.putCorrections({ language: 'zh', userId: 5, body: '[]', items: [], fetchedAt: '' });
	return db;
}

describe('sign-out (owner ruling 1)', () => {
	it('keeps the server dictionaries and stroke files and deletes group and personal ones and the overlay', async () => {
		const factory = new IDBFactory();
		const db = await seeded(factory);
		await db.close();
		await forgetPersonalOffline(factory);
		const after = new OfflineDB(factory);
		expect((await after.dictionaries()).map((d) => d.id)).toEqual([1]);
		expect((await after.entriesByForm('好')).map((e) => e.dict)).toEqual([1]);
		expect(await after.corrections('zh')).toBeUndefined();
		expect(await after.stroke('zh', '好')).toEqual({ strokes: [] });
		expect((await after.meta())?.instanceId).toBe('inst-1');
	});

	it('another person signing in deletes what belongs to the previous one', async () => {
		const db = await seeded(new IDBFactory());
		await db.ensureUser(6);
		expect((await db.dictionaries()).map((d) => d.id)).toEqual([1]);
		expect(await db.corrections('zh')).toBeUndefined();
	});

	it('the same person keeps everything', async () => {
		const db = await seeded(new IDBFactory());
		await db.ensureUser(5);
		expect((await db.dictionaries()).map((d) => d.id)).toEqual([1, 2, 3]);
	});
});

describe('another instance and "Clear offline data"', () => {
	it('another instanceId deletes everything', async () => {
		const db = await seeded(new IDBFactory());
		expect(await db.ensureInstance('inst-2')).toBe(true);
		expect(await db.dictionaries()).toEqual([]);
		expect(await db.stroke('zh', '好')).toBeUndefined();
		expect((await db.meta())?.instanceId).toBe('inst-2');
	});

	it('clear offline data deletes the whole database', async () => {
		const factory = new IDBFactory();
		const db = await seeded(factory);
		await db.close();
		await forgetAllOffline(factory);
		const after = new OfflineDB(factory);
		expect(await after.meta()).toBeUndefined();
		expect(await after.dictionaries()).toEqual([]);
	});

	it('deleting one dictionary leaves the others', async () => {
		const db = await seeded(new IDBFactory());
		await db.deleteDictionary(2);
		expect((await db.dictionaries()).map((d) => d.id)).toEqual([1, 3]);
		expect((await db.entriesByForm('好')).map((e) => e.dict).sort()).toEqual([1, 3]);
	});
});

describe('readers', () => {
	it('never return the rows of a revision that is not active', async () => {
		const db = await seeded(new IDBFactory());
		const rec = (await db.dictionary(1))!;
		await db.putDictionary({ ...rec, active: null });
		expect((await db.entriesByForm('好')).map((e) => e.dict).sort()).toEqual([2, 3]);
	});
});
