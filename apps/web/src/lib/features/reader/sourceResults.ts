import { t } from '#lib/i18n/index.ts';

/**
 * resultCountText is the status line of a source search: the number of
 * results shown, or — when the server returned `limit` results, so more
 * may exist — a hint that the list is cut off. `shown` is what the list
 * displays (after any language filter), `returned` what the server sent.
 */
export function resultCountText(shown: number, returned: number, limit: number): string {
	if (returned >= limit) return t('reader.source.capped', { count: shown });
	return t('reader.source.results', { count: shown });
}

/**
 * The sources whose works in a language are written in an older spelling: Project Gutenberg's Portuguese texts
 * mostly predate the spelling reforms of 1911, 1945 and 1990 (#735, Portuguese plan P1), so a learner of today's
 * European Portuguese meets forms such as pharmacia, acção or óptimo there; and some of them are Brazilian.
 */
const OLDER_SPELLING: Readonly<Record<string, readonly string[]>> = { gutenberg: ['pt'] };

const olderSpelling = (source: string, language: string | undefined): boolean =>
	OLDER_SPELLING[source]?.includes((language ?? '').toLowerCase().split(/[-_]/)[0]) ?? false;

/** sourceNote: the note a source's work carries in the list (the older spelling note), or empty. */
export function sourceNote(source: string, language: string | undefined): string {
	return olderSpelling(source, language) ? t('reader.sources.olderSpelling') : '';
}

/**
 * sourceListNote: the one line above a source's list in a workspace language whose works there are in an older
 * spelling (the reforms, and that some books are Brazilian Portuguese; teacher review, #735), or empty.
 */
export function sourceListNote(source: string, language: string | undefined): string {
	return olderSpelling(source, language) ? t('reader.sources.olderSpellingNote') : '';
}
