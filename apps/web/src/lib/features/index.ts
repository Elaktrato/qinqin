// The core features: flashcards (Decks), the reader, the journal, grammar, the writing-system trainer (scripts, #204),
// Practice (the drills, docs/contracts/drills/), courses (#222) and Stats (#295).
// They are the app (record 0006, #199): there are no code plugins. Each user
// can switch one off for themselves (GET /api/features, PUT
// /api/features/{id}; docs/contracts/features/). Switching off only hides the
// nav link, the widgets and the page; the server keeps accepting and
// counting the feature's data and events.

import { t, type MessageKey } from '#lib/i18n/index.ts';
import type { SourceCredit } from '#lib/sources/credits.ts';
import type { WidgetDef } from '#lib/widgets/types.ts';
import { availableDrillIds, deviceStorage } from '#lib/features/practice/applies.ts';
import { writingSystemsOf } from '#lib/languages/profiles.ts';
import type { FeatureSwitch, FeatureSwitchesValue } from './switches.svelte';

export const FLASHCARDS_ID = 'flashcards';
export const READER_ID = 'reader';
export const JOURNAL_ID = 'journal';
export const GRAMMAR_ID = 'grammar';
export const SCRIPTS_ID = 'scripts';
export const PRACTICE_ID = 'practice';
export const COURSES_ID = 'courses';
export const STATS_ID = 'stats';
/** Every AI-powered part of the app (corrections, the AI partner, AI examples, AI voices...): a switch, no page. */
export const AI_ID = 'ai';
/** The Community place (friends, groups, challenges, the activity feed): a switch, its pages are the frame's. */
export const COMMUNITY_FEATURE_ID = 'community';

/** What the web build ships for a feature besides its page: widgets and third-party credits (by feature: ./defs.ts). */
export interface FeatureDef {
	/** Stats and home widgets; they exist only while the feature is on (lib/widgets/registry.ts). */
	widgets?: WidgetDef[];
	/** Third-party material the feature ships or fetches, credited on the Sources page. */
	sources?: SourceCredit[];
}

export interface CoreFeature {
	id: string;
	/** The nav and page title (catalogue text, read when shown). */
	readonly title: string;
	/** The URL segment. */
	slug: string;
	href: string;
	/** Shown only where this accepts the workspace's language (the language profile decides); absent: every language. */
	appliesTo?: (language: string) => boolean;
}

// The registry holds what the navigation needs only: the frame reads it on every page, so whatever it imports loads
// with the first page. A feature's page is imported by its route (`routes/<slug>/[...rest]`, shown through
// FeaturePage) and its widgets and credits by ./defs.ts, so each loads with the screens that show it. Stats has no
// such page: its views are routes of their own whose layout guards them with FeatureGate (/stats/goals stays open
// with Stats off, #363).
function feature(id: string, title: MessageKey): CoreFeature {
	return {
		id,
		get title() {
			return t(title);
		},
		slug: id,
		href: `/${id}`,
		appliesTo: APPLIES_TO[id]
	};
}

/** The features that appear only for some languages: the language profile says which (#204). */
const APPLIES_TO: Readonly<Record<string, (language: string) => boolean>> = {
	[SCRIPTS_ID]: (language) => writingSystemsOf(language).length > 0,
	// Practice is in the navigation only while a drill applies to the language; /practice itself always answers.
	[PRACTICE_ID]: (language) => availableDrillIds(language, deviceStorage()).length > 0
};

/** The core features in the navigation order (docs/contracts/features/switches.json). */
export const coreFeatures: readonly CoreFeature[] = [
	feature(FLASHCARDS_ID, 'features.flashcards.title'),
	feature(READER_ID, 'features.reader.title'),
	feature(JOURNAL_ID, 'features.journal.title'),
	feature(GRAMMAR_ID, 'features.grammar.title'),
	feature(SCRIPTS_ID, 'features.scripts.title'),
	feature(PRACTICE_ID, 'features.practice.title'),
	feature(COURSES_ID, 'features.courses.title'),
	feature(STATS_ID, 'features.stats.title')
];

/** A switch that is no page and no navigation entry: Settings → Features and Setup list it after the core features. */
export interface SwitchOnlyFeature {
	id: string;
	readonly title: string;
}

/** The switch-only features (docs/contracts/features/switches.json `switchOnly`). */
export const switchOnlyFeatures: readonly SwitchOnlyFeature[] = [
	{
		id: AI_ID,
		get title() {
			return t('features.ai.title');
		}
	},
	{
		id: COMMUNITY_FEATURE_ID,
		get title() {
			return t('features.community.title');
		}
	}
];

/** SWITCH_ONLY_FEATURES: the ids of the switch-only features. */
export const SWITCH_ONLY_FEATURES: readonly string[] = switchOnlyFeatures.map((f) => f.id);

/**
 * The heading of a switched-off feature's page: one whole message per feature (a label and a verb glued
 * together cannot be translated; spec Ruling).
 */
const SWITCHED_OFF: Readonly<Record<string, MessageKey>> = {
	[FLASHCARDS_ID]: 'features.flashcards.switchedOff',
	[READER_ID]: 'features.reader.switchedOff',
	[JOURNAL_ID]: 'features.journal.switchedOff',
	[GRAMMAR_ID]: 'features.grammar.switchedOff',
	[SCRIPTS_ID]: 'features.scripts.switchedOff',
	[PRACTICE_ID]: 'features.practice.switchedOff',
	[COURSES_ID]: 'features.courses.switchedOff',
	[STATS_ID]: 'features.stats.switchedOff',
	[AI_ID]: 'features.ai.switchedOff',
	[COMMUNITY_FEATURE_ID]: 'features.community.switchedOff'
};

/** switchedOffTitle: "Flashcards are switched off" for a core feature id (or the AI switch's). */
export function switchedOffTitle(id: string): string {
	return t(SWITCHED_OFF[id === AI_ID || id === COMMUNITY_FEATURE_ID ? id : featureById(id).id]);
}

function stateOf(id: string, states: readonly FeatureSwitch[]): FeatureSwitch | undefined {
	return states.find((s) => s.id === id);
}

/** featureEnabled: the user's switch; a feature without a row is on. */
export function featureEnabled(id: string, states: readonly FeatureSwitch[]): boolean {
	return stateOf(id, states)?.enabled ?? true;
}

/**
 * aiOn: the AI switch is on (no row, or a list not loaded yet, is on). Off hides every AI-powered control without
 * a "set up AI" hint: the learner chose no AI, so nothing nudges them towards it.
 */
export function aiOn(states: readonly FeatureSwitch[]): boolean {
	return featureEnabled(AI_ID, states);
}

/** widgetFeatures: the features a widget needs on: its owner (unless core), then the ones it `requires`. */
export function widgetFeatures(widget: Pick<WidgetDef, 'owner' | 'requires'>): string[] {
	return [...(widget.owner === 'core' ? [] : [widget.owner]), ...(widget.requires ?? [])];
}

/**
 * widgetOffFeature: the first feature a widget needs that the server does not list as on (switched off, or no
 * row yet), or null when all are on.
 */
export function widgetOffFeature(
	widget: Pick<WidgetDef, 'owner' | 'requires'>,
	states: readonly FeatureSwitch[]
): string | null {
	return widgetFeatures(widget).find((id) => stateOf(id, states)?.enabled !== true) ?? null;
}

/**
 * featureKnownOff: the switches are loaded and say the feature is off. A link into a feature's pages from
 * elsewhere hides then; while loading or after a failed load it stays, and the page says what it knows (#295).
 */
export function featureKnownOff(id: string, value: FeatureSwitchesValue): boolean {
	return value.status === 'ready' && !featureEnabled(id, value.list);
}

/** featureById: the core feature of an id. */
export function featureById(id: string): CoreFeature {
	const found = coreFeatures.find((f) => f.id === id);
	if (found === undefined) throw new Error(`not a core feature: ${id}`);
	return found;
}

/** findFeature resolves a feature by its slug; a switched-off one is undefined. */
export function findFeature(slug: string, states: readonly FeatureSwitch[]): CoreFeature | undefined {
	return coreFeatures.find((f) => f.slug === slug && featureEnabled(f.id, states));
}
