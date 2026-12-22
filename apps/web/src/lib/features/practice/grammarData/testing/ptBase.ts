// Test helpers of the Portuguese grammar drills (#746): entry bases as pt-words writes them (the grammar attr, the
// conjugation attr and the variety and spelling attrs; docs/contracts/inflection/).

import type { EntryBaseRow } from '#lib/api/types.ts';

/** ptBase: a Portuguese entry base with its grammar, conjugation and other attrs. */
export function ptBase(
	id: number,
	written: string,
	grammar: Record<string, unknown> | null,
	opts: { conjugation?: Record<string, unknown>; attrs?: Record<string, string>; glosses?: string[] } = {}
): EntryBaseRow {
	const attrs: Record<string, string> = { ...opts.attrs };
	if (grammar !== null) attrs.grammar = JSON.stringify(grammar);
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

const PERSONS = ['1s', '2s', '3s', '1p', '2p', '3p'] as const;

/** tense: a tense's cells from its six forms (a form '' leaves its person out; a form with `|` is two forms). */
export function tense(...forms: string[]): Record<string, string[]> {
	const out: Record<string, string[]> = {};
	PERSONS.forEach((p, i) => {
		if (forms[i]) out[p] = forms[i].split('|');
	});
	return out;
}

/** FALAR: falar's present and preterite as pt-words gives them. */
export const FALAR = {
	present: tense('falo', 'falas', 'fala', 'falamos', 'falais', 'falam'),
	preterite: tense('falei', 'falaste', 'falou', 'falámos', 'falastes', 'falaram'),
	imperfect: tense('falava', 'falavas', 'falava', 'falávamos', 'faláveis', 'falavam')
};
