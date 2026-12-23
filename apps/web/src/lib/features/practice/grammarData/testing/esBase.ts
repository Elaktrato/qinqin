// Test helpers of the Spanish grammar drills (#207): entry bases as es-words writes them (the grammar attr with gender
// and plural, the conjugation attr, the IPA reading; docs/contracts/inflection/).

import type { EntryBaseRow } from '#lib/api/types.ts';
import { ptBase } from './ptBase';

/** esBase: a Spanish entry base with its grammar, for a verb its conjugation tables, and optionally its IPA. */
export function esBase(
	id: number,
	written: string,
	grammar: Record<string, unknown>,
	opts: { conjugation?: Record<string, unknown>; glosses?: string[]; ipa?: string } = {}
): EntryBaseRow {
	const base = ptBase(id, written, grammar, opts);
	return {
		...base,
		language: 'es',
		readings: opts.ipa === undefined ? [] : [{ type: 'ipa', value: opts.ipa, plain: opts.ipa, ord: 0 }]
	};
}
