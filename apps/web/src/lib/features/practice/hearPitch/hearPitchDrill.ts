// The hear-the-pitch drill (contract 192, drill id `hear-pitch`): a Japanese word is played with no text and the
// learner picks its pitch pattern. Its items are the four kinds (`heiban`, `atamadaka`, `nakadaka`, `odaka`,
// docs/contracts/pitch/patterns.json), each practised with words of that kind from the learner's decks, then the
// installed word list; it needs an installed pitch pack (no words, no items).

import { t } from '#lib/i18n/index.ts';
import { pitchKindName } from '#lib/pitch/lines.ts';
import type { PitchKind } from '#lib/pitch/pitch.ts';
import { drillAppliesTo } from '../applies';
import type { DrillDef } from '../types';
import HearPitchQuestion from './HearPitchQuestion.svelte';
import { HEAR_PITCH_DRILL, loadPitchItems, PITCH_KINDS, type PitchItemData } from './words';

export const hearPitchDrill: DrillDef = {
	id: HEAR_PITCH_DRILL,
	icon: 'sound',
	get title() {
		return t('practice.hearPitch.title');
	},
	get description() {
		return t('practice.hearPitch.description');
	},
	appliesTo: drillAppliesTo(HEAR_PITCH_DRILL),
	items: ({ session, workspace, history }) =>
		loadPitchItems(session, workspace.language, history.cards, history.drillAnswers ?? []),
	// The word asked and its kind, shown in the round's summary once it is answered.
	label: (item) => {
		const data = item.data as PitchItemData | undefined;
		const word = data?.words[data.next];
		const kind = PITCH_KINDS.includes(item.key as PitchKind) ? pitchKindName(item.key as PitchKind) : item.key;
		return word === undefined ? kind : t('practice.hearPitch.label', { word: word.written, kind });
	},
	question: HearPitchQuestion
};
