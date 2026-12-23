// A device database with dictionaries installed from offline-file lines (#455 tests): the lines of a contract
// fixture (docs/contracts/offline/search.json, longest-match.json) go through the same decoder and writer as a real
// install, and each dictionary is active at revision 1.
import { IDBFactory } from 'fake-indexeddb';

import { decodeChunk, writeLines } from '#lib/offline/chunks.ts';
import { OfflineDB, type DictionaryRecord } from '#lib/offline/db.ts';

export interface FixtureDictionary {
	id: number;
	language: string;
	lines: string[];
	name?: string;
	scope?: DictionaryRecord['scope'];
	userId?: number | null;
	/** The meaning language the record names; absent: a record kept before it was named. */
	glossLanguage?: string;
}

/** The device database record of a fixture dictionary, active at revision 1. */
export function dictionaryRecord(d: FixtureDictionary): DictionaryRecord {
	const scope = d.scope ?? 'server';
	return {
		id: d.id,
		packId: `${d.language}-fixture`,
		name: d.name ?? `Dict ${d.language}-fixture`,
		version: '1',
		language: d.language,
		scope,
		groupId: scope === 'group' ? 7 : null,
		groupName: scope === 'group' ? 'Class 2b' : null,
		userId: scope === 'server' ? null : (d.userId ?? 5),
		license: 'CC0-1.0',
		attribution: 'tests',
		notice: '',
		...(d.glossLanguage === undefined ? {} : { glossLanguage: d.glossLanguage }),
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

/** offlineDbWith: a fresh device database holding the dictionaries. */
export async function offlineDbWith(
	dictionaries: readonly FixtureDictionary[],
	factory: IDBFactory = new IDBFactory()
): Promise<OfflineDB> {
	const db = new OfflineDB(factory);
	await db.ensureInstance('inst-fixture');
	for (const d of dictionaries) {
		await writeLines(
			await db.db(),
			{ kind: 'dictionary', id: d.id, rev: 1, language: d.language },
			decodeChunk(d.lines.map((l) => `${l}\n`).join('')),
			0
		);
		await db.putDictionary(dictionaryRecord(d));
	}
	return db;
}
