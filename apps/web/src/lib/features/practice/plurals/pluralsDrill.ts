// The plural drill (drill id `plurals`, #746): a European Portuguese noun the learner studies, ending in -ão, -l or -m,
// with its article and meaning, the plural article and a gap (os ___), and three or four plurals to choose from. Right
// is Good, wrong Again (mode `choose`). The nouns are the workspace's studied cards (plurals/items.ts), read with the
// entry bases; the drill data (grammarData/pt.json) gives the articles and the words left out. A Spanish noun (#207)
// is asked the same way, the plural article los or las before the gap (grammarData/es.json).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadRomanceDrillData } from '../grammarData/romance';
import type { DrillDef, DrillItem } from '../types';
import PluralQuestion from './PluralQuestion.svelte';
import { PLURALS_DRILL, pluralItems, type PluralItemData } from './items';

export const pluralsDrill: DrillDef = {
	id: PLURALS_DRILL,
	icon: 'contents',
	get title() {
		return t('practice.plurals.title');
	},
	get description() {
		return t('practice.plurals.description');
	},
	// A Spanish workspace's description names its own endings, persons and tenses (#207).
	describe: (language) =>
		primaryLanguage(language) === 'es' ? t('practice.plurals.descriptionEs') : t('practice.plurals.description'),
	appliesTo: drillAppliesTo(PLURALS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		const data = await loadRomanceDrillData(workspace.language);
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
