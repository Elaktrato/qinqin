// The plural drill (drill id `plurals`, #746): a European Portuguese noun the learner studies, ending in -ão, -l or -m,
// with its article and meaning, the plural article and a gap (os ___), and three or four plurals to choose from. Right
// is Good, wrong Again (mode `choose`). The nouns are the workspace's studied cards (plurals/items.ts), read with the
// entry bases; the drill data (grammarData/pt.json) gives the articles and the words left out. A Spanish noun (#207)
// is asked the same way, the plural article los or las before the gap (grammarData/es.json), and a German noun with
// die before the gap, its plural from its article line (plurals/german.ts, grammarData/de.json).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadRomanceDrillData } from '../grammarData/romance';
import { loadGermanDrillData } from '../grammarData/german';
import { germanPluralItems } from './german';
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
	describe: (language) => {
		const primary = primaryLanguage(language);
		if (primary === 'es') return t('practice.plurals.descriptionEs');
		if (primary === 'it') return t('practice.plurals.descriptionIt');
		if (primary === 'fr') return t('practice.plurals.descriptionFr');
		return primary === 'de' ? t('practice.plurals.descriptionDe') : t('practice.plurals.description');
	},
	appliesTo: drillAppliesTo(PLURALS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const ids = studiedNounIds(history, false);
		if (ids.length === 0) return [];
		if (primaryLanguage(workspace.language) === 'de') {
			const german = await loadGermanDrillData(workspace.language);
			if (german === null) return [];
			return germanPluralItems(ids, await loadEntryBases(session.caches.entryBases, ids), german);
		}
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
