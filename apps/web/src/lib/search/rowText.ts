// The search result row's text (#104): the first gloss the workspace does not hide.

import type { SearchHit } from '#lib/api/types.ts';

/** firstGloss: the first gloss of a visible dictionary, or '' when all are hidden. */
export function firstGloss(hit: SearchHit, hidden: ReadonlySet<number>): string {
	for (const gloss of hit.glosses ?? []) {
		if (!hidden.has(gloss.dictionaryId)) return gloss.gloss;
	}
	return '';
}
