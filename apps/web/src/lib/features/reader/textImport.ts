// Importing your own text into the library (#69, docs/contracts/library/import.json): the limits the page checks
// before sending, and the labels of sources and formats.

import { t } from '#lib/i18n/index.ts';
import { languageLabel } from '#lib/languages/index.ts';
import type { ImportKind, ImportPreview } from '#lib/api/library.ts';

/** IMPORT_MAX_BYTES caps one file, one paste and one fetched page (import.json `maxBytes`). */
export const IMPORT_MAX_BYTES = 20 * 1024 * 1024;

/** PREVIEW_CHAPTERS is how many chapters a preview lists (import.json `previewChapters`). */
export const PREVIEW_CHAPTERS = 50;

/** IMPORT_ACCEPT is the file picker's accept list: the extensions the server reads (import.json `extensions`). */
export const IMPORT_ACCEPT = '.txt,.text,.md,.epub,.srt,.vtt,.ass,.ssa';

/** sourceLabel is a book's source as the library list shows it; a public-domain library keeps its own name. */
export function sourceLabel(source: string): string {
	switch (source) {
		case 'paste':
			return t('reader.source.paste');
		case 'file':
			return t('reader.source.file');
		case 'subtitles':
			return t('reader.source.subtitles');
		case 'web':
			return t('reader.source.web');
		case 'upload':
			return t('reader.source.upload');
		case 'shared':
			return t('reader.source.shared');
	}
	return source;
}

/** formatLabel names what the text was read as. */
export function formatLabel(format: string): string {
	switch (format) {
		case 'text':
			return t('reader.import.format.text');
		case 'epub':
			return t('reader.import.format.epub');
		case 'srt':
			return t('reader.import.format.srt');
		case 'vtt':
			return t('reader.import.format.vtt');
		case 'ass':
			return t('reader.import.format.ass');
		case 'html':
			return t('reader.import.format.html');
	}
	return format;
}

/** What the form holds; only the field of the chosen kind matters. */
export interface ImportDraft {
	kind: ImportKind;
	text?: string;
	file?: File;
	url?: string;
}

/** importProblem is the sentence that stops Next before anything is sent ('' when the input can go). */
export function importProblem(draft: ImportDraft): string {
	switch (draft.kind) {
		case 'paste':
			return (draft.text ?? '').trim() === '' ? t('reader.import.needText') : '';
		case 'file':
			if (!draft.file) return t('reader.import.needFile');
			return draft.file.size > IMPORT_MAX_BYTES ? t('reader.error.fileTooLarge') : '';
		case 'url': {
			const raw = (draft.url ?? '').trim();
			let ok = false;
			try {
				const u = new URL(raw);
				ok = (u.protocol === 'http:' || u.protocol === 'https:') && u.hostname !== '';
			} catch {
				ok = false;
			}
			return ok ? '' : t('reader.import.needUrl');
		}
	}
	return '';
}

/**
 * languageConflict is the warning of a preview whose language is not the workspace's: the import would be refused
 * (422 language_mismatch), so the confirm step says why instead of offering it.
 */
export function languageConflict(preview: Pick<ImportPreview, 'language'>, workspaceLanguage: string): string {
	if (preview.language === workspaceLanguage) return '';
	return t('reader.import.mismatch', {
		detected: languageLabel(preview.language),
		workspace: languageLabel(workspaceLanguage)
	});
}
