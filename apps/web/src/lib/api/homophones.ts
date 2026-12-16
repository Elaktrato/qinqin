// The listening card's homophones (#135): GET /api/entries/{id}/homophones, the other words of the entry's language
// that sound the same (tones included), ranked by the server (level lists first), at most 8. Signed-in only.
// Contract: docs/contracts/cards/README.md, "Listening".
import { api } from './client';
import type { EntryBase, SearchGloss } from './types';

/** One homophone: the word's base fields and the first gloss of each dictionary. */
export interface Homophone extends EntryBase {
	glosses: SearchGloss[];
}

/** getHomophones: the entry's homophones; an answer that is not a list is none. */
export async function getHomophones(entryId: number): Promise<Homophone[]> {
	const body = await api<{ homophones?: Homophone[] }, 'GET /api/entries/{id}/homophones'>(
		`/api/entries/${entryId}/homophones`
	);
	return Array.isArray(body?.homophones) ? body.homophones : [];
}
