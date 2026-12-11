import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';

import fixture from '../../../../../docs/contracts/offline/corrections.json';
import { parseOverlay, type OverlayItem } from '#lib/api/offline.ts';
import { applyOverlay, overlayItemsOf, refreshOverlay, storedOverlay, type LayerEntry } from './corrections';
import { OfflineDB } from './db';

describe('docs/contracts/offline/corrections.json layer cases (applyOverlay)', () => {
	const entry = fixture.entry as unknown as LayerEntry & { id: number };
	for (const c of fixture.layer) {
		it(c.name, () => {
			const got = applyOverlay(entry, overlayItemsOf(c.items as unknown as OverlayItem[], entry.id));
			expect(got).toEqual(c.want);
		});
	}
	it('never changes the entry it layers', () => {
		const before = JSON.stringify(entry);
		applyOverlay(entry, fixture.layer[0].items as unknown as OverlayItem[]);
		expect(JSON.stringify(entry)).toBe(before);
	});
});

describe('refreshOverlay', () => {
	it('stores the overlay for the person and replaces it only when it changed', async () => {
		const db = new OfflineDB(new IDBFactory());
		const overlay = parseOverlay(fixture.answer);
		const fetch = async () => overlay;
		expect(await refreshOverlay(db, 'zh', 5, fetch)).toBe(true);
		expect(await refreshOverlay(db, 'zh', 5, fetch)).toBe(false);
		expect(await storedOverlay(db, 'zh', 5)).toHaveLength(overlay.corrections.length);
		// Another person never reads it, and their refresh replaces it.
		expect(await storedOverlay(db, 'zh', 6)).toEqual([]);
		expect(await refreshOverlay(db, 'zh', 6, async () => ({ ...overlay, corrections: [] }))).toBe(true);
		expect(await storedOverlay(db, 'zh', 5)).toEqual([]);
	});
});
