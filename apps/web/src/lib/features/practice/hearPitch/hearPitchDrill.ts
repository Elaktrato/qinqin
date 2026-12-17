// The hear-the-pitch drill (contract 192, drill id `hear-pitch`): a Japanese word is played with no text and the
// learner picks its pitch pattern. Its items are the four kinds (`heiban`, `atamadaka`, `nakadaka`, `odaka`,
// docs/contracts/pitch/patterns.json), each practised with words of that kind from the learner's decks, then the
// installed word list; it needs an installed pitch pack (no words, no items).

import { t } from '#lib/i18n/index.ts';
import type { PitchKind } from '#lib/pitch/pitch.ts';
import { drillAppliesTo } from '../applies';
import type { DrillDef } from '../types';
import HearPitchQuestion from './HearPitchQuestion.svelte';
import { HEAR_PITCH_DRILL, loadPitchItems } from './words';

/** The kinds' Japanese names (an item's label is study-language text). */
const KIND_NAMES: Readonly<Record<PitchKind, string>> = {
	heiban: '平板型',
	atamadaka: '頭高型',
	nakadaka: '中高型',
	odaka: '尾高型'
};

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
	// The kind alone, in Japanese (the notebook marks an item's name as the study language): the notebook names an item
	// by the word it asks next, which a listening drill must not show.
	label: (item) => KIND_NAMES[item.key as PitchKind] ?? item.key,
	question: HearPitchQuestion
};
