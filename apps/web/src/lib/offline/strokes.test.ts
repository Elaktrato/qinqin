import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it } from 'vitest';

import { OfflineDB } from './db';
import { offlineStroke } from './strokes';
import { writeLines } from './chunks';

async function withStrokes(files: Record<string, Record<string, unknown>>) {
	const db = new OfflineDB(new IDBFactory());
	for (const [language, chars] of Object.entries(files)) {
		await writeLines(
			await db.db(),
			{ kind: 'strokes', id: language, rev: 2 },
			Object.entries(chars).map(([char, data]) => ({
				kind: 'stroke',
				char,
				data: data as Record<string, unknown>
			})),
			0
		);
		await db.putStrokeFile({
			language,
			active: { revision: 2, contentHash: 'h', formatVersion: 1, bytes: 1, items: 1, installedAt: '' },
			installing: null,
			updateAvailable: null,
			error: null,
			addedAt: ''
		});
	}
	return db;
}

describe('offlineStroke (lib/offline/strokes.ts)', () => {
	it("reads the language's kept file (a region code reads its primary language)", async () => {
		const db = await withStrokes({ zh: { 好: { strokes: ['zh'] } }, ja: { 好: { strokes: ['ja'] } } });
		expect(await offlineStroke(db, '好', 'ja')).toEqual({ strokes: ['ja'] });
		expect(await offlineStroke(db, '好', 'zh-TW')).toEqual({ strokes: ['zh'] });
	});

	it('falls back to the only kept file, never guesses between two', async () => {
		const one = await withStrokes({ zh: { 好: { strokes: ['zh'] } } });
		expect(await offlineStroke(one, '好')).toEqual({ strokes: ['zh'] });
		expect(await offlineStroke(one, '好', 'ko')).toEqual({ strokes: ['zh'] });
		const two = await withStrokes({ zh: { 好: { strokes: ['zh'] } }, ja: { 水: { strokes: ['ja'] } } });
		expect(await offlineStroke(two, '好')).toBeNull();
	});

	it('is null for a character no kept file has', async () => {
		const db = await withStrokes({ zh: { 好: { strokes: [] } } });
		expect(await offlineStroke(db, '水', 'zh')).toBeNull();
		expect(await offlineStroke(new OfflineDB(new IDBFactory()), '水', 'zh')).toBeNull();
	});
});
