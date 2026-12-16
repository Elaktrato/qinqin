// The word map's compounds (#276): GET /api/entries/{id}/compounds, the words that contain each Han character of an
// entry, ranked by the server (level lists first). Signed-in only. Contract: docs/contracts/aids/README.md, "Word maps".
import type { CompoundGroup } from '#lib/aids/wordMap.ts';
import { api } from './client';

/** getCompounds: the entry's compound groups; an answer that is not a list is none. */
export async function getCompounds(entryId: number): Promise<CompoundGroup[]> {
	const body = await api<{ compounds?: CompoundGroup[] }, 'GET /api/entries/{id}/compounds'>(
		`/api/entries/${entryId}/compounds`
	);
	return Array.isArray(body?.compounds) ? body.compounds : [];
}
