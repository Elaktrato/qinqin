// Test helpers of the Portuguese grammar drills (#746): entry bases as pt-words writes them (the grammar attr with
// gender and plural, the conjugation attr; docs/contracts/inflection/).

import type { EntryBaseRow } from '#lib/api/types.ts';

/** ptBase: a Portuguese entry base with its grammar and, for a verb, its conjugation tables. */
export function ptBase(
	id: number,
	written: string,
	grammar: Record<string, unknown>,
	opts: { conjugation?: Record<string, unknown>; glosses?: string[] } = {}
): EntryBaseRow {
	const attrs: Record<string, string> = { grammar: JSON.stringify(grammar) };
	if (opts.conjugation !== undefined) attrs.conjugation = JSON.stringify(opts.conjugation);
	return {
		id,
		language: 'pt',
		kind: 'word',
		written,
		readings: [],
		attrs,
		radicalId: null,
		glosses: opts.glosses ?? []
	};
}
