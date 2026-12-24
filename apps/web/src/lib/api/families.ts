// Word families (docs/contracts/families/): an entry's families (GET /api/entries/{id}/families, signed in) and the
// installed packs' credits (GET /api/family-packs, public).
import { api } from './client';
import { decodeFamilies, type WordFamily } from '#lib/entry/families.ts';

/** getEntryFamilies is the entry's word families, the largest first; [] when it has none. */
export async function getEntryFamilies(entryId: number): Promise<WordFamily[]> {
	return decodeFamilies(await api<unknown>(`/api/entries/${entryId}/families`));
}

/** One installed word family pack with the credits the Sources page shows. */
export interface FamilyPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
}

/** getFamilyPacks lists the installed word family packs (public). */
export function getFamilyPacks(): Promise<FamilyPack[]> {
	return api<FamilyPack[], 'GET /api/family-packs'>('/api/family-packs', { auth: false });
}
