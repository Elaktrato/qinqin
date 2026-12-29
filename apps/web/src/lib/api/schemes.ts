import { api } from './client';
import type { SchemeLevelMembers } from '#lib/studycore/charGroups.ts';
import type { EntryBase, Scheme } from './types';
import type { SchemeCache, SchemeListCache, SessionCaches } from '../context/caches';

/**
 * getSchemes queries GET /api/schemes: every installed level scheme with
 * its ordered levels. The list is public and workspace-independent, so a
 * page filters it by the current workspace's language. It changes only when
 * an administrator installs or removes a pack, so the session keeps it
 * (forgetSchemes drops it then); concurrent callers share one request and
 * errors are not cached. Callers share the answer: never change it.
 */
export function getSchemes(cache: SchemeListCache): Promise<Scheme[]> {
	return cache.load('all', () => api<Scheme[], 'GET /api/schemes'>('/api/schemes'));
}

/**
 * forgetSchemes drops the session's scheme list and the schemes' level
 * characters, level items and tone-pair words, after a pack was installed or removed: the
 * next read asks the server again, so a new pack's levels show without a
 * reload.
 */
export function forgetSchemes(
	caches: Pick<SessionCaches, 'schemeList' | 'schemes' | 'levelItems' | 'tonePairWords'>
): void {
	caches.schemeList.clear();
	caches.schemes.clear();
	caches.levelItems.clear();
	caches.tonePairWords.clear();
}

/**
 * getSchemeEntries queries GET /api/schemes/{id}/entries. With a level
 * name the API serves only that level's members: words plus the
 * characters derived from them. `unit: 'word'` asks for a words deck's
 * members (`direct=1`): the entries the pack lists, its one-character words
 * (好) included, without the characters of its longer words. Entries are
 * listing rows, so the review runner still fetches a full entry by id for
 * its sentences and glosses.
 */
export function getSchemeEntries(schemeId: number, level?: string, unit?: string): Promise<EntryBase[]> {
	const params = new URLSearchParams();
	if (level !== undefined) params.set('level', level);
	if (level !== undefined && unit === 'word') params.set('direct', '1');
	const query = params.toString();
	return api<EntryBase[], 'GET /api/schemes/{id}/entries'>(
		`/api/schemes/${schemeId}/entries${query ? `?${query}` : ''}`
	);
}

/** The body of GET /api/schemes/{id}/characters, as served. */
interface SchemeCharactersBody {
	levels?: unknown;
}

// A scheme's characters change only when its pack is re-installed, so a
// loaded scheme stays in memory for the session; revalidation across
// visits is the browser cache's job (the server sends a weak ETag with
// `max-age=0, must-revalidate`). Concurrent callers share one request.

function toLevels(body: SchemeCharactersBody | null): SchemeLevelMembers[] {
	const raw = Array.isArray(body?.levels) ? body.levels : [];
	const levels: SchemeLevelMembers[] = [];
	for (const item of raw) {
		if (item === null || typeof item !== 'object') continue;
		const { id, name, chars } = item as {
			id?: unknown;
			name?: unknown;
			chars?: unknown;
		};
		if (typeof id !== 'number' || typeof name !== 'string') continue;
		levels.push({
			levelId: id,
			name,
			chars: new Set(typeof chars === 'string' ? Array.from(chars) : [])
		});
	}
	return levels;
}

/**
 * fetchSchemeCharacters loads GET /api/schemes/{id}/characters: the
 * scheme's levels in level order, each with the Han characters that
 * belong to it (lowest level wins, the rule the server derives badges
 * by), in the shape `buildSections` takes. A loaded scheme is kept in
 * memory; concurrent callers share one request; errors are not cached
 * (HTTP errors arrive as ApiError).
 */
export function fetchSchemeCharacters(cache: SchemeCache, schemeId: number): Promise<SchemeLevelMembers[]> {
	return cache.load(schemeId, () =>
		api<SchemeCharactersBody | null>(`/api/schemes/${schemeId}/characters`).then(toLevels)
	);
}
