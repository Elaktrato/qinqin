import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it, vi } from 'vitest';
import { testContext } from '#lib/testing/context.ts';
import { secondSubtitleStore } from './secondSubtitle';
import { CLIP_MAX_BYTES, CLIPS_MAX_BYTES, forgetLineClips, lineClipStore, type LinePlace } from './lineClips';

const at = (paragraph: number, bookId = 5, chapter = 0): LinePlace => ({ bookId, chapter, paragraph });
const clip = (bytes: number, type = 'audio/webm'): Blob => new Blob([new Uint8Array(bytes)], { type });
const when = (minute: number): Date => new Date(Date.UTC(2026, 11, 13, 10, minute));

describe('the line clips kept on this device (#554 stage 3)', () => {
	it('keeps one clip per line of a video text, per user, apart from the second subtitles', async () => {
		const idb = new IDBFactory();
		const mine = lineClipStore({ indexedDB: idb, user: 1 });
		expect(await mine.put(at(2), clip(300), when(0))).toBe(true);
		const back = await mine.get(at(2));
		expect([back?.size, back?.type]).toEqual([300, 'audio/webm']);
		expect(await mine.has(at(2))).toBe(true);
		// Another line, chapter, book or user has none.
		expect(await mine.get(at(3))).toBeNull();
		expect(await mine.get(at(2, 5, 1))).toBeNull();
		expect(await mine.get(at(2, 6))).toBeNull();
		expect(await lineClipStore({ indexedDB: idb, user: 2 }).get(at(2))).toBeNull();
		expect(await secondSubtitleStore({ indexedDB: idb, user: 1 }).get(5)).toBeNull();
		// A new clip of the same line replaces it.
		await mine.put(at(2), clip(200, 'audio/ogg'), when(1));
		expect((await mine.get(at(2)))?.type).toBe('audio/ogg');
	});

	it('goes with its video text from this device’s library, the other texts’ clips stay', async () => {
		const idb = new IDBFactory();
		const mine = lineClipStore({ indexedDB: idb, user: 1 });
		const theirs = lineClipStore({ indexedDB: idb, user: 2 });
		await mine.put(at(0), clip(10), when(0));
		await mine.put(at(1, 5, 1), clip(10), when(1));
		await mine.put(at(0, 6), clip(10), when(2));
		await theirs.put(at(0), clip(10), when(3));
		await mine.deleteBook(5);
		expect(await mine.get(at(0))).toBeNull();
		expect(await mine.get(at(1, 5, 1))).toBeNull();
		expect(await mine.get(at(0, 6))).not.toBeNull();
		expect(await theirs.get(at(0))).not.toBeNull();
	});

	it('every clip of a user goes on sign-out, another user’s stay', async () => {
		const idb = new IDBFactory();
		await lineClipStore({ indexedDB: idb, user: 1 }).put(at(0), clip(10), when(0));
		await lineClipStore({ indexedDB: idb, user: 1 }).put(at(0, 9), clip(10), when(1));
		await lineClipStore({ indexedDB: idb, user: 2 }).put(at(0), clip(10), when(2));
		await forgetLineClips(idb, 1);
		expect(await lineClipStore({ indexedDB: idb, user: 1 }).get(at(0))).toBeNull();
		expect(await lineClipStore({ indexedDB: idb, user: 1 }).get(at(0, 9))).toBeNull();
		expect(await lineClipStore({ indexedDB: idb, user: 2 }).get(at(0))).not.toBeNull();
	});

	it('an explicit sign-out on this device forgets the user’s clips', async () => {
		const idb = new IDBFactory();
		const ctx = testContext({ user: { id: 7 }, deps: { indexedDB: idb } });
		const mine = lineClipStore({ indexedDB: idb, user: 7 });
		await mine.put(at(0), clip(10), when(0));
		ctx.app.auth.logout();
		await vi.waitFor(async () => expect(await mine.has(at(0))).toBe(false));
	});

	it('keeps at most the total size per user: the oldest clips go first', async () => {
		const idb = new IDBFactory();
		const mine = lineClipStore({ indexedDB: idb, user: 1, maxBytes: 1000 });
		await mine.put(at(0), clip(400), when(0));
		await mine.put(at(1), clip(400), when(1));
		// Another user's clips do not count against mine.
		await lineClipStore({ indexedDB: idb, user: 2, maxBytes: 1000 }).put(at(0), clip(900), when(2));
		await mine.put(at(2), clip(400), when(3));
		expect(await mine.get(at(0))).toBeNull();
		expect(await mine.has(at(1))).toBe(true);
		expect(await mine.has(at(2))).toBe(true);
		expect(await lineClipStore({ indexedDB: idb, user: 2 }).has(at(0))).toBe(true);
	});

	it('refuses an empty clip and one over the size of a clip; the limits are sane', async () => {
		const idb = new IDBFactory();
		const mine = lineClipStore({ indexedDB: idb, user: 1 });
		expect(await mine.put(at(0), clip(0), when(0))).toBe(false);
		expect(await mine.put(at(1), clip(CLIP_MAX_BYTES + 1), when(0))).toBe(false);
		expect(await mine.has(at(0))).toBe(false);
		expect(await mine.has(at(1))).toBe(false);
		expect(CLIP_MAX_BYTES).toBeLessThan(CLIPS_MAX_BYTES);
		expect(CLIPS_MAX_BYTES).toBe(50 * 1024 * 1024);
	});

	it('keeps nothing without IndexedDB and never rejects', async () => {
		const none = lineClipStore({ indexedDB: null, user: 1 });
		expect(await none.put(at(0), clip(10), when(0))).toBe(false);
		expect(await none.get(at(0))).toBeNull();
		expect(await none.has(at(0))).toBe(false);
		await none.deleteBook(5);
		await forgetLineClips(null, 1);
	});
});
