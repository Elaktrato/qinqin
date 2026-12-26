// The verb-form drill (drill id `verb-forms`, #746): a European Portuguese verb the learner studies, with its meaning,
// a tense (present, preterite, imperfect) and a person (eu ___, tu ___ …), and the tense's forms to choose from. Right
// is Good, wrong Again (mode `choose`). The items are verb × tense × person (verbForms/items.ts), read with the entry
// bases' conjugation tables; the drill data (grammarData/pt.json) gives the tenses, the person cues and the verbs left
// out. A Spanish verb (#207) is asked the same way with the six persons of Spain (grammarData/es.json).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadRomanceDrillData } from '../grammarData/romance';
import type { DrillDef, DrillItem } from '../types';
import VerbFormQuestion from './VerbFormQuestion.svelte';
import { VERB_FORMS_DRILL, verbFormItems, type VerbFormItemData } from './items';

export const verbFormsDrill: DrillDef = {
	id: VERB_FORMS_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.verbForms.title');
	},
	get description() {
		return t('practice.verbForms.description');
	},
	// A Spanish, Italian or French workspace's description names its own persons and tenses (#207, Italian plan I6).
	describe: (language) => {
		switch (primaryLanguage(language)) {
			case 'es':
				return t('practice.verbForms.descriptionEs');
			case 'it':
				return t('practice.verbForms.descriptionIt');
			case 'fr':
				return t('practice.verbForms.descriptionFr');
			default:
				return t('practice.verbForms.description');
		}
	},
	appliesTo: drillAppliesTo(VERB_FORMS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadRomanceDrillData(workspace.language);
		if (data === null) return [];
		return verbFormItems(ids, await loadEntryBases(session.caches.entryBases, ids), data);
	},
	// The verb and the form asked (falar → falaste).
	label: (item) => {
		const data = item.data as VerbFormItemData | undefined;
		return data === undefined ? item.key : `${data.written} → ${data.answer}`;
	},
	question: VerbFormQuestion
};
