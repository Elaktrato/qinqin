// Card browser rows for the print tests: only what the sheets read.
import type { BrowseRow } from '../../browse/browseRows';

/** row: a card of `kind` for the word `written` (entry `entryId`), with its reading and meanings. */
export function row(
	entryId: number,
	written: string,
	reading: string | null,
	glosses: string[],
	kind: BrowseRow['card']['kind'] = 'vocab'
): BrowseRow {
	return {
		card: { id: `${kind}-${entryId}`, kind, entryId, written, deckIds: ['d'], createdAt: '2026-12-01T00:00:00Z' },
		written,
		reading,
		readings: reading === null ? [] : [{ value: reading, plain: reading }],
		glosses,
		levels: [],
		based: true
	} as unknown as BrowseRow;
}
