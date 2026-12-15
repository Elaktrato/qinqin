// What each core feature ships besides its page: its widgets and its credits (FeatureDef, ./index.ts), by feature
// id. Kept apart from the feature list (./index.ts), which the frame reads on every page: the widgets load with the
// screens that show them (Home, Stats, the Home editor) and the credits with the Sources page, not with the first
// page.

import { flashcardsDef } from '#lib/features/flashcards/manifest.ts';
import { readerDef } from '#lib/features/reader/manifest.ts';
import { journalDef } from '#lib/features/journal/manifest.ts';
import { grammarDef } from '#lib/features/grammar/manifest.ts';
import { scriptsDef } from '#lib/features/scripts/manifest.ts';
import { practiceDef } from '#lib/features/practice/manifest.ts';
import { coursesDef } from '#lib/features/courses/manifest.ts';
import { statsDef } from '#lib/stats/manifest.ts';
import type { WidgetDef } from '#lib/widgets/types.ts';
import {
	COURSES_ID,
	FLASHCARDS_ID,
	GRAMMAR_ID,
	JOURNAL_ID,
	PRACTICE_ID,
	READER_ID,
	SCRIPTS_ID,
	STATS_ID,
	coreFeatures,
	featureById,
	widgetOffFeature,
	type CoreFeature,
	type FeatureDef
} from './index';
import type { FeatureSwitch } from './switches.svelte';

const DEFS: Readonly<Record<string, FeatureDef>> = {
	[FLASHCARDS_ID]: flashcardsDef,
	[READER_ID]: readerDef,
	[JOURNAL_ID]: journalDef,
	[GRAMMAR_ID]: grammarDef,
	[SCRIPTS_ID]: scriptsDef,
	[PRACTICE_ID]: practiceDef,
	[COURSES_ID]: coursesDef,
	[STATS_ID]: statsDef
};

/** featureDef: the widgets and credits of a core feature. */
export function featureDef(id: string): FeatureDef {
	return DEFS[featureById(id).id];
}

/** A core feature with its definition (the Sources page lists the credits in the features' order). */
export interface DefinedFeature {
	id: string;
	readonly title: string;
	def: FeatureDef;
}

/** definedFeatures: the core features in the navigation order, each with its definition. */
export function definedFeatures(features: readonly CoreFeature[] = coreFeatures): DefinedFeature[] {
	return features.map((f) => ({
		id: f.id,
		get title() {
			return f.title;
		},
		def: featureDef(f.id)
	}));
}

/**
 * featureWidgets: the widgets of the features the server lists as on (and
 * every feature a widget requires). A feature without a row (no switches
 * loaded yet) shows none, so a switched-off feature's widget never flashes in.
 */
export function featureWidgets(states: readonly FeatureSwitch[]): WidgetDef[] {
	return coreFeatures
		.flatMap((f) => featureDef(f.id).widgets ?? [])
		.filter((widget) => widgetOffFeature(widget, states) === null);
}
