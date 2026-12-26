// The conjugation trainer's form families (#178; docs/contracts/conjugation/families.json, settings.json): which
// families a workspace practises, the workspace-settings key `conjugation: {families: {<family>: boolean}}`. Each
// family alone: a boolean, else its default (the beginner families on, the later ones off). Written one family at a
// time by merge patch. A Japanese workspace's families are the server's form families; a German, Spanish, Portuguese,
// Russian or Lithuanian workspace's are the tenses of its words' conjugation tables (docs/contracts/conjugation/
// tables.json), a Korean workspace's its speech levels and connecting forms; the same key names another family set
// in each language (a workspace has one language).

import { primaryLanguage } from '#lib/languages/primary.ts';
import type { Tense } from '#lib/entry/inflection.ts';

/** The workspace-settings key (docs/contracts/settings/README.md). */
export const CONJUGATION_SETTINGS_KEY = 'conjugation';

export const CONJUGATION_FAMILIES = [
	'polite',
	'polite-past',
	'negative',
	'past',
	'te-form',
	'potential',
	'volitional',
	'conditional',
	'passive',
	'causative'
] as const;
export type ConjugationFamily = (typeof CONJUGATION_FAMILIES)[number];

/** A family's forms in question order (the server's form ids). */
export const FAMILY_FORMS: Readonly<Record<ConjugationFamily, readonly string[]>> = {
	polite: ['polite', 'polite-negative', 'polite-volitional'],
	'polite-past': ['polite-past', 'polite-past-negative'],
	negative: ['negative'],
	past: ['past', 'past-negative'],
	'te-form': ['te'],
	potential: ['potential'],
	volitional: ['volitional'],
	conditional: ['conditional-ba', 'conditional-tara'],
	passive: ['passive'],
	causative: ['causative']
};

/** On by default: the beginner families. */
export const DEFAULT_CONJUGATION_FAMILIES: readonly ConjugationFamily[] = [
	'polite',
	'polite-past',
	'negative',
	'past',
	'te-form'
];

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/**
 * The tenses the drill asks in a language with conjugation tables, in the order Settings lists them, and those on at
 * the start (docs/contracts/conjugation/tables.json). Left out: the Portuguese simple pluperfect and personal
 * infinitive, the Spanish future subjunctive (literary or archaic).
 */
export const TABLE_FAMILIES: Readonly<Record<string, { families: readonly Tense[]; defaults: readonly Tense[] }>> = {
	de: { families: ['present', 'perfect', 'past', 'subjunctive-ii'], defaults: ['present', 'perfect'] },
	es: {
		families: [
			'present',
			'preterite',
			'imperfect',
			'future',
			'conditional',
			'present-subjunctive',
			'imperfect-subjunctive'
		],
		defaults: ['present', 'preterite']
	},
	pt: {
		families: [
			'present',
			'preterite',
			'imperfect',
			'future',
			'conditional',
			'present-subjunctive',
			'imperfect-subjunctive',
			'future-subjunctive'
		],
		defaults: ['present', 'preterite']
	},
	// A Russian verb has a present (imperfective) or a simple future (perfective), and every verb a past.
	// Italian (Italian plan I6): the A1–B1 tenses on at the start, the passato remoto of books and the subjunctive later.
	it: {
		families: [
			'present',
			'imperfect',
			'future',
			'preterite',
			'conditional',
			'present-subjunctive',
			'imperfect-subjunctive'
		],
		defaults: ['present', 'imperfect', 'future']
	},
	// French: the présent, imparfait and futur simple on at the start; the passé simple of books, the conditionnel and the
	// subjonctif (présent, and the literary imparfait) to switch on.
	fr: {
		families: [
			'present',
			'imperfect',
			'future',
			'preterite',
			'conditional',
			'present-subjunctive',
			'imperfect-subjunctive'
		],
		defaults: ['present', 'imperfect', 'future']
	},
	ru: { families: ['present', 'future', 'past'], defaults: ['present', 'future', 'past'] },
	lt: {
		families: ['present', 'past', 'future', 'past-frequentative', 'conditional'],
		defaults: ['present', 'past', 'future']
	}
};

/**
 * Korean's families (docs/contracts/conjugation/tables.json `korean`): the polite style (해요체), the formal style
 * (합니다체), each in the present and the past, and the connecting forms (-고, -아서/-어서); the first two on at the start.
 */
export const KOREAN_FAMILIES = ['polite', 'formal', 'connective'] as const;
export const KOREAN_DEFAULTS: readonly string[] = ['polite', 'formal'];

/** tableLanguage: the key of TABLE_FAMILIES a workspace language uses (its primary subtag), or null for another. */
export function tableLanguage(language: string): string | null {
	const p = primaryLanguage(language);
	return Object.hasOwn(TABLE_FAMILIES, p) ? p : null;
}

/** conjugationFamiliesOf: the families a workspace language can switch on, in Settings order; none for another. */
export function conjugationFamiliesOf(language: string): readonly string[] {
	if (language === 'ja') return CONJUGATION_FAMILIES;
	if (primaryLanguage(language) === 'ko') return KOREAN_FAMILIES;
	const table = tableLanguage(language);
	return table === null ? [] : TABLE_FAMILIES[table].families;
}

function defaultFamiliesOf(language: string): readonly string[] {
	if (language === 'ja') return DEFAULT_CONJUGATION_FAMILIES;
	if (primaryLanguage(language) === 'ko') return KOREAN_DEFAULTS;
	const table = tableLanguage(language);
	return table === null ? [] : TABLE_FAMILIES[table].defaults;
}

/** Whether a value names a conjugation family. */
export function isConjugationFamily(id: unknown): id is ConjugationFamily {
	return typeof id === 'string' && (CONJUGATION_FAMILIES as readonly string[]).includes(id);
}

/**
 * enabledFamilies: the families switched on in a workspace's settings, in family order, for the workspace's language
 * (Japanese when none is given).
 */
export function enabledFamilies(settings: Record<string, unknown> | null | undefined, language = 'ja'): string[] {
	const stored = settings?.[CONJUGATION_SETTINGS_KEY];
	const families = isObject(stored) && isObject(stored.families) ? stored.families : {};
	const defaults = defaultFamiliesOf(language);
	return conjugationFamiliesOf(language).filter((f) => {
		const value = families[f];
		return typeof value === 'boolean' ? value : defaults.includes(f);
	});
}

/** conjugationFamilyPatch: the merge patch that switches one family (`PUT /api/workspaces/{id}` `{settings: patch}`). */
export function conjugationFamilyPatch(family: string, on: boolean): Record<string, unknown> {
	return { [CONJUGATION_SETTINGS_KEY]: { families: { [family]: on } } };
}

/** hasConjugationSettings: Settings shows the switches where the drill applies (Japanese, Korean, the table languages). */
export function hasConjugationSettings(language: string): boolean {
	return conjugationFamiliesOf(language).length > 0;
}
