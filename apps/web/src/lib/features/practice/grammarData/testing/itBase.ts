// Test helpers of the Italian grammar drills (Italian plan I6): entry bases as it-words writes them (the grammar attr
// with gender and plural, the conjugation attr; docs/contracts/inflection/).

import type { EntryBaseRow } from '#lib/api/types.ts';
import { ptBase } from './ptBase';

/** itBase: an Italian entry base with its grammar and, for a verb, its conjugation tables. */
export function itBase(
	id: number,
	written: string,
	grammar: Record<string, unknown>,
	opts: { conjugation?: Record<string, unknown>; glosses?: string[] } = {}
): EntryBaseRow {
	return { ...ptBase(id, written, grammar, opts), language: 'it' };
}
