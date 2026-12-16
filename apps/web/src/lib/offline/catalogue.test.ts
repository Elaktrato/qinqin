import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/offline/versioning.json';
import catalogue from '../../../../../docs/contracts/offline/catalogue.json';
import { parseOfflineCatalogue } from '#lib/api/offline.ts';
import { metered, offered, offlineAction, planChecks } from './catalogue';
import { keepRecord, keepStrokesRecord } from './install';
import type { DictionaryRecord } from './db';

interface Case {
	name: string;
	installed: { revision: number; contentHash: string; formatVersion: number } | null;
	row: { state: string; revision: number; formatVersion: number; contentHash: string } | null;
	knownFormats: number[];
	localInstance: string | null;
	remoteInstance: string;
	action: string;
}
const cases = fixture.cases as Case[];

describe('docs/contracts/offline/versioning.json (offlineAction)', () => {
	it('has every action', () => {
		for (const action of fixture.actions)
			expect(
				cases.some((c) => c.action === action),
				action
			).toBe(true);
	});
	for (const c of cases) {
		it(`${c.action}: ${c.name}`, () => {
			expect(offlineAction(c.installed, c.row as never, c.knownFormats, c.localInstance, c.remoteInstance)).toBe(
				c.action
			);
		});
	}
});

describe('metered (owner ruling 3)', () => {
	it('is true only for save-data or a cellular connection', () => {
		expect(metered(undefined)).toBe(false);
		expect(metered({})).toBe(false);
		expect(metered({ type: 'wifi' })).toBe(false);
		expect(metered({ type: 'cellular' })).toBe(true);
		expect(metered({ saveData: true, type: 'wifi' })).toBe(true);
	});
});

const cat = parseOfflineCatalogue(catalogue.answer);
const ready = cat.dictionaries.find((d) => d.state === 'ready')!;
const installed = (rev: number, hash: string): DictionaryRecord => ({
	...keepRecord(ready, 1),
	active: {
		revision: rev,
		contentHash: hash,
		formatVersion: 1,
		bytes: 10,
		items: 1,
		installedAt: '2026-12-01T00:00:00Z'
	}
});

describe('keepRecord', () => {
	it("keeps the catalogue row's meaning language", () => {
		expect(keepRecord({ ...ready, glossLanguage: 'es' }, 1).glossLanguage).toBe('es');
	});
});

describe('planChecks', () => {
	const opts = { metered: false, knownFormats: [1] };
	it('installs a dictionary switched on and keeps one up to date', () => {
		expect(planChecks(cat, [keepRecord(ready, 1)], [], cat.instanceId, opts)).toEqual([
			{ kind: 'install', target: 'dictionary', row: ready, update: false }
		]);
		expect(planChecks(cat, [installed(ready.revision, ready.contentHash)], [], cat.instanceId, opts)).toEqual([]);
	});
	it('updates on an unmetered connection and offers the update on a metered one', () => {
		const old = installed(ready.revision + 100, 'sha256:' + '0'.repeat(64));
		expect(planChecks(cat, [old], [], cat.instanceId, opts)).toEqual([
			{ kind: 'install', target: 'dictionary', row: ready, update: true }
		]);
		expect(planChecks(cat, [old], [], cat.instanceId, { ...opts, metered: true })).toEqual([
			{ kind: 'offer', target: 'dictionary', id: ready.id, revision: ready.revision, bytes: ready.bytes }
		]);
		expect(planChecks(cat, [old], [], cat.instanceId, { ...opts, metered: true, manual: true })).toEqual([
			{ kind: 'install', target: 'dictionary', row: ready, update: true }
		]);
	});
	it('resumes an interrupted first install even on a metered connection', () => {
		const rec = {
			...keepRecord(ready, 1),
			installing: {
				revision: ready.revision,
				contentHash: ready.contentHash,
				formatVersion: 1,
				bytes: ready.bytes,
				chunks: ready.chunks,
				chunksDone: 0,
				items: 0
			}
		};
		expect(planChecks(cat, [rec], [], cat.instanceId, { ...opts, metered: true })[0]).toMatchObject({
			kind: 'install',
			update: false
		});
	});
	it('deletes what left the catalogue and resets for another instance', () => {
		const gone = { ...keepRecord(ready, 1), id: 999_999 };
		expect(planChecks(cat, [gone], [keepStrokesRecord('xx')], cat.instanceId, opts)).toEqual([
			{ kind: 'delete', target: 'dictionary', id: 999_999 },
			{ kind: 'delete', target: 'strokes', language: 'xx' }
		]);
		expect(planChecks(cat, [gone], [], 'another', opts)).toEqual([{ kind: 'reset' }]);
	});
});

describe('offered', () => {
	it('offers only main server dictionaries of the language not kept yet', () => {
		const named = {
			...cat,
			dictionaries: cat.dictionaries.map((d) => ({ ...d, packId: d.scope === 'server' ? 'cedict' : d.packId }))
		};
		const all = offered(named, 'zh', []);
		expect(all.map((d) => d.id)).toEqual([ready.id]);
		expect(offered(named, 'ja', [])).toEqual([]);
		expect(
			offered(
				named,
				'zh',
				all.map((d) => keepRecord(d, 1))
			)
		).toEqual([]);
	});
});
