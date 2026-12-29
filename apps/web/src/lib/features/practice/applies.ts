// Which language each drill applies to, apart from the drills themselves (drills.ts): the navigation shows Practice
// only while a drill applies (lib/features/index.ts), and the frame reads that on every page, so it must not load the
// drills' questions, items and words. Each drill's definition takes its `appliesTo` from here (a test checks it).

import { primaryLanguage } from '#lib/languages/primary.ts';
import { hasConjugationSettings } from '#lib/exercises/conjugationSettings.ts';
import { hasToneSettings } from '#lib/exercises/toneSettings.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { DRILL_IDS } from '#lib/studycore/drills.ts';

const japanese = (language: string) => language === 'ja';
// A language with a profile of its own (not the fallback): the segmenter and the voices know it.
const profiled = (language: string) => profileOf(language).code !== '*';
const chineseOrJapanese = (language: string) =>
	primaryLanguage(language) === 'zh' || primaryLanguage(language) === 'ja';
// Translation exercises: the languages the AI review is written for (the profile's `translation`).
const translated = (language: string) => profileOf(language).translation;

/** The primary languages with sound-pair data (the files in soundPairs/). */
export const SOUND_PAIR_LANGUAGES: readonly string[] = ['de', 'es', 'ja', 'ko', 'pt', 'ru'];

/** The languages with similar-word data (similarWords/data.ts, SIMILAR_WORD_FILES; a test checks the two lists match). */
export const SIMILAR_WORD_LANGUAGES: readonly string[] = ['de', 'en', 'es', 'ja', 'ko', 'lt', 'ms', 'pt', 'ru', 'zh'];
/** The primary languages with a bundled collocation pack (server/tools/collocationpacks). */
export const COLLOCATION_LANGUAGES: readonly string[] = [
	'de',
	'en',
	'es',
	'fr',
	'it',
	'ja',
	'ko',
	'lt',
	'pt',
	'ru',
	'zh'
];

/** The sample drill's id: the test harness, offered only behind the developer flag (drills.ts). */
export const SAMPLE_DRILL = 'sample';

/** The languages of each drill, by drill id (the registered ones and the sample harness). */
export const DRILL_LANGUAGES: Readonly<Record<string, (language: string) => boolean>> = Object.freeze({
	'tone-pairs': hasToneSettings,
	// Japanese (the server conjugates), Korean (by rule) and the languages whose verbs have conjugation tables (de, es,
	// pt, ru, lt, it, fr).
	conjugation: hasConjugationSettings,
	// The Chinese languages (zh, zh-Hant): the languages with tones, as the tone settings.
	'measure-words': hasToneSettings,
	counters: japanese,
	'counter-readings': japanese,
	'look-alikes': chineseOrJapanese,
	translation: translated,
	'sentence-dictation': profiled,
	// Tones are Mandarin's (as the tone pairs); the pitch accent is Japanese.
	'hear-tones': hasToneSettings,
	'hear-pitch': japanese,
	// The languages with sound-pair data (soundPairs/data.ts, SOUND_PAIR_FILES; a test checks the two lists match).
	'sound-pairs': (language: string) => SOUND_PAIR_LANGUAGES.includes(primaryLanguage(language)),
	// The languages with similar-word data (similarWords/data.ts, SIMILAR_WORD_FILES).
	'similar-words': (language: string) => SIMILAR_WORD_LANGUAGES.includes(primaryLanguage(language)),
	// The gender of a noun from its article line (the profile's gender aid: German's dictionary gives the article).
	articles: (language: string) => profileOf(language).genderAid === 'article',
	// The gender of a noun from its entry's grammar attr, where the profile lists the drill (Russian's ru-words, #722;
	// Portuguese's pt-words by its article o or a, #746; Spanish's es-words by el or la, #207).
	genders: (language: string) => profileOf(language).grammarDrills.includes('genders'),
	// The grammar drills with data of their own, as the profile names them (Russian, #722).
	'aspect-pairs': (language: string) => profileOf(language).grammarDrills.includes('aspect-pairs'),
	'case-endings': (language: string) => profileOf(language).grammarDrills.includes('case-endings'),
	// European Portuguese's plurals of -ão, -l and -m and its verb forms (#746); Spanish's plurals that change a letter
	// or an accent and its verb forms with vosotros (#207); German's plurals from the article line.
	plurals: (language: string) => profileOf(language).grammarDrills.includes('plurals'),
	'verb-forms': (language: string) => profileOf(language).grammarDrills.includes('verb-forms'),
	// Malay's verb prefixes (meN-, di-, ber-) in a sentence and its counting words (orang, ekor, buah …).
	affixes: (language: string) => profileOf(language).grammarDrills.includes('affixes'),
	classifiers: (language: string) => profileOf(language).grammarDrills.includes('classifiers'),
	// Korean's particles, polite forms and number readings, from its own drill data (#209).
	particles: (language: string) => profileOf(language).grammarDrills.includes('particles'),
	'polite-forms': (language: string) => profileOf(language).grammarDrills.includes('polite-forms'),
	'number-readings': (language: string) => profileOf(language).grammarDrills.includes('number-readings'),
	// German's cases, adjective endings, separable verbs and word order, from its own drill data (and plurals above).
	cases: (language: string) => profileOf(language).grammarDrills.includes('cases'),
	'adjective-endings': (language: string) => profileOf(language).grammarDrills.includes('adjective-endings'),
	'separable-verbs': (language: string) => profileOf(language).grammarDrills.includes('separable-verbs'),
	'word-order': (language: string) => profileOf(language).grammarDrills.includes('word-order'),
	// The languages with a bundled collocation pack (<code>-collocations; docs/contracts/collocations/).
	collocations: (language: string) => COLLOCATION_LANGUAGES.includes(primaryLanguage(language)),
	[SAMPLE_DRILL]: () => true
});

/** drillAppliesTo: the language rule of a drill id; a drill without one is a programming error. */
export function drillAppliesTo(id: string): (language: string) => boolean {
	const rule = DRILL_LANGUAGES[id];
	if (rule === undefined) throw new Error(`no language rule for drill: ${id}`);
	return rule;
}

/** The developer flag: `localStorage["qinqin.dev.drills"] = "sample"` offers the sample drill on this device. */
export const DEV_DRILLS_KEY = 'qinqin.dev.drills';

/** devDrillIds: the harness drills this device's developer flag names. */
export function devDrillIds(storage: Pick<Storage, 'getItem'> | null): string[] {
	try {
		return storage?.getItem(DEV_DRILLS_KEY) === SAMPLE_DRILL ? [SAMPLE_DRILL] : [];
	} catch {
		return [];
	}
}

/** availableDrillIds: the ids of the drills that apply to a language (registered ones, then the flagged harness). */
export function availableDrillIds(language: string, storage: Pick<Storage, 'getItem'> | null): string[] {
	return [...DRILL_IDS, ...devDrillIds(storage)].filter((id) => drillAppliesTo(id)(language));
}

/** deviceStorage: the device's local storage, or null where it cannot be read. */
export function deviceStorage(): Storage | null {
	try {
		return typeof localStorage === 'undefined' ? null : localStorage;
	} catch {
		return null;
	}
}
