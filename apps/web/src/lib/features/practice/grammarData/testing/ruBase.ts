// Test helpers of the Russian grammar drills (#722): entry bases as ru-words writes them (a stress reading, the
// grammar attr and the declension attr; docs/contracts/inflection/).

import type { EntryBaseRow } from '#lib/api/types.ts';

export const NOUN_CASES = ['nominative', 'genitive', 'dative', 'accusative', 'instrumental', 'prepositional'] as const;

/** ruBase: a Russian entry base with its stress reading, grammar and (optionally) singular declension. */
export function ruBase(
	id: number,
	stressed: string,
	grammar: Record<string, unknown>,
	opts: { singular?: string[][]; glosses?: string[] } = {}
): EntryBaseRow {
	const written = stressed
		.normalize('NFD')
		.replace(/[\u0300\u0301]/gu, '')
		.normalize('NFC');
	const attrs: Record<string, string> = { grammar: JSON.stringify(grammar) };
	if (opts.singular !== undefined) {
		const singular: Record<string, string[]> = {};
		NOUN_CASES.forEach((c, i) => {
			if (opts.singular![i] !== undefined) singular[c] = opts.singular![i];
		});
		attrs.declension = JSON.stringify({ singular });
	}
	return {
		id,
		language: 'ru',
		kind: 'word',
		written,
		readings: [{ type: 'stress', value: stressed, plain: written, ord: 0 }],
		attrs,
		radicalId: null,
		glosses: opts.glosses ?? []
	};
}
