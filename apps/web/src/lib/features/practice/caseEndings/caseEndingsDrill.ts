// The case-ending drill (drill id `case-endings`, #722): a Russian noun the learner studies in a short sentence with a
// gap, one sentence per case (the drill data's frames), and the noun's singular forms to choose from. Right is Good,
// wrong Again (mode `choose`). The items are noun × case (caseEndings/items.ts), read with the entry bases.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { stripStress } from '#lib/languages/stress.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadDrillData } from '../grammarData/drillData';
import type { DrillDef, DrillItem } from '../types';
import CaseQuestion from './CaseQuestion.svelte';
import { CASE_ENDINGS_DRILL, caseItems, type CaseItemData } from './items';

export const caseEndingsDrill: DrillDef = {
	id: CASE_ENDINGS_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.caseEndings.title');
	},
	get description() {
		return t('practice.caseEndings.description');
	},
	appliesTo: drillAppliesTo(CASE_ENDINGS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadDrillData(workspace.language);
		if (data === null) return [];
		return caseItems(ids, await loadEntryBases(session.caches.entryBases, ids), data);
	},
	// The noun and the form asked (кни́ги), no stress.
	label: (item) => {
		const data = item.data as CaseItemData | undefined;
		return data === undefined ? item.key : `${data.written} → ${stripStress(data.answer)}`;
	},
	question: CaseQuestion
};
