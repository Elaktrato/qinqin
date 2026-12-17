// Pitch accent (#182, contract 128, docs/contracts/pitch/): an entry's pitch (GET
// /api/entries/{id}/pitch, signed in) and the installed packs' credits (GET /api/pitch-packs, public).
import { api } from './client';
import type { EntryBase } from './types';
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

/** Ids per POST /api/entries/bases request (the route takes 1 to 500). */
export const PITCH_CHUNK = 500;

/**
 * getEntriesPitch is the base and the pitch of many entries at once (POST /api/entries/bases with "with": ["pitch"],
 * contract 193): each known entry's base and its readings' pitch, decoded as GET /api/entries/{id}/pitch's (a row
 * without pitch has []), in the given order, in chunks of PITCH_CHUNK ids one after the other. Unknown ids are absent.
 * A failed request rejects the call.
 */
export async function getEntriesPitch(ids: readonly number[]): Promise<EntryWithPitch[]> {
	const wanted = [...new Set(ids)];
	const out: EntryWithPitch[] = [];
	for (let i = 0; i < wanted.length; i += PITCH_CHUNK) {
		const rows = await api<(EntryBase & { pitch?: unknown })[], 'POST /api/entries/bases'>('/api/entries/bases', {
			method: 'POST',
			body: { ids: wanted.slice(i, i + PITCH_CHUNK), with: ['pitch'] }
		});
		for (const { pitch, ...base } of Array.isArray(rows) ? rows : []) {
			out.push({ base, pitch: decodePitchAnswer({ pitch: pitch ?? [] }) ?? [] });
		}
	}
	return out;
}

/** One row of getEntriesPitch: the entry's base and the pitch of its readings. */
export interface EntryWithPitch {
	base: EntryBase;
	pitch: ReadingPitch[];
}
