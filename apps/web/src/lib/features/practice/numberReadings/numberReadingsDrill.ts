// The number drill (drill id `number-readings`, Korean plan K19): a number in digits with a counter (사과 3개, 3층),
// and its reading to choose: native Korean (세 개) or Sino-Korean (삼 층), the native number's form before a counter (세,
// not 셋). Right is Good, wrong Again (mode `choose`). The counters and numbers are the Korean drill data's
// (grammarData/ko.json).

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { loadKoreanDrillData } from '../grammarData/korean';
import type { DrillDef, DrillItem } from '../types';
import NumberQuestion from './NumberQuestion.svelte';
import { NUMBER_READINGS_DRILL, numberItems, type NumberItemData } from './items';

export const numberReadingsDrill: DrillDef = {
	id: NUMBER_READINGS_DRILL,
	icon: 'contents',
	get title() {
		return t('practice.numberReadings.title');
	},
	get description() {
		return t('practice.numberReadings.description');
	},
	appliesTo: drillAppliesTo(NUMBER_READINGS_DRILL),
	items: async ({ workspace }): Promise<DrillItem[]> => {
		const data = await loadKoreanDrillData(workspace.language);
		return data === null ? [] : numberItems(data);
	},
	label: (item) => {
		const data = item.data as NumberItemData | undefined;
		return data === undefined ? item.key : `${data.shown} – ${data.answer}`;
	},
	question: NumberQuestion
};
