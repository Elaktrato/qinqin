// The particle drill (drill id `particles`, Korean plan K19): a short Korean frame with a noun and a blank, and the
// subject, topic and object particles to choose from (이/가, 은/는, 을/를). Right is Good, wrong Again (mode `choose`).
// The frames and nouns are the Korean drill data's (grammarData/ko.json), not the learner's cards: every item is a
// candidate from the start.

import { t } from '#lib/i18n/index.ts';
import { drillAppliesTo } from '../applies';
import { loadKoreanDrillData } from '../grammarData/korean';
import type { DrillDef, DrillItem } from '../types';
import ParticleQuestion from './ParticleQuestion.svelte';
import { PARTICLES_DRILL, particleItems, type ParticleItemData } from './items';

export const particlesDrill: DrillDef = {
	id: PARTICLES_DRILL,
	icon: 'sentence',
	get title() {
		return t('practice.particles.title');
	},
	get description() {
		return t('practice.particles.description');
	},
	appliesTo: drillAppliesTo(PARTICLES_DRILL),
	items: async ({ workspace }): Promise<DrillItem[]> => {
		const data = await loadKoreanDrillData(workspace.language);
		return data === null ? [] : particleItems(data);
	},
	label: (item) => {
		const data = item.data as ParticleItemData | undefined;
		return data === undefined ? item.key : `${data.noun}${data.answer}`;
	},
	question: ParticleQuestion
};
