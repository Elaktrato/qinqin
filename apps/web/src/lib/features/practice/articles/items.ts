// The items of the der/die/das drill (drill id `articles`; docs/contracts/drills/README.md): the German nouns of the
// learner's studied cards whose dictionary gives their article, in the order of their first review. The item is the
// noun's entry id; its data the noun, its articles (two for a noun of two genders: der/die See) and the article line
// the dictionary writes (das Haus, die Häuser), shown after the answer.

import type { EntryBaseRow } from '#lib/api/types.ts';
import { articleLines, nounArticles } from '#lib/aids/genders.ts';
import type { DrillItem } from '../types';

export const ARTICLES_DRILL = 'articles';

/** The three articles, in the order the drill offers them. */
export const ARTICLES = ['der', 'die', 'das'] as const;

export interface ArticleItemData {
	written: string;
	/** The noun's articles, the first the one its line names first. */
	articles: string[];
	/** The dictionary's article line (das Haus, die Häuser); a noun whose meanings differ in gender has each of its
	 * lines, joined with " · " (der Gehalt, die Gehalte · das Gehalt, die Gehälter). */
	line: string;
	/** Its first meaning, or ''. */
	gloss: string;
}

/** articleItems: the nouns of `ids` (in that order) with an article reading, of a German workspace. */
export function articleItems(
	ids: readonly number[],
	bases: ReadonlyMap<number, EntryBaseRow>
): DrillItem<ArticleItemData>[] {
	const out: DrillItem<ArticleItemData>[] = [];
	for (const id of ids) {
		const base = bases.get(id);
		if (base === undefined) continue;
		const articles = nounArticles(base.readings);
		if (articles.length === 0) continue;
		const line = articleLines(base.readings).join(' · ');
		out.push({
			key: String(id),
			data: { written: base.written, articles, line, gloss: base.glosses?.[0] ?? '' }
		});
	}
	return out;
}

/** isRight: the pick is one of the noun's articles. */
export function isRight(data: ArticleItemData, picked: string): boolean {
	return data.articles.includes(picked);
}
