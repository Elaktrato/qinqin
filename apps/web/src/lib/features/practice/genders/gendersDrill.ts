// The gender drill (drill id `genders`, #722): a Russian noun the learner studies, with its stress and meaning, and
// masculine, feminine and neuter to choose from. Right is Good, wrong Again (mode `choose`). The nouns are the
// workspace's studied cards whose entry's grammar attr gives one gender (genders/items.ts), read with the entry bases;
// the drill data's skip list leaves out numerals and other words tagged as nouns. A Portuguese noun (#746) is asked by
// its article, o or a (grammarData/pt.json).

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadDrillData, NO_SKIPS } from '../grammarData/drillData';
import { loadPtDrillData, PT_GENDERS, ptSkipped } from '../grammarData/portuguese';
import type { DrillDef, DrillItem } from '../types';
import GenderQuestion from './GenderQuestion.svelte';
import { GENDERS_DRILL, genderItems, russianGenders, type GenderItemData, type GenderOptions } from './items';

/** The gender options of a workspace language: Portuguese's articles, else Russian's genders; null: no items. */
async function optionsOf(language: string): Promise<GenderOptions | null> {
	const pt = await loadPtDrillData(language);
	if (pt !== null) {
		return {
			language: 'pt',
			genders: PT_GENDERS,
			articles: { m: pt.articles.m.singular, f: pt.articles.f.singular },
			skipped: (w, gender) => ptSkipped(pt, GENDERS_DRILL, w, gender)
		};
	}
	if (language.trim().toLowerCase().split(/[-_]/)[0] === 'pt') return null;
	return russianGenders((await loadDrillData(language)) ?? NO_SKIPS);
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
	// A Portuguese workspace's nouns are asked as o or a.
	describe: (language) =>
		language.trim().toLowerCase().split(/[-_]/)[0] === 'pt'
			? t('practice.genders.descriptionPt')
			: t('practice.genders.description'),
	appliesTo: drillAppliesTo(GENDERS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const opts = await optionsOf(workspace.language);
		if (opts === null) return [];
		return genderItems(ids, await loadEntryBases(session.caches.entryBases, ids), opts);
	},
	// The noun, with its article where the language asks by article (o cão).
	label: (item) => {
		const data = item.data as GenderItemData | undefined;
		if (data === undefined) return item.key;
		const article = data.articles[data.gender];
		return article === undefined ? data.written : `${article} ${data.written}`;
	},
	question: GenderQuestion
};
