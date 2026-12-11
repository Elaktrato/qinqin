// The study session's state and data (#101, routes/study/session): the load of a session from the saved setup,
// the queue and how each item is resolved into a card, grading, Back and regrade (#131), suspend (#302), bury and
// its Undo (#359), leeches (#66), the session-done timestamps and goal, grammar review (#181) and the session's
// keys. One per session page, built during the page's init: its effects are created in the constructor in the
// order they had in the page (study day, started at, ended at, the first listening play, autoplay, warming the
// next clip, resolving the current item, keep awake, the workspace load), so they run as they did there. The page
// keeps the context reads, the navigation and the markup; the face (SessionFace) binds the heading, the grade
// buttons and the card instances to fields here.
import { loadStrokeData } from '#lib/writing/strokeData.ts';
import { errorText } from '#lib/api/apiErrors.ts';
import { UserError } from '#lib/api/userError.ts';
import { t } from '#lib/i18n/index.ts';
import { tick, untrack } from 'svelte';
import { keepAwake } from '#lib/native/awake.ts';
import { buzzOnGrade } from '#lib/native/haptics.ts';
import { resolveAudio, type AudioResolution } from '#lib/api/audio.ts';
import { getEntryOrOffline } from '#lib/offline/fallback.ts';
import { segmentBatch } from '#lib/api/segment.ts';
import { activate, canSound, headwordClips } from '#lib/audio/button.ts';
import { withShownWritten } from '#lib/features/flashcards/cards/cardView.ts';
import { readAudioSettings } from '#lib/audio/settings.ts';
import { autoplayDue, cardAudio, preloadClips } from '#lib/audio/cue.ts';
import type { ShortcutStore } from '#lib/shortcuts/store.svelte.ts';
import { suspendedNote } from '#lib/features/flashcards/session/suspendNote.ts';
import { keyLabel } from '#lib/shortcuts/labels.ts';
import { SHORTCUTS } from '#lib/shortcuts/registry.ts';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { Entry, EntryBase, SegmentMatch, Sentence } from '#lib/api/types.ts';
import type ReverseCard from '#lib/features/flashcards/cards/ReverseCard.svelte';
import type ListeningCard from '#lib/features/flashcards/cards/ListeningCard.svelte';
import type DictationCard from '#lib/features/flashcards/cards/DictationCard.svelte';
import { getEntryPitch } from '#lib/api/pitch.ts';
import { profileOf } from '#lib/languages/profiles.ts';
import { accentPatterns } from '#lib/pitch/answer.ts';
import type { PitchAccentPattern } from '#lib/speaking/japanese.ts';
import type { KeptTake } from '#lib/speaking/recordings.ts';
import { modelLoader, type ModelAudio } from '#lib/speaking/modelSource.ts';
import { DICTATION_SLOW, readDictationSettings } from '#lib/features/flashcards/cards/dictation.ts';
import {
	listeningAudio,
	listeningSound,
	voiceReady,
	type ListeningSound,
	type NoSound
} from '#lib/features/flashcards/cards/listening.ts';
import { getHomophones, type Homophone } from '#lib/api/homophones.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import { readSentenceOf } from '#lib/features/flashcards/cards/readSentence.ts';
import { scheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
import { EMPTY_KNOWN_INDEX, knownIndex, type KnownIndex } from '#lib/studycore/known.ts';
import {
	buryAfterAnswer,
	cardedSentenceIds,
	clozeDistractorPool,
	deckSessionPlan,
	dropItem,
	fromCard,
	isEligible,
	levelSessionItems,
	rememberDrop,
	resolveSentence,
	revealsOnKey,
	reviewCountFor,
	shouldIgnoreGrade,
	tierForCard,
	type CardResult,
	type FlowItem
} from '#lib/features/flashcards/session/cardFlow.ts';
import {
	backFrom,
	dropUpcoming,
	pushStep,
	regradeAction,
	regradeQueue,
	replaceSessionReview,
	suspendInQueue,
	unsuspendInQueue,
	type GradedStep
} from '#lib/features/flashcards/session/regrade.ts';
import { companionEntryIds } from '#lib/features/flashcards/session/eligibility.svelte.ts';
import {
	acceptedClozeAnswers,
	clozeCandidates,
	clozeMode,
	pickDistractors,
	resolveClozeShowing,
	type ClozeMode,
	type ClozePrompt
} from '#lib/exercises/cloze.ts';
import { buriedLevelEntries, buriedNow } from '#lib/features/flashcards/session/siblings.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { IDENTITY_CLOCK, type StudyClock } from '#lib/studycore/studyClock.ts';
import type { Run } from '#lib/studycore/vacation.ts';
import type { GrammarRun } from '#lib/studycore/grammarRuns.ts';
import { GRAMMAR_ID, featureEnabled } from '#lib/features/index.ts';
import type { CourseStep } from '#lib/studycore/courseCounting.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import { gradeItem } from '#lib/features/flashcards/session/grade.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { buildLevelPlan, type LevelUnit } from '#lib/features/flashcards/session/levelQueue.ts';
import { applyGrade, progressOf, removeAt } from '#lib/features/flashcards/session/requeue.ts';
import { SESSION_CONFIG_KEY, type StudySessionConfig } from '#lib/features/flashcards/session/session.ts';
import { loadGoalStatus } from '#lib/goals/loadGoal.ts';
import { progressText } from '#lib/goals/goalText.ts';
import { focusRequestOf, practiceRequestOf, recordsPractice } from '#lib/features/flashcards/session/practiceSession.ts';
import { planPractice } from '#lib/features/flashcards/session/practicePlan.ts';
import { planFocus } from '#lib/features/flashcards/session/focusPlan.ts';
import { plansOffline, sessionStartError } from '#lib/features/flashcards/session/sessionStart.ts';
import { addCard, buryCards, restoreCards, suspendCards, unsuspendCards } from '#lib/features/flashcards/commands/cards.ts';
import { catchUpLeeches, markLeeches } from '#lib/features/flashcards/commands/leeches.ts';
import { leechAtAnswer, leechNote as leechNoteText, sessionCopy, withMarks } from '#lib/features/flashcards/session/leechStep.ts';
import { DEFAULT_LEECH_POLICY, type LeechPolicy } from '#lib/studycore/leech.ts';
import { loadStudyData, withStudy } from '#lib/studycore/data.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { getFrequencyPacks } from '#lib/api/frequency.ts';
import { loadRanks } from '#lib/features/flashcards/session/frequencyRanks.ts';
import { loadLevelKeys } from '#lib/features/flashcards/session/levelKeys.ts';
import { sessionNewOrder, sessionSeedOf, sessionTypeOrder } from '#lib/features/flashcards/session/session.ts';
import { candidateNewEntries, deckOrdersOf, sessionNewKey } from '#lib/features/flashcards/session/sessionOrder.ts';
import { mixFlowQueue } from '#lib/features/flashcards/session/sessionMix.ts';
import {
	CARD_KINDS,
	type AnswerEvent,
	type PracticeEvent,
	type ReviewEvent,
	type ReviewGrade,
	type ReviewMeta,
	type StudyCard,
	type StudyCardKind
} from '#lib/studycore/types.ts';
import { shuffleTokens, type SaladTier } from '#lib/exercises/wordSalad.ts';
import { usableChars } from '#lib/exercises/writing.ts';
import { hasStrokeData } from '#lib/writing/strokeIndex.ts';
import { newUlid } from '#lib/events/ulid.ts';
import { loadNoteCfg, loadNotes } from '#lib/notes/store.ts';
import { applyHints } from '#lib/features/flashcards/face/hints.ts';
import { nextIntervals } from '#lib/studycore/scheduler.ts';
import { longInterval } from '#lib/features/flashcards/session/intervalText.ts';
import type { AppContext } from '#lib/context/app.svelte.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { SessionHints } from './sessionHints.svelte';

const GRADES: readonly ReviewGrade[] = [1, 2, 3, 4];
// The key line describes the default keys; with the learner's own keys it points to the overlay.
const STUDY_SCOPES = new Set(['study', 'study.flip', 'study.grade', 'study.tone', 'study.tiles', 'choice']);

/**
 * A queue item once it can be shown: its entry is loaded and its kind
 * is eligible for the word. Sentence cards carry their sentence,
 * writing cards the characters that have stroke data.
 */
export interface Resolved {
	item: FlowItem;
	entry: Entry;
	sentence: Sentence | null;
	chars: string[];
	tier: SaladTier;
	seed: string;
	/** Cloze: the shown sentence, its prompt, answer mode, choices and accepted answers. */
	cloze?: {
		sentence: Sentence;
		prompt: ClozePrompt;
		mode: ClozeMode;
		choices: string[];
		accepted: Set<string>;
	};
	/** Listening (#135): the word's sound, what the front can play, and why it cannot. */
	listening?: { audio: CardAudio; sound: ListeningSound; noSound: NoSound | null };
	/** Dictation (#229): the same sound as a listening card. */
	dictation?: { audio: CardAudio; sound: ListeningSound; noSound: NoSound | null };
	/** Speaking (#136): the model (a listening card's sound), the pitch accents (Japanese) and the first kept take. */
	speaking?: { audio: CardAudio; sound: ListeningSound; accents: PitchAccentPattern[]; earlier: KeptTake | null };
}

/**
 * A levels session belongs to the workspace language it was set up
 * in. The scheme list is global, so the saved id/level must be
 * re-validated against the current workspace: a mid-session switch
 * to another language must abort instead of studying (or writing)
 * cards in the wrong workspace.
 */
export class LevelWorkspaceMismatch extends UserError {}

/** The configured level's entries and the unit of its scheme. */
interface LevelRequest {
	entries: EntryBase[];
	unit: LevelUnit;
}

/**
 * loadConfig always falls back to the defaults. A direct visit to the
 * runner has no setup to honour, so it is sent back to the setup page
 * instead of silently studying the default decks. Blocked storage must
 * not redirect: saving a setup would fail forever and loop.
 */
export function sessionConfigPresent(): boolean {
	try {
		if (typeof sessionStorage === 'undefined') return true;
		return sessionStorage.getItem(SESSION_CONFIG_KEY) !== null;
	} catch {
		return true;
	}
}

/**
 * sessionReview mirrors the event recordReview builds (with the card's
 * real kind as the mode, and the meta), so the session's XP is computed
 * from the same shape as the stored log, even when the POST is queued
 * for retry.
 */
function sessionReview(
	card: StudyCard,
	grade: ReviewGrade,
	workspaceId: number,
	mode: StudyCardKind,
	meta: ReviewMeta
): ReviewEvent {
	return {
		id: newUlid(),
		workspaceId,
		device: 'web',
		ts: new Date().toISOString(),
		type: 'review',
		payload: { cardId: card.id, mode, grade, meta }
	};
}

// Vocab, tone and reverse cards pronounce their word (reverse only after the reveal); a listening card's front
// is its word's sound (#135), and so is a dictation card's (#229).
export function hasWordAudio(item: FlowItem): boolean {
	return item.kind === 'vocab' || item.kind === 'tone' || item.kind === 'reverse' || hearsFirst(item);
}

/** A card whose front is its word's sound: listening (#135) and dictation (#229). */
export function hearsFirst(item: FlowItem): boolean {
	return item.kind === 'listening' || item.kind === 'dictation';
}

/** Focused form controls, buttons and links keep native Space/Enter. */
function isInteractive(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false;
	return (
		target.closest('input, textarea, select, button, a, [contenteditable="true"]') !== null
	);
}

/**
 * Grade digits never fire into a text field or while a card's own
 * input (writing pad, word tiles, tone pads) holds focus.
 */
function blocksGradeKeys(target: EventTarget | null): boolean {
	if (!(target instanceof HTMLElement)) return false;
	return (
		target.closest('input, textarea, select, [contenteditable="true"], [data-card-input]') !==
		null
	);
}

export interface StudySessionOptions {
	session: Session;
	app: AppContext;
	/** The saved setup (loadConfig: the defaults when none is saved). */
	config: StudySessionConfig;
	/** No setup was saved: the page goes back to the setup and nothing loads. */
	missingConfig: boolean;
	/** The page's shortcut store, with the study scopes entered. */
	shortcuts: ShortcutStore;
	/** The hints of the card on screen. */
	hints: SessionHints;
}

type StudyDayRule = ReturnType<Session['zone']['day']>;

export class StudySessionController {
	readonly #session: Session;
	readonly #app: AppContext;
	readonly #shortcuts: ShortcutStore;
	readonly #hints: SessionHints;

	readonly config: StudySessionConfig;
	readonly missingConfig: boolean;
	/** The labels of the grades, the sentence tiers and the key line of each kind, read once at setup. */
	readonly gradeNames: Record<ReviewGrade, string>;
	readonly tierLabels: Record<SaladTier, string>;
	readonly keyHints: Record<StudyCardKind, string>;
	// The shuffle's seed lives in the saved setup, so a reload of the same
	// session keeps its order; a setup without one gets a seed drawn once
	// per tab (sessionSeedOf), never a new one per load.
	readonly sessionSeed: number;
	readonly kinds: StudyCardKind[];
	// A practice session (#303, docs/contracts/study/practice.json): review ahead or cram. Its answers are
	// `practice` events that no scheduler reads, unless review ahead counts as real reviews; it plans stored
	// cards only (no companions), applies no limits and buries nothing.
	readonly practiceMode: NonNullable<StudySessionConfig['practice']> | null;
	readonly recordsAsPractice: boolean;
	// A focus session (#76) is planned like one but records ordinary reviews.
	readonly focusMode: boolean;
	readonly practiceLabel: string | null;
	// The order of card types (#132): the same seed, so a reload keeps the mix.
	// Deck sessions show a new word's Recognise card before its other types;
	// a character level gates writing itself.
	readonly #mixOptions: { seed: number; order: ReturnType<typeof sessionTypeOrder>; vocabFirst: boolean };

	readonly ownKeys = $derived.by(() =>
		SHORTCUTS.some((s) => STUDY_SCOPES.has(s.scope) && !s.fixed && this.#shortcuts.keysOf(s.id).join(' ') !== s.keys.join(' '))
	);
	readonly ownKeysLine = $derived.by(() => {
		const help = this.#shortcuts.keysOf('global.help');
		return help.length > 0 ? t('study.session.keysCustom', { key: keyLabel(help[0]).text }) : t('study.session.keysCustomNoHelp');
	});

	loading = $state(true);
	loadError = $state('');
	// True when this session was planned from saved data (no companion cards).
	offlineSession = $state(false);
	// Why the new cards keep the order added (#75): mixed decks, no pack, offline.
	orderNote = $state('');
	workspaceMismatch = $state('');
	noWorkspace = $state(false);
	sessionWorkspaceId = $state<number | null>(null);
	sessionLanguage = $state('');
	cards = $state.raw<StudyCard[]>([]);
	queue = $state.raw<FlowItem[]>([]);
	// Deck-session companions held back beyond the new-card budget; one
	// replaces each companion dropped as ineligible.
	reserve = $state.raw<FlowItem[]>([]);
	#backfillLeft = 0;
	reviews = $state.raw<ReviewEvent[]>([]);
	// The weights loaded with this session; a change elsewhere waits for the next load.
	weights = $state.raw<readonly number[]>(DEFAULT_W);
	// The study clock of the session's workspace (set when the session loads).
	sessionClock = $state.raw<StudyClock>(IDENTITY_CLOCK);
	sessionVacation = $state.raw<readonly Run[]>([]);
	sessionReviews = $state.raw<ReviewEvent[]>([]);
	// The workspace's grammar lesson runs: EXP and the streak count them (#277).
	grammarRuns = $state.raw<readonly GrammarRun[]>([]);
	// And its drill answers (docs/contracts/drills/).
	drillAnswers = $state.raw<readonly DrillAnswer[]>([]);
	// And its course steps (#225).
	courseSteps = $state.raw<readonly CourseStep[]>([]);
	// And its practice answers (#303), and this session's: EXP and the streak count them, no schedule reads them.
	practiceAnswers = $state.raw<readonly PracticeEvent[]>([]);
	sessionPractice = $state.raw<PracticeEvent[]>([]);
	// Back (#131): the graded showings of this session (newest last) and the
	// one shown again, if any (an index into `steps`; null: the current card).
	steps = $state.raw<GradedStep<Resolved>[]>([]);
	backAt = $state<number | null>(null);
	index = $state(0);
	// Re-shows answered this session; practice only, never recorded.
	reshown = $state(0);
	// Said once a graded answer buried related cards; cleared by the next grade.
	buryNote = $state('');
	// The learner's leech policy (#66), read with the session's data; the line said
	// when an answer made a card a leech (cleared by the next grade), and how
	// many cards became leeches in this session (the summary).
	leechPolicy = $state.raw<LeechPolicy>(DEFAULT_LEECH_POLICY);
	leechNote = $state('');
	newLeeches = $state(0);
	// Segmenter results per sentence id for this session (cloze blanks).
	#segmentCache = new Map<number, Promise<SegmentMatch[]>>();
	entries = $state.raw<Record<number, Entry>>({});
	// The known words at the session's start: a Read the sentence card (#184) lists the others.
	sessionKnown = $state.raw<KnownIndex>(EMPTY_KNOWN_INDEX);
	// The recordings of every entry in the queue, resolved once per session.
	audioMap = $state.raw<Record<string, AudioResolution>>({});
	// True once the resolution has finished (found, failed or not needed): autoplay
	// waits for it so a recording that arrives late still plays on its card.
	audioSettled = $state(false);
	entryError = $state('');
	gradeError = $state('');
	// The learner's notes of this workspace (entry id -> text), loaded once per
	// session next to the start and never awaited by it; empty while loading,
	// after a failure, when the workspace switched them off, and offline.
	sessionNotes = $state.raw<Map<number, string>>(new Map());
	grading = $state(false);
	// The names of the workspace's decks (deck · level on the kind label).
	deckNames = $state.raw<Map<string, string>>(new Map());
	// A level session's level, as "JLPT kanji N5".
	sessionLevel = $state('');
	// The polite announcement of the last grade (outside the card, so it survives the next card).
	gradedMessage = $state('');
	// When the current card was finished: the interval preview's `now`.
	finishedAt = $state<number | null>(null);
	/** The face's heading (bound from SessionFace): focus goes there after every step. */
	faceHeading = $state<HTMLElement>();

	// The card being shown and how far the learner got with it. `done`
	// unlocks the grade buttons; `suggested` is preselected on them.
	reverseCard = $state<ReverseCard | null>(null);
	listeningCard = $state<ListeningCard | null>(null);
	dictationCard = $state<DictationCard | null>(null);
	// The listening cards' homophones (#135), by entry id; absent = not asked or unavailable.
	homophones = $state.raw<Record<string, Homophone[]>>({});
	resolved = $state.raw<Resolved | null>(null);
	done = $state(false);
	suggested = $state<ReviewGrade | null>(null);
	doneMeta = $state.raw<ReviewMeta>({});
	#shownAt = 0;
	// When the suggested grade button received focus; null when not focused.
	#suggestionFocusedAt: number | null = null;
	#resolveSeq = 0;
	gradeButtons = $state<(HTMLButtonElement | null)[]>([]);

	// A non-reactive in-flight marker: only the cache and the error are
	// rendered, so an entry load must not re-trigger itself.
	#pendingEntryId: number | null = null;
	// The next card, prepared while this one shows (#486): its entry loaded ahead (silently) and the item resolved,
	// so a grade swaps the face at once instead of passing through "Loading card…". Non-reactive: used once.
	#prefetching = new Set<number>();
	#prepared: { item: FlowItem; entry: Entry; cards: readonly StudyCard[]; result: Resolved | null } | null = null;
	#prepareSeq = 0;

	// Guards a slow load from an earlier workspace overwriting the session.
	#requestSeq = 0;

	readonly currentItem = $derived.by(() => this.queue[this.index]);
	// The step shown by Back, and what the face shows: that step's card
	// (answer side, the exercise not replayed) or the current card.
	readonly viewing = $derived.by(() => this.backAt === null ? null : (this.steps[this.backAt] ?? null));
	readonly shownCard = $derived.by(() => this.viewing !== null ? this.viewing.shown : this.resolved);
	readonly shownDone = $derived.by(() => this.viewing !== null || this.done);
	readonly queueProgress = $derived.by(() => progressOf(this.queue, this.index));
	readonly currentEntry = $derived.by(() =>
		this.currentItem === undefined ? undefined : this.entries[this.currentItem.entryId]
	);

	readonly complete = $derived.by(() =>
		!this.loading &&
			this.loadError === '' &&
			!this.noWorkspace &&
			this.queue.length > 0 &&
			this.index >= this.queue.length
	);

	// XP is the difference the session made to the whole log, so the
	// daily bonus is only counted when this session earned it.
	// The learner's day rule; a zone change recomputes XP and the streak.
	studyDay = $state.raw<StudyDayRule>(undefined as unknown as StudyDayRule);

	// Grammar review (#181): a session whose setup includes it runs the round after its cards (also when no card
	// is due), while the grammar feature is on; its runs count in this session's EXP and the streak.
	grammarDone = $state(false);
	sessionGrammarRuns = $state.raw<readonly GrammarRun[]>([]);
	readonly grammarOn = $derived.by(() => this.#session.features.status === 'ready' && featureEnabled(GRAMMAR_ID, this.#session.features.list));
	readonly grammarPending = $derived.by(() => this.config.grammar === true && this.grammarOn && !this.grammarDone);
	readonly sessionReady = $derived.by(() => !this.missingConfig && !this.workspaceMismatch && !this.loadError && !this.noWorkspace && !this.loading);
	readonly showGrammar = $derived.by(() => this.sessionReady && this.grammarPending && (this.queue.length === 0 || (this.complete && this.viewing === null)));

	// The session-done board (#359): when the first card showed and when the last was answered; today's goal.
	startedAt = $state<number | null>(null);
	endedAt = $state<number | null>(null);
	goalView = $state.raw<{ text: string; fraction: number } | null>(null);

	// The card menu (#359, design §12): a long press on the card, its options button or the context-menu key.
	menuOpen = $state(false);
	/** A bury Undo can take back: the item, where it was and the card as it was. */
	buryUndo = $state.raw<{ item: FlowItem; pos: number } | null>(null);
	readonly menuCard = $derived.by(() => this.viewing === null && !this.complete ? this.resolved : null);
	readonly lastStep = $derived.by(() => this.steps.length > 0 ? this.steps[this.steps.length - 1] : undefined);

	readonly audioSettings = $derived.by(() => readAudioSettings(this.#session.workspaces.current?.settings));
	readonly dictationSettings = $derived.by(() => readDictationSettings(this.#session.workspaces.current?.settings));
	readonly currentAudio = $derived.by(() =>
		this.shownCard !== null && this.shownCard.item.kind === 'speaking'
			? this.shownCard.speaking !== undefined && this.shownCard.speaking.sound !== 'none'
				? this.shownCard.speaking.audio
				: null
			: this.shownCard !== null && hearsFirst(this.shownCard.item)
			? (this.shownCard.listening ?? this.shownCard.dictation) !== undefined && (this.shownCard.listening ?? this.shownCard.dictation)?.sound !== 'none'
				? ((this.shownCard.listening ?? this.shownCard.dictation)?.audio ?? null)
				: null
			: this.shownCard !== null && hasWordAudio(this.shownCard.item)
				? cardAudio(
						this.shownCard.entry,
						this.audioMap[String(this.shownCard.item.entryId)],
						this.audioSettings,
						this.#session.aiVoice.on && this.#app.offline.online,
						this.#session.naturalVoice.usable(this.shownCard.entry.language)
					)
				: null
	);
	#listenedFor: string | null = null;
	#autoplayedFor: string | null = null;

	// The latest take of the speaking card on screen (#136): kept on this device when the card is graded, if the
	// person keeps recordings; otherwise it is only ever in memory.
	#spokenTake: { key: string; blob: Blob } | null = null;

	/**
	 * Sentences translated on a card (#184), by id: a re-show in this session
	 * shows the new translation. Not reactive: changing the entry would
	 * resolve the card on screen again.
	 */
	readonly translatedSentences = new Map<number, Sentence>();

	/**
	 * The next interval of each grade (#101): the same replay, weights and
	 * study clock as the grade itself, at the moment the card was finished.
	 * A re-show is practice (never recorded): no interval.
	 */
	readonly intervals = $derived.by((): Record<ReviewGrade, number> | null => {
		if (!this.done || this.resolved === null || this.finishedAt === null || this.resolved.item.reshow !== undefined || this.recordsAsPractice) return null;
		const item = this.resolved.item;
		return nextIntervals(
			item.virtual ? null : item.cardId,
			[...this.reviews, ...this.sessionReviews],
			new Date(this.finishedAt),
			this.weights,
			this.sessionClock
		);
	});

	/**
	 * The intervals of a step shown by Back: the same preview, from the
	 * history without the step's own review, at the moment it was finished.
	 * A practice step (a re-show) has none.
	 */
	readonly backIntervals = $derived.by((): Record<ReviewGrade, number> | null => {
		const viewing = this.viewing;
		if (viewing === null || viewing.review === null || this.recordsAsPractice) return null;
		const own = viewing.review.id;
		return nextIntervals(
			viewing.item.cardId,
			[...this.reviews, ...this.sessionReviews.filter((review) => review.id !== own)],
			new Date(viewing.finishedAt),
			this.weights,
			this.sessionClock
		);
	});

	/**
	 * canSuspend: the card on screen is a stored card (a virtual item has no
	 * row to mark until its first grade) and nothing else is running (#302).
	 * Offline too (#455): the change waits in the outbox.
	 */
	readonly canSuspend = $derived.by(() =>
		this.viewing === null && !this.complete && !this.grading && this.resolved !== null && this.resolved.item.virtual !== true
	);

	constructor(opts: StudySessionOptions) {
		const session = opts.session;
		this.#session = session;
		this.#app = opts.app;
		this.#shortcuts = opts.shortcuts;
		this.#hints = opts.hints;
		this.config = opts.config;
		this.missingConfig = opts.missingConfig;
		const config = this.config;
		this.gradeNames = {
			1: t('study.grade.again'),
			2: t('study.grade.hard'),
			3: t('study.grade.good'),
			4: t('study.grade.easy')
		};
		this.tierLabels = {
			0: t('study.session.tier0'),
			1: t('study.session.tier1'),
			2: t('study.session.tier2')
		};
		// The key map per kind, shown under the grade buttons.
		this.keyHints = {
			vocab: t('study.session.keys.vocab'),
			sentence: t('study.session.keys.sentence'),
			writing: t('study.session.keys.writing'),
			tone: t('study.session.keys.tone'),
			reverse: t('study.session.keys.reverse'),
			cloze: t('study.session.keys.cloze'),
			read: t('study.session.keys.read'),
			listening: t('study.session.keys.listening'),
			dictation: t('study.session.keys.dictation'),
			speaking: t('study.session.keys.speaking')
		};
		this.sessionSeed = sessionSeedOf(config);
		this.kinds = CARD_KINDS.filter((kind) => config.cardTypes.includes(kind));
		this.practiceMode = config.practice ?? null;
		this.recordsAsPractice = this.practiceMode !== null && recordsPractice(this.practiceMode);
		this.focusMode = this.practiceMode?.type === 'focus';
		this.practiceLabel =
			this.practiceMode === null
				? null
				: this.practiceMode.type === 'focus'
					? t('study.focus.tag')
					: this.practiceMode.type === 'ahead'
						? t('study.practice.ahead')
						: t('study.practice.cram');
		this.#mixOptions = {
			seed: this.sessionSeed,
			order: sessionTypeOrder(config),
			vocabFirst: config.mode === 'decks'
		};
		this.studyDay = session.zone.day();

		$effect(() => session.zone.onChange((next) => (this.studyDay = next)));

		$effect(() => {
			if (this.startedAt === null && this.sessionReady && this.currentItem !== undefined) this.startedAt = Date.now();
		});
		$effect(() => {
			const workspaceId = this.sessionWorkspaceId;
			if (!this.complete || this.viewing !== null || this.showGrammar) {
				this.endedAt = null;
				return;
			}
			if (this.endedAt !== null) return;
			this.endedAt = Date.now();
			this.goalView = null;
			if (workspaceId === null) return;
			void loadGoalStatus(session, workspaceId, { force: true })
				.then((view) => {
					if (this.sessionWorkspaceId !== workspaceId || view.today.metric === null || view.today.target === null) return;
					this.goalView = { text: progressText(view.today, view.sources), fraction: view.today.fraction };
				})
				.catch(() => {
					// No goal line: the rest of the summary stands.
				});
		});

		// A listening card plays its word once on its own when it appears (#135): the front is the sound. So does a
		// dictation card (#229), at its setting's speed; that first play is not a replay.
		$effect(() => {
			const current = this.resolved;
			if (current === null || !hearsFirst(current.item) || this.done || this.viewing !== null) return;
			const key = `${this.index}:${current.item.cardId}`;
			if (this.#listenedFor === key) return;
			this.#listenedFor = key;
			const heard = current.listening ?? current.dictation;
			if (heard?.sound === undefined || heard.sound === 'none') return;
			untrack(() => {
				if (current.item.kind === 'dictation') {
					this.playCurrent(this.dictationSettings.slow ? DICTATION_SLOW : undefined);
					this.dictationCard?.markPlayed();
					return;
				}
				this.playCurrent();
				this.listeningCard?.markPlayed();
			});
		});

		// Autoplay: once per card, right after the reveal, only when the workspace
		// setting is on (it is off by default).
		$effect(() => {
			const key = this.resolved === null ? '' : `${this.index}:${this.resolved.item.cardId}`;
			const due = autoplayDue({
				done: this.done,
				autoplay: this.audioSettings.autoplay,
				ready: this.audioSettled,
				playedFor: this.#autoplayedFor,
				key
			});
			if (!due || key === '') return;
			// Decided: it plays now (the recordings are in), or there is nothing to play.
			this.#autoplayedFor = key;
			untrack(() => this.playCurrent());
		});

		// Warm the next card's recording while this one is on screen.
		$effect(() => {
			const next = this.queue[this.index + 1];
			const res = next === undefined ? undefined : this.audioMap[String(next.entryId)];
			if (res !== undefined && next !== undefined && hasWordAudio(next)) {
				preloadClips(session.caches.clips, { clips: headwordClips(res), speakText: '', lang: '', deviceVoice: false });
			}
		});

		// Resolve the current item whenever it (or its entry) changes. The
		// card state resets with it, so a new card always starts unanswered.
		$effect(() => {
			const item = this.currentItem;
			const entry = this.currentEntry;
			const seq = ++this.#resolveSeq;
			// The card prepared while the previous one showed (#486), when it is still this item with this entry.
			const ready = untrack(() => this.takePrepared(item, entry));
			untrack(() => {
				this.resolved = null;
				this.done = false;
				this.suggested = null;
				this.doneMeta = {};
				this.gradeError = '';
				this.finishedAt = null;
				if (ready !== null) {
					this.#shownAt = Date.now();
					this.resolved = ready;
				}
			});
			if (item === undefined || entry === undefined || ready !== null) return;

			void untrack(() => this.resolveItem(item, entry)).then(
				(result) => {
					if (seq !== this.#resolveSeq) return;
					if (result === null) {
						this.dropIneligible(item, entry);
						return;
					}
					this.#shownAt = Date.now();
					this.resolved = result;
				},
				() => {
					if (seq === this.#resolveSeq) this.dropIneligible(item, null);
				}
			);
		});

		// Prepare the next card while this one shows (#486): load its entry and resolve it, so grading moves straight on.
		// Not for a showing of the same card or word: its resolution may change with this one's grade.
		$effect(() => {
			const current = this.resolved;
			const next = this.queue[this.index + 1];
			if (current === null || next === undefined || this.viewing !== null) return;
			if (next.cardId === current.item.cardId || next.entryId === current.item.entryId) return;
			const entry = this.entries[next.entryId];
			if (entry === undefined) {
				untrack(() => this.prefetchEntry(next.entryId));
				return;
			}
			if (this.#prepared !== null && this.#prepared.item === next && this.#prepared.entry === entry) return;
			const seq = ++this.#prepareSeq;
			const cards = untrack(() => this.cards);
			void untrack(() => this.resolveItem(next, entry)).then(
				(result) => {
					if (seq === this.#prepareSeq) this.#prepared = { item: next, entry, cards, result };
				},
				() => {
					// Resolved again when it is shown; a failure there is handled there.
				}
			);
		});

		// The screen stays on while cards are being studied; it may sleep again at the end of the session and when
		// the page is left (the effect's cleanup).
		$effect(() => {
			if (this.missingConfig || this.complete || this.loading || this.loadError !== '' || this.noWorkspace) return;
			return keepAwake();
		});

		// Refetch when the active workspace changes; the header switcher makes
		// that possible without leaving the page, and the session is
		// workspace-scoped just like the setup that created it.
		// Only the workspace is tracked: load() reads the offline state, which the
		// load itself changes (the outbox flush, a cached answer), and a tracked
		// read there reloaded the session for ever in a real browser.
		$effect(() => {
			if (this.missingConfig) return;
			const workspace = session.workspaces.current;
			untrack(() => void this.load(workspace?.id ?? null, workspace?.language ?? null));
		});
	}

	/** gradeOfKey: the grade a key press gives (study.grade.1–4), or undefined. */
	gradeOfKey = (event: KeyboardEvent): ReviewGrade | undefined => {
		return GRADES.find((grade) => this.#shortcuts.matches(`study.grade.${grade}`, event));
	};

	/** levelEntriesRequest loads the configured level, or nothing in decks mode. */
	levelEntriesRequest = async (language: string | null): Promise<LevelRequest> => {
		const config = this.config;
		if (config.mode !== 'levels') return { entries: [], unit: 'word' };
		if (config.schemeId === null || config.levelName === null) {
			return Promise.reject(new UserError('study.session.levelUnset'));
		}

		const schemes = await getSchemes();
		const scheme = schemes.find(
			(candidate) => candidate.id === config.schemeId && candidate.language === language
		);
		if (scheme !== undefined && config.levelName !== null) {
			this.sessionLevel = t('study.session.levelName', { scheme: scheme.name, level: config.levelName });
		}
		if (scheme === undefined) {
			throw new LevelWorkspaceMismatch('study.session.schemeMissing');
		}
		if (!scheme.levels.some((level) => level.name === config.levelName)) {
			throw new LevelWorkspaceMismatch('study.session.levelGone', {
				level: config.levelName ?? '',
				scheme: scheme.name
			});
		}
		return {
			entries: await getSchemeEntries(config.schemeId, config.levelName),
			unit: scheme.unit === 'character' ? 'character' : 'word'
		};
	};

	loadSessionNotes = async (workspaceId: number, seq: number): Promise<void> => {
		try {
			const [notes, cfg] = await Promise.all([loadNotes(workspaceId), loadNoteCfg(workspaceId)]);
			if (seq === this.#requestSeq && cfg.onAnswer) this.sessionNotes = notes;
		} catch {
			// Notes are optional help: a failed load shows none.
		}
	};

	grammarFinished = (runs: GrammarRun[]): void => {
		this.sessionGrammarRuns = runs;
		this.grammarDone = true;
	};

	openMenu = (): void => {
		if (this.menuCard === null || this.grading) return;
		this.menuOpen = true;
	};

	/** buryCurrent: "Not today" — the card's row is buried until the next learner day and it leaves the queue. */
	buryCurrent = async (): Promise<void> => {
		const current = this.resolved;
		const workspaceId = this.sessionWorkspaceId;
		if (!this.canSuspend || current === null || workspaceId === null) return;
		const item = current.item;
		const day = this.studyDay.today();
		this.gradeError = '';
		this.grading = true;
		try {
			await buryCards(this.#session.study, workspaceId, [item.cardId], day);
			if (this.sessionWorkspaceId !== workspaceId) return;
			this.cards = this.cards.map((card) => (card.id === item.cardId ? { ...card, buried: { day } } : card));
			if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
			this.buryUndo = { item, pos: this.index };
			this.buryNote = '';
			this.leechNote = '';
			this.queue = suspendInQueue(this.queue, this.index);
			this.gradedMessage = t('study.menu.buried');
			this.ensureEntry(this.queue[this.index]);
			await tick();
			this.focusNewCard();
		} catch (err) {
			if (this.sessionWorkspaceId === workspaceId) this.gradeError = errorText(err, t('study.menu.buryFailed'));
		} finally {
			this.grading = false;
		}
	};

	/** undoBury takes "Not today" back: the card is unburied and comes next in the session. */
	undoBury = async (): Promise<void> => {
		const undo = this.buryUndo;
		const workspaceId = this.sessionWorkspaceId;
		this.buryUndo = null;
		if (undo === null || workspaceId === null) return;
		try {
			await buryCards(this.#session.study, workspaceId, [undo.item.cardId], null);
			if (this.sessionWorkspaceId !== workspaceId) return;
			this.cards = this.cards.map((card) => {
				if (card.id !== undo.item.cardId) return card;
				const { buried: _gone, ...rest } = card;
				void _gone;
				return rest;
			});
			this.queue = unsuspendInQueue(this.queue, this.index, undo.item);
			this.gradedMessage = t('study.menu.unburied');
			this.ensureEntry(this.queue[this.index]);
		} catch (err) {
			if (this.sessionWorkspaceId === workspaceId) this.gradeError = errorText(err, t('study.menu.buryFailed'));
		}
	};

	loadEntry = async (entryId: number): Promise<void> => {
		if (this.entries[entryId] !== undefined || this.#pendingEntryId === entryId) return;

		const seq = this.#requestSeq;
		this.#pendingEntryId = entryId;
		this.entryError = '';
		try {
			// A word added offline has no saved entry page: the kept dictionaries' copy when the server cannot be reached.
			const entry = await getEntryOrOffline(entryId, (id) => this.#session.offlineDictionaries.entry(id, this.#session.user));
			if (seq !== this.#requestSeq) return;
			this.entries = { ...this.entries, [entryId]: entry };
		} catch (err) {
			if (seq !== this.#requestSeq) return;
			this.entryError = errorText(err, t('study.session.wordFailed'));
		} finally {
			if (seq === this.#requestSeq && this.#pendingEntryId === entryId) {
				this.#pendingEntryId = null;
			}
		}
	};

	/** ensureEntry loads a card's entry once, on its first display. */
	ensureEntry = (item: FlowItem | undefined): void => {
		if (item === undefined) return;
		this.entryError = '';
		if (this.entries[item.entryId] !== undefined) return;
		void this.loadEntry(item.entryId);
	};

	/**
	 * focusNewCard: after a step to the next card, focus goes to the face's heading, unless the new card already took it
	 * into its own answer field (a Recall card's typing field, a pad). A prepared card (#486) is on screen before this
	 * runs, so its own focus must not be taken away; before, the card came a moment later and focused itself after.
	 */
	focusNewCard = (): void => {
		const active = typeof document === 'undefined' ? null : document.activeElement;
		const card = this.faceHeading?.closest('.fc');
		if (
			active instanceof HTMLElement &&
			active !== this.faceHeading &&
			card?.contains(active) === true &&
			active.matches('input, textarea, select, [contenteditable="true"], [data-card-input]')
		) {
			return;
		}
		this.faceHeading?.focus();
	};

	/** prefetchEntry loads the next card's entry ahead (#486), silently: the card's own load shows any error. */
	prefetchEntry = (entryId: number): void => {
		if (this.entries[entryId] !== undefined || this.#prefetching.has(entryId) || this.#pendingEntryId === entryId) return;
		const seq = this.#requestSeq;
		this.#prefetching.add(entryId);
		getEntryOrOffline(entryId, (id) => this.#session.offlineDictionaries.entry(id, this.#session.user))
			.then(
				(entry) => {
					if (seq === this.#requestSeq && this.entries[entryId] === undefined) this.entries = { ...this.entries, [entryId]: entry };
				},
				() => {
					// Loaded again (and its error shown) when the card comes up.
				}
			)
			.finally(() => this.#prefetching.delete(entryId));
	};

	/**
	 * takePrepared: the card prepared for this item and entry (#486), once; null when there is none, it was dropped
	 * as ineligible (resolved again, so the usual path drops it) or the cards changed under a sentence or cloze card
	 * (their sentence depends on the cards).
	 */
	takePrepared = (item: FlowItem | undefined, entry: Entry | undefined): Resolved | null => {
		const prepared = this.#prepared;
		if (item === undefined || entry === undefined || prepared === null) return null;
		if (prepared.item !== item || prepared.entry !== entry) return null;
		this.#prepared = null;
		if (prepared.result === null) return null;
		if ((item.kind === 'sentence' || item.kind === 'cloze') && prepared.cards !== this.cards) return null;
		return prepared.result;
	};

	load = async (workspaceId: number | null, language: string | null): Promise<void> => {
		const session = this.#session;
		const app = this.#app;
		const config = this.config;
		const seq = ++this.#requestSeq;
		this.loading = true;
		this.loadError = '';
		this.workspaceMismatch = '';
		this.noWorkspace = false;
		this.sessionWorkspaceId = workspaceId;
		this.sessionLanguage = language ?? '';
		this.cards = [];
		this.queue = [];
		this.reserve = [];
		this.#backfillLeft = 0;
		this.reviews = [];
		this.sessionReviews = [];
		this.grammarRuns = [];
		this.drillAnswers = [];
		this.courseSteps = [];
		this.practiceAnswers = [];
		this.sessionPractice = [];
		this.steps = [];
		this.backAt = null;
		this.index = 0;
		this.reshown = 0;
		this.startedAt = null;
		this.endedAt = null;
		this.buryUndo = null;
		this.menuOpen = false;
		this.buryNote = '';
		this.leechNote = '';
		this.newLeeches = 0;
		this.leechPolicy = DEFAULT_LEECH_POLICY;
		this.orderNote = '';
		this.#segmentCache = new Map();
		this.entries = {};
		this.audioMap = {};
		this.audioSettled = false;
		this.entryError = '';
		this.gradeError = '';
		this.grading = false;
		this.#pendingEntryId = null;
		this.#prepared = null;
		this.#prepareSeq += 1;

		this.sessionNotes = new Map();
		this.deckNames = new Map();
		this.sessionLevel = '';
		this.gradedMessage = '';
		if (workspaceId === null) {
			this.noWorkspace = true;
			this.loading = false;
			return;
		}
		if (app.offline.online) void this.loadSessionNotes(workspaceId, seq);

		try {
			// Queued reviews must land before the history is read: the
			// queue is built from those events, and a review still in the
			// outbox would let the same card be graded twice. A failed
			// retry leaves the queue for the next boot and never blocks
			// the session.
			try {
				await session.outbox.flush();
			} catch {
				// The outbox retries on the next boot or reconnect.
			}
			// Duplicate cards arrive merged, their reviews re-pointed.
			const [data, levelRequest] = await Promise.all([
				loadStudyData(session.study, workspaceId),
				this.levelEntriesRequest(language)
			]);
			if (seq !== this.#requestSeq) return;

			// Offline (or answered from the saved copy): real cards only, see planCompanions.
			this.offlineSession = plansOffline(app.offline);
			// Online, the server says which words can make which companion (#288):
			// none is planned that would be dropped when shown.
			if (!this.offlineSession) {
				await session.eligibility.ensure(companionEntryIds(data.cards));
				if (seq !== this.#requestSeq) return;
			}
			// Leeches (#66): the rule acts on every card it is due on before the queue is
			// planned (answers given offline, a lowered threshold), so a suspended leech is
			// not planned. A failure waits for the next start.
			this.leechPolicy = data.leechPolicy ?? DEFAULT_LEECH_POLICY;
			if (!this.offlineSession) {
				try {
					const at = new Date().toISOString();
					const marked = await catchUpLeeches(session.study, workspaceId, data, { at });
					if (seq !== this.#requestSeq) return;
					if (marked.length > 0) data.cards = withMarks(data.cards, marked, this.leechPolicy, at);
				} catch {
					// Retried at the next start or when the card browser opens.
				}
			}
			const history = data.reviews;
			this.reviews = history;
			this.grammarRuns = data.grammarRuns;
			this.drillAnswers = data.drillAnswers ?? [];
			this.courseSteps = data.courseSteps ?? [];
			this.practiceAnswers = data.practice ?? [];
			this.weights = activeWeights(data);
			const loaded = contextForData(session.zone, data, workspaceId);
			this.sessionClock = loaded.clock;
			this.sessionVacation = loaded.vacation;
			const w = this.weights;
			this.cards = data.cards;
			const schedules = scheduleIndex(data.cards, history, w, loaded.clock);
			this.sessionKnown = knownIndex(data.cards, (cardId) => schedules.get(cardId) ?? null, data.known);
			this.deckNames = new Map(data.decks.map((deck) => [deck.id, deck.name]));
			const now = new Date();
			// The order of new cards (#75): ranks or level keys only for entries
			// that can be new; offline or on failure the order added, with a note.
			const order = this.practiceMode !== null ? { key: null, note: undefined } : await sessionNewKey(
				{
					mode: config.mode,
					order: sessionNewOrder(config),
					language: language ?? '',
					deckOrders: deckOrdersOf(config.deckIds, data.decks, data.deckSettings),
					levelUnit: levelRequest.unit,
					newEntryIds:
						config.mode === 'levels'
							? candidateNewEntries({
									cards: data.cards,
									reviews: history,
									entries: levelRequest.entries.map((entry) => entry.id),
									kinds: this.kinds
								})
							: candidateNewEntries({ cards: data.cards, reviews: history, deckIds: config.deckIds }),
					online: !this.offlineSession,
					seed: this.sessionSeed
				},
				{ packs: getFrequencyPacks, schemes: getSchemes, ranks: (language, ids) => loadRanks(session.caches.ranks, language, ids), levelKeys: (scheme) => loadLevelKeys(session.caches.levelItems, scheme) }
			);
			if (seq !== this.#requestSeq) return;
			this.orderNote = order.note ?? '';
			const keyOf = order.key;
			const practiceRequest = practiceRequestOf(config, levelRequest.entries.map((entry) => entry.id));
			const focusRequest = focusRequestOf(config);
			if (focusRequest !== null) {
				// A focus session (#76): the weakest characters' cards or the leeches, from every deck, shuffled with
				// the seed; answered as ordinary reviews.
				this.queue = planFocus({
					request: focusRequest,
					cards: data.cards,
					scheduleOf: (cardId) => schedules.get(cardId) ?? null,
					reviews: history,
					now,
					day: loaded.day,
					seed: this.sessionSeed
				}).map(fromCard);
				this.reserve = [];
				this.#backfillLeft = 0;
			} else if (practiceRequest !== null) {
				// Review ahead or cram (#303): stored cards only, in the planner's order (cram shuffled with the seed).
				this.queue = planPractice({
					request: practiceRequest,
					cards: data.cards,
					scheduleOf: (cardId) => schedules.get(cardId) ?? null,
					reviews: history,
					practice: data.practice ?? [],
					now,
					day: loaded.day,
					seed: this.sessionSeed
				}).map(fromCard);
				this.reserve = [];
				this.#backfillLeft = 0;
			} else if (config.mode === 'levels') {
				// Character levels study recognition and writing; word levels vocab
				// only. Companions are deck-only. A dropped virtual item (no stroke
				// data) is replaced from the reserve, as in a deck session.
				// A word answered today through reverse or cloze is buried: left out
				// before the limits, so the next word takes its slot.
				const ctx = contextForData(session.zone, data, workspaceId);
				const day = ctx.day;
				const buried = buriedNow({ cards: data.cards, reviews: history, now, studyDay: day });
				const plan = buildLevelPlan({
					entries: levelRequest.entries,
					cards: data.cards,
					reviews: history,
					newLimit: config.newLimit,
					reviewLimit: config.reviewLimit,
					now,
					w,
					unit: levelRequest.unit,
					kinds: this.kinds,
					ctx,
					hasStrokes: hasStrokeData,
					skip: session.eligibility.skip(),
					excludeEntries: buriedLevelEntries(buried, data.cards),
					newKey: keyOf ?? undefined,
					studyAll: config.studyAll === true
				});
				// The order of card types (#132): due first, kinds interleaved.
				this.queue = mixFlowQueue(levelSessionItems(plan.queue, data.cards, this.kinds, buried), history, this.#mixOptions);
				this.reserve = levelSessionItems(plan.reserve, data.cards, this.kinds, buried);
				this.#backfillLeft = plan.backfillLeft;
			} else {
				const plan = deckSessionPlan({
					cards: data.cards,
					reviews: history,
					deckIds: config.deckIds,
					kinds: this.kinds,
					newLimit: config.newLimit,
					reviewLimit: config.reviewLimit,
					now,
					w,
					ctx: contextForData(session.zone, data, workspaceId),
					deckSettings: data.deckSettings,
					offline: this.offlineSession,
					// Offline the words the eligibility index learned online still plan their companions; the first
					// grade writes the card, which waits in the outbox (#455).
					offlineKnown: (id) => session.eligibility.knows(id),
					language: language ?? '',
					// Words the server (or this session, when shown) found unsuitable.
					skip: session.eligibility.skip(),
					newKey: keyOf === null ? undefined : (card) => keyOf(card.entryId),
					studyAll: config.studyAll === true,
					// The mistake notebook's cards (#227): only these, when due.
					onlyCards: config.cardIds === undefined ? undefined : new Set(config.cardIds)
				});
				this.queue = mixFlowQueue(plan.queue, history, this.#mixOptions);
				this.reserve = plan.reserve;
				this.#backfillLeft = plan.backfillLeft;
			}
			this.ensureEntry(this.queue[0]);
			this.prefetchAudio(seq);
		} catch (err) {
			if (seq !== this.#requestSeq) return;
			this.queue = [];
			this.reserve = [];
			if (err instanceof LevelWorkspaceMismatch) {
				this.workspaceMismatch = errorText(err, t('study.session.schemeMissing'));
			} else {
				this.loadError = sessionStartError({
					offline: !app.offline.online || err instanceof TypeError,
					mode: config.mode,
					fallback: errorText(err, t('study.session.startFailed'))
				});
			}
		} finally {
			if (seq === this.#requestSeq) this.loading = false;
		}
	};

	/**
	 * resolveItem decides whether an item can be shown now and gathers
	 * what its card needs. Null means ineligible: the item is dropped from
	 * this session, and a virtual one is never created.
	 */
	resolveItem = async (item: FlowItem, entry: Entry): Promise<Resolved | null> => {
		// Every face shows the card's kana snapshot when it is a reading (a
		// starter deck's kana row), like the deck list.
		entry = withShownWritten(entry, item.card?.written ?? item.written);
		const language = this.sessionLanguage || entry.language;
		const now = new Date();
		const history = [...this.reviews, ...this.sessionReviews];
		const base: Resolved = {
			item,
			entry,
			sentence: null,
			chars: [],
			tier: 0,
			seed: item.cardId
		};

		switch (item.kind) {
			case 'vocab':
				return base;
			case 'sentence': {
				const usable = entry.sentences.filter((sentence) => sentence.hanzi.trim() !== '');
				// A companion takes the word's first sentence without a card;
				// an existing card keeps its own sentence, or shows the word's
				// first one when its sentence is gone.
				const sentence = resolveSentence(item, usable, cardedSentenceIds(this.cards, item.entryId));
				if (!isEligible('sentence', entry, { language, hasSentence: sentence !== null })) {
					return null;
				}
				const cardId = item.virtual ? null : item.cardId;
				return {
					...base,
					item: item.virtual ? { ...item, sentenceId: sentence?.id } : item,
					sentence,
					tier: item.tier ?? tierForCard(cardId, history, now, this.weights, this.sessionClock),
					seed: `${item.card?.id ?? item.cardId}:${reviewCountFor(cardId, history)}`
				};
			}
			case 'writing': {
				const chars = await usableChars(item.written ?? entry.written, (ch) => loadStrokeData(this.#session.caches.strokes, ch, undefined, entry.language));
				if (!isEligible('writing', entry, { language, hasSentence: false, usableChars: chars })) {
					return null;
				}
				return { ...base, chars };
			}
			case 'tone':
				return isEligible('tone', entry, { language, hasSentence: false }) ? base : null;
			case 'reverse':
				return isEligible('reverse', entry, { language, hasSentence: false }) ? base : null;
			case 'listening': {
				if (!isEligible('listening', entry, { language, hasSentence: false })) return null;
				const listening = await this.resolveListening(item, entry);
				// A planned card that cannot make a sound on this device is never created (#135); a stored one says why.
				if (listening.sound === 'none' && item.virtual) return null;
				this.fetchHomophones(item.entryId);
				return { ...base, listening };
			}
			case 'dictation': {
				if (!isEligible('dictation', entry, { language, hasSentence: false })) return null;
				const dictation = await this.resolveListening(item, entry);
				// As listening (#135): a planned card that cannot make a sound here is never created; a stored one says why.
				if (dictation.sound === 'none' && item.virtual) return null;
				return { ...base, dictation };
			}
			case 'speaking': {
				if (!isEligible('speaking', entry, { language, hasSentence: false })) return null;
				// No model never drops a speaking card (#136): the learner says it from the reading and records anyway.
				const { audio, sound } = await this.resolveListening(item, entry);
				const [accents, earlier] = await Promise.all([this.speakingAccents(entry, audio.speakText), this.firstKeptTake(item.entryId)]);
				return { ...base, speaking: { audio, sound, accents, earlier } };
			}
			case 'read': {
				// Exactly its own sentence (#184); one that is gone or blank drops the card.
				const own = readSentenceOf(item.card ?? {}, entry.sentences);
				const sentence = own === null ? null : (this.translatedSentences.get(own.id) ?? own);
				return isEligible('read', entry, { language, hasSentence: sentence !== null }) ? { ...base, sentence } : null;
			}
			case 'cloze':
				return this.resolveCloze(item, entry, language, history, now, base);
			default:
				return null;
		}
	};

	/**
	 * resolveListening finds a listening card's sound (#135): a headword clip of the installed packs (online only:
	 * recordings are not kept offline), else the AI voice when it is on and online (#301), else the device voice when
	 * the setting is on and the device has one.
	 */
	resolveListening = async (item: FlowItem, entry: Entry): Promise<NonNullable<Resolved['listening']>> => {
		const session = this.#session;
		const app = this.#app;
		const online = app.offline.online;
		let res: AudioResolution | undefined = online ? this.audioMap[String(item.entryId)] : undefined;
		if (res === undefined && online && app.auth.token) {
			res = (await resolveAudio(session.caches.audio, [item.entryId]))[String(item.entryId)];
		}
		// The AI voice (#301) only online: offline it would only delay the device voice.
		const ai = session.aiVoice.on && online;
		const voice = headwordClips(res ?? null).length === 0 && this.audioSettings.deviceVoice ? await voiceReady(entry.language) : false;
		// Without a recording, the AI voice or a device voice, the card sounds only if the server's natural voice speaks
		// its language: ask the server once per session (GET /api/speech) rather than hide the card's sound.
		if (online && !ai && !voice && headwordClips(res ?? null).length === 0 && session.naturalVoice.mayTry(entry.language)) {
			await session.naturalVoice.getSpeechStatus();
		}
		const audio = listeningAudio(entry, res, this.audioSettings, item.card?.reading, ai, session.naturalVoice.usable(entry.language));
		const sound = listeningSound(audio, voice);
		return { audio, sound, noSound: sound === 'none' ? { offline: !online, voiceOff: !this.audioSettings.deviceVoice } : null };
	};

	/** speakingAccents: the pitch accents of the reading a Japanese speaking card says (#182, #136); none on failure. */
	speakingAccents = async (entry: Entry, said: string): Promise<PitchAccentPattern[]> => {
		if (!profileOf(entry.language).kana || !this.#app.auth.token || !this.#app.offline.online) return [];
		try {
			const pitch = await getEntryPitch(entry.id);
			const reading = pitch.find((r) => r.reading === said) ?? pitch[0];
			return reading ? accentPatterns(reading) : [];
		} catch {
			return [];
		}
	};

	/** firstKeptTake: the first take of the word this person kept on this device (Keep my recordings, #136). */
	firstKeptTake = async (entryId: number): Promise<KeptTake | null> => {
		const workspace = this.sessionWorkspaceId;
		if (!this.#session.recordings.on || workspace === null) return null;
		return (await this.#session.recordings.store?.first({ workspace, entryId })) ?? null;
	};

	/**
	 * speakingModel: the model's audio of a card's Say it, to compare a take with (#519, lib/speaking/modelSource.ts):
	 * an audio-pack recording, else the AI voice's clip (the same slot Play the model plays), else the server's natural
	 * voice (the same clip Play the model plays), else the device voice spoken into a file in the Android app;
	 * undefined when none can be had here.
	 */
	speakingModel = (audio: CardAudio): (() => Promise<ModelAudio | null>) | undefined =>
		modelLoader({ audio, clips: this.#session.caches.clips, ai: this.#session.aiVoice, natural: this.#session.naturalVoice });

	/** setSpokenTake keeps the latest take of the speaking card on screen (SpeakingCard's onTake). */
	setSpokenTake = (take: { key: string; blob: Blob }): void => {
		this.#spokenTake = take;
	};

	/** fetchHomophones asks once per entry for the words that sound the same; a failure only means none are shown. */
	fetchHomophones = (entryId: number): void => {
		const key = String(entryId);
		if (key in this.homophones || !this.#app.auth.token || !this.#app.offline.online) return;
		void getHomophones(entryId).then(
			(words) => (this.homophones = { ...this.homophones, [key]: words }),
			() => undefined
		);
	};

	/** skipListening leaves a stored listening or dictation card without a sound for later: nothing is recorded, it stays due. */
	skipListening = async (item: FlowItem): Promise<void> => {
		this.#session.player.stop();
		this.dropIneligible(item, null);
		this.gradedMessage = t('flashcards.listening.skipped');
		await tick();
		this.focusNewCard();
	};

	/** segmentOf caches one sentence's segmenter matches for the session. */
	segmentOf = (language: string, sentence: Sentence): Promise<SegmentMatch[]> => {
		let found = this.#segmentCache.get(sentence.id);
		if (found === undefined) {
			const cache = this.#segmentCache;
			found = segmentBatch(language, sentence.hanzi);
			// A failed request is not cached: the next showing asks again.
			found.catch(() => cache.delete(sentence.id));
			cache.set(sentence.id, found);
		}
		return found;
	};

	/**
	 * resolveCloze picks the sentence and blanks of a cloze showing. A failed
	 * segment request rejects: the item is dropped without being remembered
	 * as ineligible (the word is checked again next session).
	 */
	resolveCloze = async (
		item: FlowItem,
		entry: Entry,
		language: string,
		history: readonly ReviewEvent[],
		now: Date,
		base: Resolved
	): Promise<Resolved | null> => {
		const candidates = clozeCandidates(entry.sentences);
		const matches = new Map<number, SegmentMatch[]>();
		await Promise.all(
			candidates.map(async (sentence) => {
				matches.set(sentence.id, await this.segmentOf(language, sentence));
			})
		);
		const cardId = item.virtual ? null : item.cardId;
		const recorded = reviewCountFor(cardId, history);
		const showing = resolveClozeShowing({
			entry,
			sentences: entry.sentences,
			matchesOf: (sentence) => matches.get(sentence.id) ?? [],
			recorded,
			fixedSentenceId: item.clozeSentenceId
		});
		if (!isEligible('cloze', entry, { language, hasSentence: false, hasCloze: showing !== null })) {
			return null;
		}
		if (showing === null) return null;
		const { prompt, sentence } = showing;
		const seed = `${item.card?.id ?? item.cardId}:${recorded}`;
		const forms = [entry.written, ...(entry.forms ?? []).map((form) => form.text)];
		const distractors = pickDistractors({
			answer: prompt.answer,
			sentence: sentence.hanzi,
			candidates: clozeDistractorPool(this.cards, this.config.deckIds, item.entryId),
			seed
		});
		const mode =
			item.clozeMode ??
			clozeMode({
				tier: tierForCard(cardId, history, now, this.weights, this.sessionClock),
				answer: prompt.answer,
				entryForms: forms,
				distractors
			});
		return {
			...base,
			item: { ...item, clozeSentenceId: sentence.id, clozeMode: mode },
			seed,
			cloze: {
				sentence,
				prompt,
				mode,
				choices: mode === 'choose' ? shuffleTokens([prompt.answer, ...distractors], seed) : [],
				accepted: acceptedClozeAnswers(prompt.answer, entry)
			}
		};
	};

	/**
	 * dropIneligible removes an ineligible item (nothing is written); a
	 * dropped companion is replaced by the next reserve companion while the
	 * session's backfill bound lasts. A non-null `entry` that definitively
	 * lacks what the kind needs (see `rememberDrop`) is ruled out in the
	 * session's eligibility index: later plans and counts skip the word for
	 * that kind. Failures that may be transient (a rejected resolution,
	 * missing stroke data) are not.
	 */
	dropIneligible = (item: FlowItem, entry: Entry | null): void => {
		if (entry !== null && rememberDrop(item, item.written ?? entry.written, entry)) {
			this.#session.eligibility.ruleOut(item.kind, item.entryId);
		}
		if (item.reshow !== undefined) {
			// A re-show that cannot be shown again is just skipped.
			this.queue = removeAt(this.queue, this.index);
			this.ensureEntry(this.queue[this.index]);
			return;
		}
		const next = dropItem({ queue: this.queue, reserve: this.reserve, backfillLeft: this.#backfillLeft }, item.cardId);
		this.queue = next.queue;
		this.reserve = next.reserve;
		this.#backfillLeft = next.backfillLeft;
		this.ensureEntry(this.queue[this.index]);
	};

	/**
	 * Resolve the recordings of the whole queue once, for signed-in users:
	 * one request per 200 entries. A failure only means no recordings; a
	 * card never waits on it.
	 */
	prefetchAudio = (seq: number): void => {
		const ids = [...this.queue, ...this.reserve].filter(hasWordAudio).map((i) => i.entryId);
		if (!this.#app.auth.token || ids.length === 0) {
			this.audioSettled = true;
			return;
		}
		void resolveAudio(this.#session.caches.audio, ids).then((found) => {
			if (seq !== this.#requestSeq) return;
			this.audioMap = found;
			this.audioSettled = true;
		});
	};

	/** playCurrent plays the card's word; `rate` 0.75 is a dictation card's slow playback (#229). */
	playCurrent = (rate?: number): void => {
		const currentAudio = this.currentAudio;
		if (!canSound(currentAudio) || currentAudio === null) return;
		void activate(this.#session.player, currentAudio, currentAudio.lang, rate === 1 ? undefined : rate).catch(() => {});
	};

	retryLoad = (): void => {
		void this.load(this.#session.workspaces.current?.id ?? null, this.#session.workspaces.current?.language ?? null);
	};

	retryEntry = (): void => {
		this.ensureEntry(this.currentItem);
	};

	/** goBack shows the card graded before the one shown (Back, key Z). */
	goBack = async (): Promise<void> => {
		if (this.grading) return;
		const at = backFrom(this.steps.length, this.backAt);
		if (at === null) return;
		this.backAt = at;
		await tick();
		this.faceHeading?.focus();
	};

	/** leaveBack returns to the current card without a change (Return, Escape). */
	leaveBack = async (): Promise<void> => {
		if (this.backAt === null) return;
		this.backAt = null;
		await tick();
		this.faceHeading?.focus();
	};

	/**
	 * regrade changes the grade of the step shown by Back: the same grade
	 * changes nothing; a recorded step gets a replacing review (the outbox
	 * keeps it on failure), a practice step only its queue effect; both
	 * undo the old grade's re-show and apply the new one (regradeQueue).
	 * Then the current card is shown again.
	 */
	regrade = async (value: ReviewGrade): Promise<void> => {
		const at = this.backAt;
		const workspaceId = this.sessionWorkspaceId;
		if (at === null || this.grading || workspaceId === null) return;
		const step = this.steps[at];
		if (step === undefined || step.suspended === true) return;
		const action = regradeAction(step, value);
		if (action === 'none') {
			await this.leaveBack();
			return;
		}
		const shownIntervals = this.backIntervals;
		this.grading = true;
		try {
			let review = step.review;
			if (action === 'replace' && review !== null) {
				const next = await this.#session.outbox.recordReplacement(review, value);
				if (this.sessionWorkspaceId !== workspaceId) return;
				// Not kept (its workspace was deleted): the notice said so.
				if (next === null) return;
				// A practice answer is replaced by a practice answer (#303).
				if (next.type === 'practice') this.sessionPractice = replaceSessionReview(this.sessionPractice, review.id, next);
				else this.sessionReviews = replaceSessionReview(this.sessionReviews, review.id, next);
				review = next;
			}
			this.queue = regradeQueue(this.queue, this.index, step, value);
			this.steps = this.steps.map((other, i) => (i === at ? { ...other, grade: value, review } : other));
			// A changed grade undoes the leech this answer made, or (now Again) asks the rule (#66).
			if (step.leech !== undefined && value !== 1) await this.undoLeech(at, workspaceId);
			else if (step.leech === undefined && value === 1 && review?.type === 'review') await this.leechAfterAnswer(at, workspaceId, this.index + 1);
			if (this.sessionWorkspaceId !== workspaceId) return;
			const names = this.gradeNames;
			this.gradedMessage = this.recordsAsPractice
				? t('study.session.practiceRegraded', { grade: names[value] })
				: shownIntervals === null
					? t('study.session.regrade.changedPractice', { grade: names[value] })
					: t('study.session.regrade.changed', { grade: names[value], when: longInterval(shownIntervals[value]) });
			this.backAt = null;
			this.ensureEntry(this.queue[this.index]);
			await tick();
			this.faceHeading?.focus();
		} finally {
			this.grading = false;
		}
	};

	/**
	 * leechAfterAnswer asks the leech rule about the card of step `at`, whose
	 * Again was just recorded (#66, docs/contracts/study/leeches.json). Due and
	 * online, the card's rows are written (tag, mark, with suspend a leech
	 * suspension; its showings from `frontier` on leave the queue) and the step keeps the
	 * rows as they were for Back. Offline only the line is said: the next online
	 * start writes it. A failed write is silent: the next start retries.
	 */
	leechAfterAnswer = async (at: number, workspaceId: number, frontier: number): Promise<void> => {
		const step = this.steps[at];
		if (step === undefined) return;
		const cardId = step.item.cardId;
		const card = this.cards.find((c) => c.id === cardId);
		const verdict = leechAtAnswer(this.leechPolicy, card, [...this.reviews, ...this.sessionReviews]);
		if (!verdict.due || card === undefined) return;
		const policy = this.leechPolicy;
		const when = new Date().toISOString();
		if (this.offlineSession) {
			this.cards = this.cards.map((c) => (c.id === cardId ? sessionCopy(policy, c, verdict.lapses, when, true) : c));
			this.leechNote = leechNoteText(verdict.lapses, 'offline');
			return;
		}
		try {
			const before = await markLeeches(this.#session.study, workspaceId, [{ cardId, lapses: verdict.lapses }], policy, { at: when });
			if (this.sessionWorkspaceId !== workspaceId) return;
			const suspends = policy.action === 'suspend' && card.suspended === undefined;
			this.cards = this.cards.map((c) => (c.id === cardId ? sessionCopy(policy, c, verdict.lapses, when, false) : c));
			if (suspends) this.queue = dropUpcoming(this.queue, frontier, cardId);
			this.steps = this.steps.map((other, i) => (i === at ? { ...other, leech: { before, card } } : other));
			this.newLeeches += 1;
			this.leechNote = leechNoteText(verdict.lapses, suspends ? 'suspended' : 'tagged');
		} catch {
			// The next session start (or the card browser) writes it.
		}
	};

	/** undoLeech writes the rows of step `at` back as they were before its answer made the card a leech. */
	undoLeech = async (at: number, workspaceId: number): Promise<void> => {
		const step = this.steps[at];
		const made = step?.leech;
		if (step === undefined || made === undefined) return;
		try {
			await restoreCards(this.#session.study, workspaceId, made.before, { onlyLive: true });
			if (this.sessionWorkspaceId !== workspaceId) return;
			this.cards = this.cards.map((c) => (c.id === made.card.id ? made.card : c));
			this.steps = this.steps.map((other, i) => {
				if (i !== at) return other;
				const { leech: _gone, ...rest } = other;
				void _gone;
				return rest;
			});
			this.newLeeches = Math.max(0, this.newLeeches - 1);
			this.leechNote = '';
		} catch {
			// The card stays a leech; the learner can untag it in the card browser.
		}
	};

	/**
	 * suspendCurrent suspends the card on screen (#302, key S): its row gains
	 * extra.suspended, it and its pending re-shows leave the queue and the
	 * next card shows. Back reaches the step, where Unsuspend undoes it.
	 */
	suspendCurrent = async (): Promise<void> => {
		const current = this.resolved;
		const workspaceId = this.sessionWorkspaceId;
		if (!this.canSuspend || current === null || workspaceId === null) return;
		const item = current.item;
		this.gradeError = '';
		this.grading = true;
		try {
			await suspendCards(this.#session.study, workspaceId, [item.cardId]);
			if (this.sessionWorkspaceId !== workspaceId) return;
			this.steps = pushStep(this.steps, {
				pos: this.index,
				item,
				grade: null,
				suspended: true,
				suggested: null,
				finishedAt: this.finishedAt ?? Date.now(),
				review: null,
				tier: current.tier,
				shown: current
			});
			this.cards = this.cards.map((card) => (card.id === item.cardId ? { ...card, suspended: { at: new Date().toISOString(), reason: 'manual' } } : card));
			if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
			this.buryNote = '';
			this.leechNote = '';
			this.queue = suspendInQueue(this.queue, this.index);
			this.gradedMessage = suspendedNote(this.#shortcuts.keysOf('study.back'));
			this.ensureEntry(this.queue[this.index]);
			await tick();
			this.focusNewCard();
		} catch (err) {
			if (this.sessionWorkspaceId === workspaceId) this.gradeError = errorText(err, t('study.session.suspendFailed'));
		} finally {
			this.grading = false;
		}
	};

	/** unsuspendStep undoes a suspend shown by Back: the card comes again after the current one. */
	unsuspendStep = async (): Promise<void> => {
		const at = this.backAt;
		const workspaceId = this.sessionWorkspaceId;
		if (at === null || this.grading || workspaceId === null) return;
		const step = this.steps[at];
		if (step === undefined || step.suspended !== true) return;
		this.gradeError = '';
		this.grading = true;
		try {
			await unsuspendCards(this.#session.study, workspaceId, [step.item.cardId]);
			if (this.sessionWorkspaceId !== workspaceId) return;
			this.cards = this.cards.map((card) => {
				if (card.id !== step.item.cardId) return card;
				const { suspended: _gone, ...rest } = card;
				void _gone;
				return rest;
			});
			this.queue = unsuspendInQueue(this.queue, this.index, step.item);
			this.steps = this.steps.filter((_, i) => i !== at);
			this.gradedMessage = t('study.session.unsuspendedNote');
			this.backAt = null;
			this.ensureEntry(this.queue[this.index]);
			await tick();
			this.faceHeading?.focus();
		} catch (err) {
			if (this.sessionWorkspaceId === workspaceId) this.gradeError = errorText(err, t('study.session.unsuspendFailed'));
		} finally {
			this.grading = false;
		}
	};

	/** withSuspendKey adds "S suspends" while the card on screen can be suspended. */
	withSuspendKey = (keys: string): string => {
		return this.canSuspend ? t('study.session.keysSuspend', { keys }) : keys;
	};

	/** The card's first deck (General for general) and its level ("JLPT kanji N5"), each a tag on the face (#286). */
	deckAndLevel = (item: FlowItem): { deck: string | null; level: string | null } => {
		const deckId = (item.card?.deckIds ?? item.deckIds ?? [])[0];
		const deck =
			deckId === undefined ? '' : deckId === 'general' ? t('flashcards.deck.general') : (this.deckNames.get(deckId) ?? '');
		const entry = this.entries[item.entryId];
		const badge = entry?.badges?.[0];
		const level =
			this.sessionLevel ||
			(badge === undefined ? '' : t('study.session.levelName', { scheme: badge.schemeName, level: badge.levelName }));
		return { deck: deck || null, level: level || null };
	};

	/** onCardDone unlocks grading and preselects the card's suggestion. */
	onCardDone = async (result: CardResult): Promise<void> => {
		if (this.resolved === null || this.done) return;
		this.finishedAt = Date.now();
		this.done = true;
		this.#suggestionFocusedAt = null;
		// Easy is never suggested automatically.
		const card = { suggested: result.suggested === 4 ? 3 : result.suggested, meta: result.meta };
		// A hint asked for with the Hint control lowers the suggestion and counts in meta.hints (hints.ts).
		const hinted = applyHints(card, this.#hints.cardHints?.used ?? 0);
		this.suggested = hinted.suggested;
		this.doneMeta = { ...hinted.meta, durationMs: Math.max(0, Date.now() - this.#shownAt) };
		if (this.suggested !== null) {
			// Focus the suggestion so Enter/Space (or 1–4) confirms it and a
			// tile or pad no longer holds focus.
			await tick();
			const button = this.gradeButtons[this.suggested - 1];
			if (button) {
				button.focus();
				this.#suggestionFocusedAt = Date.now();
			}
		}
	};

	// The card face's onDone: the current card finishes; a card shown by Back is already done.
	readonly onCardShown = (result: CardResult): Promise<void> => this.onCardDone(result);
	readonly noop = (): void => {};

	/** withBackKey adds "Z goes back" to the key line once something was graded. */
	withBackKey = (keys: string): string => {
		return this.steps.length > 0 ? t('study.session.regrade.keysWithBack', { keys }) : keys;
	};

	/** withHintKey adds "H shows a hint" while the card still has a hint to offer (#215). */
	withHintKey = (keys: string): string => {
		return this.#hints.cardHints?.canReveal ? t('study.session.keysHint', { keys }) : keys;
	};

	revealByKey = (): void => {
		const resolved = this.resolved;
		if (resolved === null || !revealsOnKey(resolved.item.kind)) return;
		// A reverse card finishes through its own path, so what was typed and the
		// shown reading count (suggestion and hint) like the Show answer button.
		if (resolved.item.kind === 'reverse' && this.reverseCard !== null) {
			this.reverseCard.finish();
			return;
		}
		// A dictation card (#229) likewise checks what was typed and counts its replays.
		if (resolved.item.kind === 'dictation' && this.dictationCard !== null) {
			this.dictationCard.finish();
			return;
		}
		void this.onCardDone({ suggested: null, meta: {} });
	};

	/** keepSpokenTake: a graded speaking card's last take goes to this device's kept recordings, if the person keeps them. */
	keepSpokenTake = (item: FlowItem, workspaceId: number): void => {
		const take = this.#spokenTake;
		this.#spokenTake = null;
		if (item.kind !== 'speaking' || take === null || take.key !== `${this.index}:${item.cardId}` || !this.#session.recordings.on) return;
		void this.#session.recordings.store?.keep({ workspace: workspaceId, entryId: item.entryId }, take.blob, new Date());
	};

	/**
	 * submitGrade runs the extracted grade transaction with the card's
	 * real kind as the mode. A virtual item creates its card first inside
	 * gradeItem (only now: abandoning a session creates nothing), so the
	 * review always names a real id; a failure leaves the queue untouched
	 * and surfaces inline. recordReview keeps a failed POST in the outbox.
	 */
	submitGrade = async (
		value: ReviewGrade,
		source: 'key-digit' | 'click' | 'activation'
	): Promise<void> => {
		const session = this.#session;
		const current = this.resolved;
		const workspaceId = this.sessionWorkspaceId;
		if (!this.done || current === null || workspaceId === null || this.grading) return;
		if (
			shouldIgnoreGrade({
				now: Date.now(),
				focusedAt: this.#suggestionFocusedAt,
				source,
				hadSuggestion: this.suggested !== null
			})
		) {
			return;
		}

		const item = current.item;
		const meta: ReviewMeta = { ...this.doneMeta };
		const shownIntervals = this.intervals;
		const practiceMode = this.practiceMode;
		const recordsAsPractice = this.recordsAsPractice;

		this.gradeError = '';
		this.grading = true;
		try {
			const step = await applyGrade({
				queue: this.queue,
				index: this.index,
				grade: value,
				tier: current.tier,
				cloze:
					item.kind === 'cloze' && item.clozeSentenceId !== undefined && item.clozeMode !== undefined
						? { sentenceId: item.clozeSentenceId, mode: item.clozeMode }
						: undefined,
				record: () =>
					gradeItem({
						item,
						grade: value,
						workspaceId,
						mode: item.kind,
						meta,
						currentWorkspaceId: session.workspaces.current?.id ?? null,
						entry: current.entry,
						addCard: withStudy(session.study, addCard),
						recordReview:
							practiceMode !== null && practiceMode.type !== 'focus' && recordsAsPractice
								? (ws, cardId, grade, mode, meta) =>
										session.outbox.recordPractice(ws, cardId, grade, mode ?? item.kind, practiceMode.type, meta)
								: (...args) => session.outbox.recordReview(...args)
					})
			});
			if (!step.ok) {
				if (this.sessionWorkspaceId === workspaceId) this.gradeError = step.error;
				return;
			}
			if (this.sessionWorkspaceId !== workspaceId) return;
			buzzOnGrade(session.workspaces.current?.settings, value);
			this.keepSpokenTake(item, workspaceId);

			const result = step.recorded;
			let recorded: AnswerEvent | null = null;
			if (result === null) {
				// A re-show is practice: no review event, so FSRS, XP, streak and
				// the log count the card once.
				this.reshown += 1;
			} else {
				// addCard may hand back a card this page already holds.
				if (result.created && !this.cards.some((card) => card.id === result.card.id)) {
					this.cards = [...this.cards, result.card];
				}
				// The recorded event itself, so Back can name it (#131). A review
				// that was not kept (its workspace is gone) has no id to name: its
				// step changes the session only, like practice.
				recorded = result.review ?? null;
				if (recordsAsPractice) {
					// A practice answer (#303): EXP and the streak only; a lost one (its workspace is gone) counts nowhere.
					if (recorded?.type === 'practice') this.sessionPractice = [...this.sessionPractice, recorded];
				} else {
					this.sessionReviews = [
						...this.sessionReviews,
						recorded?.type === 'review' ? recorded : sessionReview(result.card, value, workspaceId, item.kind, meta)
					];
				}
			}
			const gradedItem =
				result === null ? item : { ...item, cardId: result.card.id, virtual: false, card: result.card };
			this.steps = pushStep(this.steps, {
				pos: this.index,
				item: gradedItem,
				grade: value,
				suggested: this.suggested,
				finishedAt: this.finishedAt ?? Date.now(),
				review: recorded,
				tier: current.tier,
				shown: { ...current, item: gradedItem }
			});
			const names = this.gradeNames;
			this.gradedMessage = recordsAsPractice
				? t('study.session.practiceGraded', { grade: names[value] })
				: shownIntervals === null
					? t('study.session.gradedPractice', { grade: names[value] })
					: t('study.session.graded', { grade: names[value], when: longInterval(shownIntervals[value]) });
			// The grade bar goes with the card; the next card's heading takes the
			// focus (below), so Space/Enter keep reaching the window.
			if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
			this.buryNote = '';
			this.leechNote = '';
			if (result !== null && !recordsAsPractice) {
				// The answer may bury the word's other cards until tomorrow (a practice answer buries nothing, #303).
				const next = buryAfterAnswer({ queue: step.queue, reserve: this.reserve, backfillLeft: this.#backfillLeft }, this.index, {
					kind: item.kind,
					entryId: item.entryId,
					cardId: item.cardId
				});
				if (next.buried > 0) {
					this.buryNote = t('study.session.buried', { count: next.buried });
				}
				this.queue = next.plan.queue;
				this.reserve = next.plan.reserve;
				this.#backfillLeft = next.plan.backfillLeft;
			} else {
				this.queue = step.queue;
			}
			this.index = step.index;
			// Leeches (#66): an Again recorded as a review may make the card a leech now.
			if (value === 1 && recorded?.type === 'review') {
				await this.leechAfterAnswer(this.steps.length - 1, workspaceId, this.index);
				if (this.sessionWorkspaceId !== workspaceId) return;
			}
			this.ensureEntry(this.queue[this.index]);
			// Screen readers hear the new card; keyboard users keep Space/Enter.
			await tick();
			this.focusNewCard();
		} finally {
			this.grading = false;
		}
	};

	/**
	 * Key map: vocab and reverse — Space/Enter reveal, then 1–4 grade. Other kinds own
	 * their keys until the learner finishes the card (tone uses 1–5 for
	 * tones), then 1–4 grade. The runner never handles a key before then.
	 */
	onKeydown = (event: KeyboardEvent): void => {
		const shortcuts = this.#shortcuts;
		// The registry refuses held, handled, composing and Ctrl/Meta presses (lib/shortcuts).
		if (event.defaultPrevented || event.repeat) return;
		// Back (#131): Z steps back, Escape returns; never into a field or a card's input.
		if (!blocksGradeKeys(event.target)) {
			if (shortcuts.matches('study.back', event) && this.steps.length > 0 && !this.grading) {
				event.preventDefault();
				void this.goBack();
				return;
			}
			if (shortcuts.matches('study.leave', event) && this.viewing !== null) {
				event.preventDefault();
				void this.leaveBack();
				return;
			}
			// Suspend (#302): S (study.suspend), before or after the answer.
			if (shortcuts.matches('study.suspend', event) && this.canSuspend) {
				event.preventDefault();
				void this.suspendCurrent();
				return;
			}
		}
		const viewing = this.viewing;
		if (viewing !== null) {
			if (blocksGradeKeys(event.target) || viewing.suspended === true) return;
			const value = this.gradeOfKey(event);
			if (value !== undefined) {
				event.preventDefault();
				void this.regrade(value);
			}
			return;
		}
		const current = this.resolved;
		if (current === null || this.complete) return;

		if (!this.done) {
			// A listening card's front is its sound (#135): P plays it again before the answer too.
			if (current.item.kind === 'listening' && !isInteractive(event.target) && shortcuts.matches('study.play', event) && canSound(this.currentAudio)) {
				event.preventDefault();
				this.playCurrent();
				return;
			}
			// A speaking card (#136) plays its model with P before it is done too.
			if (current.item.kind === 'speaking' && !isInteractive(event.target) && shortcuts.matches('study.play', event) && canSound(this.currentAudio)) {
				event.preventDefault();
				this.playCurrent();
				return;
			}
			// A dictation card (#229) replays with P, or Alt+P from its field (study.play is a field shortcut); it counts.
			if (current.item.kind === 'dictation' && shortcuts.matches('study.play', event) && canSound(this.currentAudio)) {
				event.preventDefault();
				this.dictationCard?.replay();
				return;
			}
			if (!revealsOnKey(current.item.kind) || isInteractive(event.target)) return;
			if (shortcuts.matches('study.reveal', event)) {
				event.preventDefault();
				this.revealByKey();
			}
			return;
		}

		if (blocksGradeKeys(event.target)) return;
		if (shortcuts.matches('study.play', event) && canSound(this.currentAudio)) {
			// Only after the reveal: this branch is past the `!done` return.
			event.preventDefault();
			this.playCurrent();
			return;
		}
		const value = this.gradeOfKey(event);
		if (value !== undefined) {
			event.preventDefault();
			void this.submitGrade(value, 'key-digit');
		}
	};
}
