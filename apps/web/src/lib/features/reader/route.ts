import type { SentenceSource } from '#lib/api/types.ts';

export type ReaderRoute =
	| { view: 'library' }
	| { view: 'sources' }
	| { view: 'import' }
	| { view: 'feeds' }
	| { view: 'story' }
	| { view: 'book'; id: number; chapter: number }
	| { view: 'video'; id: number | null };

export const LIBRARY_HREF = '/reader';
export const SOURCES_HREF = '/reader/sources';
/** News and feeds: suggested feeds, the learner's own and a feed's articles. */
export const FEEDS_HREF = '/reader/feeds';
/** A story written around the learner's due words (docs/contracts/story/). */
export const STORY_HREF = '/reader/story';
/** The Import page (#362): your own text and the free libraries. */
export const IMPORT_HREF = '/reader/import';

/** sourceHref of the browser opened on one source's tab (the Read place's Graded tile, the Import page's rows). */
/** The `?source=` that asks for the first library of books for the language that is not the graded readers. */
export const BOOKS_SOURCE = 'books';

export function sourceTabHref(id: string): string {
	return `${SOURCES_HREF}?source=${encodeURIComponent(id)}`;
}

/** The video page (#470): a new video with its subtitles; with an id, the video text to watch again. */
export const VIDEO_HREF = '/reader/video';

/** The URL of a video in the reader. */
export function videoHref(id: number): string {
	return `${VIDEO_HREF}/${id}`;
}

/** videoLineHref is the video page of a video text opened at one line (#554 stage 4): ?at={chapter}:{paragraph}. */
export function videoLineHref(id: number, chapter: number, paragraph: number): string {
	return `${videoHref(id)}?at=${chapter}:${paragraph}`;
}

/** The URL of a book's chapter in the reader (chapter 0 by default). */
export function bookHref(id: number, chapter = 0): string {
	return `${LIBRARY_HREF}/book/${id}/${chapter}`;
}

/** safeHttpUrl returns url when it is an http(s) link, else '' (never a javascript: or data: URL). */
export function safeHttpUrl(url: string): string {
	return url.startsWith('https://') || url.startsWith('http://') ? url : '';
}

const library: ReaderRoute = { view: 'library' };

// A plain non-negative decimal integer; rejects signs, fractions, exponents.
function parseIndex(part: string): number | null {
	if (!/^\d+$/.test(part)) return null;
	const n = Number(part);
	return Number.isSafeInteger(n) ? n : null;
}

/** Maps the part of the URL after /reader to a view; unknown input is the library. */
export function parseRoute(rest: string): ReaderRoute {
	const parts = rest.split('/').filter((part) => part !== '');
	if (parts.length === 0) return library;
	if (parts[0] === 'sources' && parts.length === 1) return { view: 'sources' };
	if (parts[0] === 'import' && parts.length === 1) return { view: 'import' };
	if (parts[0] === 'feeds' && parts.length === 1) return { view: 'feeds' };
	if (parts[0] === 'story' && parts.length === 1) return { view: 'story' };
	if (parts[0] === 'video' && parts.length === 1) return { view: 'video', id: null };
	if (parts[0] === 'video' && parts.length === 2) {
		const id = parseIndex(parts[1]);
		if (id !== null && id > 0) return { view: 'video', id };
	}
	if (parts[0] === 'book' && (parts.length === 2 || parts.length === 3)) {
		const id = parseIndex(parts[1]);
		const chapter = parts.length === 3 ? parseIndex(parts[2]) : 0;
		if (id !== null && id > 0 && chapter !== null) return { view: 'book', id, chapter };
	}
	return library;
}

/** The contract's caps of a source's place (reader/sentence-sources.json `limits`). */
export const MAX_SOURCE_PARAGRAPH = 100000;
export const MAX_SOURCE_OFFSET = 100000;

/** A word's place in the open chapter: paragraph and code-point range [start, end). */
export interface SourcePlace {
	paragraph: number;
	start: number;
	end: number;
}

/**
 * sourceHref is the link of a saved sentence's source (#280):
 * /reader/book/{bookId}/{chapter}?at={paragraph}:{start}-{end}; a line saved
 * on the video page (it has a time, #470) opens the video page at that line
 * instead, /reader/video/{bookId}?at={chapter}:{paragraph} (#554 stage 4);
 * null when there is no book to open (deleted, or not a book source).
 */
export function sourceHref(source: SentenceSource): string | null {
	if (source.kind !== 'book' || source.bookId === null) return null;
	if (typeof source.time === 'number') return videoLineHref(source.bookId, source.chapter, source.paragraph);
	return `${bookHref(source.bookId, source.chapter)}?at=${source.paragraph}:${source.start}-${source.end}`;
}

/** parseAt reads the reader's `at` parameter; anything malformed or out of range is null. */
export function parseAt(at: string | null): SourcePlace | null {
	const m = /^(\d+):(\d+)-(\d+)$/.exec(at ?? '');
	if (!m) return null;
	const [paragraph, start, end] = [m[1], m[2], m[3]].map(Number);
	if (paragraph > MAX_SOURCE_PARAGRAPH || start >= end || end > MAX_SOURCE_OFFSET) return null;
	return { paragraph, start, end };
}

/** A line of a video text: its chapter and paragraph, the place a reading position names. */
export interface VideoLinePlace {
	chapter: number;
	paragraph: number;
}

/** parseVideoAt reads the video page's `at` parameter ("chapter:paragraph"); anything malformed or too large is null. */
export function parseVideoAt(at: string | null): VideoLinePlace | null {
	const m = /^(\d+):(\d+)$/.exec(at ?? '');
	if (!m) return null;
	const chapter = parseIndex(m[1]);
	const paragraph = parseIndex(m[2]);
	if (chapter === null || paragraph === null || paragraph > MAX_SOURCE_PARAGRAPH) return null;
	return { chapter, paragraph };
}
