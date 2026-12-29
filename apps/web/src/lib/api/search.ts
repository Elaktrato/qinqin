import { api } from './client';
import type { SearchHit } from './types';

export interface SearchOptions {
	kind?: string;
	scheme?: string;
	level?: string;
	/** The person's dictionary order (`dictionaries.prefs(ws).order`): meaning matches and each hit's glosses follow it. */
	dicts?: readonly number[];
}

/**
 * search queries GET /api/search for `q` in the language `lang`. Only
 * the options the caller provides are sent; the API defaults the rest.
 * Search needs a signed-in user, so the session goes with it.
 */
export async function search(lang: string, q: string, opts: SearchOptions = {}): Promise<SearchHit[]> {
	const params = new URLSearchParams();
	params.set('q', q);
	params.set('lang', lang);
	if (opts.kind) params.set('kind', opts.kind);
	if (opts.scheme) params.set('scheme', opts.scheme);
	if (opts.level) params.set('level', opts.level);
	if (opts.dicts && opts.dicts.length > 0) params.set('dicts', opts.dicts.join(','));

	return api<SearchHit[], 'GET /api/search'>(`/api/search?${params.toString()}`);
}
