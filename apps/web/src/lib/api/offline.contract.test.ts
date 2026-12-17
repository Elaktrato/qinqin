import { afterEach, describe, expect, it, vi } from 'vitest';

import catalogue from '../../../../../docs/contracts/offline/catalogue.json';
import corrections from '../../../../../docs/contracts/offline/corrections.json';
import { answerWith, keys, members, requestOf, type Wire } from '#lib/testing/contract.ts';
import {
	dictionaryChunkPath,
	getOfflineCatalogue,
	getOverlay,
	parseOfflineCatalogue,
	strokesChunkPath,
	type OfflineChunk,
	type OfflineDictionaryRow,
	type OfflineStrokesRow,
	type OverlayItem
} from './offline';

afterEach(() => vi.unstubAllGlobals());

// The fixtures as the client types read them (compile-time check of every member and its JSON type).
const dictionaries: Wire<OfflineDictionaryRow>[] = catalogue.answer.dictionaries as never;
const items: Wire<OverlayItem>[] = corrections.answer.corrections as never;

describe('docs/contracts/offline/catalogue.json (#455)', () => {
	it('decodes the answer with every declared member', async () => {
		const fetchMock = answerWith(catalogue.answer);
		const cat = await getOfflineCatalogue();
		expect(requestOf(fetchMock).url.pathname).toBe('/api/offline/dictionaries');
		expect(cat.instanceId).toBe(catalogue.answer.instanceId);
		expect(cat.dictionaries).toHaveLength(dictionaries.length);
		const base = members<OfflineDictionaryRow>({
			id: true,
			packId: true,
			name: true,
			version: true,
			language: true,
			glossLanguage: true,
			scope: true,
			groupId: false,
			groupName: false,
			state: true,
			formatVersion: true,
			revision: true,
			contentHash: true,
			bytes: true,
			entries: true,
			deviceBytes: false,
			chunks: true,
			builtAt: true,
			license: true,
			attribution: true,
			notice: true
		});
		expect(base).toEqual([...catalogue.dictionaryKeys].sort());
		const device = (r: { deviceBytes?: number }) => (r.deviceBytes !== undefined ? catalogue.deviceKeys : []);
		for (const d of cat.dictionaries) {
			expect(keys(d)).toEqual(
				[...base, ...(d.scope === 'group' ? catalogue.groupKeys : []), ...device(d)].sort()
			);
			for (const c of d.chunks) expect(keys(c)).toEqual(members<OfflineChunk>({ sha256: true, bytes: true }));
		}
		expect(cat.dictionaries.some((d) => d.scope === 'group')).toBe(true);
		const strokes = members<OfflineStrokesRow>({
			language: true,
			state: true,
			formatVersion: true,
			revision: true,
			contentHash: true,
			bytes: true,
			characters: true,
			deviceBytes: false,
			chunks: true,
			builtAt: true,
			sources: true
		});
		expect(strokes).toEqual([...catalogue.strokesKeys].sort());
		for (const s of cat.strokes) expect(keys(s)).toEqual([...strokes, ...device(s)].sort());
		// The fixture has rows with and without the optional device estimate (an older server sends none).
		expect(
			cat.dictionaries.some((d) => d.deviceBytes !== undefined) &&
				cat.dictionaries.some((d) => d.state === 'ready' && d.deviceBytes === undefined)
		).toBe(true);
		expect(members<OfflineChunk>({ sha256: true, bytes: true })).toEqual([...catalogue.chunkKeys].sort());
	});

	it('knows every state and scope', () => {
		const seen = new Set(dictionaries.map((d) => d.state));
		for (const s of catalogue.states) expect(['ready', 'building', 'failed']).toContain(s);
		expect([...seen].every((s) => catalogue.states.includes(s))).toBe(true);
		for (const s of catalogue.scopes) expect(['server', 'group', 'personal']).toContain(s);
	});

	for (const c of catalogue.invalid) {
		it(`refuses ${c.name}`, () => {
			expect(() => parseOfflineCatalogue(c.catalogue)).toThrow();
		});
	}

	it('names the chunk URLs as the routes do', () => {
		expect(dictionaryChunkPath(12, 3, 0)).toBe('/api/offline/dictionaries/12/3/0');
		expect(strokesChunkPath('zh', 2, 1)).toBe('/api/offline/strokes/zh/2/1');
	});
});

describe('docs/contracts/offline/corrections.json (#455)', () => {
	it('decodes the overlay with every declared member', async () => {
		const fetchMock = answerWith(corrections.answer);
		const overlay = await getOverlay('zh');
		const req = requestOf(fetchMock);
		expect(req.url.pathname).toBe('/api/offline/corrections');
		expect(req.url.searchParams.get('language')).toBe('zh');
		expect(overlay.corrections).toHaveLength(items.length);
		const want = members<OverlayItem>({
			id: true,
			entryId: true,
			kind: true,
			groupId: true,
			groupName: true,
			patch: true,
			decidedAt: true
		});
		expect(want).toEqual([...corrections.itemKeys].sort());
		for (const c of overlay.corrections) expect(keys(c)).toEqual(want);
	});
});
