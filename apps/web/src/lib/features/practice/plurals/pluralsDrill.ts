// The plural drill (drill id `plurals`, #746): a Portuguese noun the learner studies whose plural is not its singular
// and -s, or that ends in -ão, with its meaning, and its plural among the wrong plurals of its ending's rules. Right is
// Good, wrong Again (mode `choose`). The items come from the workspace's studied cards (plurals/items.ts), read with
// the entry bases; the drill data's skip lists leave out words tagged as nouns that a learner meets as other words.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadPtDrillData } from '../grammarData/ptData';
import type { DrillDef, DrillItem } from '../types';
import PluralQuestion from './PluralQuestion.svelte';
import { PLURALS_DRILL, pluralItems, type PluralItemData } from './items';

export const pluralsDrill: DrillDef = {
	id: PLURALS_DRILL,
	icon: 'copy',
	get title() {
		return t('practice.plurals.title');
	},
	get description() {
		return t('practice.plurals.description');
	},
	appliesTo: drillAppliesTo(PLURALS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadPtDrillData(workspace.language);
		if (data === null) return [];
		return pluralItems(ids, await loadEntryBases(session.caches.entryBases, ids), data);
	},
	// The noun and its plural (cão → cães).
	label: (item) => {
		const data = item.data as PluralItemData | undefined;
		return data === undefined ? item.key : `${data.written} → ${data.answer}`;
	},
	question: PluralQuestion
};
