// The collocation drill (drill id `collocations`): a typical phrase of a word the learner studies with its partner
// hidden (eine Entscheidung ___, ___电话, 電話を___), and four words to choose from. Right is Good, wrong Again (mode
// `choose`). The phrases and the choices are the server's (POST /api/drills/collocations/words, from the installed
// collocation pack of the language; docs/contracts/collocations/).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { studiedNounIds } from '../counters/items';
import type { DrillDef, DrillItem } from '../types';
import CollocationQuestion from './CollocationQuestion.svelte';
import { COLLOCATIONS_DRILL, collocationItems, loadDrillWords, type CollocationItemData } from './items';

/** A typical phrase with its partner hidden, per language of the collocation packs: the drill's description shows it. */
const COLLOCATION_EXAMPLES: Readonly<Record<string, string>> = {
	de: 'eine Entscheidung ___',
	en: 'make a ___',
	es: 'tomar una ___',
	fr: 'prendre une ___',
	it: 'prendere una ___',
	ja: '電話を___',
	ko: '결정을 ___',
	lt: 'priimti ___',
	pt: 'tomar uma ___',
	ru: 'принять ___',
	zh: '___电话'
};

export const collocationsDrill: DrillDef = {
	id: COLLOCATIONS_DRILL,
	icon: 'contents',
	get title() {
		return t('practice.collocations.title');
	},
	get description() {
		return t('practice.collocations.description', { example: COLLOCATION_EXAMPLES.de });
	},
	// The example phrase is in the workspace's language (learner test 2026-12-29: a Chinese learner read
	// "eine Entscheidung ___").
	describe: (language) =>
		t('practice.collocations.description', {
			example: COLLOCATION_EXAMPLES[primaryLanguage(language)] ?? COLLOCATION_EXAMPLES.de
		}),
	appliesTo: drillAppliesTo(COLLOCATIONS_DRILL),
	items: async ({ session, workspace, history }): Promise<DrillItem[]> => {
		// CC-CEDICT keeps a one-hanzi word (打) as a character entry: character cards count for Chinese.
		const ids = studiedNounIds(history, primaryLanguage(workspace.language) === 'zh');
		if (ids.length === 0) return [];
		return collocationItems(await loadDrillWords(session.deps.api, ids));
	},
	// The phrase whole (eine Entscheidung treffen).
	label: (item) => (item.data as CollocationItemData | undefined)?.phrase ?? item.key,
	question: CollocationQuestion
};
