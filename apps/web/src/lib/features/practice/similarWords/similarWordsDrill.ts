// The similar-words drill (drill id `similar-words`; docs/contracts/drills/README.md, "Similar words"): a sentence
// with a gap and two to four words of a similar meaning that learners mix up (知道 · 认识, wissen · kennen,
// ser · estar); only one fits. Then the group is shown side by side, with a note on when to use which. Its items are
// the groups of the language's data (similarWords/<lang>.json), not the learner's cards: every group is a candidate
// from the start, and a group answered wrong comes back sooner. Right is Good, wrong Again (mode `choose`).

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import type { DrillDef, DrillItem } from '../types';
import { loadSimilarWords } from './data';
import { SIMILAR_WORDS_DRILL, similarItems, type SimilarItemData } from './items';
import SimilarWordsQuestion from './SimilarWordsQuestion.svelte';

export const similarWordsDrill: DrillDef = {
	id: SIMILAR_WORDS_DRILL,
	icon: 'words',
	get title() {
		return t('practice.similarWords.title');
	},
	get description() {
		return t('practice.similarWords.description');
	},
	appliesTo: drillAppliesTo(SIMILAR_WORDS_DRILL),
	items: async ({ workspace, history }): Promise<DrillItem[]> => {
		const data = await loadSimilarWords(workspace.language);
		return data === null ? [] : similarItems(data, history.drillAnswers ?? [], workspace.language);
	},
	// The group's words (wissen · kennen): every one is a choice, so the label gives nothing away.
	label: (item) => (item.data as SimilarItemData | undefined)?.name ?? item.key,
	question: SimilarWordsQuestion
};
