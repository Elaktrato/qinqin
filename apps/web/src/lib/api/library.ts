import { ApiError, api, apiBlob } from './client';
import type {
	Audiobook,
	AudiobookTiming,
	Book,
	BookVideo,
	Bookmark,
	Chapter,
	FeedAnswer,
	SuggestedFeed,
	GradedText,
	Highlight,
	HighlightColor,
	SourceInfo,
	SourceResult
} from './types';

/** listAllBooks lists the books of all the caller's workspaces (each carries its workspaceId). */
export function listAllBooks(): Promise<Book[]> {
	return api<Book[], 'GET /api/library/books'>('/api/library/books');
}

/** listBooks lists the books of one workspace's library. */
export function listBooks(workspaceId: number): Promise<Book[]> {
	const query = new URLSearchParams({ workspace: String(workspaceId) });
	return api<Book[], 'GET /api/library/books'>(`/api/library/books?${query}`);
}

/** GET /api/library/books/{id}: a library book. */
export function getBook(id: number): Promise<Book> {
	return api<Book, 'GET /api/library/books/{id}'>(`/api/library/books/${id}`);
}

/** GET /api/library/books/{id}/chapters/{n}: one chapter's text. */
export function getChapter(id: number, n: number): Promise<Chapter> {
	return api<Chapter, 'GET /api/library/books/{id}/chapters/{n}'>(`/api/library/books/${id}/chapters/${n}`);
}

/** PUT /api/library/books/{id}/position: stores the reading position in a book. */
export function setPosition(id: number, position: string): Promise<void> {
	return api<void, 'PUT /api/library/books/{id}/position'>(`/api/library/books/${id}/position`, {
		method: 'PUT',
		body: { position }
	});
}

/** DELETE /api/library/books/{id}: deletes a book from the library. */
export function deleteBook(id: number): Promise<void> {
	return api<void, 'DELETE /api/library/books/{id}'>(`/api/library/books/${id}`, { method: 'DELETE' });
}

/** GET /api/library/books/{id}/bookmarks: a book's bookmarks. */
export function listBookmarks(bookId: number): Promise<Bookmark[]> {
	return api<Bookmark[], 'GET /api/library/books/{id}/bookmarks'>(`/api/library/books/${bookId}/bookmarks`);
}

/**
 * addBookmark sets a bookmark at a reading position. When one already
 * exists at that position the server returns it (200) instead of a new
 * one (201); at the cap of 200 per book it answers 409.
 */
export function addBookmark(bookId: number, position: string, label: string): Promise<Bookmark> {
	return api<Bookmark, 'POST /api/library/books/{id}/bookmarks'>(`/api/library/books/${bookId}/bookmarks`, {
		method: 'POST',
		body: { position, label }
	});
}

/** renameBookmark sets the label; the server returns the bookmark with its cleaned label. */
export function renameBookmark(bookId: number, id: number, label: string): Promise<Bookmark> {
	return api<Bookmark, 'PUT /api/library/books/{id}/bookmarks/{bid}'>(
		`/api/library/books/${bookId}/bookmarks/${id}`,
		{
			method: 'PUT',
			body: { label }
		}
	);
}

/** DELETE /api/library/books/{id}/bookmarks/{bid}: deletes a bookmark. */
export function deleteBookmark(bookId: number, id: number): Promise<void> {
	return api<void, 'DELETE /api/library/books/{id}/bookmarks/{bid}'>(`/api/library/books/${bookId}/bookmarks/${id}`, {
		method: 'DELETE'
	});
}

/** GET /api/library/books/{id}/highlights: a book's highlights. */
export function listHighlights(bookId: number): Promise<Highlight[]> {
	return api<Highlight[], 'GET /api/library/books/{id}/highlights'>(`/api/library/books/${bookId}/highlights`);
}

/** NewHighlight is the body of addHighlight; `note` defaults to empty. */
export interface NewHighlight {
	chapter: number;
	paragraph: number;
	start: number;
	end: number;
	text: string;
	color: HighlightColor;
	note?: string;
}

/**
 * HighlightOverlapError is addHighlight's 409 for a span that overlaps an
 * existing highlight: `existingId` is that highlight, so the caller can
 * open it instead.
 */
export class HighlightOverlapError extends ApiError {
	existingId: number;

	constructor(message: string, existingId: number) {
		super(409, message);
		this.name = 'HighlightOverlapError';
		this.existingId = existingId;
	}
}

// The server's 409 highlight_overlap names the covering highlight in
// existingId; anything else (the cap: highlight_limit) is left as it came.
function conflictOf(err: unknown): ApiError | null {
	if (!(err instanceof ApiError) || err.status !== 409 || err.code !== 'highlight_overlap') return null;
	const existingId = err.body?.existingId;
	if (typeof existingId === 'number' && Number.isInteger(existingId) && existingId > 0) {
		return new HighlightOverlapError(JSON.stringify(err.body), existingId);
	}
	return null;
}

/**
 * addHighlight creates a highlight (201). An overlap with an existing
 * highlight throws HighlightOverlapError carrying its id; the cap of 2000
 * per book throws a plain ApiError(409) with the server's text; invalid
 * spans or values are a 422. Only the known fields are sent: the server
 * rejects unknown keys.
 */
export async function addHighlight(bookId: number, body: NewHighlight): Promise<Highlight> {
	const { chapter, paragraph, start, end, text, color, note } = body;
	const payload: NewHighlight = { chapter, paragraph, start, end, text, color };
	if (note !== undefined) payload.note = note;
	try {
		return await api<Highlight, 'POST /api/library/books/{id}/highlights'>(
			`/api/library/books/${bookId}/highlights`,
			{ method: 'POST', body: payload }
		);
	} catch (err) {
		throw conflictOf(err) ?? err;
	}
}

/** updateHighlight changes colour and/or note; only the given fields are sent. */
export function updateHighlight(
	bookId: number,
	id: number,
	patch: { color?: HighlightColor; note?: string }
): Promise<Highlight> {
	const body: { color?: HighlightColor; note?: string } = {};
	if (patch.color !== undefined) body.color = patch.color;
	if (patch.note !== undefined) body.note = patch.note;
	return api<Highlight, 'PUT /api/library/books/{id}/highlights/{hid}'>(
		`/api/library/books/${bookId}/highlights/${id}`,
		{ method: 'PUT', body }
	);
}

/** DELETE /api/library/books/{id}/highlights/{hid}: deletes a highlight. */
export function deleteHighlight(bookId: number, id: number): Promise<void> {
	return api<void, 'DELETE /api/library/books/{id}/highlights/{hid}'>(
		`/api/library/books/${bookId}/highlights/${id}`,
		{ method: 'DELETE' }
	);
}

/** ImportKind is how a text comes in (docs/contracts/library/import.json `kinds`). */
export type ImportKind = 'paste' | 'file' | 'url' | 'pdf';

/** ImportInput is one text import: the pasted text, the file or the web address, for a workspace. */
export interface ImportInput {
	kind: ImportKind;
	workspaceId: number;
	text?: string;
	file?: File;
	url?: string;
	/**
	 * Kind pdf (#469, docs/contracts/library/pdf.json): the pages' text read on the device, sent as JSON named after
	 * `file` (the PDF, which itself is never sent).
	 */
	pages?: unknown;
	/** The title the learner confirmed; empty or absent = the detected one. */
	title?: string;
	/** A video text (#470): the video's name and length go with its subtitle file; the video itself never does. */
	video?: BookVideo;
}

/** ImportPreview is what POST /api/library/import answers with preview=1 (library/README.md). */
export interface ImportPreview {
	title: string;
	author: string;
	language: string;
	/** 'ja', 'zh' or '' (Han only: fits both). */
	detectedLanguage: string;
	format: 'text' | 'epub' | 'srt' | 'vtt' | 'ass' | 'html' | 'pdf';
	encoding: string;
	source: string;
	sourceUrl: string;
	chapterCount: number;
	characters: number;
	chapters: { title: string; paragraphs: number }[];
}

function importForm(input: ImportInput, preview: boolean): FormData {
	const form = new FormData();
	form.append('workspace', String(input.workspaceId));
	form.append('kind', input.kind);
	// A paste travels as a file part: 20 MB never meets the form-value limit.
	if (input.kind === 'paste') form.append('file', new File([input.text ?? ''], 'paste.txt', { type: 'text/plain' }));
	if (input.kind === 'file' && input.file) form.append('file', input.file);
	if (input.kind === 'url') form.append('url', input.url ?? '');
	if (input.kind === 'pdf')
		form.append(
			'file',
			new File([JSON.stringify(input.pages ?? {})], input.file?.name || 'document.pdf', {
				type: 'application/json'
			})
		);
	if (input.title) form.append('title', input.title);
	if (input.video) {
		form.append('videoName', input.video.name);
		form.append('videoMs', String(input.video.durationMs));
	}
	if (preview) form.append('preview', '1');
	return form;
}

/**
 * readSubtitleLines reads a subtitle file into its lines without storing anything (POST /api/library/import with
 * lines=1, #554: a video's second subtitle, in any language). The answer is checked by the caller.
 */
export function readSubtitleLines(workspaceId: number, file: File): Promise<unknown> {
	const form = new FormData();
	form.append('workspace', String(workspaceId));
	form.append('kind', 'file');
	form.append('lines', '1');
	form.append('file', file);
	return api<unknown>('/api/library/import', { method: 'POST', body: form });
}

/** previewImport reads a text without storing it: title, languages, format, encoding and chapters. */
export function previewImport(input: ImportInput): Promise<ImportPreview> {
	return api<ImportPreview, 'POST /api/library/import'>('/api/library/import', {
		method: 'POST',
		body: importForm(input, true)
	});
}

/**
 * importText stores the text as a book of the workspace (201). A text in another language than the workspace's is
 * 422 language_mismatch, the same text again 409 book_exists.
 */
export function importText(input: ImportInput): Promise<Book> {
	return api<Book, 'POST /api/library/import'>('/api/library/import', {
		method: 'POST',
		body: importForm(input, false)
	});
}

/** GET /api/library/sources: the online book sources the server can search. */
export function listSources(): Promise<SourceInfo[]> {
	return api<SourceInfo[], 'GET /api/library/sources'>('/api/library/sources');
}

/** SOURCE_SEARCH_LIMIT is the most results a source search returns (the server max). */
export const SOURCE_SEARCH_LIMIT = 100;

/** GET /api/library/sources/{source}/search: searches one book source (at most SOURCE_SEARCH_LIMIT results). */
export function searchSource(source: string, q: string): Promise<SourceResult[]> {
	const query = new URLSearchParams({ q, limit: String(SOURCE_SEARCH_LIMIT) });
	return api<SourceResult[], 'GET /api/library/sources/{source}/search'>(
		`/api/library/sources/${encodeURIComponent(source)}/search?${query}`
	);
}

/** importFromSource imports a work into a workspace's library (409 when it is already there). */
export function importFromSource(source: string, sourceId: string, workspaceId: number): Promise<Book> {
	return api<Book, 'POST /api/library/sources/{source}/import'>(
		`/api/library/sources/${encodeURIComponent(source)}/import`,
		{
			method: 'POST',
			body: { sourceId, workspaceId }
		}
	);
}

/** BROWSE_LIMIT is the size of the browse assortment ("Suggestions for today"). */
export const BROWSE_LIMIT = 12;

/**
 * browseSource fetches an assortment of a source's works in `language`:
 * the same for the same seed (the server defaults to the caller's learner date).
 * An empty list means the catalog is empty or not available yet; a 501
 * means the source has no assortment.
 */
export function browseSource(
	source: string,
	opts: { language?: string; seed?: string; limit?: number } = {}
): Promise<SourceResult[]> {
	const query = new URLSearchParams();
	if (opts.language) query.set('language', opts.language);
	if (opts.seed) query.set('seed', opts.seed);
	query.set('limit', String(opts.limit ?? BROWSE_LIMIT));
	return api<SourceResult[], 'GET /api/library/sources/{source}/browse'>(
		`/api/library/sources/${encodeURIComponent(source)}/browse?${query}`
	);
}

/** gradedCatalogue lists the graded readers of a language (every language without one), level by level. */
export async function gradedCatalogue(language?: string): Promise<GradedText[]> {
	const query = language ? `?${new URLSearchParams({ language })}` : '';
	const res = await api<{ texts: GradedText[] }, 'GET /api/library/graded'>(`/api/library/graded${query}`);
	return res.texts;
}

/** audiobooks lists the audiobooks shelf of a language (every language without one). */
export async function audiobooks(language?: string): Promise<Audiobook[]> {
	const query = language ? `?${new URLSearchParams({ language })}` : '';
	const res = await api<{ books: Audiobook[] }, 'GET /api/library/audiobooks'>(`/api/library/audiobooks${query}`);
	return res.books;
}

/** audiobookTiming fetches the time of every word of a shelf book on its recordings. */
export function audiobookTiming(id: string): Promise<AudiobookTiming> {
	return api<AudiobookTiming, 'GET /api/library/audiobooks/{id}/timing'>(
		`/api/library/audiobooks/${encodeURIComponent(id)}/timing`
	);
}

/** audiobookAudio fetches a shelf book chapter's recording (an MP3; the server fetches it from archive.org first). */
export function audiobookAudio(id: string, chapter: number): Promise<Blob> {
	return apiBlob(`/api/library/audiobooks/${encodeURIComponent(id)}/chapters/${chapter}/audio`);
}

/** suggestedFeeds lists the feeds the reader suggests for a language, easiest first. */
export async function suggestedFeeds(language: string): Promise<SuggestedFeed[]> {
	const query = new URLSearchParams({ language });
	const out = await api<{ feeds: SuggestedFeed[] }, 'GET /api/library/feeds/suggested'>(
		`/api/library/feeds/suggested?${query}`
	);
	return out.feeds;
}

/** readFeed reads a feed (or the one a page announces) through the server; refresh asks for a new fetch. */
export function readFeed(url: string, refresh = false): Promise<FeedAnswer> {
	return api<FeedAnswer, 'POST /api/library/feeds/read'>('/api/library/feeds/read', {
		method: 'POST',
		body: { url, refresh }
	});
}

/** importFeedItem reads one item of a feed into a workspace's library (409 when it is there already). */
export function importFeedItem(workspaceId: number, url: string, key: string): Promise<Book> {
	return api<Book, 'POST /api/library/feeds/import'>('/api/library/feeds/import', {
		method: 'POST',
		body: { workspaceId, url, key }
	});
}
