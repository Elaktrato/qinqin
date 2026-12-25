// Sayings and idioms (docs/contracts/sayings/): a page of a study language's sayings (GET /api/sayings, signed in),
// an entry's sayings (GET /api/entries/{id}/sayings, signed in) and the installed packs' credits (GET
// /api/saying-packs, public).
import { api } from './client';
import {
	decodeEntrySayings,
	decodeSayingsPage,
	PAGE_SIZE,
	type Saying,
	type SayingKind,
	type SayingsPage
} from '#lib/sayings/sayings.ts';

export interface SayingsQuery {
	language: string;
	kind?: SayingKind | null;
	q?: string;
	offset?: number;
}

/** getSayings is a page of the language's sayings: of one kind, matching a search, from an offset. */
export async function getSayings(query: SayingsQuery): Promise<SayingsPage> {
	const params = new URLSearchParams({ language: query.language, limit: String(PAGE_SIZE) });
	if (query.kind) params.set('kind', query.kind);
	if (query.q) params.set('q', query.q);
	if (query.offset) params.set('offset', String(query.offset));
	return decodeSayingsPage(await api<unknown>(`/api/sayings?${params}`));
}

/** getEntrySayings is the sayings that use the entry's word; [] when there are none. */
export async function getEntrySayings(entryId: number): Promise<Saying[]> {
	return decodeEntrySayings(await api<unknown>(`/api/entries/${entryId}/sayings`));
}

/** One installed saying pack with the credits the Sources page shows. */
export interface SayingPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
}

/** getSayingPacks lists the installed saying packs (public). */
export function getSayingPacks(): Promise<SayingPack[]> {
	return api<SayingPack[], 'GET /api/saying-packs'>('/api/saying-packs', { auth: false });
}
