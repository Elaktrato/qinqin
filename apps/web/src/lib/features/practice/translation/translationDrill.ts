// The translation drill (#307, drill id `translation`; docs/contracts/translation/): the prompts the learner got wrong
// in a translation exercise, each an item with its own schedule. Its question is self-graded against the stored model
// translations (mode `recall`); the AI-reviewed exercises themselves are answers of mode `exercise`
// (TranslatePage). The items come from the server's exercise list; offline the drill has none.

import { t } from '#lib/i18n/index.ts';
import type { DrillDef, DrillItem } from '../types';
import { practiceHref } from '../route';
import { listExercises } from './api';
import { TRANSLATION_DRILL, latestByKey, translationCandidates, type Exercise } from './exercise';
import TranslationQuestion from './TranslationQuestion.svelte';

export interface TranslationItemData {
	/** The prompt's latest exercise (its prompt and model translations). */
	exercise: Exercise;
}

const primary = (language: string) => language.trim().toLowerCase().split(/[-_]/)[0];

/** translationItems: the drill's candidates with their latest exercise. */
export function translationItems(exercises: readonly Exercise[]): DrillItem<TranslationItemData>[] {
	const latest = latestByKey(exercises);
	return translationCandidates(exercises).flatMap((key) => {
		const exercise = latest.get(key);
		return exercise ? [{ key, data: { exercise } }] : [];
	});
}

export const translationDrill: DrillDef = {
	id: TRANSLATION_DRILL,
	icon: 'sentence',
	// The row opens the exercise page; the drill's own round of prompts to try again is a row there.
	href: practiceHref({ view: 'translate' }),
	get title() {
		return t('practice.translation.title');
	},
	get description() {
		return t('practice.translation.description');
	},
	appliesTo: (language) => primary(language) === 'zh' || primary(language) === 'ja',
	items: async ({ workspace }) => {
		try {
			return translationItems(await listExercises(workspace.id));
		} catch {
			return [];
		}
	},
	label: (item) => (item.data as TranslationItemData | undefined)?.exercise.prompt.text ?? item.key,
	question: TranslationQuestion
};
