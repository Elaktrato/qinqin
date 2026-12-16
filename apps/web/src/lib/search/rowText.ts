// The search result row's text (#104): the first gloss the workspace does not hide, from the first dictionary of the
// person's order (dictionaryPrefs: their own, else the dictionaries in the interface language first).

import type { SearchGloss, SearchHit } from '#lib/api/types.ts';
import { orderByDictionary } from '#lib/workspace/dictionaryPrefs.ts';
import type { InstalledDictionaries } from '#lib/workspace/installedDictionaries.svelte.ts';

/** firstGlossOf: the first gloss of a visible dictionary in `order`, or undefined when all are hidden. */
export function firstGlossOf(
	hit: SearchHit,
	hidden: ReadonlySet<number>,
	order: readonly number[] = []
): SearchGloss | undefined {
	return orderByDictionary(hit.glosses ?? [], order).find((gloss) => !hidden.has(gloss.dictionaryId));
}

/** firstGloss: the text of firstGlossOf, or '' when all are hidden. */
export function firstGloss(hit: SearchHit, hidden: ReadonlySet<number>, order: readonly number[] = []): string {
	return firstGlossOf(hit, hidden, order)?.gloss ?? '';
}

/** The meaning a row shows and its `lang` (its dictionary's meaning language; absent when unknown). */
export interface RowGloss {
	text: string;
	lang?: string;
}

/**
 * rowGloss: the row's meaning from the first visible dictionary of `order` (the person's order,
 * `dictionaries.prefs(ws).order`: their own, else the dictionaries in the interface language first; a list derives
 * it once for all its rows), with its dictionary's language.
 */
export function rowGloss(
	hit: SearchHit,
	hidden: ReadonlySet<number>,
	order: readonly number[],
	dictionaries: Pick<InstalledDictionaries, 'glossLanguage'>
): RowGloss {
	const first = firstGlossOf(hit, hidden, order);
	// The hit names its gloss's language; an answer without it (saved before contract 191), the installed list.
	return {
		text: first?.gloss ?? '',
		lang: first && (first.glossLanguage?.trim() || dictionaries.glossLanguage(first.dictionaryId))
	};
}
