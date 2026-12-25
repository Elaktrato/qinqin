// The name of each registered drill, apart from the drills themselves (drills.ts): Setup and Settings → Features list
// the drills to show or hide without loading their questions, items and words. A drill's builder adds its name here
// (drillNames.test.ts checks every registered drill has one, and that each drill's own title is the same message).

import type { MessageKey } from '#lib/i18n/index.ts';

/** The name of each registered drill, by drill id. */
export const DRILL_NAMES: Readonly<Record<string, MessageKey>> = Object.freeze({
	'tone-pairs': 'practice.tonePairs.title',
	conjugation: 'practice.conjugation.title',
	'measure-words': 'practice.measureWords.title',
	counters: 'practice.counters.title',
	'counter-readings': 'practice.counterReadings.title',
	'look-alikes': 'practice.lookAlikes.title',
	translation: 'practice.translation.title',
	'sentence-dictation': 'practice.dictation.title',
	'hear-tones': 'practice.hearTones.title',
	'hear-pitch': 'practice.hearPitch.title',
	'sound-pairs': 'practice.soundPairs.title',
	'similar-words': 'practice.similarWords.title',
	articles: 'practice.articles.title',
	genders: 'practice.genders.title',
	'aspect-pairs': 'practice.aspectPairs.title',
	'case-endings': 'practice.caseEndings.title',
	plurals: 'practice.plurals.title',
	'verb-forms': 'practice.verbForms.title',
	affixes: 'practice.affixes.title',
	classifiers: 'practice.classifiers.title',
	particles: 'practice.particles.title',
	'polite-forms': 'practice.politeForms.title',
	'number-readings': 'practice.numberReadings.title',
	cases: 'practice.cases.title',
	'adjective-endings': 'practice.adjectiveEndings.title',
	'separable-verbs': 'practice.separableVerbs.title',
	'word-order': 'practice.wordOrder.title',
	collocations: 'practice.collocations.title'
});
