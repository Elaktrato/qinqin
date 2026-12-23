// Test helpers of the Malay grammar drills: entry bases as the Malay dictionary writes them (no attrs the drills read).

import type { EntryBaseRow } from '#lib/api/types.ts';

/** msBase: a Malay entry base. */
export function msBase(id: number, written: string): EntryBaseRow {
	return { id, language: 'ms', kind: 'word', written, readings: [], attrs: {}, radicalId: null, glosses: [] };
}
