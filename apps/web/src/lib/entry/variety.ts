// The variety of a European Portuguese entry (#745, Portuguese plan P8; docs/contracts/inflection/README.md `variety`
// and `spelling`, written by server/tools/portuguesepacks): a word or spelling of Brazil (`BR`) or a spelling from
// before the 1990 agreement (`pre1990`) is labelled on the word page, and an entry that is another spelling links the
// headword of Portugal it names. A word of Portugal (`PT`) carries no label: it is the norm taught (plan §4). The
// labels of single senses are glossVariety.ts.

import { goLower } from '#lib/languages/diacritics.ts';

export type VarietyLabel = 'brazil' | 'brazilianSpelling' | 'pre1990' | 'otherSpelling';

export interface EntryVariety {
	/** The label shown, or null for a word of Portugal or of both countries with no other spelling. */
	label: VarietyLabel | null;
	/** The headword of Portugal this entry is another spelling of, or null. */
	spelling: string | null;
}

/** entryVariety: the label and the headword of Portugal an entry's attrs give. */
export function entryVariety(attrs: Readonly<Record<string, string>> | undefined): EntryVariety {
	const variety = attrs?.variety ?? '';
	const spelling = attrs?.spelling?.trim() || null;
	if (variety === 'BR') return { label: spelling === null ? 'brazil' : 'brazilianSpelling', spelling };
	if (variety === 'pre1990') return { label: 'pre1990', spelling };
	return { label: spelling === null ? null : 'otherSpelling', spelling };
}

/** A search hit as the link reads it. */
export interface SpellingHit {
	id: number;
	written: string;
	attrs?: Readonly<Record<string, string>>;
}

const OTHER_SPELLINGS = new Set(['BR', 'pre1990']);

/**
 * spellingHref: the address of the headword `spelling` names (a search hit written so, not itself another spelling),
 * or null when the search fails or finds none; the page then names the word without a link.
 */
export async function spellingHref(
	spelling: string,
	find: (written: string) => Promise<readonly SpellingHit[]>
): Promise<string | null> {
	let hits: readonly SpellingHit[];
	try {
		hits = await find(spelling);
	} catch {
		return null;
	}
	const want = goLower(spelling);
	const hit = hits.find(
		(h) => goLower(h.written) === want && !OTHER_SPELLINGS.has(h.attrs?.variety ?? '') && !h.attrs?.spelling
	);
	return hit === undefined ? null : `/entry/${hit.id}`;
}
