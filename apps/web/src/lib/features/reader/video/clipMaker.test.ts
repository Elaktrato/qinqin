import 'fake-indexeddb/auto';
import { IDBFactory } from 'fake-indexeddb';
import { describe, expect, it, vi } from 'vitest';
import { ClipMaker } from './clipMaker';
import { lineClipStore } from './lineClips';
import type { VideoLine } from './video';

const line = (chapter: number, paragraph: number, start: number, end: number): VideoLine => ({
	chapter,
	paragraph,
	start,
	end,
	runs: [],
	text: ''
});
// The third line has no end of its own: it plays to the next line's start.
const LINES = [line(0, 0, 500, 2500), line(0, 1, 3000, 5000), line(1, 0, 6000, 6000), line(1, 1, 7000, 7500)];

function maker(
	opts: { allowed?: boolean; cut?: (src: string, span: { start: number; end: number }) => Promise<Blob | null> } = {}
) {
	const store = lineClipStore({ indexedDB: new IDBFactory(), user: 1 });
	const cut = vi.fn(opts.cut ?? (async () => new Blob([new Uint8Array(10)], { type: 'audio/webm' })));
	const m = new ClipMaker({
		bookId: 5,
		lines: () => LINES,
		src: () => 'blob:video',
		store,
		cut,
		now: () => new Date('2026-12-13T10:00:00Z'),
		allowed: () => opts.allowed ?? true
	});
	return { m, store, cut };
}

describe('a card’s line clip, cut when the card is made on the video page (#554 stage 3)', () => {
	it('cuts the line the sentence was saved from (its replay span) and keeps it on the device', async () => {
		const { m, store, cut } = maker();
		await m.want({ bookId: 5, chapter: 1, paragraph: 0, time: 6000 });
		expect(cut).toHaveBeenCalledWith('blob:video', { start: 6000, end: 7000 });
		expect((await store.get({ bookId: 5, chapter: 1, paragraph: 0 }))?.size).toBe(10);
	});

	it('cuts a line once: not again while it is cut, nor once it is kept', async () => {
		const { m, cut } = maker();
		const place = { bookId: 5, chapter: 0, paragraph: 1, time: 3000 };
		await Promise.all([m.want(place), m.want(place)]);
		await m.want(place);
		expect(cut).toHaveBeenCalledTimes(1);
	});

	it('cuts one line after the other (one recording at a time)', async () => {
		let running = 0;
		let most = 0;
		const { m, cut } = maker({
			cut: async () => {
				most = Math.max(most, ++running);
				await new Promise((r) => setTimeout(r, 1));
				running--;
				return new Blob([new Uint8Array(4)]);
			}
		});
		await Promise.all([
			m.want({ bookId: 5, chapter: 0, paragraph: 0, time: 500 }),
			m.want({ bookId: 5, chapter: 0, paragraph: 1, time: 3000 }),
			m.want({ bookId: 5, chapter: 1, paragraph: 1, time: 7000 })
		]);
		expect(cut).toHaveBeenCalledTimes(3);
		expect(most).toBe(1);
	});

	it('cuts nothing for another text, a line it does not have, a place without a time or when not allowed', async () => {
		const { m, cut } = maker();
		await m.want({ bookId: 6, chapter: 0, paragraph: 0, time: 500 });
		await m.want({ bookId: 5, chapter: 3, paragraph: 0, time: 500 });
		await m.want({ bookId: 5, chapter: 0, paragraph: 0 });
		expect(cut).not.toHaveBeenCalled();
		const off = maker({ allowed: false });
		await off.m.want({ bookId: 5, chapter: 0, paragraph: 0, time: 500 });
		expect(off.cut).not.toHaveBeenCalled();
	});

	it('a failed cut keeps nothing and never rejects; the next want tries again', async () => {
		const { m, store, cut } = maker({ cut: async () => null });
		const place = { bookId: 5, chapter: 0, paragraph: 0, time: 500 };
		await m.want(place);
		expect(await store.has(place)).toBe(false);
		cut.mockRejectedValueOnce(new Error('no'));
		await expect(m.want(place)).resolves.toBeUndefined();
		expect(cut).toHaveBeenCalledTimes(2);
	});
});
