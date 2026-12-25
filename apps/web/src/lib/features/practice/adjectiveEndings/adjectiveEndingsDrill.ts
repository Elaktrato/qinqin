// The adjective-ending drill (drill id `adjective-endings`): a short German sentence with an adjective before a noun
// (Was ist mit einem ___ Freund?, gut) and the adjective with -e, -en, -er, -es and -em to choose from. Right is Good,
// wrong Again (mode `choose`). Its items are the ending slots (adjectiveEndings/items.ts), its words the German drill
// data's phrases (grammarData/de.json), not the learner's cards: every slot is a candidate from the start.

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { loadGermanDrillData } from '../grammarData/german';
import type { DrillDef, DrillItem } from '../types';
import AdjectiveQuestion from './AdjectiveQuestion.svelte';
import { ADJECTIVE_ENDINGS_DRILL, adjectiveItems, type AdjectiveItemData } from './items';

export const adjectiveEndingsDrill: DrillDef = {
	id: ADJECTIVE_ENDINGS_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.adjectiveEndings.title');
	},
	get description() {
		return t('practice.adjectiveEndings.description');
	},
	appliesTo: drillAppliesTo(ADJECTIVE_ENDINGS_DRILL),
	items: async ({ workspace, history }): Promise<DrillItem[]> => {
		const data = await loadGermanDrillData(workspace.language);
		return data === null ? [] : adjectiveItems(data, history.drillAnswers ?? []);
	},
	// The phrase asked (einem guten Freund).
	label: (item) => {
		const data = item.data as AdjectiveItemData | undefined;
		return data === undefined
			? item.key
			: [data.determiner, data.answer, data.form].filter((w) => w !== '').join(' ');
	},
	question: AdjectiveQuestion
};
