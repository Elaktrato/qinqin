// The search result row's text (#104): the first gloss the workspace does not hide, from the first dictionary of the
// person's order (dictionaryPrefs: their own, else the dictionaries in the interface language first).

import type { SearchGloss, SearchHit, Workspace } from '#lib/api/types.ts';
import { glossLang } from '#lib/i18n/lang.ts';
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

/** The meaning a row shows and its `lang` (its dictionary's meaning language, English when unknown). */
export interface RowGloss {
	text: string;
	lang: string;
}

/**
 * rowGloss: the row's meaning from the first visible dictionary of the person's order (`dictionaries.prefs`: their
 * own order, else the dictionaries in the interface language first), with its dictionary's language.
 */
export function rowGloss(
	hit: SearchHit,
	hidden: ReadonlySet<number>,
	ws: Workspace | null | undefined,
	dictionaries: Pick<InstalledDictionaries, 'prefs' | 'glossLanguage'>
): RowGloss {
	const first = firstGlossOf(hit, hidden, dictionaries.prefs(ws).order);
	return { text: first?.gloss ?? '', lang: glossLang(first && dictionaries.glossLanguage(first.dictionaryId)) };
}
