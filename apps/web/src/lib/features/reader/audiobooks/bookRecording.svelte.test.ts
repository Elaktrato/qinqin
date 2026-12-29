import { describe, expect, it, vi } from 'vitest';
import { BookRecording } from './bookRecording.svelte';

const timing = (id: string) => ({
	id,
	chapters: [{ durationMs: 1000, words: [[0, 0, 2, 0, 500]] as [number, number, number, number, number][] }]
});

describe('BookRecording', () => {
	it('loads a shelf book’s timings and fetches a chapter’s recording once', async () => {
		const audio = vi.fn((_id: string, _n: number) => Promise.resolve(new Blob(['mp3'])));
		const revoke = vi.fn();
		let made = 0;
		const r = new BookRecording({
			timing: (id) => Promise.resolve(timing(id)),
			audio,
			objectUrl: () => `blob:${++made}`,
			revoke
		});
		r.open('de-x');
		await Promise.resolve();
		await Promise.resolve();
		expect(r.timing?.id).toBe('de-x');
		expect(r.chapterTiming(0)?.durationMs).toBe(1000);
		expect(r.chapterTiming(3)).toBeNull();
		expect(await r.audio(0)).toBe('blob:1');
		expect(await r.audio(0)).toBe('blob:1');
		expect(audio).toHaveBeenCalledTimes(1);
		expect(await r.audio(1)).toBe('blob:2');
		await Promise.resolve();
		expect(revoke).toHaveBeenCalledWith('blob:1');
		r.close();
		expect(r.timing).toBeNull();
		await expect(r.audio(0)).rejects.toThrow();
	});

	it('drops timings that arrive for a book no longer open', async () => {
		let release: (() => void) | null = null;
		const r = new BookRecording({
			timing: (id) => new Promise((ok) => (release = () => ok(timing(id)))),
			audio: () => Promise.resolve(new Blob()),
			objectUrl: () => 'blob:x',
			revoke: () => undefined
		});
		r.open('de-a');
		r.open(null);
		release!();
		await Promise.resolve();
		await Promise.resolve();
		expect(r.timing).toBeNull();
	});
});
