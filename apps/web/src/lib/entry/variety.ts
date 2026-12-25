// The variety of a European Portuguese entry (#745, Portuguese plan P8; docs/contracts/inflection/README.md `variety`
// and `spelling`, written by server/tools/portuguesepacks): a word or spelling of Brazil (`BR`) or a spelling from
// before the 1990 agreement (`pre1990`) is labelled on the word page, and an entry that is another spelling links the
// headword of Portugal it names. A word of Portugal (`PT`) carries no label: it is the norm taught (plan §4). The
// labels of single senses are glossVariety.ts.
//
// Spanish (#207, Spanish plan S6; written by server/tools/spanishpacks): a word or spelling of Latin America (`LatAm`)
// or a spelling the Real Academia no longer uses (`old`) is labelled the same way, linking the headword Spain uses or
// today's spelling; a word of Spain (`ES`) carries no label, being the norm taught.
//
// English (written by server/tools/englishpacks): British English is taught, so a word used only in North America or an
// American spelling (`US`) is labelled, an American spelling linking its British headword (color: colour).
//
// French (written by server/tools/romancepacks): the French of France is taught, so a word used only in other regions
// (`regional`: Quebec, Canada, Louisiana, Belgium, Switzerland, Africa) is labelled, a regional form naming the word it
// stands for (Quebec y: il), linked when that word is not regional itself.

import { goLower } from '#lib/languages/diacritics.ts';

export type VarietyLabel =
	| 'brazil'
	| 'brazilianSpelling'
	| 'pre1990'
	| 'latinAmerica'
	| 'latinAmericanSpelling'
	| 'oldSpelling'
	| 'otherSpelling'
	| 'northAmerica'
	| 'americanSpelling'
	| 'regional'
	| 'regionalSpelling';

export interface EntryVariety {
	/** The label shown, or null for a word of the variety taught (Portugal, Spain) or common to all, with no other spelling. */
	label: VarietyLabel | null;
	/** The headword (of Portugal, of Spain, or today's) this entry is another spelling of, or null. */
	spelling: string | null;
}

/** entryVariety: the label and the headword of Portugal an entry's attrs give. */
export function entryVariety(attrs: Readonly<Record<string, string>> | undefined): EntryVariety {
	const variety = attrs?.variety ?? '';
	const spelling = attrs?.spelling?.trim() || null;
	if (variety === 'BR') return { label: spelling === null ? 'brazil' : 'brazilianSpelling', spelling };
	if (variety === 'pre1990') return { label: 'pre1990', spelling };
	if (variety === 'LatAm') return { label: spelling === null ? 'latinAmerica' : 'latinAmericanSpelling', spelling };
	if (variety === 'US') return { label: spelling === null ? 'northAmerica' : 'americanSpelling', spelling };
	if (variety === 'regional') return { label: spelling === null ? 'regional' : 'regionalSpelling', spelling };
	if (variety === 'old') return { label: spelling === null ? 'otherSpelling' : 'oldSpelling', spelling };
	return { label: spelling === null ? null : 'otherSpelling', spelling };
}

/** A search hit as the link reads it. */
export interface SpellingHit {
	id: number;
	written: string;
	attrs?: Readonly<Record<string, string>>;
}

const OTHER_SPELLINGS = new Set(['BR', 'pre1990', 'old', 'US', 'regional']);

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
