// The German case drill (drill id `cases`): a German noun the learner studies, in a short sentence with a gap for its
// definite article (Was ist mit ___ Hund los?, Ich bin wegen ___ Hauses hier), and the six articles der, die, das,
// den, dem, des to choose from. Right is Good, wrong Again (mode `choose`). The items are noun × case (cases/items.ts),
// read with the entry bases; the frames are the German drill data's (grammarData/de.json).

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadGermanDrillData } from '../grammarData/german';
import type { DrillDef, DrillItem } from '../types';
import CasesQuestion from './CasesQuestion.svelte';
import { CASES_DRILL, casesItems, type CasesItemData } from './items';

export const casesDrill: DrillDef = {
	id: CASES_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.cases.title');
	},
	get description() {
		return t('practice.cases.description');
	},
	appliesTo: drillAppliesTo(CASES_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadGermanDrillData(workspace.language);
		if (data === null) return [];
		const bases = await loadEntryBases(session.caches.entryBases, ids);
		return casesItems(ids, bases, data, history.drillAnswers ?? []);
	},
	// The article and the noun's form asked (dem Hund).
	label: (item) => {
		const data = item.data as CasesItemData | undefined;
		return data === undefined ? item.key : `${data.answer} ${data.form}`;
	},
	question: CasesQuestion
};
