// The study layer's persistent shapes. Deck and card definitions live in
// typed study rows (docs/contracts/study/: decks and cards); review history and scheduling are separate (events, never
// stored schedules).

import type { ParsedStudyPlan } from '#lib/studyplan/row.ts';
import type { ParsedGoals } from '#lib/goals/goals.ts';
import type { DeckSettings } from './deckSettings';
import type { FsrsState } from './fsrsParams';
import type { CourseStep } from './courseCounting';
import type { DrillAnswer } from './drills';
import type { GrammarRun } from './grammarRuns';
import type { StudyEvent } from '#lib/events/index.ts';
import type { KnownBatch } from './knownMarks';
import type { LimitPair } from './limits';
import type { NotebookMark } from './notebook';
import type { SeenMilestone } from '#lib/milestones/seen.ts';
import type { VacationPeriod } from './vacation';

/** Where an owned copy of a system deck came from (decks view, "Add to my decks"). */
export type DeckSource =
	{ type: 'level'; packId: string; level: string } | { type: 'frequency'; packId: string; size: number };

/** The implicit deck every card without another deck is in; it has no stored row. */
export const GENERAL_DECK_ID = 'general';

/** One user-created deck. The implicit `general` deck has no stored row. */
export interface Deck {
	id: string;
	name: string;
	createdAt: string;
	/** Set on a copy of a level or starter deck: "Copied from HSK 1". */
	source?: DeckSource;
}

/**
 * `read` (Read the sentence, #184): made only by the learner, one card per own sentence. `listening` (#135): the
 * word's sound on the front, its meaning recalled; opt-in per deck. `dictation` (#229): the word's sound
 * on the front, the word typed; opt-in per deck. `speaking` (#136): the word shown, the learner says it, records
 * and compares on the device; opt-in per deck.
 */
export type StudyCardKind =
	'vocab' | 'sentence' | 'writing' | 'tone' | 'reverse' | 'cloze' | 'read' | 'listening' | 'dictation' | 'speaking';

export const CARD_KINDS: readonly StudyCardKind[] = [
	'vocab',
	'sentence',
	'writing',
	'tone',
	'reverse',
	'cloze',
	'read',
	'listening',
	'dictation',
	'speaking'
];

/** Kinds a deck must switch on (deckcfg:) before they are planned. */
export type OptInKind = 'reverse' | 'cloze' | 'listening' | 'dictation' | 'speaking';

export const OPT_IN_KINDS: readonly OptInKind[] = ['reverse', 'cloze', 'listening', 'dictation', 'speaking'];

/**
 * Kinds that exist only as cards the learner made (#184): never planned as a
 * companion, studied unless the setup unchecks them (study/setup.json).
 */
export type OwnKind = 'read';

export const OWN_KINDS: readonly OwnKind[] = ['read'];

/** The kinds a study setup lists in `unchecked`: the opt-in kinds, then the own kinds. */
export type UncheckableKind = OptInKind | OwnKind;

export const UNCHECKABLE_KINDS: readonly UncheckableKind[] = [...OPT_IN_KINDS, ...OWN_KINDS];

const KIND_TOKEN = /^[a-z][a-z0-9-]{0,31}$/;

/** isKindToken: the shape of every card kind, known or not (contract 61). */
export function isKindToken(value: unknown): value is string {
	return typeof value === 'string' && KIND_TOKEN.test(value);
}

/**
 * isForeignKind: a kind token this version does not know, a newer client's
 * card kind (docs/contracts/cards/README.md, "Unknown card kinds"). Its cards
 * are protected and skipped; in `skipKinds` and `cardTypes` it is kept.
 */
export function isForeignKind(value: unknown): value is string {
	return isKindToken(value) && !(CARD_KINDS as readonly string[]).includes(value);
}

/** Anki-style grades: 1 Again, 2 Hard, 3 Good, 4 Easy. */
export type ReviewGrade = 1 | 2 | 3 | 4;

/** Optional detail a review event carries beyond its grade. */
export interface ReviewMeta {
	tier?: 0 | 1 | 2;
	mistakes?: number;
	hints?: number;
	durationMs?: number;
}

/**
 * The payload of a `review` study event. Events stored before kinds
 * existed carry mode 'vocab' and no meta, and still parse.
 */
export interface ReviewPayload {
	cardId: string;
	mode: StudyCardKind;
	grade: ReviewGrade;
	meta?: ReviewMeta;
	/** The id of the review this one replaces (a changed grade, #131). */
	replaces?: string;
}

/**
 * One review as the append-only event log stores it. A card's schedule
 * is derived by replaying these events; it is never written anywhere.
 */
export interface ReviewEvent {
	id: string;
	workspaceId: number;
	device: string;
	ts: string;
	type: 'review';
	payload: ReviewPayload;
}

/** Which kind of practice session an answer came from (#303, docs/contracts/study/practice.json). */
export type PracticeSession = 'ahead' | 'cram';

/** The payload of a `practice` study event: a review's, plus the session kind. */
export interface PracticePayload extends ReviewPayload {
	session: PracticeSession;
}

/**
 * One answer in a review-ahead or cram session (#303): a study event of its
 * own type that no scheduler reads. EXP, the streak and the activity cell
 * `practice` count it.
 */
export interface PracticeEvent {
	id: string;
	workspaceId: number;
	device: string;
	ts: string;
	type: 'practice';
	payload: PracticePayload;
}

/** A graded flashcard answer: a review, or a practice answer (#303). */
export type AnswerEvent = ReviewEvent | PracticeEvent;

/** One study card. A card may belong to several decks at once. */
export interface StudyCard {
	id: string;
	kind: StudyCardKind;
	entryId: number;
	// The entry's written form as it looked when the card was added. It is
	// a snapshot: later analysis uses it without another entry fetch.
	// Cards added before this field existed have no snapshot.
	written?: string;
	// Set on cards created from a character entry (level sessions): no
	// sentence or tone companions, writing unlocks a learner day later.
	entryKind?: 'character';
	sentenceId?: number;
	/**
	 * Vocab rows only: non-vocab kinds the learner removed for this word, so
	 * lazy creation does not bring them back. Absent = nothing skipped.
	 */
	skipKinds?: StudyCardKind[];
	/**
	 * Vocab rows only: the kinds of `skipKinds` a newer client wrote that this
	 * version does not know (contract 61), written back unchanged after the
	 * known ones so an edit here never drops them. Absent = none.
	 */
	keptSkipKinds?: string[];
	deckIds: string[];
	createdAt: string;
	/**
	 * The reading the card is pinned to (#346): its back shows only that
	 * reading's meanings (docs/contracts/senses). Stored as the row's
	 * `extra.reading`; set when the Starter words are added.
	 */
	reading?: string;
	/**
	 * Set while the card is suspended (#302): no session plans it, its reviews
	 * and schedule stay. Stored as the row's `extra.suspended`
	 * (docs/contracts/study/suspend.json); read and written by suspend.ts.
	 */
	suspended?: Suspension;
	/**
	 * Set when the learner buried the card until tomorrow (#359, "Not today"): no session plans it on that learner
	 * day. Stored as the row's `extra.buried` (docs/contracts/study/bury.json); read and written by bury.ts.
	 */
	buried?: Bury;
	/**
	 * The card's tags (#305), one word each; absent without any. Stored as the
	 * row's `extra.tags` (docs/contracts/study/card-browser.json; tags.ts).
	 */
	tags?: string[];
	/**
	 * Set once the card's schedule was reset (#305): its reviews up to `at` no
	 * longer count for it. Stored as the row's `extra.reset` (reset.ts).
	 */
	reset?: CardReset;
	/**
	 * Set once the leech rule acted on the card (#66): when, and at how many
	 * lapses. Never shown; stored as the row's `extra.leech` (leech.ts).
	 */
	leech?: LeechMark;
	/**
	 * Set when a word of the card was missed in a sentence dictation: the card is due at `at` at the latest, until
	 * it is reviewed at or after `at`. Stored as the row's `extra.sooner` (sooner.ts).
	 */
	sooner?: CardSooner;
}

/** A card asked to come up sooner (sentence dictation): due at `at` at the latest until its next review. */
export interface CardSooner {
	at: string;
}

/** The leech rule's mark on a card (#66): it acted at `lapses` lapses, at `at`. */
export interface LeechMark {
	at: string;
	lapses: number;
}

/** A card's reset (#305): the instant its schedule started over. */
export interface CardReset {
	at: string;
}

/** A card's suspension (#302): when, and why (`manual`, `leech` (#66), or a newer client's reason as read). */
export interface Suspension {
	at: string;
	reason: string;
}

/**
 * A bury (#359): the learner day the card is buried from, YYYY-MM-DD, and with a leech rescue's rest the last day it
 * stays buried (inclusive; absent: `day` alone, "Not today").
 */
export interface Bury {
	day: string;
	until?: string;
}

/** The parsed `limits:*` rows of one workspace. */
export interface StudyLimits {
	workspace: Partial<LimitPair> | null;
	decks: Record<string, Partial<LimitPair>>;
}

/** Everything a study page needs: the decks and the cards in them. */
export interface StudyData {
	decks: Deck[];
	cards: StudyCard[];
	/** The workspace's FSRS parameter sets; always set by the store. */
	fsrs?: FsrsState;
	/** Per-deck card type switches (`deckcfg:` rows), by deck id. */
	deckSettings?: Record<string, DeckSettings>;
	/** The user's vacation periods (user-global rows), absent when there are none. */
	vacations?: VacationPeriod[];
	/** The user's leech policy (the user-global `leech-policy` row, #66, studycore/leech.ts); absent without one: the default. */
	leechPolicy?: { threshold: number; action: 'tag' | 'suspend' | 'off' };
	/** The workspace's daily limit rows; absent without any. */
	limits?: StudyLimits;
	/** The workspace's `goals:workspace` row ('newer': a newer client's); absent without one. */
	goals?: Exclude<ParsedGoals, null>;
	/** The workspace's exam target (`study-plan`, #226; 'newer': a newer client's); absent without one. */
	studyPlan?: Exclude<ParsedStudyPlan, null>;
	/** Entries the learner marked known (live `known:` rows), absent without any. */
	known?: number[];
	/** The live marks a declaration wrote (#74), by entry; absent without any. */
	knownDeclared?: { entryId: number; createdAt: string; batch: KnownBatch }[];
	/** When each live mark was made (its row's `createdAt`), by entry; marks without one are left out; absent without any. */
	knownSince?: { entryId: number; createdAt: string }[];
	/** Seen milestones (live `milestone:` rows) by id, absent without any. */
	seenMilestones?: ReadonlyMap<string, SeenMilestone>;
	/** Tombstoned `milestone:` rows by id: their newest stamp (a re-dismiss is stamped after it). */
	milestoneTombstones?: ReadonlyMap<string, string>;
}

/**
 * StudyData plus the review history, with duplicate cards merged and
 * their reviews pointing at the surviving card (see canonical.ts).
 */
export interface StudyHistory extends StudyData {
	reviews: ReviewEvent[];
	/** The workspace's grammar lesson runs (#277), in replay order: EXP and the streak count them. */
	grammarRuns: GrammarRun[];
	/**
	 * The workspace's drill answers (docs/contracts/drills/), in replay order: EXP and the streak count them, the
	 * Practice area schedules them. `historyOf` always sets it; absent means none (test mocks).
	 */
	drillAnswers?: DrillAnswer[];
	/**
	 * The workspace's practice answers (#303, practice.ts), in replay order, replaced ones left out: EXP and the
	 * streak count them, no scheduler reads them. `historyOf` always sets it; absent means none (test mocks).
	 */
	practice?: PracticeEvent[];
	/** The workspace's course steps (#225, courseCounting.ts), in replay order: EXP and the streak count them. `historyOf` always sets it; absent means none (test mocks). */
	courseSteps?: CourseStep[];
	/** The workspace's `course` events (#222) as logged (queued ones included), for the course derivation. */
	courseEvents: StudyEvent[];
	/**
	 * The workspace's mistake-notebook marks (#227, docs/contracts/notebook/), in replay order. `historyOf` always sets
	 * it; absent means none (test mocks).
	 */
	notebookMarks?: NotebookMark[];
	/**
	 * The workspace's practice-exam events (#659: `exam` and `exam.note`, examEvents.ts), queued ones included.
	 * `historyOf` always sets it; absent means none (test mocks).
	 */
	examEvents?: StudyEvent[];
	/** How many stored duplicate cards were folded away. */
	merged: number;
}
