// The gender drill (drill id `genders`, #722): a Russian noun the learner studies, with its stress and meaning, and
// masculine, feminine and neuter to choose from. Right is Good, wrong Again (mode `choose`). The nouns are the
// workspace's studied cards whose entry's grammar attr gives one gender (genders/items.ts), read with the entry bases;
// the drill data's skip list leaves out numerals and other words tagged as nouns. A Portuguese noun (#746) is asked by
// its article, o or a (grammarData/pt.json), a Spanish one (#207) by el or la (grammarData/es.json; a feminine noun
// that takes el, el agua, is never asked, nor a person noun whose feminine is the word itself, el or la cliente); an
// Italian one (Italian plan I6) by il or la, lo or la, or un or un' where both definite articles are l'; a French one by le
// or la, or un or une before a vowel or an h (grammarData/frenchArticles.ts).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadDrillData, NO_SKIPS } from '../grammarData/drillData';
import {
	isRomanceDrillLanguage,
	loadRomanceDrillData,
	ROMANCE_GENDERS,
	romanceSkipped,
	takesBothArticles,
	takesMasculineArticle
} from '../grammarData/romance';
import { withArticle } from '../grammarData/italianArticles';
import type { DrillDef, DrillItem } from '../types';
import GenderQuestion from './GenderQuestion.svelte';
import { GENDERS_DRILL, genderItems, russianGenders, type GenderItemData, type GenderOptions } from './items';

/** The gender options of a workspace language: Portuguese's or Spanish's articles, else Russian's genders; null: no items. */
async function optionsOf(language: string): Promise<GenderOptions | null> {
	const romance = await loadRomanceDrillData(language);
	if (romance !== null) {
		return {
			language: romance.language,
			genders: ROMANCE_GENDERS,
			articles: { m: romance.articles.m.singular, f: romance.articles.f.singular },
			...(romance.genderArticlesOf ? { articlesOf: romance.genderArticlesOf } : {}),
			skipped: (w, gender, base) =>
				romanceSkipped(romance, GENDERS_DRILL, w, gender) ||
				romance.articleUnsure?.(w) === true ||
				takesMasculineArticle(romance, gender, base) ||
				takesBothArticles(romance, gender, base)
		};
	}
	if (isRomanceDrillLanguage(language)) return null;
	return russianGenders((await loadDrillData(language)) ?? NO_SKIPS);
}

/** The description of a workspace language whose nouns are asked by their article. */
function describeGenders(language: string): string {
	switch (primaryLanguage(language)) {
		case 'pt':
			return t('practice.genders.descriptionPt');
		case 'es':
			return t('practice.genders.descriptionEs');
		case 'it':
			return t('practice.genders.descriptionIt');
		case 'fr':
			return t('practice.genders.descriptionFr');
		default:
			return t('practice.genders.description');
	}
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
	// A Portuguese, Spanish, Italian or French workspace's nouns are asked as o or a, el or la, il or la, le or la.
	describe: describeGenders,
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
		return article === undefined ? data.written : withArticle(article, data.written);
	},
	question: GenderQuestion
};
