// Words that go together (docs/contracts/collocations/): an entry's phrases (GET /api/entries/{id}/collocations,
// signed in) and the installed packs' credits (GET /api/collocation-packs, public).
import { api } from './client';
import { decodeCollocations, type Collocations } from '#lib/entry/collocations.ts';

/** getEntryCollocations is the entry's typical phrases; none when no pack lists its headword. */
export async function getEntryCollocations(entryId: number): Promise<Collocations> {
	return decodeCollocations(await api<unknown>(`/api/entries/${entryId}/collocations`));
}

/** One installed collocation pack with the credits the Sources page shows. */
export interface CollocationPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
}

/** getCollocationPacks lists the installed collocation packs (public). */
export function getCollocationPacks(): Promise<CollocationPack[]> {
	return api<CollocationPack[], 'GET /api/collocation-packs'>('/api/collocation-packs', { auth: false });
}
