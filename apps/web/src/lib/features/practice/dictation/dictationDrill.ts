// The sentence dictation drill (drill id `sentence-dictation`, docs/contracts/dictation/): the sentences the learner
// saved (in the reader, a video, a grammar lesson, a conversation) are played; the learner types what they hear. Each
// sentence is an item (its id) with its own schedule; the words missed bring their cards forward
// (docs/contracts/study/sooner.json). The items come from the server; offline the drill has none.

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import type { DrillDef, DrillItem } from '../types';
import { listDictationSentences, type DictationSentence } from './api';
import DictationQuestion from './DictationQuestion.svelte';

export const SENTENCE_DICTATION_DRILL = 'sentence-dictation';

/** The one mode: type the sentence heard. */
export const DICTATION_MODE = 'type';

export interface DictationItemData {
	sentence: DictationSentence;
}

/** dictationItems: one item per saved sentence, keyed by its id, in the order the list gives (newest first). */
export function dictationItems(sentences: readonly DictationSentence[]): DrillItem<DictationItemData>[] {
	return sentences.map((sentence) => ({ key: String(sentence.id), data: { sentence } }));
}

export const sentenceDictationDrill: DrillDef = {
	id: SENTENCE_DICTATION_DRILL,
	icon: 'edit',
	get title() {
		return t('practice.dictation.title');
	},
	get description() {
		return t('practice.dictation.description');
	},
	appliesTo: drillAppliesTo(SENTENCE_DICTATION_DRILL),
	items: async ({ workspace }) => {
		try {
			return dictationItems(await listDictationSentences(workspace.id));
		} catch {
			return [];
		}
	},
	label: (item) => (item.data as DictationItemData | undefined)?.sentence.text ?? item.key,
	question: DictationQuestion
};
