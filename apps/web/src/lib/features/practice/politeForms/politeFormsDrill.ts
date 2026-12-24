// The polite-form drill (drill id `polite-forms`, Korean plan K19): a Korean verb or adjective in its dictionary form
// and a tense, and its polite present or past (해요체) to choose among the mistakes its class invites. Right is Good,
// wrong Again (mode `choose`). The verbs are the Korean drill data's (grammarData/ko.json), not the learner's cards.

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { loadKoreanDrillData } from '../grammarData/korean';
import type { DrillDef, DrillItem } from '../types';
import PoliteFormQuestion from './PoliteFormQuestion.svelte';
import { POLITE_FORMS_DRILL, politeFormItems, type PoliteFormItemData } from './items';

export const politeFormsDrill: DrillDef = {
	id: POLITE_FORMS_DRILL,
	icon: 'repeat',
	get title() {
		return t('practice.politeForms.title');
	},
	get description() {
		return t('practice.politeForms.description');
	},
	appliesTo: drillAppliesTo(POLITE_FORMS_DRILL),
	items: async ({ workspace }): Promise<DrillItem[]> => {
		const data = await loadKoreanDrillData(workspace.language);
		return data === null ? [] : politeFormItems(data);
	},
	label: (item) => {
		const data = item.data as PoliteFormItemData | undefined;
		return data === undefined ? item.key : `${data.verb} – ${data.answer}`;
	},
	question: PoliteFormQuestion
};
