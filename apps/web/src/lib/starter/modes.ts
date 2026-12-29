// Setup's study modes (step 4): the learner picks one or more study goals, each turning on the modes it needs; every
// other mode starts off, so the first weeks stay calm ("lean start"). "Customise" lists every mode by group and
// switches one at a time, over what the goals say. Nothing is lost: each mode stays switchable in Settings
// (areas: Settings → Features; card types: a deck's settings; drills: Settings → Features, Practice drills).
//
// A mode is one of three things, each written where its Settings screen writes it (setupRun.ts):
//   area:<feature>  a core feature, the account's switch (docs/contracts/features/)
//   card:<kind>     an opt-in card type, the General deck's card types in each workspace Setup made
//   drill:<id>      a Practice drill, the workspace-settings key `practiceDrills` (docs/contracts/drills/switches.json)
// Practice itself is on while any drill of a chosen language is on, and Flashcards is always on (Setup never offers it).
// Pure: what the goals turn on, what a choice writes.

import { AI_ID } from '#lib/features/index.ts';
import { AI_DRILLS } from '#lib/features/practice/drillSwitches.ts';
import { DRILL_LANGUAGES } from '#lib/features/practice/applies.ts';
import { DRILL_IDS } from '#lib/studycore/drills.ts';
import { OPT_IN_KINDS, type OptInKind } from '#lib/studycore/types.ts';

export const GOALS = ['words', 'reading', 'listening', 'writing'] as const;
export type Goal = (typeof GOALS)[number];

/** The own-switch key of the AI switch (Setup step 4 shows it under the goals; no goal changes it). */
export const AI_MODE = `area:${AI_ID}`;

/** The goals picked before the learner touches anything. */
export const DEFAULT_GOALS: readonly Goal[] = ['words', 'reading'];

/** The areas Setup lists (every core feature but Flashcards, always on, and Practice, which follows its drills). */
export const SETUP_AREAS = ['reader', 'journal', 'grammar', 'scripts', 'courses', 'stats'] as const;

/** Areas no goal names but that start on: they are not study modes (Stats keeps the streak and the goal in view). */
const ALWAYS_ON_AREAS: readonly string[] = ['stats'];

/**
 * What each goal turns on. A drill id that is not registered (yet) is skipped, so a goal can name a drill that a
 * later change adds.
 */
export const GOAL_MODES: Readonly<Record<Goal, readonly string[]>> = Object.freeze({
	// Words: the cards and lessons in order, plus the drills about words themselves.
	words: [
		'area:courses',
		'card:reverse',
		'drill:measure-words',
		'drill:counters',
		'drill:counter-readings',
		'drill:articles',
		'drill:genders',
		'drill:aspect-pairs',
		'drill:plurals',
		'drill:classifiers',
		'drill:number-readings',
		'drill:similar-words',
		'drill:collocations'
	],
	// Reading and grammar: the reader (and its news feeds), grammar, sentences with a gap, translating, conjugating (also
	// Portuguese's and Spanish's verb forms, Malay's verb prefixes, Korean's polite forms), putting nouns into their case
	// and Korean's particles.
	reading: [
		'area:reader',
		'area:grammar',
		'card:cloze',
		'drill:translation',
		'drill:conjugation',
		'drill:case-endings',
		'drill:verb-forms',
		'drill:affixes',
		'drill:particles',
		'drill:polite-forms',
		'drill:cases',
		'drill:adjective-endings',
		'drill:separable-verbs',
		'drill:word-order'
	],
	// Listen and speak: cards by ear and out loud, the tone and pitch drills, dictation, talking with the AI partner.
	listening: [
		'area:journal',
		'card:listening',
		'card:dictation',
		'card:speaking',
		'drill:tone-pairs',
		'drill:hear-tones',
		'drill:hear-pitch',
		'drill:sound-pairs',
		'drill:sentence-dictation'
	],
	// Write: the writing-system trainer, telling look-alike characters apart, and the journal with corrections.
	writing: ['area:scripts', 'area:journal', 'drill:look-alikes']
});

export type ModeGroup = 'area' | 'card' | 'drill';

export interface Mode {
	/** `area:reader`, `card:listening`, `drill:tone-pairs`. */
	key: string;
	group: ModeGroup;
	/** The feature id, card kind or drill id. */
	id: string;
}

const isDrill = (id: string): boolean => DRILL_IDS.includes(id);

/** drillApplies: a registered drill applies to one of the languages. */
function drillApplies(id: string, languages: readonly string[]): boolean {
	const rule = DRILL_LANGUAGES[id];
	return isDrill(id) && rule !== undefined && languages.some((l) => rule(l));
}

/**
 * setupModes: every mode Setup lists for these languages, by group: the areas that apply to one of them (`areaApplies`,
 * the features' own rule), every opt-in card type, then the registered drills of one of them, in registry order.
 */
export function setupModes(languages: readonly string[], areaApplies: (id: string) => boolean): Mode[] {
	return [
		...SETUP_AREAS.filter(areaApplies).map((id): Mode => ({ key: `area:${id}`, group: 'area', id })),
		...OPT_IN_KINDS.map((id): Mode => ({ key: `card:${id}`, group: 'card', id })),
		...DRILL_IDS.filter((id) => drillApplies(id, languages)).map((id): Mode => ({
			key: `drill:${id}`,
			group: 'drill',
			id
		}))
	];
}

/** goalModes: the mode keys the picked goals turn on (with the areas that are always on). */
export function goalModes(goals: readonly Goal[]): Set<string> {
	const out = new Set(ALWAYS_ON_AREAS.map((id) => `area:${id}`));
	for (const goal of goals) for (const key of GOAL_MODES[goal]) out.add(key);
	return out;
}

/** modeOn: a mode as the learner sees it: their own switch from Customise, else what the goals say. */
export function modeOn(key: string, goals: readonly Goal[], own: Readonly<Record<string, boolean>>): boolean {
	return own[key] ?? goalModes(goals).has(key);
}

export interface ModeChoice {
	/** Each listed area (Practice included) → on. */
	areas: Record<string, boolean>;
	/** The card types each workspace Setup made studies (its General deck's). */
	cardTypes: OptInKind[];
	/** Per language: each drill of it → shown. */
	drills: (language: string) => Record<string, boolean>;
}

/**
 * modeChoice: what the step writes. Practice is on while any listed drill is on; a workspace's drills are the
 * registered drills of its language, each shown or hidden. `aiKey`: the learner has an AI key now (aiReady); without
 * one the AI drills are not offered, so they keep Practice on no more than with AI switched off.
 */
/** aiModeOn: the AI switch of the setup screen, on unless the learner switched it off. */
export function aiModeOn(own: Readonly<Record<string, boolean>>): boolean {
	return own[AI_MODE] ?? true;
}

export function modeChoice(
	modes: readonly Mode[],
	goals: readonly Goal[],
	own: Readonly<Record<string, boolean>>,
	aiKey: boolean
): ModeChoice {
	const on = (m: Mode): boolean => modeOn(m.key, goals, own);
	const areas: Record<string, boolean> = {};
	for (const m of modes) if (m.group === 'area') areas[m.id] = on(m);
	const drillModes = modes.filter((m) => m.group === 'drill');
	// Practice follows its drills, unless the account stored its own Practice switch (always kept: not listed here).
	// The AI switch belongs to no goal: on unless the learner switched it off (SetupModes shows it under the goals).
	areas[AI_ID] = aiModeOn(own);
	// With AI off, or no AI key, the AI drills are hidden, so they do not keep Practice on.
	const counted = (m: Mode): boolean => (areas[AI_ID] && aiKey) || !AI_DRILLS.includes(m.id);
	if (drillModes.length > 0) areas.practice = own['area:practice'] ?? drillModes.some((m) => counted(m) && on(m));
	const cardTypes = OPT_IN_KINDS.filter((kind) => modes.some((m) => m.key === `card:${kind}` && on(m)));
	return {
		areas,
		cardTypes,
		drills(language) {
			const out: Record<string, boolean> = {};
			// An AI drill is written as the goals say even with AI off: Practice hides it while AI is off, and the
			// learner's choice holds once AI is switched back on.
			for (const m of drillModes) if (drillApplies(m.id, [language])) out[m.id] = on(m);
			return out;
		}
	};
}
