// The verb-form drill (drill id `verb-forms`, #746): a Portuguese verb the learner studies in a short sentence with a
// gap, one sentence per tense and person (the drill data's frames: the present and the preterite, eu, tu, ela, nós,
// eles), and the tense's forms to choose from. Right is Good, wrong Again (mode `choose`). The items are verb × tense ×
// person (verbForms/items.ts), read with the entry bases.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadPtDrillData } from '../grammarData/ptData';
import type { DrillDef, DrillItem } from '../types';
import VerbQuestion from './VerbQuestion.svelte';
import { VERB_FORMS_DRILL, verbItems, type VerbItemData } from './items';

export const verbFormsDrill: DrillDef = {
	id: VERB_FORMS_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.verbForms.title');
	},
	get description() {
		return t('practice.verbForms.description');
	},
	appliesTo: drillAppliesTo(VERB_FORMS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadPtDrillData(workspace.language);
		if (data === null) return [];
		return verbItems(ids, await loadEntryBases(session.caches.entryBases, ids), data);
	},
	// The verb and the form asked (falar → falámos).
	label: (item) => {
		const data = item.data as VerbItemData | undefined;
		return data === undefined ? item.key : `${data.written} → ${data.answer}`;
	},
	question: VerbQuestion
};
