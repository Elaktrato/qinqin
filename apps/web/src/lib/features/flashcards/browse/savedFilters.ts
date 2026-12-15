// Saved card filters (#305): the workspace keyed row `card-filters`,
// `{filters: [{id, name, query}]}`, read tolerantly and written whole. The
// query is a filter query in canonical form (query.ts). Pure; rule:
// docs/contracts/study/card-browser.json "savedFilters".

import { parseQuery, writeQuery } from './query';

export const CARD_FILTERS_KEY = 'card-filters';
export const MAX_SAVED_FILTERS = 30;
export const MAX_FILTER_NAME = 60;
export const MAX_FILTER_ID = 64;

const ID = /^[A-Za-z0-9_-]+$/;

export interface SavedFilter {
	id: string;
	name: string;
	/** Canonical filter query, without '?'. */
	query: string;
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** cleanName: trimmed and cut to MAX_FILTER_NAME characters. */
export function cleanName(name: string): string {
	return [...name.trim()].slice(0, MAX_FILTER_NAME).join('').trim();
}

const nameKey = (name: string): string => name.toLowerCase();

/** parseSavedFilters reads the row's data; invalid entries are skipped. */
export function parseSavedFilters(data: unknown): SavedFilter[] {
	if (!isRecord(data) || !Array.isArray(data.filters)) return [];
	const out: SavedFilter[] = [];
	for (const raw of data.filters) {
		if (out.length === MAX_SAVED_FILTERS) break;
		if (!isRecord(raw)) continue;
		const { id, name, query } = raw;
		if (typeof id !== 'string' || id.length > MAX_FILTER_ID || !ID.test(id)) continue;
		if (typeof name !== 'string') continue;
		const clean = cleanName(name);
		if (clean === '') continue;
		if (out.some((f) => f.id === id || nameKey(f.name) === nameKey(clean))) continue;
		out.push({ id, name: clean, query: writeQuery(parseQuery(typeof query === 'string' ? query : '')) });
	}
	return out;
}

/** The row's data for a list. */
export function savedFiltersData(filters: readonly SavedFilter[]): { filters: SavedFilter[] } {
	return { filters: filters.map((f) => ({ ...f })) };
}

export type SaveProblem = 'empty' | 'full';

/**
 * withSavedFilter adds a filter (or replaces the query of the one with the
 * same name, any case); a problem when the name is empty or the list is full.
 */
export function withSavedFilter(
	filters: readonly SavedFilter[],
	name: string,
	query: string,
	newId: () => string
): SavedFilter[] | SaveProblem {
	const clean = cleanName(name);
	if (clean === '') return 'empty';
	const canonical = writeQuery(parseQuery(query));
	const same = filters.findIndex((f) => nameKey(f.name) === nameKey(clean));
	if (same >= 0) return filters.map((f, i) => (i === same ? { ...f, name: clean, query: canonical } : f));
	if (filters.length >= MAX_SAVED_FILTERS) return 'full';
	return [...filters, { id: newId(), name: clean, query: canonical }];
}

/** withoutSavedFilter drops the filter with this id. */
export function withoutSavedFilter(filters: readonly SavedFilter[], id: string): SavedFilter[] {
	return filters.filter((f) => f.id !== id);
}

/** newFilterId: a random id of [a-z0-9]. */
export function newFilterId(): string {
	const bytes = new Uint8Array(12);
	crypto.getRandomValues(bytes);
	return (
		'f' +
		[...bytes]
			.map((b) => b.toString(36).padStart(2, '0'))
			.join('')
			.slice(0, 20)
	);
}
