// Test helpers of the French grammar drills: entry bases as fr-words writes them (the grammar attr with gender and
// plural, the conjugation attr; docs/contracts/inflection/).

import type { EntryBaseRow } from '#lib/api/types.ts';
import { ptBase } from './ptBase';

/** frBase: a French entry base with its grammar and, for a verb, its conjugation tables. */
export function frBase(
	id: number,
	written: string,
	grammar: Record<string, unknown>,
	opts: { conjugation?: Record<string, unknown>; glosses?: string[] } = {}
): EntryBaseRow {
	return { ...ptBase(id, written, grammar, opts), language: 'fr' };
}
