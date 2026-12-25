// The separable-verb drill (drill id `separable-verbs`): a German verb with its meaning (anrufen, to call) and three
// sentences with it, one right (Ich rufe dich morgen an.) and two with the usual mistakes (Ich anrufe dich morgen.),
// in the present, after dass, or in the perfect; inseparable verbs (verstehen) are asked as a contrast. Right is Good,
// wrong Again (mode `choose`). The verbs are the German drill data's (grammarData/de.json); those the learner studies
// come first.

import { loadEntryBases } from '#lib/api/entryBases.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import { loadGermanDrillData } from '../grammarData/german';
import type { DrillDef, DrillItem } from '../types';
import SeparableQuestion from './SeparableQuestion.svelte';
import { SEPARABLE_VERBS_DRILL, separableItems, type SentenceKind, type SeparableItemData } from './items';

const KIND_NAME: Readonly<Record<SentenceKind, MessageKey>> = {
	present: 'practice.separableVerbs.kind.present',
	subordinate: 'practice.separableVerbs.kind.subordinate',
	perfect: 'practice.separableVerbs.kind.perfect'
};

export const separableVerbsDrill: DrillDef = {
	id: SEPARABLE_VERBS_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.separableVerbs.title');
	},
	get description() {
		return t('practice.separableVerbs.description');
	},
	appliesTo: drillAppliesTo(SEPARABLE_VERBS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		const data = await loadGermanDrillData(workspace.language);
		if (data === null) return [];
		const ids = studiedNounIds(history, false);
		const bases = ids.length === 0 ? new Map() : await loadEntryBases(session.caches.entryBases, ids);
		const studied = ids.flatMap((id) => {
			const written = bases.get(id)?.written;
			return written === undefined ? [] : [written];
		});
		return separableItems(data.verbs, studied);
	},
	// The verb and the sentence kind (anrufen · perfect): the label never gives the sentence away.
	label: (item) => {
		const data = item.data as SeparableItemData | undefined;
		return data === undefined ? item.key : `${data.verb} · ${t(KIND_NAME[data.kind])}`;
	},
	question: SeparableQuestion
};
