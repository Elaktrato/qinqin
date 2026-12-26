// The names of the conjugation forms and families (catalogue keys, literal so the catalogue lint sees each one), and
// of the families and slots of Korean and the table languages.

import { primaryLanguage } from '#lib/languages/primary.ts';
import type { Tense } from '#lib/entry/inflection.ts';
import { tenseLabel } from '#lib/entry/tenseLabels.ts';
import { tableLanguage } from '#lib/exercises/conjugationSettings.ts';
import { t, type MessageKey } from '#lib/i18n/index.ts';
import { pronounOf } from './tables';

const FORM_KEYS: Readonly<Record<string, MessageKey>> = {
	polite: 'practice.conjugation.form.polite',
	'polite-negative': 'practice.conjugation.form.politeNegative',
	'polite-volitional': 'practice.conjugation.form.politeVolitional',
	'polite-past': 'practice.conjugation.form.politePast',
	'polite-past-negative': 'practice.conjugation.form.politePastNegative',
	negative: 'practice.conjugation.form.negative',
	past: 'practice.conjugation.form.past',
	'past-negative': 'practice.conjugation.form.pastNegative',
	te: 'practice.conjugation.form.te',
	potential: 'practice.conjugation.form.potential',
	volitional: 'practice.conjugation.form.volitional',
	'conditional-ba': 'practice.conjugation.form.conditionalBa',
	'conditional-tara': 'practice.conjugation.form.conditionalTara',
	passive: 'practice.conjugation.form.passive',
	causative: 'practice.conjugation.form.causative'
};

const FAMILY_KEYS: Readonly<Record<string, MessageKey>> = {
	polite: 'practice.conjugation.family.polite',
	'polite-past': 'practice.conjugation.family.politePast',
	negative: 'practice.conjugation.family.negative',
	past: 'practice.conjugation.family.past',
	'te-form': 'practice.conjugation.family.teForm',
	potential: 'practice.conjugation.family.potential',
	volitional: 'practice.conjugation.family.volitional',
	conditional: 'practice.conjugation.family.conditional',
	passive: 'practice.conjugation.family.passive',
	causative: 'practice.conjugation.family.causative'
};

/** formLabel: a form's name ("plain past (〜た / 〜だった)"); an unknown id as itself. */
export function formLabel(form: string): string {
	const key = FORM_KEYS[form];
	return key === undefined ? form : t(key);
}

/** familyLabel: a family's name (Settings, the round's summary). */
export function familyLabel(family: string): string {
	const key = FAMILY_KEYS[family];
	return key === undefined ? family : t(key);
}

const KOREAN_FAMILY_KEYS: Readonly<Record<string, MessageKey>> = {
	polite: 'practice.conjugation.family.koPolite',
	formal: 'practice.conjugation.family.koFormal',
	connective: 'practice.conjugation.family.koConnective'
};

const KOREAN_SLOT_KEYS: Readonly<Record<string, MessageKey>> = {
	present: 'practice.conjugation.slot.present',
	past: 'practice.conjugation.slot.past',
	and: 'practice.conjugation.slot.and',
	so: 'practice.conjugation.slot.so'
};

const isKorean = (language: string) => primaryLanguage(language) === 'ko';

/**
 * familyLabelOf: a family's name in a workspace language: a Japanese form family, a Korean speech level or the
 * connecting forms, a table language's tense (as the word page names it).
 */
export function familyLabelOf(language: string, family: string): string {
	if (isKorean(language)) {
		const key = KOREAN_FAMILY_KEYS[family];
		return key === undefined ? family : t(key);
	}
	if (tableLanguage(language) !== null) return tenseLabel(language, family as Tense);
	return familyLabel(family);
}

/** slotLabelOf: the slot a question asks: a Korean tense or ending, a table language's pronoun (tú, он, aš). */
export function slotLabelOf(language: string, slot: string): string {
	if (isKorean(language)) {
		const key = KOREAN_SLOT_KEYS[slot];
		return key === undefined ? slot : t(key);
	}
	return pronounOf(language, slot);
}
