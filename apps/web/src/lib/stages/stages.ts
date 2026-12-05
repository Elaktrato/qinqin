// The study stages (docs/contracts/stages/README.md, #354): the one place
// that maps study state to a stage, for words and for characters. Screens
// never compute a stage themselves; they ask this module and paint the
// stage's token (`--stage-*`, lib/theme/derive.ts).
//
// Words use the vocab card's derived FSRS schedule: New = never reviewed,
// Learning = learning or relearning, Young = in review under 21 days of
// stability, Mature = 21 days or more, Mastered = 180 days or more. A word
// without a card is not studied ('none').
//
// Characters use the mastery score (lib/studycore/mastery.ts): 0 = not
// studied, 1–24 New, 25–49 Learning, 50–64 Young, 65–79 Mature, 80 and up
// Mastered. 80 is also the deck "mastered" edge (MASTERY_THRESHOLD).

import { t, type MessageKey } from '#lib/i18n/index.ts';

export type Stage = 'none' | 'new' | 'learning' | 'young' | 'mature' | 'mastered';
/** A stage of something studied (every stage but 'none'). */
export type StudiedStage = Exclude<Stage, 'none'>;

/** Every stage, from not studied to mastered. */
export const STAGES: readonly Stage[] = ['none', 'new', 'learning', 'young', 'mature', 'mastered'];
/** The five stages of something studied, in order. */
export const STUDIED_STAGES: readonly StudiedStage[] = ['new', 'learning', 'young', 'mature', 'mastered'];

/** Stability in days from which a word in review is Mature. */
export const MATURE_STABILITY_DAYS = 21;
/** Stability in days from which a Mature word is Mastered. */
export const MASTERED_STABILITY_DAYS = 180;

/** The lowest character score of each stage (0 is 'none'). */
export const CHAR_STAGE_FROM: Readonly<Record<StudiedStage, number>> = {
	new: 1,
	learning: 25,
	young: 50,
	mature: 65,
	mastered: 80
};

/**
 * The character score from which a character counts as mastered (and a
 * card, by its own score, for the deck "mastered" number). The single
 * source for every consumer.
 */
export const MASTERY_THRESHOLD = CHAR_STAGE_FROM.mastered;

// ts-fsrs State values.
const STATE_NEW = 0;
const STATE_REVIEW = 2;

/**
 * wordStage is the stage of a word that has a card, from its derived
 * schedule (null = never reviewed). A word without a card is 'none'.
 */
export function wordStage(schedule: { state: number; stability: number } | null): StudiedStage {
	if (schedule === null || schedule.state === STATE_NEW) return 'new';
	if (schedule.state !== STATE_REVIEW) return 'learning';
	if (schedule.stability >= MASTERED_STABILITY_DAYS) return 'mastered';
	return schedule.stability >= MATURE_STABILITY_DAYS ? 'mature' : 'young';
}

/** charStage is the stage of a character's 0–100 mastery score (0 or not a number: not studied). */
export function charStage(score: number): Stage {
	if (!(score >= CHAR_STAGE_FROM.new)) return 'none';
	if (score < CHAR_STAGE_FROM.learning) return 'new';
	if (score < CHAR_STAGE_FROM.young) return 'learning';
	if (score < CHAR_STAGE_FROM.mature) return 'young';
	if (score < CHAR_STAGE_FROM.mastered) return 'mature';
	return 'mastered';
}

/**
 * grammarStage is the stage of a grammar point (#360): a learned point's FSRS schedule (its review state) through
 * the word rule; a point practised but not learned yet is New; a point never practised is not studied.
 */
export function grammarStage(practised: boolean, schedule: { state: number; stability: number } | null): Stage {
	if (schedule !== null) return wordStage(schedule);
	return practised ? 'new' : 'none';
}

/** The scripts trainer's box from which a letter counts as known (its Young). */
export const SCRIPT_KNOWN_BOX = 3;

/**
 * scriptStage is the stage of a script letter (#360) from the trainer's Leitner box (0–5; null = never answered):
 * box 0 New, 1–2 Learning, 3 Young (known), 4 Mature, 5 Mastered.
 */
export function scriptStage(box: number | null): Stage {
	if (box === null) return 'none';
	if (box <= 0) return 'new';
	if (box < SCRIPT_KNOWN_BOX) return 'learning';
	if (box === SCRIPT_KNOWN_BOX) return 'young';
	return box === SCRIPT_KNOWN_BOX + 1 ? 'mature' : 'mastered';
}

/** isMatureOrBeyond: Mature or Mastered (what the weekly summary and milestones count as "mature"). */
export function isMatureOrBeyond(stage: Stage): boolean {
	return stage === 'mature' || stage === 'mastered';
}

/** stageToken is the CSS colour of a stage: `var(--stage-<stage>)` ('none' is an outline colour). */
export function stageToken(stage: Stage): string {
	return `var(--stage-${stage})`;
}

const LABELS: Record<Stage, MessageKey> = {
	none: 'study.stage.none',
	new: 'study.stage.new',
	learning: 'study.stage.learning',
	young: 'study.stage.young',
	mature: 'study.stage.mature',
	mastered: 'study.stage.mastered'
};

/** stageLabel is a stage's visible name (also the accessible name next to its colour). */
export function stageLabel(stage: Stage): string {
	return t(LABELS[stage]);
}

/** Every stage in order with its visible name (for keys and legends). */
export const STAGE_INFO: readonly { stage: Stage; readonly label: string }[] = STAGES.map((stage) => ({
	stage,
	get label() {
		return stageLabel(stage);
	}
}));
