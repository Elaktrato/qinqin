// The word-order drill (drill id `word-order`): a German sentence's translation and its blocks shuffled (Morgen ·
// fahre · ich · nach Berlin); the learner taps them into order, the verb second, at the end after weil and dass, the
// infinitive and the participle last. Right is Good, wrong Again (mode `order`). The sentences are the German drill
// data's (grammarData/de.json), not the learner's cards: every sentence is a candidate from the start.

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { loadGermanDrillData } from '../grammarData/german';
import type { DrillDef, DrillItem } from '../types';
import WordOrderQuestion from './WordOrderQuestion.svelte';
import { WORD_ORDER_DRILL, wordOrderItems, type WordOrderItemData } from './items';

export const wordOrderDrill: DrillDef = {
	id: WORD_ORDER_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.wordOrder.title');
	},
	get description() {
		return t('practice.wordOrder.description');
	},
	appliesTo: drillAppliesTo(WORD_ORDER_DRILL),
	items: async ({ workspace, history }): Promise<DrillItem[]> => {
		const data = await loadGermanDrillData(workspace.language);
		return data === null ? [] : wordOrderItems(data.wordOrder, history.drillAnswers ?? []);
	},
	label: (item) => (item.data as WordOrderItemData | undefined)?.sentence ?? item.key,
	question: WordOrderQuestion
};
