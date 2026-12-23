import type { Scheme } from '#lib/api/types.ts';
import type { Tone } from '#lib/exercises/tones.ts';
import type { DictionaryTab } from './dictionaryView';

/** The filters of the search page, mirrored in the URL. '' means unset. */
export interface SearchFilters {
	kind: string;
	scheme: string;
	level: string;
}

export const KINDS = ['character', 'word'] as const;
/** The URL's kinds: the server's two, and `notes` (the My notes tab, #361), never sent to the server. */
const URL_KINDS: readonly string[] = [...KINDS, 'notes'];

/** The search filters in the URL; an unknown kind is dropped, and a level only counts with a scheme. */
export function filtersFromParams(params: Pick<URLSearchParams, 'get'>): SearchFilters {
	const rawKind = params.get('kind') ?? '';
	const kind = URL_KINDS.includes(rawKind) ? rawKind : '';
	const scheme = params.get('scheme') ?? '';
	// The API rejects a level without a scheme.
	const level = scheme ? (params.get('level') ?? '') : '';
	return { kind, scheme, level };
}

/** No search filters. */
export function clearFilters(): SearchFilters {
	return { kind: '', scheme: '', level: '' };
}

/** Whether any search filter is set. */
export function hasFilters(f: SearchFilters): boolean {
	return f.kind !== '' || f.scheme !== '' || f.level !== '';
}

/** The filters with the kind toggled. */
export function setKind(f: SearchFilters, kind: string): SearchFilters {
	return { ...f, kind: f.kind === kind ? '' : kind };
}

/** The filters with the scheme toggled; the level is cleared either way. */
export function setScheme(f: SearchFilters, scheme: string): SearchFilters {
	if (f.scheme === scheme) return { ...f, scheme: '', level: '' };
	return { ...f, scheme, level: '' };
}

/** The filters with the level toggled. */
export function setLevel(f: SearchFilters, level: string): SearchFilters {
	return { ...f, level: f.level === level ? '' : level };
}

/** The search page URL for a query, filters, open entry and tone. */
export function searchHref(q: string, f: SearchFilters, entryId?: number | null, tone?: number | null): string {
	const params = new URLSearchParams();
	if (q) params.set('q', q);
	if (f.kind) params.set('kind', f.kind);
	if (f.scheme) params.set('scheme', f.scheme);
	if (f.scheme && f.level) params.set('level', f.level);
	if (tone != null) params.set('tone', String(tone));
	if (entryId != null) params.set('e', String(entryId));
	const s = params.toString();
	return s ? `/search?${s}` : '/search';
}

/** The URL of a submitted query: a new query drops the selected entry. */
export function submitHref(q: string, f: SearchFilters): string {
	return searchHref(q, f);
}

/** The URL after a filter change: the selected entry stays. */
export function filterHref(q: string, f: SearchFilters, entryId?: number | null): string {
	return searchHref(q, f, entryId);
}

/** selectedFromParams: the `e` entry id, or null when it is not a positive safe integer. */
export function selectedFromParams(params: Pick<URLSearchParams, 'get'>): number | null {
	const raw = params.get('e');
	if (raw === null || !/^[1-9]\d*$/.test(raw)) return null;
	const n = Number(raw);
	return Number.isSafeInteger(n) ? n : null;
}

/** Schemes of the workspace language that carry a manifest id. */
export function schemesForLanguage(schemes: readonly Scheme[], language: string | null): Scheme[] {
	if (!language) return [];
	return schemes.filter((s) => s.language === language && !!s.packId);
}

/**
 * reconcileFilters drops a scheme (and its level) that is not among the
 * workspace language's schemes, and a level the scheme does not have, so
 * a filter hidden from the chips can never silently zero the results.
 * It returns the same object when nothing needs dropping.
 */
export function reconcileFilters(f: SearchFilters, schemes: readonly Scheme[]): SearchFilters {
	if (!f.scheme) return f;
	const scheme = schemes.find((s) => s.packId === f.scheme);
	if (!scheme) return { ...f, scheme: '', level: '' };
	if (f.level && !scheme.levels.some((l) => l.name === f.level)) return { ...f, level: '' };
	return f;
}

/** serverKind: the kind GET /api/search narrows to ('' for every kind and for the My notes tab). */
export function serverKind(f: SearchFilters): string {
	return (KINDS as readonly string[]).includes(f.kind) ? f.kind : '';
}

/** tabOf: the Dictionary tab (#361) the URL's kind shows. */
export function tabOf(f: SearchFilters): DictionaryTab {
	return f.kind === 'word' ? 'words' : f.kind === 'character' ? 'characters' : f.kind === 'notes' ? 'notes' : 'all';
}

/** kindOfTab: the URL's kind for a Dictionary tab. */
export function kindOfTab(tab: DictionaryTab): string {
	return tab === 'words' ? 'word' : tab === 'characters' ? 'character' : tab === 'notes' ? 'notes' : '';
}

/** toneFromParams: the chosen tone of a syllable search (1–5), 0 for every tone, null when the URL has none. */
export function toneFromParams(params: Pick<URLSearchParams, 'get'>): Tone | 0 | null {
	const raw = params.get('tone');
	return raw !== null && /^[0-5]$/.test(raw) ? (Number(raw) as Tone | 0) : null;
}
