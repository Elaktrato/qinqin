// The der/die/das drill (drill id `articles`): a German noun the learner studies, with its meaning, and the three
// articles to choose from; a noun of two genders (der/die See) takes either. Right is Good, wrong Again (mode
// `choose`). The nouns are the workspace's studied cards whose dictionary entry has an article line
// (dewiktionary-hr's `article` reading), read with the entry bases.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import type { DrillDef, DrillItem } from '../types';
import ArticleQuestion from './ArticleQuestion.svelte';
import { ARTICLES_DRILL, articleItems, type ArticleItemData } from './items';

export const articlesDrill: DrillDef = {
	id: ARTICLES_DRILL,
	icon: 'contents',
	get title() {
		return t('practice.articles.title');
	},
	get description() {
		return t('practice.articles.description');
	},
	appliesTo: drillAppliesTo(ARTICLES_DRILL),
	items: async ({ session, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		return articleItems(ids, await loadEntryBases(session.caches.entryBases, ids));
	},
	label: (item) => {
		const data = item.data as ArticleItemData | undefined;
		return data === undefined ? item.key : `${data.articles.join('/')} ${data.written}`;
	},
	question: ArticleQuestion
};
