// Character origins (#230, contract 74, docs/contracts/origins/): an entry's origin (GET
// /api/entries/{id}/origin, signed in) and the installed packs' credits (GET /api/origin-packs, public).
import { api } from './client';
import { decodeOriginAnswer, type EntryOrigin } from '#lib/origins/answer.ts';

/** getEntryOrigin is the entry's origin, or null when it has none (or the answer is malformed). */
export async function getEntryOrigin(entryId: number): Promise<EntryOrigin | null> {
	return decodeOriginAnswer(await api<unknown>(`/api/entries/${entryId}/origin`));
}

/** One installed origins pack with the credits the Sources page shows. */
export interface OriginPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
}

/** getOriginPacks lists the installed character origin packs (public). */
export function getOriginPacks(): Promise<OriginPack[]> {
	return api<OriginPack[], 'GET /api/origin-packs'>('/api/origin-packs', { auth: false });
}
