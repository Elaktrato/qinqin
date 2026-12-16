// Pitch accent (#182, contract 128, docs/contracts/pitch/): an entry's pitch (GET
// /api/entries/{id}/pitch, signed in) and the installed packs' credits (GET /api/pitch-packs, public).
import { api } from './client';
import { decodePitchAnswer, type ReadingPitch } from '#lib/pitch/answer.ts';

/** getEntryPitch is the pitch of the entry's readings; [] when none (or the answer is malformed). */
export async function getEntryPitch(entryId: number): Promise<ReadingPitch[]> {
	return decodePitchAnswer(await api<unknown>(`/api/entries/${entryId}/pitch`)) ?? [];
}

/** One installed pitch pack with the credits the Sources page shows. */
export interface PitchPack {
	packId: string;
	name: string;
	version: string;
	language: string;
	license: string;
	attribution: string;
	notice: string;
}

/** getPitchPacks lists the installed pitch-accent packs (public). */
export function getPitchPacks(): Promise<PitchPack[]> {
	return api<PitchPack[], 'GET /api/pitch-packs'>('/api/pitch-packs', { auth: false });
}
