// The recording of the book open in the reader, when it is an audiobook of the shelf (source "librivox",
// docs/contracts/audiobooks/README.md): its word timings, loaded when the book opens, and the chapter being read
// aloud's recording as an object URL, fetched when read aloud first needs it. One chapter's recording is kept at a
// time (a 64 kbit/s MP3, a few megabytes); another book or chapter lets it go.
import type { AudiobookChapterTiming, AudiobookTiming } from '#lib/api/types.ts';
import { audiobookAudio, audiobookTiming } from '#lib/api/library.ts';

/** The library source of the shelf's books. */
export const AUDIOBOOK_SOURCE = 'librivox';

export interface BookRecordingDeps {
	timing?: (id: string) => Promise<AudiobookTiming>;
	audio?: (id: string, chapter: number) => Promise<Blob>;
	objectUrl?: (blob: Blob) => string;
	revoke?: (url: string) => void;
}

/** The recording of one open book: its timings and one chapter's sound at a time. */
export class BookRecording {
	/** The book's timings; null until they load, or for a book that has none. */
	timing = $state.raw<AudiobookTiming | null>(null);
	#id: string | null = null;
	#chapter: { n: number; url: Promise<string> } | null = null;
	#deps: Required<BookRecordingDeps>;

	constructor(deps: BookRecordingDeps = {}) {
		this.#deps = {
			// Called through, not taken at construction: a test that mocks the library API may not mock these.
			timing: (id) => audiobookTiming(id),
			audio: (id, n) => audiobookAudio(id, n),
			objectUrl: (b) => URL.createObjectURL(b),
			revoke: (u) => URL.revokeObjectURL(u),
			...deps
		};
	}

	/** open follows the book shown: a shelf book's id loads its timings; null (any other book) lets everything go. */
	open(id: string | null): void {
		if (id === this.#id) return;
		this.#drop();
		this.#id = id;
		this.timing = null;
		if (id === null) return;
		this.#deps.timing(id).then(
			(t) => {
				if (this.#id === id && t.id === id) this.timing = t;
			},
			() => undefined
		);
	}

	/** chapterTiming is chapter n's timings, null without them. */
	chapterTiming(n: number): AudiobookChapterTiming | null {
		return this.timing?.chapters[n] ?? null;
	}

	/** audio is chapter n's recording to play (an object URL), fetched on the first ask. */
	audio(n: number): Promise<string> {
		const id = this.#id;
		if (id === null) return Promise.reject(new Error('no audiobook open'));
		if (this.#chapter?.n === n) return this.#chapter.url;
		this.#drop();
		const url = this.#deps.audio(id, n).then((blob) => this.#deps.objectUrl(blob));
		const held = { n, url };
		this.#chapter = held;
		url.catch(() => {
			if (this.#chapter === held) this.#chapter = null;
		});
		return url;
	}

	/** close lets the book go (the reader is left). */
	close(): void {
		this.open(null);
	}

	#drop(): void {
		const held = this.#chapter;
		this.#chapter = null;
		held?.url.then(
			(u) => this.#deps.revoke(u),
			() => undefined
		);
	}
}
