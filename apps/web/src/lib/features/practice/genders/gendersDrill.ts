// The gender drill (drill id `genders`, #722): a Russian noun the learner studies, with its stress and meaning, and
// masculine, feminine and neuter to choose from. Right is Good, wrong Again (mode `choose`). The nouns are the
// workspace's studied cards whose entry's grammar attr gives one gender (genders/items.ts), read with the entry bases;
// the drill data's skip list leaves out numerals and other words tagged as nouns.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadDrillData, NO_SKIPS } from '../grammarData/drillData';
import type { DrillDef, DrillItem } from '../types';
import GenderQuestion from './GenderQuestion.svelte';
import { GENDERS_DRILL, genderItems, type GenderItemData } from './items';

export const gendersDrill: DrillDef = {
	id: GENDERS_DRILL,
	icon: 'contents',
	get title() {
		return t('practice.genders.title');
	},
	get description() {
		return t('practice.genders.description');
	},
	appliesTo: drillAppliesTo(GENDERS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadDrillData(workspace.language);
		return genderItems(ids, await loadEntryBases(session.caches.entryBases, ids), data ?? NO_SKIPS);
	},
	label: (item) => (item.data as GenderItemData | undefined)?.written ?? item.key,
	question: GenderQuestion
};
