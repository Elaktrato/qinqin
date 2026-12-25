// Test helpers of the German drills: entry bases as the German dictionaries write them (an `article` reading, and in
// the Croatian packs a declension attr whose cells carry their article; docs/contracts/inflection/).

import type { EntryBaseRow } from '#lib/api/types.ts';

/** deBase: a German entry base with its article line and, optionally, its declension table. */
export function deBase(
	id: number,
	written: string,
	line: string | null,
	opts: { declension?: Record<string, Record<string, string[]>>; glosses?: string[] } = {}
): EntryBaseRow {
	return {
		id,
		language: 'de',
		kind: 'word',
		written,
		readings: line === null ? [] : [{ type: 'article', value: line, plain: line, ord: 0 }],
		attrs: opts.declension === undefined ? {} : { declension: JSON.stringify(opts.declension) },
		radicalId: null,
		glosses: opts.glosses ?? []
	};
}
