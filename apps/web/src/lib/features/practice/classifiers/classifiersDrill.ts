// The Malay counting-word drill (drill id `classifiers`): a noun the learner studies, counted with a number (tiga ___
// kucing), and four counting words (penjodoh bilangan: orang, ekor, buah, biji, helai …) to choose from. Right is Good,
// wrong Again (mode `choose`). The counting words and the nouns they count are the drill data's (grammarData/ms.json);
// the nouns are the workspace's studied cards that it lists (classifiers/items.ts).

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadMalayDrills } from '../grammarData/malay';
import type { DrillDef, DrillItem } from '../types';
import ClassifierQuestion from './ClassifierQuestion.svelte';
import { CLASSIFIERS_DRILL, classifierItems, type ClassifierItemData } from './items';

export const classifiersDrill: DrillDef = {
	id: CLASSIFIERS_DRILL,
	icon: 'contents',
	get title() {
		return t('practice.classifiers.title');
	},
	get description() {
		return t('practice.classifiers.description');
	},
	appliesTo: drillAppliesTo(CLASSIFIERS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadMalayDrills(workspace.language);
		if (data === null) return [];
		return classifierItems(ids, await loadEntryBases(session.caches.entryBases, ids), data);
	},
	// The noun with its counting word (kucing · ekor).
	label: (item) => {
		const data = item.data as ClassifierItemData | undefined;
		return data === undefined ? item.key : `${data.noun} · ${data.answer}`;
	},
	question: ClassifierQuestion
};
