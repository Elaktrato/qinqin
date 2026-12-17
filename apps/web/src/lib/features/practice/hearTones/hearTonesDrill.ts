// The hear-the-tones drill (contract 192, drill id `hear-tones`): a Mandarin two-syllable word is played with no
// characters and no pinyin, and the learner marks both tones. Its items are the tone-pair drill's, the 20 pairs of
// citation tones (`3-4`, docs/contracts/tones/pairs.json), with the same words (the learner's decks, then the HSK
// list) and the same verdict; each pair has its own schedule here, apart from the tone pairs read on the page.

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { loadPairItems, type PairItemData } from '../tonePairs/words';
import type { DrillDef } from '../types';
import HearTonesQuestion from './HearTonesQuestion.svelte';

export const HEAR_TONES_DRILL = 'hear-tones';

export const hearTonesDrill: DrillDef = {
	id: HEAR_TONES_DRILL,
	icon: 'sound',
	get title() {
		return t('practice.hearTones.title');
	},
	get description() {
		return t('practice.hearTones.description');
	},
	appliesTo: drillAppliesTo(HEAR_TONES_DRILL),
	items: ({ session, workspace, history }) =>
		loadPairItems(session, workspace.language, history.cards, history.drillAnswers ?? [], HEAR_TONES_DRILL),
	// The word asked and its pair by tone numbers, shown in the round's summary once it is answered.
	label: (item) => {
		const data = item.data as PairItemData | undefined;
		const word = data?.words[data.next];
		return word === undefined ? item.key : t('practice.tonePairs.label', { word: word.written, pair: item.key });
	},
	question: HearTonesQuestion
};
