// What a drill gives the Practice area (docs/contracts/drills/README.md, "Adding a drill"): its words, the languages
// it applies to, the items the learner can practise now, and the component that asks one item. The framework does
// the rest: the list, the rounds, the events, the schedules and the counting.

import type { Component } from 'svelte';
import type { Session } from '#lib/context/session.svelte.ts';
import type { StudyHistory, ReviewGrade } from '#lib/studycore/types.ts';
import type { Workspace } from '#lib/api/types.ts';
import type { DrillAnswer, DrillStates } from '#lib/studycore/drills.ts';
import type { IconName } from '#lib/ui/index.ts';

/** One item a drill can ask: its item key and whatever the drill's question needs. */
export interface DrillItem<Data = unknown> {
	key: string;
	data?: Data;
}

/** What a drill's items are built from. */
export interface DrillContext {
	session: Session;
	workspace: Workspace;
	/** The workspace's study history (decks, cards, reviews, drill answers). */
	history: StudyHistory;
}

/** What a question reports when the learner has answered. */
export interface DrillAnswerInput {
	/** The drill's mode (direction) of this question: the id pattern. */
	mode: string;
	grade: ReviewGrade;
	/** The drill's own members of the event, after the grade (#228: `asked`, `given`). */
	extra?: Readonly<Record<string, string>>;
}

/**
 * The props of a drill's question. The component is not remounted between items: it gets the next `item` and resets
 * its own state, so a typed answer field can keep focus (and the phone keyboard stays up). It calls `onAnswer` once
 * per item, shows its own feedback, and may call `onNext` (Enter in its field); the round shows a Next button too.
 */
export interface DrillQuestionProps {
	item: DrillItem;
	/** Whether this item is answered (the answer is recorded). */
	answered: boolean;
	onAnswer: (answer: DrillAnswerInput) => void;
	onNext: () => void;
}

/**
 * The props of a drill's overview on the Practice list (the tone-pair grid): its candidate items, its own answers
 * in replay order, every item's state and the instant the list was worked out at.
 */
export interface DrillOverviewProps {
	drill: DrillDef;
	items: readonly DrillItem[];
	answers: readonly DrillAnswer[];
	states: DrillStates;
	now: number;
}

export interface DrillDef {
	/** The drill id (`lib/studycore/drills.ts`, DRILL_IDS). */
	id: string;
	/** The title in the list and on a round (catalogue text, read when shown). */
	readonly title: string;
	readonly description: string;
	/** Optional: the description for a workspace language, where the drill asks languages differently (o or a). */
	describe?: (language: string) => string;
	appliesTo: (language: string) => boolean;
	/** The items the learner can practise now, in the order new ones are introduced. */
	items: (ctx: DrillContext) => Promise<DrillItem[]>;
	/** A short name of an item for the round's summary (no reading unless through the romanisation settings). */
	label: (item: DrillItem) => string;
	question: Component<DrillQuestionProps>;
	/** Optional: what the Practice list shows under the drills (its own overview, such as the tone-pair grid). */
	overview?: Component<DrillOverviewProps>;
	/** The drill's icon on the Practice list (v0.11.0 Practice board); none: the study icon. */
	icon?: IconName;
	/** Optional: where the drill's row on the Practice list goes instead of its round (the translation page). */
	href?: string;
}

/** One question of a round. */
export interface RoundEntry {
	drill: string;
	item: DrillItem;
}
