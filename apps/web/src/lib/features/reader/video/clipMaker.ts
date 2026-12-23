// The video page's clip maker (#554 stage 3): a card made on the page (Add to deck, Save this sentence, Reading
// card) hands over its sentence's place; the maker finds the line, cuts its sound (its replay span, cutClip.ts) and
// keeps it on this device (lineClips.ts). One cut at a time, each line once; a line already kept is not cut again.
import type { BookPlace } from '../useLookup.svelte';
import type { LineClipStore } from './lineClips';
import { replayEnd, type VideoLine } from './video';

export interface ClipMakerDeps {
	/** The video text the page plays. */
	bookId: number;
	lines: () => readonly VideoLine[];
	/** The video's object URL. */
	src: () => string;
	store: LineClipStore;
	cut: (src: string, span: { start: number; end: number }) => Promise<Blob | null>;
	now: () => Date;
	/** Whether clips may be cut now (not for a video of another length: its lines may not match). */
	allowed: () => boolean;
}

/**
 * Cuts a line's sound for a card made on the video page and keeps it on the device; one cut at a time, each line
 * once.
 */
export class ClipMaker {
	#deps: ClipMakerDeps;
	/** The lines being cut or waiting, by their place. */
	#pending = new Map<string, Promise<void>>();
	/** The last cut: the next waits for it. */
	#queue: Promise<void> = Promise.resolve();

	constructor(deps: ClipMakerDeps) {
		this.#deps = deps;
	}

	/** want: the line at `place` gets its clip (if it has none and can be cut). Resolves when done; never rejects. */
	want(place: BookPlace): Promise<void> {
		const d = this.#deps;
		if (place.bookId !== d.bookId || place.time === undefined || !d.allowed()) return Promise.resolve();
		const lines = d.lines();
		const i = lines.findIndex((l) => l.chapter === place.chapter && l.paragraph === place.paragraph);
		if (i < 0) return Promise.resolve();
		const at = { bookId: d.bookId, chapter: place.chapter, paragraph: place.paragraph };
		const key = `${at.chapter}:${at.paragraph}`;
		const pending = this.#pending.get(key);
		if (pending) return pending;
		const span = { start: lines[i].start, end: replayEnd(lines, i) };
		const job = this.#queue.then(async () => {
			try {
				if (await d.store.has(at)) return;
				const clip = await d.cut(d.src(), span);
				if (clip) await d.store.put(at, clip, d.now());
			} catch {
				// No clip: the card plays as it did before.
			} finally {
				this.#pending.delete(key);
			}
		});
		this.#pending.set(key, job);
		this.#queue = job;
		return job;
	}
}
