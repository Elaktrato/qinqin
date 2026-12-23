// The study session's state (#101, routes/study/session): the queue, the card on screen, Back's steps (#131), the
// menu (#359), the leech line (#66), the session-done timestamps and goal, and grammar review (#181). One per session
// page, built during the page's init: its effects are created in the constructor in the order they had in the page
// (study day, started at, ended at, the first listening play, autoplay, warming the next clip, resolving the current
// item, keep awake, the workspace load), so they run as they did there. The page keeps the context reads, the
// navigation and the markup; the face (SessionFace) binds the heading, the grade buttons and the card instances to
// fields here. The work itself is in the modules beside it (#477): resolving an item (sessionResolve), loading
// (sessionLoad, sessionEntries), grading (sessionGrading), the card menu (sessionCardMenu), the keys (sessionKeys)
// and the labels (sessionLabels); each gets this controller and its SessionDeps.
import { t } from '#lib/i18n/index.ts';
import { tick, untrack } from 'svelte';
import { keepAwake } from '#lib/native/awake.ts';
import type { AudioResolution } from '#lib/api/audio.ts';
import { activate, canSound, headwordClips } from '#lib/audio/button.ts';
import { readAudioSettings } from '#lib/audio/settings.ts';
import { autoplayDue, preloadClips } from '#lib/audio/cue.ts';
import type { ShortcutStore } from '#lib/shortcuts/store.svelte.ts';
import { keyLabel } from '#lib/shortcuts/labels.ts';
import { SHORTCUTS } from '#lib/shortcuts/registry.ts';
import type { Entry, SegmentMatch, Sentence } from '#lib/api/types.ts';
import type ReverseCard from '#lib/features/flashcards/cards/ReverseCard.svelte';
import type ListeningCard from '#lib/features/flashcards/cards/ListeningCard.svelte';
import type DictationCard from '#lib/features/flashcards/cards/DictationCard.svelte';
import type { PitchAccentPattern } from '#lib/speaking/japanese.ts';
import type { KeptTake } from '#lib/speaking/recordings.ts';
import { modelLoader, type ModelAudio } from '#lib/speaking/modelSource.ts';
import { DICTATION_SLOW, readDictationSettings } from '#lib/features/flashcards/cards/dictation.ts';
import type { Homophone } from '#lib/api/homophones.ts';
import type { CardAudio } from '#lib/audio/cue.ts';
import { EMPTY_KNOWN_INDEX, type KnownIndex } from '#lib/studycore/known.ts';
import type { CardResult, FlowItem } from '#lib/features/flashcards/session/cardFlow.ts';
import { backFrom, type GradedStep } from '#lib/features/flashcards/session/regrade.ts';
import { IDENTITY_CLOCK, type StudyClock } from '#lib/studycore/studyClock.ts';
import type { Run } from '#lib/studycore/vacation.ts';
import type { GrammarRun } from '#lib/studycore/grammarRuns.ts';
import { GRAMMAR_ID, featureEnabled } from '#lib/features/index.ts';
import type { CourseStep } from '#lib/studycore/courseCounting.ts';
import type { DrillAnswer } from '#lib/studycore/drills.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { progressOf } from '#lib/features/flashcards/session/requeue.ts';
import { loadGoalStatus } from '#lib/goals/loadGoal.ts';
import { progressText } from '#lib/goals/goalText.ts';
import { recordsPractice } from '#lib/features/flashcards/session/practiceSession.ts';
import { DEFAULT_LEECH_POLICY, type LeechPolicy } from '#lib/studycore/leech.ts';
import { sessionSeedOf, type StudySessionConfig } from '#lib/features/flashcards/session/session.ts';
import {
	CARD_KINDS,
	type PracticeEvent,
	type ReviewEvent,
	type ReviewGrade,
	type ReviewMeta,
	type StudyCard,
	type StudyCardKind
} from '#lib/studycore/types.ts';
import type { SaladTier } from '#lib/exercises/wordSalad.ts';
import { nextIntervals } from '#lib/studycore/scheduler.ts';
import type { AppContext } from '#lib/context/app.svelte.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { SessionHints } from './sessionHints.svelte';
import * as sessionResolve from './sessionResolve.ts';
import * as sessionLoad from './sessionLoad.ts';
import * as sessionEntries from './sessionEntries.ts';
import * as sessionGrading from './sessionGrading.ts';
import * as sessionCardMenu from './sessionCardMenu.ts';
import * as sessionKeys from './sessionKeys.ts';
import * as sessionRescue from './sessionRescue.ts';
import type { RescueChange } from '#lib/features/flashcards/rescue/rescue.ts';
import { hasWordAudio, hearsFirst, type Resolved } from './sessionResolve.ts';
import type { LevelRequest } from './sessionLoad.ts';
import { GRADES, STUDY_SCOPES } from './sessionKeys.ts';
import { deckAndLevel, practiceLabelOf, sessionLabels } from './sessionLabels.ts';
import { newBook, type SessionDeps } from './sessionDeps.ts';

export { hasWordAudio, hearsFirst, type Resolved } from './sessionResolve.ts';
export { LevelWorkspaceMismatch, sessionConfigPresent } from './sessionLoad.ts';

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

/** The study session's state (#101); one per session page, built during its init so its effects run in order. */
export class StudySessionController {
	readonly #session: Session;
	readonly #shortcuts: ShortcutStore;
	readonly #hints: SessionHints;
	/** What the helper modules (sessionResolve, sessionLoad, ...) get besides the public fields. */
	readonly #deps: SessionDeps;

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

	readonly ownKeys = $derived.by(() =>
		SHORTCUTS.some(
			(s) => STUDY_SCOPES.has(s.scope) && !s.fixed && this.#shortcuts.keysOf(s.id).join(' ') !== s.keys.join(' ')
		)
	);
	readonly ownKeysLine = $derived.by(() => {
		const help = this.#shortcuts.keysOf('global.help');
		return help.length > 0
			? t('study.session.keysCustom', { key: keyLabel(help[0]).text })
			: t('study.session.keysCustomNoHelp');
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
	// Leech rescue (sessionRescue.ts): the card the leech line is about (null: none, or offline), whether its sheet is
	// open, a write running and its failure.
	leechCardId = $state<string | null>(null);
	rescueOpen = $state(false);
	rescueBusy = $state(false);
	rescueError = $state('');
	/** The cards rescued in this session: a changed grade never brings them back into its queue. */
	rescued = $state.raw<ReadonlySet<string>>(new Set());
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
	/** Reveal and grade keys pressed while a grade saved, for the next cards in order (sessionKeys.ts). */
	heldKeys = $state.raw<KeyboardEvent[]>([]);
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
	#resolveSeq = 0;
	gradeButtons = $state<(HTMLButtonElement | null)[]>([]);

	readonly currentItem = $derived.by(() => this.queue[this.index]);
	// The step shown by Back, and what the face shows: that step's card
	// (answer side, the exercise not replayed) or the current card.
	readonly viewing = $derived.by(() => (this.backAt === null ? null : (this.steps[this.backAt] ?? null)));
	readonly shownCard = $derived.by(() => (this.viewing !== null ? this.viewing.shown : this.resolved));
	readonly shownDone = $derived.by(() => this.viewing !== null || this.done);
	readonly queueProgress = $derived.by(() => progressOf(this.queue, this.index));
	readonly currentEntry = $derived.by(() =>
		this.currentItem === undefined ? undefined : this.entries[this.currentItem.entryId]
	);

	readonly complete = $derived.by(
		() =>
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
	readonly grammarOn = $derived.by(
		() => this.#session.features.status === 'ready' && featureEnabled(GRAMMAR_ID, this.#session.features.list)
	);
	readonly grammarPending = $derived.by(() => this.config.grammar === true && this.grammarOn && !this.grammarDone);
	readonly sessionReady = $derived.by(
		() => !this.missingConfig && !this.workspaceMismatch && !this.loadError && !this.noWorkspace && !this.loading
	);
	readonly showGrammar = $derived.by(
		() =>
			this.sessionReady &&
			this.grammarPending &&
			(this.queue.length === 0 || (this.complete && this.viewing === null))
	);

	// The session-done board (#359): when the first card showed and when the last was answered; today's goal.
	startedAt = $state<number | null>(null);
	endedAt = $state<number | null>(null);
	goalView = $state.raw<{ text: string; fraction: number } | null>(null);

	// The card menu (#359, design §12): a long press on the card, its options button or the context-menu key.
	menuOpen = $state(false);
	/** A bury Undo can take back: the item, where it was and the card as it was. */
	buryUndo = $state.raw<{ item: FlowItem; pos: number } | null>(null);
	readonly menuCard = $derived.by(() => (this.viewing === null && !this.complete ? this.resolved : null));
	readonly lastStep = $derived.by(() => (this.steps.length > 0 ? this.steps[this.steps.length - 1] : undefined));

	readonly audioSettings = $derived.by(() => readAudioSettings(this.#session.workspaces.current?.settings));
	readonly dictationSettings = $derived.by(() => readDictationSettings(this.#session.workspaces.current?.settings));
	/** The person's dictionary order (dictionaryPrefs: their own, else the interface language's first). */
	readonly dictionaryOrder = $derived.by(
		() => this.#session.dictionaries.prefs(this.#session.workspaces.current).order
	);
	readonly currentAudio = $derived.by(() => sessionResolve.currentAudioOf(this, this.#deps));
	#listenedFor: string | null = null;
	#autoplayedFor: string | null = null;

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
		if (
			!this.done ||
			this.resolved === null ||
			this.finishedAt === null ||
			this.resolved.item.reshow !== undefined ||
			this.recordsAsPractice
		)
			return null;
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
	 * row to mark until its first grade) and nothing else is running (#302), a leech rescue's write included.
	 * Offline too (#455): the change waits in the outbox.
	 */
	readonly canSuspend = $derived.by(
		() =>
			this.viewing === null &&
			!this.complete &&
			!this.grading &&
			!this.rescueBusy &&
			this.resolved !== null &&
			this.resolved.item.virtual !== true
	);

	constructor(opts: StudySessionOptions) {
		const session = opts.session;
		this.#session = session;
		this.#shortcuts = opts.shortcuts;
		this.#hints = opts.hints;
		this.#deps = { session, app: opts.app, shortcuts: opts.shortcuts, hints: opts.hints, book: newBook() };
		this.config = opts.config;
		this.missingConfig = opts.missingConfig;
		const config = this.config;
		({ gradeNames: this.gradeNames, tierLabels: this.tierLabels, keyHints: this.keyHints } = sessionLabels());
		this.sessionSeed = sessionSeedOf(config);
		this.kinds = CARD_KINDS.filter((kind) => config.cardTypes.includes(kind));
		this.practiceMode = config.practice ?? null;
		this.recordsAsPractice = this.practiceMode !== null && recordsPractice(this.practiceMode);
		this.focusMode = this.practiceMode?.type === 'focus';
		this.practiceLabel = practiceLabelOf(this.practiceMode);
		this.studyDay = session.zone.day();

		$effect(() => session.zone.onChange((next) => (this.studyDay = next)));

		$effect(() => {
			if (this.startedAt === null && this.sessionReady && this.currentItem !== undefined)
				this.startedAt = Date.now();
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
					if (
						this.sessionWorkspaceId !== workspaceId ||
						view.today.metric === null ||
						view.today.target === null
					)
						return;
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
				preloadClips(session.caches.clips, {
					clips: headwordClips(res),
					speakText: '',
					lang: '',
					deviceVoice: false
				});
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
					this.#deps.book.shownAt = Date.now();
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
					this.#deps.book.shownAt = Date.now();
					this.resolved = result;
				},
				() => {
					if (seq === this.#resolveSeq) this.dropIneligible(item, null);
				}
			);
		});

		// Keys pressed while the last grade saved (sessionKeys.ts) go to the next card once it is on screen.
		$effect(() => {
			if (this.heldKeys.length === 0 || this.grading || this.resolved === null) return;
			untrack(() => this.releaseHeldKeys());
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
			if (
				this.#deps.book.prepared !== null &&
				this.#deps.book.prepared.item === next &&
				this.#deps.book.prepared.entry === entry
			)
				return;
			const seq = ++this.#deps.book.prepareSeq;
			const cards = untrack(() => this.cards);
			void untrack(() => this.resolveItem(next, entry)).then(
				(result) => {
					if (seq === this.#deps.book.prepareSeq)
						this.#deps.book.prepared = { item: next, entry, cards, result };
				},
				() => {
					// Resolved again when it is shown; a failure there is handled there.
				}
			);
		});

		// The screen stays on while cards are being studied; it may sleep again at the end of the session and when
		// the page is left (the effect's cleanup).
		$effect(() => {
			if (this.missingConfig || this.complete || this.loading || this.loadError !== '' || this.noWorkspace)
				return;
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

	levelEntriesRequest = (language: string | null): Promise<LevelRequest> =>
		sessionLoad.levelEntriesRequest(this, this.#deps, language);

	loadSessionNotes = (workspaceId: number, seq: number): Promise<void> =>
		sessionLoad.loadSessionNotes(this, this.#deps, workspaceId, seq);

	grammarFinished = (runs: GrammarRun[]): void => {
		this.sessionGrammarRuns = runs;
		this.grammarDone = true;
	};

	openMenu = (): void => {
		if (this.menuCard === null || this.grading) return;
		this.menuOpen = true;
	};

	buryCurrent = (): Promise<void> => sessionCardMenu.buryCurrent(this, this.#deps);

	undoBury = (): Promise<void> => sessionCardMenu.undoBury(this, this.#deps);

	loadEntry = (entryId: number): Promise<void> => sessionEntries.loadEntry(this, this.#deps, entryId);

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

	prefetchEntry = (entryId: number): void => sessionEntries.prefetchEntry(this, this.#deps, entryId);

	takePrepared = (item: FlowItem | undefined, entry: Entry | undefined): Resolved | null =>
		sessionEntries.takePrepared(this, this.#deps, item, entry);

	load = (workspaceId: number | null, language: string | null): Promise<void> =>
		sessionLoad.load(this, this.#deps, workspaceId, language);

	resolveItem = (item: FlowItem, entry: Entry): Promise<Resolved | null> =>
		sessionResolve.resolveItem(this, this.#deps, item, entry);

	resolveListening = (item: FlowItem, entry: Entry): Promise<NonNullable<Resolved['listening']>> =>
		sessionResolve.resolveListening(this, this.#deps, item, entry);

	speakingAccents = (entry: Entry, said: string): Promise<PitchAccentPattern[]> =>
		sessionResolve.speakingAccents(this, this.#deps, entry, said);

	firstKeptTake = (entryId: number): Promise<KeptTake | null> =>
		sessionResolve.firstKeptTake(this, this.#deps, entryId);

	/**
	 * speakingModel: the model's audio of a card's Say it, to compare a take with (#519, lib/speaking/modelSource.ts):
	 * an audio-pack recording, else the AI voice's clip (the same slot Play the model plays), else the server's natural
	 * voice (the same clip Play the model plays), else the device voice spoken into a file in the Android app;
	 * undefined when none can be had here.
	 */
	speakingModel = (audio: CardAudio): (() => Promise<ModelAudio | null>) | undefined =>
		modelLoader({
			audio,
			clips: this.#session.caches.clips,
			ai: this.#session.aiVoice,
			natural: this.#session.naturalVoice
		});

	/** setSpokenTake keeps the latest take of the speaking card on screen (SpeakingCard's onTake). */
	setSpokenTake = (take: { key: string; blob: Blob }): void => {
		this.#deps.book.spokenTake = take;
	};

	fetchHomophones = (entryId: number): void => sessionResolve.fetchHomophones(this, this.#deps, entryId);

	/** skipListening leaves a stored listening or dictation card without a sound for later: nothing is recorded, it stays due. */
	skipListening = async (item: FlowItem): Promise<void> => {
		this.#session.player.stop();
		this.dropIneligible(item, null);
		this.gradedMessage = t('flashcards.listening.skipped');
		await tick();
		this.focusNewCard();
	};

	segmentOf = (language: string, sentence: Sentence): Promise<SegmentMatch[]> =>
		sessionResolve.segmentOf(this, this.#deps, language, sentence);

	resolveCloze = (
		item: FlowItem,
		entry: Entry,
		language: string,
		history: readonly ReviewEvent[],
		now: Date,
		base: Resolved
	): Promise<Resolved | null> => sessionResolve.resolveCloze(this, item, entry, language, history, now, base);

	dropIneligible = (item: FlowItem, entry: Entry | null): void =>
		sessionEntries.dropIneligible(this, this.#deps, item, entry);

	prefetchAudio = (seq: number): void => sessionEntries.prefetchAudio(this, this.#deps, seq);

	/** playCurrent plays the card's word; `rate` 0.75 is a dictation card's slow playback (#229). */
	playCurrent = (rate?: number): void => {
		const currentAudio = this.currentAudio;
		if (!canSound(currentAudio) || currentAudio === null) return;
		void activate(this.#session.player, currentAudio, currentAudio.lang, rate === 1 ? undefined : rate).catch(
			() => {}
		);
	};

	retryLoad = (): void => {
		void this.load(
			this.#session.workspaces.current?.id ?? null,
			this.#session.workspaces.current?.language ?? null
		);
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

	regrade = (value: ReviewGrade): Promise<void> => sessionGrading.regrade(this, this.#deps, value);

	leechAfterAnswer = (at: number, workspaceId: number, frontier: number): Promise<void> =>
		sessionGrading.leechAfterAnswer(this, this.#deps, at, workspaceId, frontier);

	undoLeech = (at: number, workspaceId: number): Promise<void> =>
		sessionGrading.undoLeech(this, this.#deps, at, workspaceId);

	rescueLeech = (change: RescueChange): Promise<void> => sessionRescue.rescueLeech(this, this.#deps, change);

	suspendCurrent = (): Promise<void> => sessionCardMenu.suspendCurrent(this, this.#deps);

	unsuspendStep = (): Promise<void> => sessionCardMenu.unsuspendStep(this, this.#deps);

	/** withSuspendKey adds "S suspends" while the card on screen can be suspended. */
	withSuspendKey = (keys: string): string => {
		return this.canSuspend ? t('study.session.keysSuspend', { keys }) : keys;
	};

	deckAndLevel = (item: FlowItem): { deck: string | null; level: string | null } => deckAndLevel(this, item);

	onCardDone = (result: CardResult): Promise<void> => sessionGrading.onCardDone(this, this.#deps, result);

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

	revealByKey = (): void => sessionKeys.revealByKey(this);

	keepSpokenTake = (item: FlowItem, workspaceId: number): void =>
		sessionResolve.keepSpokenTake(this, this.#deps, item, workspaceId);

	submitGrade = (value: ReviewGrade, source: 'key-digit' | 'click' | 'activation'): Promise<void> =>
		sessionGrading.submitGrade(this, this.#deps, value, source);

	onKeydown = (event: KeyboardEvent): void => sessionKeys.onKeydown(this, this.#deps, event);

	releaseHeldKeys = (): void => sessionKeys.releaseHeldKeys(this, this.#deps);
}
