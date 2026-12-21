// The aspect-pair drill (drill id `aspect-pairs`, #722): a Russian verb the learner studies, with its stress and
// meaning, and four verbs of the other aspect to pick its partner from. Right is Good, wrong Again (mode `choose`). The
// verbs are the workspace's studied cards that the drill data lists in a pair (aspectPairs/items.ts), read with the
// entry bases.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { stripStress } from '#lib/languages/stress.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadDrillData } from '../grammarData/drillData';
import type { DrillDef, DrillItem } from '../types';
import AspectQuestion from './AspectQuestion.svelte';
import { ASPECT_PAIRS_DRILL, aspectItems, type AspectItemData } from './items';

export const aspectPairsDrill: DrillDef = {
	id: ASPECT_PAIRS_DRILL,
	icon: 'repeat',
	get title() {
		return t('practice.aspectPairs.title');
	},
	get description() {
		return t('practice.aspectPairs.description');
	},
	appliesTo: drillAppliesTo(ASPECT_PAIRS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadDrillData(workspace.language);
		if (data === null) return [];
		return aspectItems(ids, await loadEntryBases(session.caches.entryBases, ids), data);
	},
	label: (item) => {
		const data = item.data as AspectItemData | undefined;
		return data === undefined ? item.key : `${data.written} – ${stripStress(data.answer)}`;
	},
	question: AspectQuestion
};
