// Visual aids (#212, #276, #281, #429): pictures, tone colours, character anatomy, grammar diagrams, word maps, the
// pitch-accent lines, the gender colours of German nouns and the case colours of their declension, each switched on or off per workspace (workspace settings key `visualAids`; docs/contracts/aids/).
// Defaults: all on - a picture only shows where an installed images pack has one, anatomy only where a components pack
// has the character, a diagram only on an annotated example, a word map only where related words exist, a pitch line
// only on a Japanese word that an installed pitch pack has, a gender colour only on a German noun with an article line,
// a case colour only in a declension table.

import { profileOf } from '#lib/languages/profiles.ts';

export const AID_KEYS = [
	'pictures',
	'toneColors',
	'toneContour',
	'anatomy',
	'grammarDiagrams',
	'wordMaps',
	'pitchAccent',
	'genderColors',
	'caseColors'
] as const;
export type AidKey = (typeof AID_KEYS)[number];
export type VisualAids = Record<AidKey, boolean>;

/** The workspace-settings key (docs/contracts/settings/workspace-settings.json). */
export const VISUAL_AIDS_KEY = 'visualAids';

export const AID_DEFAULTS: Readonly<VisualAids> = {
	pictures: true,
	toneColors: true,
	toneContour: true,
	anatomy: true,
	grammarDiagrams: true,
	wordMaps: true,
	pitchAccent: true,
	genderColors: true,
	caseColors: true
};

/** Every aid off: what a component outside a signed-in session sees. */
export const NO_AIDS: Readonly<VisualAids> = {
	pictures: false,
	toneColors: false,
	toneContour: false,
	anatomy: false,
	grammarDiagrams: false,
	wordMaps: false,
	pitchAccent: false,
	genderColors: false,
	caseColors: false
};

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);

/**
 * readVisualAids reads `settings.visualAids`: a switch that is absent or not a boolean is its default. Migration:
 * colours and contour used to be one switch (`toneColors`), so a stored `toneColors: false` without a stored
 * `toneContour` keeps the contour off too; the learner who turned tone marks off does not see a new one appear.
 */
export function readVisualAids(settings: Record<string, unknown> | null | undefined): VisualAids {
	const stored = settings?.[VISUAL_AIDS_KEY];
	const root = isObject(stored) ? stored : {};
	const out = { ...AID_DEFAULTS };
	for (const key of AID_KEYS) {
		const value = root[key];
		if (typeof value === 'boolean') out[key] = value;
	}
	if (typeof root.toneContour !== 'boolean' && root.toneColors === false) out.toneContour = false;
	return out;
}

/** visualAidPatch: the merge patch (settings contract) that sets one switch. */
export function visualAidPatch(key: AidKey, on: boolean): Record<string, unknown> {
	return { [VISUAL_AIDS_KEY]: { [key]: on } };
}

/** The languages whose declension tables have case rows (German's four cases, Russian's six). */
const CASE_LANGUAGES: readonly string[] = ['de', 'ru'];

/**
 * aidsFor: the aids that can show anything in a workspace of `language`, in AID_KEYS order, for Settings to list only
 * those. Pictures everywhere; tone colours and contour where the language has tones; anatomy, grammar diagrams and
 * word maps for Han characters; the pitch line for kana; gender colours where nouns have a gender aid; case colours
 * for declension tables. A language without a profile (or none) lists every aid. The switches of the others stay
 * stored as they are.
 */
export function aidsFor(language: string | null | undefined): readonly AidKey[] {
	const p = profileOf(language ?? '');
	if (p.code === '*') return AID_KEYS;
	const applies: Record<AidKey, boolean> = {
		pictures: true,
		toneColors: p.tones,
		toneContour: p.tones,
		anatomy: p.script === 'han',
		grammarDiagrams: p.script === 'han',
		wordMaps: p.script === 'han',
		pitchAccent: p.kana,
		genderColors: p.genderAid !== '',
		caseColors: CASE_LANGUAGES.includes(p.code)
	};
	return AID_KEYS.filter((key) => applies[key]);
}
