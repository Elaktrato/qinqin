// A Russian verb's aspect partner on its word page (#721): the grammar attr lists a verb's partners by their stressed
// spelling (docs/contracts/inflection/grammar.json), the main pair first, and delimitative по- and про- verbs after it
// (говори́ть: сказа́ть, поговори́ть). The page shows one partner: the first, and only when the pairing is mutual: the
// first partner's entry, found by a search of its written form, lists this verb first in turn (the Russian teachers'
// review, plan ruling R8.2). поговори́ть, whose first partner is говори́ть while говори́ть's is сказа́ть, shows none. A
// partner that cannot be checked (search fails, finds no verb or several) is not shown: missing information is
// better than false.

import { stripStress } from '#lib/languages/stress.ts';
import { wordGrammarOf } from './wordGrammar';

/** The partner as the page draws it: its written form, its stressed spelling (StressedText) and its entry's link. */
export interface PartnerLink {
	text: string;
	stressed: string;
	href: string;
}

/** A search hit as the check reads it. */
export interface PartnerHit {
	id: number;
	written: string;
	readings?: readonly { type: string; value: string }[];
	attrs?: Readonly<Record<string, string>>;
}

const plain = (s: string): string => stripStress(s).toLowerCase().trim();

/**
 * pairPartner: the verb `word`'s mutual first partner, linked to its entry, or null. `partners` is the verb's list
 * (its grammar attr), `find` a search of the study language.
 */
export async function pairPartner(
	word: string,
	partners: readonly string[],
	find: (written: string) => Promise<readonly PartnerHit[]>
): Promise<PartnerLink | null> {
	const first = partners[0];
	if (first === undefined || plain(word) === '') return null;
	const text = stripStress(first);
	let hits: readonly PartnerHit[];
	try {
		hits = await find(text);
	} catch {
		return null;
	}
	const verbs = hits.filter((h) => plain(h.written) === plain(first) && wordGrammarOf(h.attrs)?.pos === 'verb');
	const exact = verbs.filter((h) => h.readings?.some((r) => r.type === 'stress' && r.value === first));
	const entry = verbs.length === 1 ? verbs[0] : exact.length === 1 ? exact[0] : null;
	if (entry === null) return null;
	const back = wordGrammarOf(entry.attrs)?.aspectPartners[0];
	if (back === undefined || plain(back) !== plain(word)) return null;
	return { text, stressed: first, href: `/entry/${entry.id}` };
}
