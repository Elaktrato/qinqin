// The data of the European Portuguese grammar drills (#746, Portuguese plan P9; docs/contracts/drills/README.md,
// "Grammar drills"): the definite articles of each gender (the gender drill's choices, o and a, and the plural drill's
// os and as), the tenses the verb drill asks and one cue per tense and person (`___` the gap), and the words the drills
// leave out (in all of them or in one). Written for the project (CC BY-SA 4.0) and reviewed by agents acting as native
// European Portuguese teachers (REVIEW-pt.md). The file is read by the Romance drills' parser (romance.ts, shared with
// Spanish, #207); these are its Portuguese names.

import { primaryLanguage } from '#lib/languages/primary.ts';
import {
	loadRomanceDrillData,
	parseRomanceDrillData,
	PT_SPEC,
	ROMANCE_GENDERS,
	romanceKey,
	romanceSkipped,
	type RomanceDrill,
	type RomanceDrillData,
	type RomanceGender,
	type RomanceTense
} from './romance';

/** The Portuguese drills a skip list names. */
export type PtDrill = RomanceDrill;

/** The two genders of Portuguese, in the order the gender drill offers them. */
export const PT_GENDERS = ROMANCE_GENDERS;
export type PtGender = RomanceGender;

/** The persons the verb drill asks, in table order: eu, tu, ele, nós, eles (vós is not taught, #745). */
export const PT_PERSONS = ['1s', '2s', '3s', '1p', '3p'] as const;
export type PtPerson = (typeof PT_PERSONS)[number];

export type PtTense = RomanceTense;
export type PtDrillData = RomanceDrillData;

/** ptKey: a Portuguese word's key in the lists, lowercased with its accents kept (pôr is not por). */
export const ptKey = romanceKey;

/** parsePtDrillData: a Portuguese drill data file, or null when anything in it is wrong. */
export function parsePtDrillData(raw: unknown): PtDrillData | null {
	return parseRomanceDrillData(raw, PT_SPEC);
}

/**
 * ptSkipped: whether a Portuguese drill leaves out a word (its dictionary form, by its letters), or the entry of the
 * word with this `detail` (its gender in the gender drill, its plural in the plural drill).
 */
export const ptSkipped = romanceSkipped;

/** loadPtDrillData: the Portuguese grammar drills' data for a workspace language, or null for another language. */
export async function loadPtDrillData(language: string): Promise<PtDrillData | null> {
	const primary = primaryLanguage(language);
	return primary === 'pt' ? loadRomanceDrillData(language) : null;
}
