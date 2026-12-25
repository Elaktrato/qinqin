// The name of a tense of a conjugation table in the interface language, as the study language's grammar names it: the
// word page's tables (EntryInflection.svelte) and the conjugation drill (Practice) say the same. Literal keys, so the
// catalogue lint sees each one.

import { primaryLanguage } from '#lib/languages/primary.ts';
import { t } from '#lib/i18n/index.ts';
import type { Tense } from './inflection';

const TENSE_LABEL: Record<Tense, () => string> = {
	present: () => t('entry.inflection.tense.present'),
	future: () => t('entry.inflection.tense.future'),
	past: () => t('entry.inflection.tense.past'),
	'past-frequentative': () => t('entry.inflection.tense.pastFrequentative'),
	perfect: () => t('entry.inflection.tense.perfect'),
	'subjunctive-ii': () => t('entry.inflection.tense.subjunctive'),
	preterite: () => t('entry.inflection.tense.preterite'),
	imperfect: () => t('entry.inflection.tense.imperfect'),
	pluperfect: () => t('entry.inflection.tense.pluperfect'),
	conditional: () => t('entry.inflection.tense.conditional'),
	'present-subjunctive': () => t('entry.inflection.tense.presentSubjunctive'),
	'imperfect-subjunctive': () => t('entry.inflection.tense.imperfectSubjunctive'),
	'future-subjunctive': () => t('entry.inflection.tense.futureSubjunctive'),
	'personal-infinitive': () => t('entry.inflection.tense.personalInfinitive')
};

// Spanish labels name the tense as Spain's grammar does (#207, Spanish plan S6: pretérito indefinido, not Portugal's
// pretérito perfeito).
const TENSE_LABEL_ES: Partial<Record<Tense, () => string>> = {
	present: () => t('entry.inflection.tense.presentEs'),
	preterite: () => t('entry.inflection.tense.preteriteEs'),
	imperfect: () => t('entry.inflection.tense.imperfectEs'),
	future: () => t('entry.inflection.tense.futureEs'),
	conditional: () => t('entry.inflection.tense.conditionalEs'),
	'present-subjunctive': () => t('entry.inflection.tense.presentSubjunctiveEs'),
	'imperfect-subjunctive': () => t('entry.inflection.tense.imperfectSubjunctiveEs'),
	'future-subjunctive': () => t('entry.inflection.tense.futureSubjunctiveEs')
};

// Italian labels name the tense as Italy's grammar does (Italian plan I6: passato remoto, futuro semplice).
const TENSE_LABEL_IT: Partial<Record<Tense, () => string>> = {
	present: () => t('entry.inflection.tense.presentIt'),
	preterite: () => t('entry.inflection.tense.preteriteIt'),
	imperfect: () => t('entry.inflection.tense.imperfectIt'),
	future: () => t('entry.inflection.tense.futureIt'),
	conditional: () => t('entry.inflection.tense.conditionalIt'),
	'present-subjunctive': () => t('entry.inflection.tense.presentSubjunctiveIt'),
	'imperfect-subjunctive': () => t('entry.inflection.tense.imperfectSubjunctiveIt')
};

// French labels name the tense as France's grammar does: passé simple, futur simple, subjonctif.
const TENSE_LABEL_FR: Partial<Record<Tense, () => string>> = {
	present: () => t('entry.inflection.tense.presentFr'),
	preterite: () => t('entry.inflection.tense.preteriteFr'),
	imperfect: () => t('entry.inflection.tense.imperfectFr'),
	future: () => t('entry.inflection.tense.futureFr'),
	conditional: () => t('entry.inflection.tense.conditionalFr'),
	'present-subjunctive': () => t('entry.inflection.tense.presentSubjunctiveFr'),
	'imperfect-subjunctive': () => t('entry.inflection.tense.imperfectSubjunctiveFr')
};

const OWN_LABELS: Readonly<Record<string, Partial<Record<Tense, () => string>>>> = {
	es: TENSE_LABEL_ES,
	it: TENSE_LABEL_IT,
	fr: TENSE_LABEL_FR
};

/**
 * tenseLabel: a tense's name for a study language. The German simple past keeps its German name (Präteritum), another
 * language's past is just the past; Portuguese names its present and future as Portugal's grammar does (#736).
 */
export function tenseLabel(language: string, tense: Tense): string {
	const primary = primaryLanguage(language);
	const own = OWN_LABELS[primary]?.[tense];
	if (own !== undefined) return own();
	if (tense === 'past' && primary !== 'de') return t('entry.inflection.tense.pastPlain');
	if (primary === 'pt' && tense === 'present') return t('entry.inflection.tense.presentPt');
	if (primary === 'pt' && tense === 'future') return t('entry.inflection.tense.futurePt');
	return TENSE_LABEL[tense]();
}
