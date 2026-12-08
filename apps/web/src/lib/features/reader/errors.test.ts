import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/client.ts';
import { apiErrorMessage } from './errors';

describe('apiErrorMessage', () => {
	it('maps known statuses', () => {
		expect(apiErrorMessage(new ApiError(409, 'x'), 'import')).toMatch(/already in your library/);
		expect(apiErrorMessage(new ApiError(413, 'x'), 'fileImport')).toMatch(/too large \(max 20 MB\)/);
		expect(apiErrorMessage(new ApiError(429, 'x'), 'import')).toMatch(
			/another import is already running, try again in a moment/i
		);
		expect(apiErrorMessage(new ApiError(502, 'x'), 'search')).toMatch(
			/source is unavailable right now, try again later/
		);
		expect(apiErrorMessage(new ApiError(404, 'x'), 'import')).toMatch(
			/not available from the source/
		);
	});

	it('never shows the server text (#168): a known code by its catalogue text, else the fallback', () => {
		expect(apiErrorMessage(new ApiError(400, 'bad query'), 'search')).toMatch(/could not/i);
		const coded = new ApiError(400, JSON.stringify({ error: 'bad_request', message: 'limit must be an integer.' }));
		expect(apiErrorMessage(coded, 'search')).not.toContain('limit must');
	});

	it('hides long or markup-laden server text', () => {
		expect(apiErrorMessage(new ApiError(500, 'x'.repeat(300)), 'list')).toMatch(/could not/i);
		expect(apiErrorMessage(new ApiError(500, '<html>boom</html>'), 'list')).toMatch(/could not/i);
	});

	it('falls back for network and unknown errors', () => {
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'delete')).toMatch(/could not/i);
		expect(apiErrorMessage('weird', 'textImport')).toBe('Could not import the text.');
	});

	it('keeps 404 import-only and 409 generic across contexts', () => {
		expect(apiErrorMessage(new ApiError(404, ''), 'list')).toMatch(/could not/i);
		expect(apiErrorMessage(new ApiError(409, ''), 'textImport')).toMatch(/already in your library/);
	});

	it('explains a book in another language than the workspace', () => {
		const err = new ApiError(
			422,
			JSON.stringify({
				error: 'language_mismatch',
				message: 'workspace language is ja, book is zh',
				workspaceLanguage: 'ja',
				bookLanguage: 'zh'
			})
		);
		expect(apiErrorMessage(err, 'textImport')).toBe(
			'This book is in Chinese, but this workspace is Japanese. Switch to a Chinese workspace to add it.'
		);
		expect(apiErrorMessage(err, 'import')).toBe(
			'This book is in Chinese, but this workspace is Japanese. Switch to a Chinese workspace to add it.'
		);
	});

	it('does not read a mismatch out of plain text any more', () => {
		expect(apiErrorMessage(new ApiError(422, 'workspace language is ja, book is zh'), 'textImport')).toBe(
			'Could not import the text.'
		);
	});

	it('a text import refusal shows the sentence of its code (#69), even for 502 and 429', () => {
		const coded = (status: number, error: string) => new ApiError(status, JSON.stringify({ error, message: 'x' }));
		expect(apiErrorMessage(coded(422, 'import_encoding'), 'textImport')).toMatch(/UTF-8/);
		expect(apiErrorMessage(coded(422, 'url_blocked'), 'textImport')).toMatch(/cannot be fetched/);
		expect(apiErrorMessage(coded(502, 'fetch_failed'), 'textImport')).toMatch(/page could not be fetched/);
		expect(apiErrorMessage(coded(415, 'import_unsupported'), 'textImport')).toMatch(/cannot be imported/);
		expect(apiErrorMessage(coded(422, 'import_empty'), 'textImport')).toMatch(/no Chinese or Japanese text/);
		// Over 20 MB (413 too_large, review of #69): a file says the file is too large, a paste or a page the text.
		expect(apiErrorMessage(coded(413, 'too_large'), 'fileImport')).toBe('This file is too large (max 20 MB).');
		expect(apiErrorMessage(coded(413, 'too_large'), 'textImport')).toBe('This text is too large to import (max 20 MB). Import a pasted text in several parts.');
		expect(apiErrorMessage(coded(422, 'import_encoding'), 'fileImport')).toMatch(/UTF-8/);
		expect(apiErrorMessage('weird', 'fileImport')).toBe('Could not import the text.');
		// A source import keeps its own status sentences.
		expect(apiErrorMessage(coded(502, 'source_unavailable'), 'import')).toMatch(/unavailable right now/);
	});

	it('has calm messages for browse suggestions', () => {
		expect(apiErrorMessage(new ApiError(501, 'x'), 'browse')).toBe(
			'This source has no suggestions. Search it instead.'
		);
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'browse')).toBe(
			'Could not load suggestions.'
		);
		expect(apiErrorMessage(new ApiError(502, 'x'), 'browse')).toMatch(/unavailable right now/);
	});

	it('maps no bare 422 to an epub sentence', () => {
		expect(apiErrorMessage(new ApiError(422, ''), 'import')).not.toMatch(/epub/);
	});

	it('explains missing books and chapters in the reading view', () => {
		// Book-scoped reads 404 only when the book itself is gone (deleted,
		// or its workspace was deleted in another tab or on another device).
		for (const context of ['book', 'chapter', 'bookmarks', 'highlights', 'bookmarkAdd', 'highlightAdd'] as const) {
			expect(apiErrorMessage(new ApiError(404, 'not found'), context)).toBe(
				'This book is no longer available.'
			);
		}
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'book')).toBe('Could not load this book.');
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'chapter')).toBe(
			'Could not load this chapter.'
		);
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'lookup')).toBe(
			'Could not look this up.'
		);
	});

	it('explains the bookmark cap and has bookmark fallbacks', () => {
		expect(apiErrorMessage(new ApiError(409, 'too many bookmarks'), 'bookmark')).toBe(
			'This book already has the most bookmarks allowed (200). Delete one to add another.'
		);
		expect(apiErrorMessage(new ApiError(404, 'x'), 'bookmark')).toMatch(/bookmark no longer exists/);
		expect(apiErrorMessage(new ApiError(409, 'too many bookmarks'), 'bookmarkAdd')).toMatch(/most bookmarks/);
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'bookmarkAdd')).toBe(
			'Could not save the bookmark.'
		);
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'bookmark')).toBe(
			'Could not save the bookmark.'
		);
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'bookmarks')).toBe(
			'Could not load the bookmarks.'
		);
	});

	it('explains the highlight cap and has highlight fallbacks', () => {
		expect(apiErrorMessage(new ApiError(409, 'too many highlights'), 'highlight')).toBe(
			'This book already has the most highlights allowed (2000). Delete one to add another.'
		);
		expect(apiErrorMessage(new ApiError(404, 'x'), 'highlight')).toBe('This highlight no longer exists.');
		expect(apiErrorMessage(new ApiError(409, 'too many highlights'), 'highlightAdd')).toMatch(/most highlights/);
		expect(apiErrorMessage(new ApiError(413, 'highlight too large'), 'highlightAdd')).toMatch(/too long/);
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'highlightAdd')).toBe(
			'Could not save the highlight.'
		);
		// A highlight body over the server cap is not a file upload.
		for (const context of ['highlight', 'highlights'] as const) {
			expect(apiErrorMessage(new ApiError(413, 'highlight too large'), context)).toBe(
				'This highlight or its note is too long to save.'
			);
		}
		expect(apiErrorMessage(new ApiError(413, 'x'), 'fileImport')).toBe('This file is too large (max 20 MB).');
		expect(apiErrorMessage(new ApiError(422, 'note too long'), 'highlight')).toBe('Could not save the highlight.');
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'highlight')).toBe(
			'Could not save the highlight.'
		);
		expect(apiErrorMessage(new TypeError('Failed to fetch'), 'highlights')).toBe(
			'Could not load the highlights.'
		);
	});
});
