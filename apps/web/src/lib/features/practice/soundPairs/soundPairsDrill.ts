// The sound-pair drill (drill id `sound-pairs`; docs/contracts/drills/README.md, "Sound pairs"): a word is played
// with no text and the learner picks it among two or three words that differ only in one sound (Korean 불 · 뿔 · 풀,
// German Miete · Mitte, Spanish pero · perro). Its items are the contrasts of the language's data (soundPairs/<lang>.json),
// not the learner's cards: every contrast is a candidate from the start. Right is Good, wrong Again (mode `hear`).

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import type { DrillDef, DrillItem } from '../types';
import { loadSoundPairs } from './data';
import { SOUND_PAIRS_DRILL, soundPairItems, type SoundPairItemData } from './items';
import SoundPairQuestion from './SoundPairQuestion.svelte';

export const soundPairsDrill: DrillDef = {
	id: SOUND_PAIRS_DRILL,
	icon: 'sound',
	get title() {
		return t('practice.soundPairs.title');
	},
	get description() {
		return t('practice.soundPairs.description');
	},
	appliesTo: drillAppliesTo(SOUND_PAIRS_DRILL),
	items: async ({ workspace, history }): Promise<DrillItem[]> => {
		const data = await loadSoundPairs(workspace.language);
		return data === null ? [] : soundPairItems(data, history.drillAnswers ?? [], workspace.language);
	},
	// The contrast's sounds (ㅂ · ㅃ · ㅍ): the notebook names an item by its label, which must not give away a word.
	label: (item) => (item.data as SoundPairItemData | undefined)?.name ?? item.key,
	question: SoundPairQuestion
};
