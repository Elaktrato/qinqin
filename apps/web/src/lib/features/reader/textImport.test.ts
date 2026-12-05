import { describe, expect, it } from 'vitest';
import fixture from '../../../../../../docs/contracts/library/import.json';
import { API_ERROR_KEYS } from '#lib/api/apiErrors.ts';
import { t } from '#lib/i18n/index.ts';
import {
	IMPORT_ACCEPT,
	IMPORT_MAX_BYTES,
	PREVIEW_CHAPTERS,
	formatLabel,
	importProblem,
	languageConflict,
	sourceLabel
} from './textImport';

describe('text import rules (library/import.json)', () => {
	it('the size cap, preview length and accepted extensions are the fixture', () => {
		expect(IMPORT_MAX_BYTES).toBe(fixture.maxBytes);
		expect(PREVIEW_CHAPTERS).toBe(fixture.previewChapters);
		expect(IMPORT_ACCEPT.split(',').sort()).toEqual(Object.keys(fixture.extensions).sort());
	});

	it('every error code of the route has its interface text', () => {
		for (const code of fixture.errors) expect(Object.hasOwn(API_ERROR_KEYS, code), code).toBe(true);
	});

	it('every source and format has a readable label', () => {
		for (const source of new Set(Object.values(fixture.sources))) {
			expect(sourceLabel(source), source).not.toBe(source);
		}
		for (const format of [...new Set(Object.values(fixture.extensions)), 'html']) {
			expect(formatLabel(format), format).not.toBe(format);
		}
		// Another source (a public-domain library) keeps its own name.
		expect(sourceLabel('gutenberg')).toBe('gutenberg');
	});
});

describe('importProblem: what stops Next before anything is sent', () => {
	it('an empty paste, no file, a file over 20 MB, an address that is not http(s)', () => {
		expect(importProblem({ kind: 'paste', text: '  \n ' })).toBe(t('reader.import.needText'));
		expect(importProblem({ kind: 'paste', text: '你好' })).toBe('');
		expect(importProblem({ kind: 'file' })).toBe(t('reader.import.needFile'));
		const big = { name: 'a.txt', size: IMPORT_MAX_BYTES + 1 } as File;
		expect(importProblem({ kind: 'file', file: big })).toBe(t('reader.error.fileTooLarge'));
		expect(importProblem({ kind: 'file', file: { name: 'a.txt', size: 10 } as File })).toBe('');
		for (const url of ['', 'example.com', 'ftp://example.com/a', 'javascript:alert(1)', 'https://']) {
			expect(importProblem({ kind: 'url', url }), url).toBe(t('reader.import.needUrl'));
		}
		expect(importProblem({ kind: 'url', url: ' https://example.com/news ' })).toBe('');
	});
});

describe('languageConflict', () => {
	it('names both languages when the text is another language than the workspace', () => {
		expect(languageConflict({ language: 'ja' }, 'zh')).toMatch(/Japanese.*Chinese/);
		expect(languageConflict({ language: 'zh' }, 'zh')).toBe('');
	});
});
