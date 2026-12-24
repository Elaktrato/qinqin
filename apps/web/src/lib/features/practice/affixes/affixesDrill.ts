// The Malay prefix drill (drill id `affixes`): a verb root the learner studies, with its meaning, in a short sentence
// with a gap, and four forms to fill it with: meN- with its sound change (membaca, menulis, menyapu, mengambil), di-
// for the passive, ber- and others. Right is Good, wrong Again (mode `choose`). The sentences are the drill data's
// (grammarData/ms.json); the roots are the workspace's studied cards that it lists (affixes/items.ts).

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadMalayDrills } from '../grammarData/malay';
import type { DrillDef, DrillItem } from '../types';
import AffixQuestion from './AffixQuestion.svelte';
import { AFFIXES_DRILL, affixItems, type AffixItemData } from './items';

export const affixesDrill: DrillDef = {
	id: AFFIXES_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.affixes.title');
	},
	get description() {
		return t('practice.affixes.description');
	},
	appliesTo: drillAppliesTo(AFFIXES_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadMalayDrills(workspace.language);
		if (data === null) return [];
		return affixItems(ids, await loadEntryBases(session.caches.entryBases, ids), data);
	},
	// The root and the form asked (baca → dibaca).
	label: (item) => {
		const data = item.data as AffixItemData | undefined;
		return data === undefined ? item.key : `${data.root} → ${data.answer}`;
	},
	question: AffixQuestion
};
