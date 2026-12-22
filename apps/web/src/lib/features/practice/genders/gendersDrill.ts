// The gender drill (drill id `genders`, #722, #746): a noun the learner studies, with its meaning (and a Russian noun's
// stress), and its language's genders to choose from: Russian's masculine, feminine and neuter by name, Portuguese's
// o and a. Right is Good, wrong Again (mode `choose`). The nouns are the workspace's studied cards whose entry's
// grammar attr gives one gender (genders/items.ts), read with the entry bases; the drill data's skip lists leave out
// numerals and other words tagged as nouns. A Portuguese workspace without its drill data has no items.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadDrillData, NO_SKIPS } from '../grammarData/drillData';
import { loadPtDrillData } from '../grammarData/ptData';
import type { DrillDef, DrillItem } from '../types';
import GenderQuestion from './GenderQuestion.svelte';
import {
	GENDERS_DRILL,
	genderItems,
	portugueseGenderRules,
	russianGenderRules,
	type GenderItemData,
	type GenderRules
} from './items';

const primary = (language: string) => language.trim().toLowerCase().split(/[-_]/)[0];

/**
 * The languages whose drill data asks their genders otherwise than by the three names (data per study language, as
 * the drill data files): how to read their rules (null when the data is missing) and the drill's description.
 */
const BY_LANGUAGE: Readonly<
	Record<string, { rules: (language: string) => Promise<GenderRules | null>; description: () => string }>
> = {
	pt: {
		rules: async (language) => {
			const data = await loadPtDrillData(language);
			return data === null ? null : portugueseGenderRules(data);
		},
		description: () => t('practice.genders.descriptionPt')
	}
};

/** The drill's rules for a workspace language: its own, else the three genders by name and Russian's skip lists. */
async function rulesOf(language: string): Promise<GenderRules | null> {
	const own = BY_LANGUAGE[primary(language)];
	if (own !== undefined) return own.rules(language);
	return russianGenderRules((await loadDrillData(language)) ?? NO_SKIPS);
}

export const gendersDrill: DrillDef = {
	id: GENDERS_DRILL,
	icon: 'contents',
	get title() {
		return t('practice.genders.title');
	},
	get description() {
		return t('practice.genders.description');
	},
	// Portuguese's genders are asked as o or a.
	describe: (language) => BY_LANGUAGE[primary(language)]?.description() ?? t('practice.genders.description'),
	appliesTo: drillAppliesTo(GENDERS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const rules = await rulesOf(workspace.language);
		if (rules === null) return [];
		return genderItems(ids, await loadEntryBases(session.caches.entryBases, ids), rules);
	},
	label: (item) => (item.data as GenderItemData | undefined)?.written ?? item.key,
	question: GenderQuestion
};
