<script lang="ts">
	import { loadStrokeData } from '#lib/writing/strokeData.ts';
	import { errorText } from '#lib/api/apiErrors.ts';
	import { UserError } from '#lib/api/userError.ts';
	import { pageTitle } from '#lib/routing/pageTitle.ts';
	import { t } from '#lib/i18n/index.ts';
	import { onMount, tick, untrack } from 'svelte';
	import { keepAwake } from '#lib/native/awake.ts';
	import { buzzOnGrade } from '#lib/native/haptics.ts';
	import { goto } from '$app/navigation';
	import { resolveAudio, type AudioResolution } from '#lib/api/audio.ts';
	import { getEntry } from '#lib/api/entries.ts';
	import { segmentBatch } from '#lib/api/segment.ts';
	import { activate, canSound, headwordClips } from '#lib/audio/button.ts';
	import { withShownWritten } from '#lib/features/flashcards/cards/cardView.ts';
	import { readAudioSettings } from '#lib/audio/settings.ts';
	import { autoplayDue, cardAudio, preloadClips } from '#lib/audio/cue.ts';
	import { useShortcutScope } from '#lib/shortcuts/store.svelte.ts';
	import { suspendedNote } from '#lib/features/flashcards/session/suspendNote.ts';
	import { ariaKeys, keyLabel } from '#lib/shortcuts/labels.ts';
	import { SHORTCUTS } from '#lib/shortcuts/registry.ts';
	import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
	import type { Entry, EntryBase, SegmentMatch, Sentence } from '#lib/api/types.ts';
	import ClozeCard from '#lib/features/flashcards/cards/ClozeCard.svelte';
	import ReverseCard from '#lib/features/flashcards/cards/ReverseCard.svelte';
	import SentenceCard from '#lib/features/flashcards/cards/SentenceCard.svelte';
	import ReadCard from '#lib/features/flashcards/cards/ReadCard.svelte';
	import ListeningCard from '#lib/features/flashcards/cards/ListeningCard.svelte';
	import DictationCard from '#lib/features/flashcards/cards/DictationCard.svelte';
	import SpeakingCard from '#lib/features/flashcards/cards/SpeakingCard.svelte';
	import { getEntryPitch } from '#lib/api/pitch.ts';
	import { profileOf } from '#lib/languages/profiles.ts';
	import { accentPatterns } from '#lib/pitch/answer.ts';
	import { clipObjectUrl } from '#lib/audio/source.ts';
	import type { PitchAccentPattern } from '#lib/speaking/japanese.ts';
	import type { KeptTake } from '#lib/speaking/recordings.ts';
	import { DICTATION_SLOW, dictationHintEntry, readDictationSettings } from '#lib/features/flashcards/cards/dictation.ts';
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
	import ToneCard from '#lib/features/flashcards/cards/ToneCard.svelte';
	import VocabCard from '#lib/features/flashcards/cards/VocabCard.svelte';
	import WritingCard from '#lib/features/flashcards/cards/WritingCard.svelte';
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
	import { LESSON_RUN_XP, dailyStreak, levelProgress, xpByKind, xpFromReviews } from '#lib/studycore/exp.ts';
	import type { GrammarRun } from '#lib/studycore/grammarRuns.ts';
	import ReviewRound from '#lib/features/grammar/review/ReviewRound.svelte';
	import { GRAMMAR_ID, featureEnabled } from '#lib/features/index.ts';
	import type { CourseStep } from '#lib/studycore/courseCounting.ts';
	import type { DrillAnswer } from '#lib/studycore/drills.ts';
	import { gradeItem } from '#lib/features/flashcards/session/grade.ts';
	import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
	import { buildLevelPlan, type LevelUnit } from '#lib/features/flashcards/session/levelQueue.ts';
	import { MAX_RESHOWS, applyGrade, progressOf, removeAt } from '#lib/features/flashcards/session/requeue.ts';
	import { SESSION_CONFIG_KEY, loadConfig, saveConfig, type StudySessionConfig } from '#lib/features/flashcards/session/session.ts';
	import { gradeSplit, hardOnesConfig, minutesOf, moreCardsConfig, nextDue, troubleCards, type TroubleRow } from '#lib/features/flashcards/session/doneSummary.ts';
	import SessionDone from '#lib/features/flashcards/face/SessionDone.svelte';
	import CardMenu from '#lib/features/flashcards/face/CardMenu.svelte';
	import { loadGoalStatus } from '#lib/goals/loadGoal.ts';
	import { progressText } from '#lib/goals/goalText.ts';
	import { shortGloss } from '#lib/features/courses/flow.ts';
	import { focusRequestOf, practiceRequestOf, recordsPractice } from '#lib/features/flashcards/session/practiceSession.ts';
	import { planPractice } from '#lib/features/flashcards/session/practicePlan.ts';
	import { planFocus } from '#lib/features/flashcards/session/focusPlan.ts';
	import { safeFrom } from '#lib/routing/here.ts';
	import { companionNote, plansOffline, sessionStartError, showCompanionNote } from '#lib/features/flashcards/session/sessionStart.ts';
	import { addCard, buryCards, restoreCards, suspendCards, unsuspendCards } from '#lib/features/flashcards/commands/cards.ts';
	import { catchUpLeeches, markLeeches } from '#lib/features/flashcards/commands/leeches.ts';
	import { LEECHES_QUERY, leechAtAnswer, leechNote as leechNoteText, sessionCopy, withMarks } from '#lib/features/flashcards/session/leechStep.ts';
	import { DEFAULT_LEECH_POLICY, type LeechPolicy } from '#lib/studycore/leech.ts';
	import { flashcardsHref } from '#lib/features/flashcards/route.ts';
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
	import NoteAnswer from '#lib/notes/NoteAnswer.svelte';
	import { loadNoteCfg, loadNotes } from '#lib/notes/store.ts';
	import StudyFace from '#lib/features/flashcards/face/StudyFace.svelte';
	import GradeBar from '#lib/features/flashcards/face/GradeBar.svelte';
	import { provideCardFace } from '#lib/features/flashcards/face/cardFace.svelte.ts';
	import type { CardHints } from '#lib/features/flashcards/face/cardHints.svelte.ts';
	import HintScope from '#lib/features/flashcards/face/HintScope.svelte';
	import { pictureFor } from '#lib/aids/pictures.ts';
	import { readVisualAids } from '#lib/aids/visualAids.ts';
	import { useRomanisation } from '#lib/languages/useRomanisation.ts';
	import { applyHints, EMPTY_PLAN, hintsForEntry, readHintSettings, resolveHints, type HintKind, type HintMode } from '#lib/features/flashcards/face/hints.ts';
	import {
		readStarterSettings,
		replayStarter,
		stageNote,
		starterAppliesTo,
		starterForcedHints,
		starterFront,
		starterProfile,
		usuallyKanaOf,
		type StarterFront,
		type StarterReview
	} from '#lib/starter/starter.ts';
	import { KIND_TASK_LABELS } from '#lib/features/flashcards/face/kinds.ts';
	import { nextIntervals } from '#lib/studycore/scheduler.ts';
	import { longInterval } from '#lib/features/flashcards/session/intervalText.ts';
	import { formatNumber } from '#lib/i18n/format.ts';
	import Button from '#lib/ui/Button.svelte';
	import Tag from '#lib/ui/Tag.svelte';
	import StateNote from '#lib/ui/StateNote.svelte';
	import Skeleton from '#lib/ui/Skeleton.svelte';
	import UndoStrip from '#lib/ui/UndoStrip.svelte';
	import { useApp } from '#lib/context/context.ts';
	import { useSession } from '#lib/context/context.ts';

	const session = useSession();
	const app = useApp();

	// The session's keys come from the shortcut registry (#306): the learner's own keys, else the defaults.
	const shortcuts = useShortcutScope('study');
	useShortcutScope('study.flip', shortcuts);
	useShortcutScope('study.grade', shortcuts);
	const GRADES: readonly ReviewGrade[] = [1, 2, 3, 4];
	/** gradeOfKey: the grade a key press gives (study.grade.1–4), or undefined. */
	function gradeOfKey(event: KeyboardEvent): ReviewGrade | undefined {
		return GRADES.find((grade) => shortcuts.matches(`study.grade.${grade}`, event));
	}
	// The key line describes the default keys; with the learner's own keys it points to the overlay.
	const STUDY_SCOPES = new Set(['study', 'study.flip', 'study.grade', 'study.tone', 'study.tiles', 'choice']);
	const ownKeys = $derived(
		SHORTCUTS.some((s) => STUDY_SCOPES.has(s.scope) && !s.fixed && shortcuts.keysOf(s.id).join(' ') !== s.keys.join(' '))
	);
	const ownKeysLine = $derived.by(() => {
		const help = shortcuts.keysOf('global.help');
		return help.length > 0 ? t('study.session.keysCustom', { key: keyLabel(help[0]).text }) : t('study.session.keysCustomNoHelp');
	});
	const GRADE_NAMES: Record<ReviewGrade, string> = {
		1: t('study.grade.again'),
		2: t('study.grade.hard'),
		3: t('study.grade.good'),
		4: t('study.grade.easy')
	};

	// The open page (#101): the card registers its primary action here.
	provideCardFace();

	// The hints of the card on screen (#215): the workspace's hint settings, the card's hint state
	// (bound from its HintScope) and the plan of a resolved card.
	const hintSettings = $derived(readHintSettings(session.workspaces.current?.settings));
	let cardHints = $state<CardHints | null>(null);
	// Starter mode (#214): the stage of a vocab card's word, derived from the card's own reviews.
	const starterSettings = $derived(readStarterSettings(session.workspaces.current?.settings));
	const starterReviews = $derived.by(() => {
		const byCard = new Map<string, StarterReview[]>();
		if (!starterSettings.enabled) return byCard;
		for (const review of [...reviews, ...sessionReviews]) {
			const id = review?.payload?.cardId;
			if (typeof id !== 'string') continue;
			const list = byCard.get(id) ?? [];
			list.push({ at: review.ts, grade: review.payload.grade });
			byCard.set(id, list);
		}
		return byCard;
	});
	const NOTE_TEXT = {
		kana: t('flashcards.starter.new.kana'),
		katakana: t('flashcards.starter.new.katakana'),
		noRomaji: t('flashcards.starter.new.noRomaji'),
		pictureHint: t('flashcards.starter.new.pictureHint'),
		kanji: t('flashcards.starter.new.kanji'),
		hanzi: t('flashcards.starter.new.hanzi'),
		noPinyin: t('flashcards.starter.new.noPinyin'),
		normal: t('flashcards.starter.new.normal')
	};
	interface StarterView {
		front: StarterFront | null;
		note: string | null;
		forced: Partial<Record<HintKind, HintMode>>;
	}
	function starterOf(current: { item: FlowItem; entry: Entry }): StarterView | null {
		if (current.item.kind !== 'vocab') return null;
		const profile = starterProfile(current.entry.language);
		if (profile === null) return null;
		const deckIds = current.item.card?.deckIds ?? current.item.deckIds ?? [];
		if (!starterAppliesTo(starterSettings, current.entry.language, deckIds)) return null;
		const word = { usuallyKana: profile === 'ja' && usuallyKanaOf(current.entry) };
		const progress = replayStarter(profile, word, starterReviews.get(current.item.cardId) ?? []);
		const front = starterFront(profile, progress.stage, word, current.entry, { shows: romanisation.shows });
		const kana = current.entry.readings.find((r) => r.type === 'kana')?.value ?? '';
		const note = progress.justAdvanced
			? stageNote(profile, progress.stage, word, { katakana: /^[\u30a0-\u30ff]+$/.test(kana), shows: romanisation.shows })
			: null;
		return {
			front,
			note: note === null ? null : NOTE_TEXT[note],
			forced: starterForcedHints(profile, progress.stage, word)
		};
	}
	// The Picture hint (#212) is offered once the entry's picture is known and the Pictures visual aid is on.
	const visualAids = $derived(readVisualAids(session.workspaces.current?.settings));
	// Hidden romanisation (#284): the hidden readings are the last hint step.
	const romanisation = useRomanisation();
	let pictureTick = $state(0);
	const hasPicture = (id: number): boolean => {
		void pictureTick;
		return visualAids.pictures && (session.caches.pictures.peek(id) ?? null) !== null;
	};
	// A dictation card (#229) offers no reading hint for a word whose written form is a reading: it would be the answer.
	const hintEntryOf = (current: { item: FlowItem; entry: Entry }) => {
		const entry = hintsForEntry(current.entry, { hasPicture: hasPicture(current.entry.id), romanisation: romanisation.prefs });
		return current.item.kind === 'dictation' ? dictationHintEntry(entry) : entry;
	};
	// current is null for a moment when the card leaves: the page still reads the leaving card's hints (the key
	// line) before its HintScope is gone, and Svelte (5.59) no longer keeps the {@const} at its last card then.
	const hintPlanOf = (current: { item: FlowItem; entry: Entry } | null) =>
		current === null
			? EMPTY_PLAN
			: resolveHints({
					cardKind: current.item.kind,
					settings: hintSettings,
					entry: hintEntryOf(current),
					forced: starterOf(current)?.forced
				});
	$effect(() => {
		const id = shownCard?.entry.id;
		if (id === undefined || !visualAids.pictures) return;
		void pictureFor(session.caches.pictures, id).then(() => (pictureTick += 1));
	});


	const TIER_LABELS: Record<SaladTier, string> = {
		0: t('study.session.tier0'),
		1: t('study.session.tier1'),
		2: t('study.session.tier2')
	};

	// The key map per kind, shown under the grade buttons.
	const KEY_HINTS: Record<StudyCardKind, string> = {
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

	// The SPA has no SSR, so the tab's setup is readable during init.
	const config = loadConfig();
	// The shuffle's seed lives in the saved setup, so a reload of the same
	// session keeps its order; a setup without one gets a seed drawn once
	// per tab (sessionSeedOf), never a new one per load.
	const sessionSeed = sessionSeedOf(config);
	const kinds: StudyCardKind[] = CARD_KINDS.filter((kind) => config.cardTypes.includes(kind));
	// A practice session (#303, docs/contracts/study/practice.json): review ahead or cram. Its answers are
	// `practice` events that no scheduler reads, unless review ahead counts as real reviews; it plans stored
	// cards only (no companions), applies no limits and buries nothing.
	const practiceMode = config.practice ?? null;
	const recordsAsPractice = practiceMode !== null && recordsPractice(practiceMode);
	// A focus session (#76) is planned like one but records ordinary reviews.
	const focusMode = practiceMode?.type === 'focus';
	const practiceLabel =
		practiceMode === null
			? null
			: practiceMode.type === 'focus'
				? t('study.focus.tag')
				: practiceMode.type === 'ahead'
					? t('study.practice.ahead')
					: t('study.practice.cram');
	// The order of card types (#132): the same seed, so a reload keeps the mix.
	// Deck sessions show a new word's Recognise card before its other types;
	// a character level gates writing itself.
	const mixOptions = {
		seed: sessionSeed,
		order: sessionTypeOrder(config),
		vocabFirst: config.mode === 'decks'
	};

	/**
	 * A queue item once it can be shown: its entry is loaded and its kind
	 * is eligible for the word. Sentence cards carry their sentence,
	 * writing cards the characters that have stroke data.
	 */
	interface Resolved {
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
	class LevelWorkspaceMismatch extends UserError {}

	/** The configured level's entries and the unit of its scheme. */
	interface LevelRequest {
		entries: EntryBase[];
		unit: LevelUnit;
	}

	/** levelEntriesRequest loads the configured level, or nothing in decks mode. */
	async function levelEntriesRequest(language: string | null): Promise<LevelRequest> {
		if (config.mode !== 'levels') return { entries: [], unit: 'word' };
		if (config.schemeId === null || config.levelName === null) {
			return Promise.reject(new UserError('study.session.levelUnset'));
		}

		const schemes = await getSchemes();
		const scheme = schemes.find(
			(candidate) => candidate.id === config.schemeId && candidate.language === language
		);
		if (scheme !== undefined && config.levelName !== null) {
			sessionLevel = t('study.session.levelName', { scheme: scheme.name, level: config.levelName });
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
	}

	/**
	 * loadConfig always falls back to the defaults. A direct visit to the
	 * runner has no setup to honour, so it is sent back to the setup page
	 * instead of silently studying the default decks. Blocked storage must
	 * not redirect: saving a setup would fail forever and loop.
	 */
	function sessionConfigPresent(): boolean {
		try {
			if (typeof sessionStorage === 'undefined') return true;
			return sessionStorage.getItem(SESSION_CONFIG_KEY) !== null;
		} catch {
			return true;
		}
	}

	const missingConfig = !sessionConfigPresent();

	/**
	 * backToStudy returns to the page the session was started from; `reopen`
	 * opens the study modal there (an empty, failed or ended session), a
	 * finished session does not (the study modal design, 4.6).
	 */
	function backToStudy(event: MouseEvent | null, reopen: boolean): void {
		event?.preventDefault();
		void goto(safeFrom(config.from)).then(() => {
			if (reopen && session.alive) session.studyModal.show();
		});
	}

	let loading = $state(true);
	let loadError = $state('');
	// True when this session was planned from saved data (no companion cards).
	let offlineSession = $state(false);
	// Why the new cards keep the order added (#75): mixed decks, no pack, offline.
	let orderNote = $state('');
	let workspaceMismatch = $state('');
	let noWorkspace = $state(false);
	let sessionWorkspaceId = $state<number | null>(null);
	let sessionLanguage = $state('');
	let cards = $state.raw<StudyCard[]>([]);
	let queue = $state.raw<FlowItem[]>([]);
	// Deck-session companions held back beyond the new-card budget; one
	// replaces each companion dropped as ineligible.
	let reserve = $state.raw<FlowItem[]>([]);
	let backfillLeft = 0;
	let reviews = $state.raw<ReviewEvent[]>([]);
	// The weights loaded with this session; a change elsewhere waits for the next load.
	let weights = $state.raw<readonly number[]>(DEFAULT_W);
	// The study clock of the session's workspace (set when the session loads).
	let sessionClock = $state.raw<StudyClock>(IDENTITY_CLOCK);
	let sessionVacation = $state.raw<readonly Run[]>([]);
	let sessionReviews = $state.raw<ReviewEvent[]>([]);
	// The workspace's grammar lesson runs: EXP and the streak count them (#277).
	let grammarRuns = $state.raw<readonly GrammarRun[]>([]);
	// And its drill answers (docs/contracts/drills/).
	let drillAnswers = $state.raw<readonly DrillAnswer[]>([]);
	// And its course steps (#225).
	let courseSteps = $state.raw<readonly CourseStep[]>([]);
	// And its practice answers (#303), and this session's: EXP and the streak count them, no schedule reads them.
	let practiceAnswers = $state.raw<readonly PracticeEvent[]>([]);
	let sessionPractice = $state.raw<PracticeEvent[]>([]);
	// Back (#131): the graded showings of this session (newest last) and the
	// one shown again, if any (an index into `steps`; null: the current card).
	let steps = $state.raw<GradedStep<Resolved>[]>([]);
	let backAt = $state<number | null>(null);
	let index = $state(0);
	// Re-shows answered this session; practice only, never recorded.
	let reshown = $state(0);
	// Said once a graded answer buried related cards; cleared by the next grade.
	let buryNote = $state('');
	// The learner's leech policy (#66), read with the session's data; the line said
	// when an answer made a card a leech (cleared by the next grade), and how
	// many cards became leeches in this session (the summary).
	let leechPolicy = $state.raw<LeechPolicy>(DEFAULT_LEECH_POLICY);
	let leechNote = $state('');
	let newLeeches = $state(0);
	// Segmenter results per sentence id for this session (cloze blanks).
	let segmentCache = new Map<number, Promise<SegmentMatch[]>>();
	let entries = $state.raw<Record<number, Entry>>({});
	// The known words at the session's start: a Read the sentence card (#184) lists the others.
	let sessionKnown = $state.raw<KnownIndex>(EMPTY_KNOWN_INDEX);
	// The recordings of every entry in the queue, resolved once per session.
	let audioMap = $state.raw<Record<string, AudioResolution>>({});
	// True once the resolution has finished (found, failed or not needed): autoplay
	// waits for it so a recording that arrives late still plays on its card.
	let audioSettled = $state(false);
	let entryError = $state('');
	let gradeError = $state('');
	// The learner's notes of this workspace (entry id -> text), loaded once per
	// session next to the start and never awaited by it; empty while loading,
	// after a failure, when the workspace switched them off, and offline.
	let sessionNotes = $state.raw<Map<number, string>>(new Map());

	async function loadSessionNotes(workspaceId: number, seq: number): Promise<void> {
		try {
			const [notes, cfg] = await Promise.all([loadNotes(workspaceId), loadNoteCfg(workspaceId)]);
			if (seq === requestSeq && cfg.onAnswer) sessionNotes = notes;
		} catch {
			// Notes are optional help: a failed load shows none.
		}
	}
	let grading = $state(false);
	// The names of the workspace's decks (deck · level on the kind label).
	let deckNames = $state.raw<Map<string, string>>(new Map());
	// A level session's level, as "JLPT kanji N5".
	let sessionLevel = $state('');
	// The polite announcement of the last grade (outside the card, so it survives the next card).
	let gradedMessage = $state('');
	// When the current card was finished: the interval preview's `now`.
	let finishedAt = $state<number | null>(null);
	let faceHeading = $state<HTMLElement>();

	// The card being shown and how far the learner got with it. `done`
	// unlocks the grade buttons; `suggested` is preselected on them.
	let reverseCard = $state<ReverseCard | null>(null);
	let listeningCard = $state<ListeningCard | null>(null);
	let dictationCard = $state<DictationCard | null>(null);
	// The listening cards' homophones (#135), by entry id; absent = not asked or unavailable.
	let homophones = $state.raw<Record<string, Homophone[]>>({});
	let resolved = $state.raw<Resolved | null>(null);
	let done = $state(false);
	let suggested = $state<ReviewGrade | null>(null);
	let doneMeta = $state.raw<ReviewMeta>({});
	let shownAt = 0;
	// When the suggested grade button received focus; null when not focused.
	let suggestionFocusedAt: number | null = null;
	let resolveSeq = 0;
	let gradeButtons = $state<(HTMLButtonElement | null)[]>([]);

	// A non-reactive in-flight marker: only the cache and the error are
	// rendered, so an entry load must not re-trigger itself.
	let pendingEntryId: number | null = null;

	// Guards a slow load from an earlier workspace overwriting the session.
	let requestSeq = 0;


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

	const currentItem = $derived(queue[index]);
	// The step shown by Back, and what the face shows: that step's card
	// (answer side, the exercise not replayed) or the current card.
	const viewing = $derived(backAt === null ? null : (steps[backAt] ?? null));
	const shownCard = $derived(viewing !== null ? viewing.shown : resolved);
	const shownDone = $derived(viewing !== null || done);
	const queueProgress = $derived(progressOf(queue, index));
	const currentEntry = $derived(
		currentItem === undefined ? undefined : entries[currentItem.entryId]
	);

	const complete = $derived(
		!loading &&
			loadError === '' &&
			!noWorkspace &&
			queue.length > 0 &&
			index >= queue.length
	);

	// XP is the difference the session made to the whole log, so the
	// daily bonus is only counted when this session earned it.
	// The learner's day rule; a zone change recomputes XP and the streak.
	let studyDay = $state.raw(session.zone.day());
	$effect(() => session.zone.onChange((next) => (studyDay = next)));

	// Grammar review (#181): a session whose setup includes it runs the round after its cards (also when no card
	// is due), while the grammar feature is on; its runs count in this session's EXP and the streak.
	let grammarDone = $state(false);
	let sessionGrammarRuns = $state.raw<readonly GrammarRun[]>([]);
	const grammarOn = $derived(session.features.status === 'ready' && featureEnabled(GRAMMAR_ID, session.features.list));
	const grammarPending = $derived(config.grammar === true && grammarOn && !grammarDone);
	const sessionReady = $derived(!missingConfig && !workspaceMismatch && !loadError && !noWorkspace && !loading);
	const showGrammar = $derived(sessionReady && grammarPending && (queue.length === 0 || (complete && viewing === null)));
	const allGrammarRuns = $derived([...grammarRuns, ...sessionGrammarRuns]);

	const historyXp = $derived(xpFromReviews(reviews, studyDay.dayOf, grammarRuns, drillAnswers, courseSteps, practiceAnswers));
	const allPractice = $derived([...practiceAnswers, ...sessionPractice]);
	const totalXp = $derived(
		xpFromReviews([...reviews, ...sessionReviews], studyDay.dayOf, allGrammarRuns, drillAnswers, courseSteps, allPractice)
	);
	const sessionXp = $derived(totalXp - historyXp);
	const progress = $derived(levelProgress(totalXp));
	const streak = $derived(
		dailyStreak([...reviews, ...sessionReviews], Date.now(), studyDay, sessionVacation, allGrammarRuns, drillAnswers, courseSteps, allPractice)
	);
	// Per-kind XP of this session and the grammar runs' EXP; whatever they do not explain is the daily bonus.
	const kindXp = $derived(xpByKind(sessionReviews));
	const grammarXp = $derived(sessionGrammarRuns.length * LESSON_RUN_XP);
	// A practice answer's EXP (#303) has no daily bonus, so this is all of it.
	const practiceXp = $derived(xpFromReviews([], studyDay.dayOf, [], [], [], sessionPractice));
	const dailyBonusXp = $derived(
		sessionXp - grammarXp - practiceXp - Object.values(kindXp).reduce((sum, value) => sum + value, 0)
	);

	function grammarFinished(runs: GrammarRun[]): void {
		sessionGrammarRuns = runs;
		grammarDone = true;
	}

	// The session-done board (#359): when the first card showed and when the last was answered; today's goal.
	let startedAt = $state<number | null>(null);
	let endedAt = $state<number | null>(null);
	let goalView = $state.raw<{ text: string; fraction: number } | null>(null);
	$effect(() => {
		if (startedAt === null && sessionReady && currentItem !== undefined) startedAt = Date.now();
	});
	$effect(() => {
		const workspaceId = sessionWorkspaceId;
		if (!complete || viewing !== null || showGrammar) {
			endedAt = null;
			return;
		}
		if (endedAt !== null) return;
		endedAt = Date.now();
		goalView = null;
		if (workspaceId === null) return;
		void loadGoalStatus(session, workspaceId, { force: true })
			.then((view) => {
				if (sessionWorkspaceId !== workspaceId || view.today.metric === null || view.today.target === null) return;
				goalView = { text: progressText(view.today, view.sources), fraction: view.today.fraction };
			})
			.catch(() => {
				// No goal line: the rest of the summary stands.
			});
	});

	/** The answers this session recorded (practice answers in a practice session), regrades applied. */
	const doneEvents = $derived(recordsAsPractice ? sessionPractice : sessionReviews);
	const doneSplit = $derived(doneEvents.length === 0 ? null : gradeSplit(doneEvents));
	const doneTrouble = $derived(troubleCards(doneEvents));
	const troubleRows = $derived(
		doneTrouble.flatMap((row): TroubleRow[] => {
			const card = cards.find((c) => c.id === row.cardId);
			const entry = card === undefined ? undefined : entries[card.entryId];
			if (card === undefined || entry === undefined) return [];
			const grades = [
				row.again > 0 ? t('study.done.gradeAgain', { count: row.again }) : '',
				row.hard > 0 ? t('study.done.gradeHard', { count: row.hard }) : ''
			].filter((part) => part !== '');
			return [
				{
					cardId: row.cardId,
					word: entry.written,
					lang: entry.language,
					gloss: shortGloss(entry.senses) ?? '',
					grade: grades.join(', '),
					href: `/entry/${entry.id}`
				}
			];
		})
	);
	const doneLine = $derived(
		[
			t('study.done.cards', {
				count: doneEvents.length,
				time: t('study.done.minutes', { count: minutesOf(startedAt, endedAt ?? Date.now()) })
			}),
			streak.current > 0 ? t('study.done.streak', { count: streak.current }) : ''
		]
			.filter((part) => part !== '')
			.join(' · ')
	);
	const doneXpLine = $derived(
		[
			t('study.done.xp', { xp: formatNumber(sessionXp) }),
			t('study.done.level', {
				level: formatNumber(progress.level),
				percent: formatNumber(Math.floor((progress.xpInto / progress.xpForNext) * 100)),
				next: formatNumber(progress.level + 1)
			}),
			dailyBonusXp > 0 ? t('study.done.bonus', { xp: formatNumber(dailyBonusXp) }) : ''
		]
			.filter((part) => part !== '')
			.join(' · ')
	);
	const doneNext = $derived.by(() => {
		if (endedAt === null || recordsAsPractice) return '';
		const schedules = scheduleIndex(cards, [...reviews, ...sessionReviews], weights, sessionClock);
		const next = nextDue({
			cards,
			dueOf: (cardId) => schedules.get(cardId)?.due ?? null,
			now: new Date(endedAt),
			studyDay
		});
		return [
			next.now > 0 ? t('study.done.nextNow', { count: next.now }) : '',
			next.later > 0 && next.laterIn !== null
				? t('study.done.nextLater', { count: next.later, when: longInterval(next.laterIn) })
				: '',
			next.tomorrow > 0 ? t('study.done.nextTomorrow', { count: formatNumber(next.tomorrow) }) : ''
		]
			.filter((part) => part !== '')
			.join(' · ');
	});

	/** startFollowUp starts another session on this page (10 more cards, the hard ones): a fresh load of it. */
	function startFollowUp(next: StudySessionConfig): void {
		saveConfig(next);
		location.reload();
	}

	// The card menu (#359, design §12): a long press on the card, its options button or the context-menu key.
	let menuOpen = $state(false);
	/** A bury Undo can take back: the item, where it was and the card as it was. */
	let buryUndo = $state.raw<{ item: FlowItem; pos: number } | null>(null);
	const menuCard = $derived(viewing === null && !complete ? resolved : null);
	const lastStep = $derived(steps.length > 0 ? steps[steps.length - 1] : undefined);

	function openMenu(): void {
		if (menuCard === null || grading) return;
		menuOpen = true;
	}

	/** buryCurrent: "Not today" — the card's row is buried until the next learner day and it leaves the queue. */
	async function buryCurrent(): Promise<void> {
		const current = resolved;
		const workspaceId = sessionWorkspaceId;
		if (!canSuspend || current === null || workspaceId === null) return;
		const item = current.item;
		const day = studyDay.today();
		gradeError = '';
		grading = true;
		try {
			await buryCards(session.study, workspaceId, [item.cardId], day);
			if (sessionWorkspaceId !== workspaceId) return;
			cards = cards.map((card) => (card.id === item.cardId ? { ...card, buried: { day } } : card));
			if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
			buryUndo = { item, pos: index };
			buryNote = '';
			leechNote = '';
			queue = suspendInQueue(queue, index);
			gradedMessage = t('study.menu.buried');
			ensureEntry(queue[index]);
			await tick();
			faceHeading?.focus();
		} catch (err) {
			if (sessionWorkspaceId === workspaceId) gradeError = errorText(err, t('study.menu.buryFailed'));
		} finally {
			grading = false;
		}
	}

	/** undoBury takes "Not today" back: the card is unburied and comes next in the session. */
	async function undoBury(): Promise<void> {
		const undo = buryUndo;
		const workspaceId = sessionWorkspaceId;
		buryUndo = null;
		if (undo === null || workspaceId === null) return;
		try {
			await buryCards(session.study, workspaceId, [undo.item.cardId], null);
			if (sessionWorkspaceId !== workspaceId) return;
			cards = cards.map((card) => {
				if (card.id !== undo.item.cardId) return card;
				const { buried: _gone, ...rest } = card;
				void _gone;
				return rest;
			});
			queue = unsuspendInQueue(queue, index, undo.item);
			gradedMessage = t('study.menu.unburied');
			ensureEntry(queue[index]);
		} catch (err) {
			if (sessionWorkspaceId === workspaceId) gradeError = errorText(err, t('study.menu.buryFailed'));
		}
	}

	async function loadEntry(entryId: number): Promise<void> {
		if (entries[entryId] !== undefined || pendingEntryId === entryId) return;

		const seq = requestSeq;
		pendingEntryId = entryId;
		entryError = '';
		try {
			const entry = await getEntry(entryId);
			if (seq !== requestSeq) return;
			entries = { ...entries, [entryId]: entry };
		} catch (err) {
			if (seq !== requestSeq) return;
			entryError = errorText(err, t('study.session.wordFailed'));
		} finally {
			if (seq === requestSeq && pendingEntryId === entryId) {
				pendingEntryId = null;
			}
		}
	}

	/** ensureEntry loads a card's entry once, on its first display. */
	function ensureEntry(item: FlowItem | undefined): void {
		if (item === undefined) return;
		entryError = '';
		if (entries[item.entryId] !== undefined) return;
		void loadEntry(item.entryId);
	}

	async function load(workspaceId: number | null, language: string | null): Promise<void> {
		const seq = ++requestSeq;
		loading = true;
		loadError = '';
		workspaceMismatch = '';
		noWorkspace = false;
		sessionWorkspaceId = workspaceId;
		sessionLanguage = language ?? '';
		cards = [];
		queue = [];
		reserve = [];
		backfillLeft = 0;
		reviews = [];
		sessionReviews = [];
		grammarRuns = [];
		drillAnswers = [];
		courseSteps = [];
		practiceAnswers = [];
		sessionPractice = [];
		steps = [];
		backAt = null;
		index = 0;
		reshown = 0;
		startedAt = null;
		endedAt = null;
		buryUndo = null;
		menuOpen = false;
		buryNote = '';
		leechNote = '';
		newLeeches = 0;
		leechPolicy = DEFAULT_LEECH_POLICY;
		orderNote = '';
		segmentCache = new Map();
		entries = {};
		audioMap = {};
		audioSettled = false;
		entryError = '';
		gradeError = '';
		grading = false;
		pendingEntryId = null;

		sessionNotes = new Map();
		deckNames = new Map();
		sessionLevel = '';
		gradedMessage = '';
		if (workspaceId === null) {
			noWorkspace = true;
			loading = false;
			return;
		}
		if (app.offline.online) void loadSessionNotes(workspaceId, seq);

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
				levelEntriesRequest(language)
			]);
			if (seq !== requestSeq) return;

			// Offline (or answered from the saved copy): real cards only, see planCompanions.
			offlineSession = plansOffline(app.offline);
			// Online, the server says which words can make which companion (#288):
			// none is planned that would be dropped when shown.
			if (!offlineSession) {
				await session.eligibility.ensure(companionEntryIds(data.cards));
				if (seq !== requestSeq) return;
			}
			// Leeches (#66): the rule acts on every card it is due on before the queue is
			// planned (answers given offline, a lowered threshold), so a suspended leech is
			// not planned. A failure waits for the next start.
			leechPolicy = data.leechPolicy ?? DEFAULT_LEECH_POLICY;
			if (!offlineSession) {
				try {
					const at = new Date().toISOString();
					const marked = await catchUpLeeches(session.study, workspaceId, data, { at });
					if (seq !== requestSeq) return;
					if (marked.length > 0) data.cards = withMarks(data.cards, marked, leechPolicy, at);
				} catch {
					// Retried at the next start or when the card browser opens.
				}
			}
			const history = data.reviews;
			reviews = history;
			grammarRuns = data.grammarRuns;
			drillAnswers = data.drillAnswers ?? [];
			courseSteps = data.courseSteps ?? [];
			practiceAnswers = data.practice ?? [];
			weights = activeWeights(data);
			const loaded = contextForData(session.zone, data, workspaceId);
			sessionClock = loaded.clock;
			sessionVacation = loaded.vacation;
			const w = weights;
			cards = data.cards;
			const schedules = scheduleIndex(data.cards, history, w, loaded.clock);
			sessionKnown = knownIndex(data.cards, (cardId) => schedules.get(cardId) ?? null, data.known);
			deckNames = new Map(data.decks.map((deck) => [deck.id, deck.name]));
			const now = new Date();
			// The order of new cards (#75): ranks or level keys only for entries
			// that can be new; offline or on failure the order added, with a note.
			const order = practiceMode !== null ? { key: null, note: undefined } : await sessionNewKey(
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
									kinds
								})
							: candidateNewEntries({ cards: data.cards, reviews: history, deckIds: config.deckIds }),
					online: !offlineSession,
					seed: sessionSeed
				},
				{ packs: getFrequencyPacks, schemes: getSchemes, ranks: (language, ids) => loadRanks(session.caches.ranks, language, ids), levelKeys: (scheme) => loadLevelKeys(session.caches.levelItems, scheme) }
			);
			if (seq !== requestSeq) return;
			orderNote = order.note ?? '';
			const keyOf = order.key;
			const practiceRequest = practiceRequestOf(config, levelRequest.entries.map((entry) => entry.id));
			const focusRequest = focusRequestOf(config);
			if (focusRequest !== null) {
				// A focus session (#76): the weakest characters' cards or the leeches, from every deck, shuffled with
				// the seed; answered as ordinary reviews.
				queue = planFocus({
					request: focusRequest,
					cards: data.cards,
					scheduleOf: (cardId) => schedules.get(cardId) ?? null,
					reviews: history,
					now,
					day: loaded.day,
					seed: sessionSeed
				}).map(fromCard);
				reserve = [];
				backfillLeft = 0;
			} else if (practiceRequest !== null) {
				// Review ahead or cram (#303): stored cards only, in the planner's order (cram shuffled with the seed).
				queue = planPractice({
					request: practiceRequest,
					cards: data.cards,
					scheduleOf: (cardId) => schedules.get(cardId) ?? null,
					reviews: history,
					practice: data.practice ?? [],
					now,
					day: loaded.day,
					seed: sessionSeed
				}).map(fromCard);
				reserve = [];
				backfillLeft = 0;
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
					kinds,
					ctx,
					hasStrokes: hasStrokeData,
					skip: session.eligibility.skip(),
					excludeEntries: buriedLevelEntries(buried, data.cards),
					newKey: keyOf ?? undefined,
					studyAll: config.studyAll === true
				});
				// The order of card types (#132): due first, kinds interleaved.
				queue = mixFlowQueue(levelSessionItems(plan.queue, data.cards, kinds, buried), history, mixOptions);
				reserve = levelSessionItems(plan.reserve, data.cards, kinds, buried);
				backfillLeft = plan.backfillLeft;
			} else {
				const plan = deckSessionPlan({
					cards: data.cards,
					reviews: history,
					deckIds: config.deckIds,
					kinds,
					newLimit: config.newLimit,
					reviewLimit: config.reviewLimit,
					now,
					w,
					ctx: contextForData(session.zone, data, workspaceId),
					deckSettings: data.deckSettings,
					offline: offlineSession,
					language: language ?? '',
					// Words the server (or this session, when shown) found unsuitable.
					skip: session.eligibility.skip(),
					newKey: keyOf === null ? undefined : (card) => keyOf(card.entryId),
					studyAll: config.studyAll === true,
					// The mistake notebook's cards (#227): only these, when due.
					onlyCards: config.cardIds === undefined ? undefined : new Set(config.cardIds)
				});
				queue = mixFlowQueue(plan.queue, history, mixOptions);
				reserve = plan.reserve;
				backfillLeft = plan.backfillLeft;
			}
			ensureEntry(queue[0]);
			prefetchAudio(seq);
		} catch (err) {
			if (seq !== requestSeq) return;
			queue = [];
			reserve = [];
			if (err instanceof LevelWorkspaceMismatch) {
				workspaceMismatch = errorText(err, t('study.session.schemeMissing'));
			} else {
				loadError = sessionStartError({
					offline: !app.offline.online || err instanceof TypeError,
					mode: config.mode,
					fallback: errorText(err, t('study.session.startFailed'))
				});
			}
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	/**
	 * resolveItem decides whether an item can be shown now and gathers
	 * what its card needs. Null means ineligible: the item is dropped from
	 * this session, and a virtual one is never created.
	 */
	async function resolveItem(item: FlowItem, entry: Entry): Promise<Resolved | null> {
		// Every face shows the card's kana snapshot when it is a reading (a
		// starter deck's kana row), like the deck list.
		entry = withShownWritten(entry, item.card?.written ?? item.written);
		const language = sessionLanguage || entry.language;
		const now = new Date();
		const history = [...reviews, ...sessionReviews];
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
				const sentence = resolveSentence(item, usable, cardedSentenceIds(cards, item.entryId));
				if (!isEligible('sentence', entry, { language, hasSentence: sentence !== null })) {
					return null;
				}
				const cardId = item.virtual ? null : item.cardId;
				return {
					...base,
					item: item.virtual ? { ...item, sentenceId: sentence?.id } : item,
					sentence,
					tier: item.tier ?? tierForCard(cardId, history, now, weights, sessionClock),
					seed: `${item.card?.id ?? item.cardId}:${reviewCountFor(cardId, history)}`
				};
			}
			case 'writing': {
				const chars = await usableChars(item.written ?? entry.written, (ch) => loadStrokeData(session.caches.strokes, ch, undefined, entry.language));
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
				const listening = await resolveListening(item, entry);
				// A planned card that cannot make a sound on this device is never created (#135); a stored one says why.
				if (listening.sound === 'none' && item.virtual) return null;
				fetchHomophones(item.entryId);
				return { ...base, listening };
			}
			case 'dictation': {
				if (!isEligible('dictation', entry, { language, hasSentence: false })) return null;
				const dictation = await resolveListening(item, entry);
				// As listening (#135): a planned card that cannot make a sound here is never created; a stored one says why.
				if (dictation.sound === 'none' && item.virtual) return null;
				return { ...base, dictation };
			}
			case 'speaking': {
				if (!isEligible('speaking', entry, { language, hasSentence: false })) return null;
				// No model never drops a speaking card (#136): the learner says it from the reading and records anyway.
				const { audio, sound } = await resolveListening(item, entry);
				const [accents, earlier] = await Promise.all([speakingAccents(entry, audio.speakText), firstKeptTake(item.entryId)]);
				return { ...base, speaking: { audio, sound, accents, earlier } };
			}
			case 'read': {
				// Exactly its own sentence (#184); one that is gone or blank drops the card.
				const own = readSentenceOf(item.card ?? {}, entry.sentences);
				const sentence = own === null ? null : (translatedSentences.get(own.id) ?? own);
				return isEligible('read', entry, { language, hasSentence: sentence !== null }) ? { ...base, sentence } : null;
			}
			case 'cloze':
				return resolveCloze(item, entry, language, history, now, base);
			default:
				return null;
		}
	}

	/**
	 * resolveListening finds a listening card's sound (#135): a headword clip of the installed packs (online only:
	 * recordings are not kept offline), else the AI voice when it is on and online (#301), else the device voice when
	 * the setting is on and the device has one.
	 */
	async function resolveListening(item: FlowItem, entry: Entry): Promise<NonNullable<Resolved['listening']>> {
		const online = app.offline.online;
		let res: AudioResolution | undefined = online ? audioMap[String(item.entryId)] : undefined;
		if (res === undefined && online && app.auth.token) {
			res = (await resolveAudio(session.caches.audio, [item.entryId]))[String(item.entryId)];
		}
		// The AI voice (#301) only online: offline it would only delay the device voice.
		const audio = listeningAudio(entry, res, audioSettings, item.card?.reading, session.aiVoice.on && online);
		const voice = audio.clips.length === 0 && audio.deviceVoice ? await voiceReady(audio.lang) : false;
		const sound = listeningSound(audio, voice);
		return { audio, sound, noSound: sound === 'none' ? { offline: !online, voiceOff: !audioSettings.deviceVoice } : null };
	}

	/** speakingAccents: the pitch accents of the reading a Japanese speaking card says (#182, #136); none on failure. */
	async function speakingAccents(entry: Entry, said: string): Promise<PitchAccentPattern[]> {
		if (!profileOf(entry.language).kana || !app.auth.token || !app.offline.online) return [];
		try {
			const pitch = await getEntryPitch(entry.id);
			const reading = pitch.find((r) => r.reading === said) ?? pitch[0];
			return reading ? accentPatterns(reading) : [];
		} catch {
			return [];
		}
	}

	/** firstKeptTake: the first take of the word this person kept on this device (Keep my recordings, #136). */
	async function firstKeptTake(entryId: number): Promise<KeptTake | null> {
		const workspace = sessionWorkspaceId;
		if (!session.recordings.on || workspace === null) return null;
		return (await session.recordings.store?.first({ workspace, entryId })) ?? null;
	}

	/** speakingModel: the model clip of a speaking card, to compare a take with (an audio pack recording only). */
	function speakingModel(audio: CardAudio): (() => Promise<Blob | null>) | undefined {
		const clip = audio.clips[0];
		if (clip === undefined) return undefined;
		return async () => {
			const url = await clipObjectUrl(session.caches.clips, clip.url);
			return (await fetch(url)).blob();
		};
	}

	// The latest take of the speaking card on screen (#136): kept on this device when the card is graded, if the
	// person keeps recordings; otherwise it is only ever in memory.
	let spokenTake: { key: string; blob: Blob } | null = null;

	/** fetchHomophones asks once per entry for the words that sound the same; a failure only means none are shown. */
	function fetchHomophones(entryId: number): void {
		const key = String(entryId);
		if (key in homophones || !app.auth.token || !app.offline.online) return;
		void getHomophones(entryId).then(
			(words) => (homophones = { ...homophones, [key]: words }),
			() => undefined
		);
	}

	/** skipListening leaves a stored listening or dictation card without a sound for later: nothing is recorded, it stays due. */
	async function skipListening(item: FlowItem): Promise<void> {
		session.player.stop();
		dropIneligible(item, null);
		gradedMessage = t('flashcards.listening.skipped');
		await tick();
		faceHeading?.focus();
	}

	/** segmentOf caches one sentence's segmenter matches for the session. */
	function segmentOf(language: string, sentence: Sentence): Promise<SegmentMatch[]> {
		let found = segmentCache.get(sentence.id);
		if (found === undefined) {
			found = segmentBatch(language, sentence.hanzi);
			// A failed request is not cached: the next showing asks again.
			found.catch(() => segmentCache.delete(sentence.id));
			segmentCache.set(sentence.id, found);
		}
		return found;
	}

	/**
	 * resolveCloze picks the sentence and blanks of a cloze showing. A failed
	 * segment request rejects: the item is dropped without being remembered
	 * as ineligible (the word is checked again next session).
	 */
	async function resolveCloze(
		item: FlowItem,
		entry: Entry,
		language: string,
		history: readonly ReviewEvent[],
		now: Date,
		base: Resolved
	): Promise<Resolved | null> {
		const candidates = clozeCandidates(entry.sentences);
		const matches = new Map<number, SegmentMatch[]>();
		await Promise.all(
			candidates.map(async (sentence) => {
				matches.set(sentence.id, await segmentOf(language, sentence));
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
			candidates: clozeDistractorPool(cards, config.deckIds, item.entryId),
			seed
		});
		const mode =
			item.clozeMode ??
			clozeMode({
				tier: tierForCard(cardId, history, now, weights, sessionClock),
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
	}

	/**
	 * dropIneligible removes an ineligible item (nothing is written); a
	 * dropped companion is replaced by the next reserve companion while the
	 * session's backfill bound lasts. A non-null `entry` that definitively
	 * lacks what the kind needs (see `rememberDrop`) is ruled out in the
	 * session's eligibility index: later plans and counts skip the word for
	 * that kind. Failures that may be transient (a rejected resolution,
	 * missing stroke data) are not.
	 */
	function dropIneligible(item: FlowItem, entry: Entry | null): void {
		if (entry !== null && rememberDrop(item, item.written ?? entry.written, entry)) {
			session.eligibility.ruleOut(item.kind, item.entryId);
		}
		if (item.reshow !== undefined) {
			// A re-show that cannot be shown again is just skipped.
			queue = removeAt(queue, index);
			ensureEntry(queue[index]);
			return;
		}
		const next = dropItem({ queue, reserve, backfillLeft }, item.cardId);
		queue = next.queue;
		reserve = next.reserve;
		backfillLeft = next.backfillLeft;
		ensureEntry(queue[index]);
	}

	/**
	 * Resolve the recordings of the whole queue once, for signed-in users:
	 * one request per 200 entries. A failure only means no recordings; a
	 * card never waits on it.
	 */
	function prefetchAudio(seq: number): void {
		const ids = [...queue, ...reserve].filter(hasWordAudio).map((i) => i.entryId);
		if (!app.auth.token || ids.length === 0) {
			audioSettled = true;
			return;
		}
		void resolveAudio(session.caches.audio, ids).then((found) => {
			if (seq !== requestSeq) return;
			audioMap = found;
			audioSettled = true;
		});
	}

	// Vocab, tone and reverse cards pronounce their word (reverse only after the reveal); a listening card's front
	// is its word's sound (#135), and so is a dictation card's (#229).
	function hasWordAudio(item: FlowItem): boolean {
		return item.kind === 'vocab' || item.kind === 'tone' || item.kind === 'reverse' || hearsFirst(item);
	}

	/** A card whose front is its word's sound: listening (#135) and dictation (#229). */
	function hearsFirst(item: FlowItem): boolean {
		return item.kind === 'listening' || item.kind === 'dictation';
	}

	const audioSettings = $derived(readAudioSettings(session.workspaces.current?.settings));
	const dictationSettings = $derived(readDictationSettings(session.workspaces.current?.settings));
	const currentAudio = $derived(
		shownCard !== null && shownCard.item.kind === 'speaking'
			? shownCard.speaking !== undefined && shownCard.speaking.sound !== 'none'
				? shownCard.speaking.audio
				: null
			: shownCard !== null && hearsFirst(shownCard.item)
			? (shownCard.listening ?? shownCard.dictation) !== undefined && (shownCard.listening ?? shownCard.dictation)?.sound !== 'none'
				? ((shownCard.listening ?? shownCard.dictation)?.audio ?? null)
				: null
			: shownCard !== null && hasWordAudio(shownCard.item)
				? cardAudio(shownCard.entry, audioMap[String(shownCard.item.entryId)], audioSettings, session.aiVoice.on && app.offline.online)
				: null
	);
	let listenedFor: string | null = null;

	// A listening card plays its word once on its own when it appears (#135): the front is the sound. So does a
	// dictation card (#229), at its setting's speed; that first play is not a replay.
	$effect(() => {
		const current = resolved;
		if (current === null || !hearsFirst(current.item) || done || viewing !== null) return;
		const key = `${index}:${current.item.cardId}`;
		if (listenedFor === key) return;
		listenedFor = key;
		const heard = current.listening ?? current.dictation;
		if (heard?.sound === undefined || heard.sound === 'none') return;
		untrack(() => {
			if (current.item.kind === 'dictation') {
				playCurrent(dictationSettings.slow ? DICTATION_SLOW : undefined);
				dictationCard?.markPlayed();
				return;
			}
			playCurrent();
			listeningCard?.markPlayed();
		});
	});
	let autoplayedFor: string | null = null;

	/** playCurrent plays the card's word; `rate` 0.75 is a dictation card's slow playback (#229). */
	function playCurrent(rate?: number): void {
		if (!canSound(currentAudio) || currentAudio === null) return;
		void activate(session.player, currentAudio, currentAudio.lang, rate === 1 ? undefined : rate).catch(() => {});
	}

	// Autoplay: once per card, right after the reveal, only when the workspace
	// setting is on (it is off by default).
	$effect(() => {
		const key = resolved === null ? '' : `${index}:${resolved.item.cardId}`;
		const due = autoplayDue({
			done,
			autoplay: audioSettings.autoplay,
			ready: audioSettled,
			playedFor: autoplayedFor,
			key
		});
		if (!due || key === '') return;
		// Decided: it plays now (the recordings are in), or there is nothing to play.
		autoplayedFor = key;
		untrack(playCurrent);
	});

	// Warm the next card's recording while this one is on screen.
	$effect(() => {
		const next = queue[index + 1];
		const res = next === undefined ? undefined : audioMap[String(next.entryId)];
		if (res !== undefined && next !== undefined && hasWordAudio(next)) {
			preloadClips(session.caches.clips, { clips: headwordClips(res), speakText: '', lang: '', deviceVoice: false });
		}
	});

	// Resolve the current item whenever it (or its entry) changes. The
	// card state resets with it, so a new card always starts unanswered.
	$effect(() => {
		const item = currentItem;
		const entry = currentEntry;
		const seq = ++resolveSeq;
		untrack(() => {
			resolved = null;
			done = false;
			suggested = null;
			doneMeta = {};
			gradeError = '';
			finishedAt = null;
		});
		if (item === undefined || entry === undefined) return;

		void untrack(() => resolveItem(item, entry)).then(
			(result) => {
				if (seq !== resolveSeq) return;
				if (result === null) {
					dropIneligible(item, entry);
					return;
				}
				shownAt = Date.now();
				resolved = result;
			},
			() => {
				if (seq === resolveSeq) dropIneligible(item, null);
			}
		);
	});

	function retryLoad(): void {
		void load(session.workspaces.current?.id ?? null, session.workspaces.current?.language ?? null);
	}

	/**
	 * Sentences translated on a card (#184), by id: a re-show in this session
	 * shows the new translation. Not reactive: changing the entry would
	 * resolve the card on screen again.
	 */
	const translatedSentences = new Map<number, Sentence>();

	function retryEntry(): void {
		ensureEntry(currentItem);
	}


	/**
	 * The next interval of each grade (#101): the same replay, weights and
	 * study clock as the grade itself, at the moment the card was finished.
	 * A re-show is practice (never recorded): no interval.
	 */
	const intervals = $derived.by((): Record<ReviewGrade, number> | null => {
		if (!done || resolved === null || finishedAt === null || resolved.item.reshow !== undefined || recordsAsPractice) return null;
		const item = resolved.item;
		return nextIntervals(
			item.virtual ? null : item.cardId,
			[...reviews, ...sessionReviews],
			new Date(finishedAt),
			weights,
			sessionClock
		);
	});

	/**
	 * The intervals of a step shown by Back: the same preview, from the
	 * history without the step's own review, at the moment it was finished.
	 * A practice step (a re-show) has none.
	 */
	const backIntervals = $derived.by((): Record<ReviewGrade, number> | null => {
		if (viewing === null || viewing.review === null || recordsAsPractice) return null;
		const own = viewing.review.id;
		return nextIntervals(
			viewing.item.cardId,
			[...reviews, ...sessionReviews.filter((review) => review.id !== own)],
			new Date(viewing.finishedAt),
			weights,
			sessionClock
		);
	});

	/** goBack shows the card graded before the one shown (Back, key Z). */
	async function goBack(): Promise<void> {
		if (grading) return;
		const at = backFrom(steps.length, backAt);
		if (at === null) return;
		backAt = at;
		await tick();
		faceHeading?.focus();
	}

	/** leaveBack returns to the current card without a change (Return, Escape). */
	async function leaveBack(): Promise<void> {
		if (backAt === null) return;
		backAt = null;
		await tick();
		faceHeading?.focus();
	}

	/**
	 * regrade changes the grade of the step shown by Back: the same grade
	 * changes nothing; a recorded step gets a replacing review (the outbox
	 * keeps it on failure), a practice step only its queue effect; both
	 * undo the old grade's re-show and apply the new one (regradeQueue).
	 * Then the current card is shown again.
	 */
	async function regrade(value: ReviewGrade): Promise<void> {
		const at = backAt;
		const workspaceId = sessionWorkspaceId;
		if (at === null || grading || workspaceId === null) return;
		const step = steps[at];
		if (step === undefined || step.suspended === true) return;
		const action = regradeAction(step, value);
		if (action === 'none') {
			await leaveBack();
			return;
		}
		const shownIntervals = backIntervals;
		grading = true;
		try {
			let review = step.review;
			if (action === 'replace' && review !== null) {
				const next = await session.outbox.recordReplacement(review, value);
				if (sessionWorkspaceId !== workspaceId) return;
				// Not kept (its workspace was deleted): the notice said so.
				if (next === null) return;
				// A practice answer is replaced by a practice answer (#303).
				if (next.type === 'practice') sessionPractice = replaceSessionReview(sessionPractice, review.id, next);
				else sessionReviews = replaceSessionReview(sessionReviews, review.id, next);
				review = next;
			}
			queue = regradeQueue(queue, index, step, value);
			steps = steps.map((other, i) => (i === at ? { ...other, grade: value, review } : other));
			// A changed grade undoes the leech this answer made, or (now Again) asks the rule (#66).
			if (step.leech !== undefined && value !== 1) await undoLeech(at, workspaceId);
			else if (step.leech === undefined && value === 1 && review?.type === 'review') await leechAfterAnswer(at, workspaceId, index + 1);
			if (sessionWorkspaceId !== workspaceId) return;
			gradedMessage = recordsAsPractice
				? t('study.session.practiceRegraded', { grade: GRADE_NAMES[value] })
				: shownIntervals === null
					? t('study.session.regrade.changedPractice', { grade: GRADE_NAMES[value] })
					: t('study.session.regrade.changed', { grade: GRADE_NAMES[value], when: longInterval(shownIntervals[value]) });
			backAt = null;
			ensureEntry(queue[index]);
			await tick();
			faceHeading?.focus();
		} finally {
			grading = false;
		}
	}

	/**
	 * leechAfterAnswer asks the leech rule about the card of step `at`, whose
	 * Again was just recorded (#66, docs/contracts/study/leeches.json). Due and
	 * online, the card's rows are written (tag, mark, with suspend a leech
	 * suspension; its showings from `frontier` on leave the queue) and the step keeps the
	 * rows as they were for Back. Offline only the line is said: the next online
	 * start writes it. A failed write is silent: the next start retries.
	 */
	async function leechAfterAnswer(at: number, workspaceId: number, frontier: number): Promise<void> {
		const step = steps[at];
		if (step === undefined) return;
		const cardId = step.item.cardId;
		const card = cards.find((c) => c.id === cardId);
		const verdict = leechAtAnswer(leechPolicy, card, [...reviews, ...sessionReviews]);
		if (!verdict.due || card === undefined) return;
		const policy = leechPolicy;
		const when = new Date().toISOString();
		if (offlineSession) {
			cards = cards.map((c) => (c.id === cardId ? sessionCopy(policy, c, verdict.lapses, when, true) : c));
			leechNote = leechNoteText(verdict.lapses, 'offline');
			return;
		}
		try {
			const before = await markLeeches(session.study, workspaceId, [{ cardId, lapses: verdict.lapses }], policy, { at: when });
			if (sessionWorkspaceId !== workspaceId) return;
			const suspends = policy.action === 'suspend' && card.suspended === undefined;
			cards = cards.map((c) => (c.id === cardId ? sessionCopy(policy, c, verdict.lapses, when, false) : c));
			if (suspends) queue = dropUpcoming(queue, frontier, cardId);
			steps = steps.map((other, i) => (i === at ? { ...other, leech: { before, card } } : other));
			newLeeches += 1;
			leechNote = leechNoteText(verdict.lapses, suspends ? 'suspended' : 'tagged');
		} catch {
			// The next session start (or the card browser) writes it.
		}
	}

	/** undoLeech writes the rows of step `at` back as they were before its answer made the card a leech. */
	async function undoLeech(at: number, workspaceId: number): Promise<void> {
		const step = steps[at];
		const made = step?.leech;
		if (step === undefined || made === undefined) return;
		try {
			await restoreCards(session.study, workspaceId, made.before, { onlyLive: true });
			if (sessionWorkspaceId !== workspaceId) return;
			cards = cards.map((c) => (c.id === made.card.id ? made.card : c));
			steps = steps.map((other, i) => {
				if (i !== at) return other;
				const { leech: _gone, ...rest } = other;
				void _gone;
				return rest;
			});
			newLeeches = Math.max(0, newLeeches - 1);
			leechNote = '';
		} catch {
			// The card stays a leech; the learner can untag it in the card browser.
		}
	}

	/**
	 * canSuspend: the card on screen is a stored card (a virtual item has no
	 * row to mark until its first grade) and nothing else is running (#302).
	 */
	const canSuspend = $derived(
		viewing === null && !complete && !grading && resolved !== null && resolved.item.virtual !== true && !offlineSession
	);

	/**
	 * suspendCurrent suspends the card on screen (#302, key S): its row gains
	 * extra.suspended, it and its pending re-shows leave the queue and the
	 * next card shows. Back reaches the step, where Unsuspend undoes it.
	 */
	async function suspendCurrent(): Promise<void> {
		const current = resolved;
		const workspaceId = sessionWorkspaceId;
		if (!canSuspend || current === null || workspaceId === null) return;
		const item = current.item;
		gradeError = '';
		grading = true;
		try {
			await suspendCards(session.study, workspaceId, [item.cardId]);
			if (sessionWorkspaceId !== workspaceId) return;
			steps = pushStep(steps, {
				pos: index,
				item,
				grade: null,
				suspended: true,
				suggested: null,
				finishedAt: finishedAt ?? Date.now(),
				review: null,
				tier: current.tier,
				shown: current
			});
			cards = cards.map((card) => (card.id === item.cardId ? { ...card, suspended: { at: new Date().toISOString(), reason: 'manual' } } : card));
			if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
			buryNote = '';
			leechNote = '';
			queue = suspendInQueue(queue, index);
			gradedMessage = suspendedNote(shortcuts.keysOf('study.back'));
			ensureEntry(queue[index]);
			await tick();
			faceHeading?.focus();
		} catch (err) {
			if (sessionWorkspaceId === workspaceId) gradeError = errorText(err, t('study.session.suspendFailed'));
		} finally {
			grading = false;
		}
	}

	/** unsuspendStep undoes a suspend shown by Back: the card comes again after the current one. */
	async function unsuspendStep(): Promise<void> {
		const at = backAt;
		const workspaceId = sessionWorkspaceId;
		if (at === null || grading || workspaceId === null) return;
		const step = steps[at];
		if (step === undefined || step.suspended !== true) return;
		gradeError = '';
		grading = true;
		try {
			await unsuspendCards(session.study, workspaceId, [step.item.cardId]);
			if (sessionWorkspaceId !== workspaceId) return;
			cards = cards.map((card) => {
				if (card.id !== step.item.cardId) return card;
				const { suspended: _gone, ...rest } = card;
				void _gone;
				return rest;
			});
			queue = unsuspendInQueue(queue, index, step.item);
			steps = steps.filter((_, i) => i !== at);
			gradedMessage = t('study.session.unsuspendedNote');
			backAt = null;
			ensureEntry(queue[index]);
			await tick();
			faceHeading?.focus();
		} catch (err) {
			if (sessionWorkspaceId === workspaceId) gradeError = errorText(err, t('study.session.unsuspendFailed'));
		} finally {
			grading = false;
		}
	}

	/** withSuspendKey adds "S suspends" while the card on screen can be suspended. */
	function withSuspendKey(keys: string): string {
		return canSuspend ? t('study.session.keysSuspend', { keys }) : keys;
	}

	/** The card's first deck (General for general) and its level ("JLPT kanji N5"), each a tag on the face (#286). */
	function deckAndLevel(item: FlowItem): { deck: string | null; level: string | null } {
		const deckId = (item.card?.deckIds ?? item.deckIds ?? [])[0];
		const deck =
			deckId === undefined ? '' : deckId === 'general' ? t('flashcards.deck.general') : (deckNames.get(deckId) ?? '');
		const entry = entries[item.entryId];
		const badge = entry?.badges?.[0];
		const level =
			sessionLevel ||
			(badge === undefined ? '' : t('study.session.levelName', { scheme: badge.schemeName, level: badge.levelName }));
		return { deck: deck || null, level: level || null };
	}

	/** onCardDone unlocks grading and preselects the card's suggestion. */
	async function onCardDone(result: CardResult): Promise<void> {
		if (resolved === null || done) return;
		finishedAt = Date.now();
		done = true;
		suggestionFocusedAt = null;
		// Easy is never suggested automatically.
		const card = { suggested: result.suggested === 4 ? 3 : result.suggested, meta: result.meta };
		// A hint asked for with the Hint control lowers the suggestion and counts in meta.hints (hints.ts).
		const hinted = applyHints(card, cardHints?.used ?? 0);
		suggested = hinted.suggested;
		doneMeta = { ...hinted.meta, durationMs: Math.max(0, Date.now() - shownAt) };
		if (suggested !== null) {
			// Focus the suggestion so Enter/Space (or 1–4) confirms it and a
			// tile or pad no longer holds focus.
			await tick();
			const button = gradeButtons[suggested - 1];
			if (button) {
				button.focus();
				suggestionFocusedAt = Date.now();
			}
		}
	}

	// The card face's onDone: the current card finishes; a card shown by Back is already done.
	const onCardShown = (result: CardResult): Promise<void> => onCardDone(result);
	const noop = (): void => {};

	/** withBackKey adds "Z goes back" to the key line once something was graded. */
	function withBackKey(keys: string): string {
		return steps.length > 0 ? t('study.session.regrade.keysWithBack', { keys }) : keys;
	}

	/** withHintKey adds "H shows a hint" while the card still has a hint to offer (#215). */
	function withHintKey(keys: string): string {
		return cardHints?.canReveal ? t('study.session.keysHint', { keys }) : keys;
	}

	function revealByKey(): void {
		if (resolved === null || !revealsOnKey(resolved.item.kind)) return;
		// A reverse card finishes through its own path, so what was typed and the
		// shown reading count (suggestion and hint) like the Show answer button.
		if (resolved.item.kind === 'reverse' && reverseCard !== null) {
			reverseCard.finish();
			return;
		}
		// A dictation card (#229) likewise checks what was typed and counts its replays.
		if (resolved.item.kind === 'dictation' && dictationCard !== null) {
			dictationCard.finish();
			return;
		}
		void onCardDone({ suggested: null, meta: {} });
	}

	/** keepSpokenTake: a graded speaking card's last take goes to this device's kept recordings, if the person keeps them. */
	function keepSpokenTake(item: FlowItem, workspaceId: number): void {
		const take = spokenTake;
		spokenTake = null;
		if (item.kind !== 'speaking' || take === null || take.key !== `${index}:${item.cardId}` || !session.recordings.on) return;
		void session.recordings.store?.keep({ workspace: workspaceId, entryId: item.entryId }, take.blob, new Date());
	}

	/**
	 * submitGrade runs the extracted grade transaction with the card's
	 * real kind as the mode. A virtual item creates its card first inside
	 * gradeItem (only now: abandoning a session creates nothing), so the
	 * review always names a real id; a failure leaves the queue untouched
	 * and surfaces inline. recordReview keeps a failed POST in the outbox.
	 */
	async function submitGrade(
		value: ReviewGrade,
		source: 'key-digit' | 'click' | 'activation'
	): Promise<void> {
		const current = resolved;
		const workspaceId = sessionWorkspaceId;
		if (!done || current === null || workspaceId === null || grading) return;
		if (
			shouldIgnoreGrade({
				now: Date.now(),
				focusedAt: suggestionFocusedAt,
				source,
				hadSuggestion: suggested !== null
			})
		) {
			return;
		}

		const item = current.item;
		const meta: ReviewMeta = { ...doneMeta };
		const shownIntervals = intervals;

		gradeError = '';
		grading = true;
		try {
			const step = await applyGrade({
				queue,
				index,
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
				if (sessionWorkspaceId === workspaceId) gradeError = step.error;
				return;
			}
			if (sessionWorkspaceId !== workspaceId) return;
			buzzOnGrade(session.workspaces.current?.settings, value);
			keepSpokenTake(item, workspaceId);

			const result = step.recorded;
			let recorded: AnswerEvent | null = null;
			if (result === null) {
				// A re-show is practice: no review event, so FSRS, XP, streak and
				// the log count the card once.
				reshown += 1;
			} else {
				// addCard may hand back a card this page already holds.
				if (result.created && !cards.some((card) => card.id === result.card.id)) {
					cards = [...cards, result.card];
				}
				// The recorded event itself, so Back can name it (#131). A review
				// that was not kept (its workspace is gone) has no id to name: its
				// step changes the session only, like practice.
				recorded = result.review ?? null;
				if (recordsAsPractice) {
					// A practice answer (#303): EXP and the streak only; a lost one (its workspace is gone) counts nowhere.
					if (recorded?.type === 'practice') sessionPractice = [...sessionPractice, recorded];
				} else {
					sessionReviews = [
						...sessionReviews,
						recorded?.type === 'review' ? recorded : sessionReview(result.card, value, workspaceId, item.kind, meta)
					];
				}
			}
			const gradedItem =
				result === null ? item : { ...item, cardId: result.card.id, virtual: false, card: result.card };
			steps = pushStep(steps, {
				pos: index,
				item: gradedItem,
				grade: value,
				suggested,
				finishedAt: finishedAt ?? Date.now(),
				review: recorded,
				tier: current.tier,
				shown: { ...current, item: gradedItem }
			});
			gradedMessage = recordsAsPractice
				? t('study.session.practiceGraded', { grade: GRADE_NAMES[value] })
				: shownIntervals === null
					? t('study.session.gradedPractice', { grade: GRADE_NAMES[value] })
					: t('study.session.graded', { grade: GRADE_NAMES[value], when: longInterval(shownIntervals[value]) });
			// The grade bar goes with the card; the next card's heading takes the
			// focus (below), so Space/Enter keep reaching the window.
			if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
			buryNote = '';
			leechNote = '';
			if (result !== null && !recordsAsPractice) {
				// The answer may bury the word's other cards until tomorrow (a practice answer buries nothing, #303).
				const next = buryAfterAnswer({ queue: step.queue, reserve, backfillLeft }, index, {
					kind: item.kind,
					entryId: item.entryId,
					cardId: item.cardId
				});
				if (next.buried > 0) {
					buryNote = t('study.session.buried', { count: next.buried });
				}
				queue = next.plan.queue;
				reserve = next.plan.reserve;
				backfillLeft = next.plan.backfillLeft;
			} else {
				queue = step.queue;
			}
			index = step.index;
			// Leeches (#66): an Again recorded as a review may make the card a leech now.
			if (value === 1 && recorded?.type === 'review') {
				await leechAfterAnswer(steps.length - 1, workspaceId, index);
				if (sessionWorkspaceId !== workspaceId) return;
			}
			ensureEntry(queue[index]);
			// Screen readers hear the new card; keyboard users keep Space/Enter.
			await tick();
			faceHeading?.focus();
		} finally {
			grading = false;
		}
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

	/**
	 * Key map: vocab and reverse — Space/Enter reveal, then 1–4 grade. Other kinds own
	 * their keys until the learner finishes the card (tone uses 1–5 for
	 * tones), then 1–4 grade. The runner never handles a key before then.
	 */
	function onKeydown(event: KeyboardEvent): void {
		// The registry refuses held, handled, composing and Ctrl/Meta presses (lib/shortcuts).
		if (event.defaultPrevented || event.repeat) return;
		// Back (#131): Z steps back, Escape returns; never into a field or a card's input.
		if (!blocksGradeKeys(event.target)) {
			if (shortcuts.matches('study.back', event) && steps.length > 0 && !grading) {
				event.preventDefault();
				void goBack();
				return;
			}
			if (shortcuts.matches('study.leave', event) && viewing !== null) {
				event.preventDefault();
				void leaveBack();
				return;
			}
			// Suspend (#302): S (study.suspend), before or after the answer.
			if (shortcuts.matches('study.suspend', event) && canSuspend) {
				event.preventDefault();
				void suspendCurrent();
				return;
			}
		}
		if (viewing !== null) {
			if (blocksGradeKeys(event.target) || viewing.suspended === true) return;
			const value = gradeOfKey(event);
			if (value !== undefined) {
				event.preventDefault();
				void regrade(value);
			}
			return;
		}
		const current = resolved;
		if (current === null || complete) return;

		if (!done) {
			// A listening card's front is its sound (#135): P plays it again before the answer too.
			if (current.item.kind === 'listening' && !isInteractive(event.target) && shortcuts.matches('study.play', event) && canSound(currentAudio)) {
				event.preventDefault();
				playCurrent();
				return;
			}
			// A speaking card (#136) plays its model with P before it is done too.
			if (current.item.kind === 'speaking' && !isInteractive(event.target) && shortcuts.matches('study.play', event) && canSound(currentAudio)) {
				event.preventDefault();
				playCurrent();
				return;
			}
			// A dictation card (#229) replays with P, or Alt+P from its field (study.play is a field shortcut); it counts.
			if (current.item.kind === 'dictation' && shortcuts.matches('study.play', event) && canSound(currentAudio)) {
				event.preventDefault();
				dictationCard?.replay();
				return;
			}
			if (!revealsOnKey(current.item.kind) || isInteractive(event.target)) return;
			if (shortcuts.matches('study.reveal', event)) {
				event.preventDefault();
				revealByKey();
			}
			return;
		}

		if (blocksGradeKeys(event.target)) return;
		if (shortcuts.matches('study.play', event) && canSound(currentAudio)) {
			// Only after the reveal: this branch is past the `!done` return.
			event.preventDefault();
			playCurrent();
			return;
		}
		const value = gradeOfKey(event);
		if (value !== undefined) {
			event.preventDefault();
			void submitGrade(value, 'key-digit');
		}
	}

	onMount(() => {
		if (missingConfig) void goto('/study', { replace: true });
	});

	// The screen stays on while cards are being studied; it may sleep again at the end of the session and when
	// the page is left (the effect's cleanup).
	$effect(() => {
		if (missingConfig || complete || loading || loadError !== '' || noWorkspace) return;
		return keepAwake();
	});

	// Refetch when the active workspace changes; the header switcher makes
	// that possible without leaving the page, and the session is
	// workspace-scoped just like the setup that created it.
	// Only the workspace is tracked: load() reads the offline state, which the
	// load itself changes (the outbox flush, a cached answer), and a tracked
	// read there reloaded the session for ever in a real browser.
	$effect(() => {
		if (missingConfig) return;
		const workspace = session.workspaces.current;
		untrack(() => void load(workspace?.id ?? null, workspace?.language ?? null));
	});
</script>

<svelte:head>
	<title>{pageTitle(t('study.session.title'), t('study.setup.title'))}</title>
</svelte:head>

<svelte:window onkeydown={onKeydown} />

<div class="page-body session" class:open={viewing !== null || (currentItem !== undefined && !complete)}>
	{#if (missingConfig || workspaceMismatch || loadError || noWorkspace || loading || queue.length === 0) && !showGrammar}
		<!-- The face and the summary carry their own h1; every state between them keeps the page outline. -->
		<h1 class="visually-hidden">{t('study.session.title')}</h1>
	{/if}
	{#if missingConfig}
		<Skeleton shape="text" label={t('study.session.opening')} />
	{:else if workspaceMismatch}
		<StateNote
			kind="error"
			level={2}
			title={t('study.session.unavailable')}
			text={workspaceMismatch}
			action={{ label: t('study.session.back'), href: '/study', onclick: (e: MouseEvent) => backToStudy(e, true) }}
		/>
	{:else if loadError}
		<StateNote kind="error" level={2} title={t('study.session.unavailable')} text={loadError} action={{ label: t('study.session.retry'), onclick: retryLoad }} />
		<p class="back"><a class="back-link" href="/study" onclick={(e: MouseEvent) => backToStudy(e, true)}>{t('study.session.back')}</a></p>
	{:else if noWorkspace}
		<StateNote
			kind="no-workspace"
			level={2}
			title={t('study.session.noWorkspace')}
			text={t('study.session.noWorkspaceText')}
			action={{ label: t('study.session.back'), href: '/study', onclick: (e: MouseEvent) => backToStudy(e, true) }}
		/>
	{:else if loading}
		<div class="loading"><Skeleton shape="text" count={4} label={t('study.session.loading')} /></div>
	{:else if showGrammar}
		<ReviewRound embedded onDone={grammarFinished} />
	{:else if queue.length === 0 && sessionGrammarRuns.length === 0}
		<StateNote
			kind="empty"
			level={2}
			title={focusMode ? t('study.focus.empty') : practiceMode !== null ? t('study.session.practiceEmpty') : t('study.session.empty')}
			text={focusMode ? t('study.focus.emptyText') : practiceMode !== null ? t('study.session.practiceEmptyText') : t('study.session.emptyText')}
			action={{ label: t('study.session.back'), href: '/study', onclick: (e: MouseEvent) => backToStudy(e, true) }}
		/>
	{:else if (complete || queue.length === 0) && viewing === null}
		<SessionDone
			line={doneLine}
			xpLine={doneXpLine}
			split={doneSplit}
			goal={goalView}
			trouble={troubleRows}
			next={doneNext}
			leeches={newLeeches}
			leechHref={`${flashcardsHref({ view: 'cards' })}?${LEECHES_QUERY}`}
			still={!(app.theme.preview ?? app.theme.appearance).waterMotion}
			homeLabel={t('study.done.home')}
			homeHref={safeFrom(config.from)}
			onhome={(e: MouseEvent) => backToStudy(e, false)}
			onmore={() => startFollowUp(moreCardsConfig(config))}
			onhard={troubleRows.length > 0 ? () => startFollowUp(hardOnesConfig(troubleRows.map((row) => row.cardId), config)) : undefined}
			onback={steps.length > 0 ? () => void goBack() : undefined}
		>
			{#snippet notes()}
				{#if recordsAsPractice}
					<p data-practice-unchanged>{t('study.session.practiceUnchanged')}</p>
				{/if}
				{#if sessionGrammarRuns.length > 0}
					<p>{t('study.done.grammar', { count: sessionGrammarRuns.length })}</p>
				{/if}
				{#if reshown > 0}
					<p>{t('study.done.reshown', { count: reshown })}</p>
				{/if}
			{/snippet}
		</SessionDone>
	{:else if viewing !== null || currentItem !== undefined}
		{@const item = shownCard?.item ?? viewing?.item ?? currentItem!}
		{@const kindLabel = KIND_TASK_LABELS[item.kind]}
		<StudyFace
			{kindLabel}
			onend={() => backToStudy(null, true)}
			onmenu={menuCard !== null ? openMenu : undefined}
			{menuOpen}
			{...deckAndLevel(item)}
			cardLabel={t('study.session.cardLabel', { kind: kindLabel })}
			headingLabel={t('study.session.cardHeading', {
				kind: kindLabel,
				position: queueProgress.position,
				total: queueProgress.total
			})}
			progress={queueProgress}
			countText={queueProgress.pending > 0
				? t('study.session.progressRepeat', {
						position: queueProgress.position,
						total: queueProgress.total,
						count: queueProgress.pending
					})
				: t('study.session.count', { position: queueProgress.position, total: queueProgress.total })}
			done={shownDone && shownCard !== null}
			keys={ownKeys
				? ownKeysLine
				: viewing !== null
				? viewing.suspended === true
					? t('study.session.suspendedKeys')
					: t('study.session.regrade.keys')
				: withSuspendKey(withBackKey(withHintKey(
						done && canSound(currentAudio) && !hearsFirst(item)
							? t('study.session.keysPlays', { keys: KEY_HINTS[item.kind] })
							: KEY_HINTS[item.kind]
					)))}
			bind:heading={faceHeading}
		>
			{#snippet chips()}
				{#if practiceLabel !== null}
					<Tag>{practiceLabel}</Tag>
				{/if}
				{#if viewing !== null && viewing.suspended === true}
					<Tag>{t('study.session.suspendedChip')}</Tag>
				{:else if viewing !== null && viewing.grade !== null}
					<Tag>{t('study.session.regrade.chip', { grade: GRADE_NAMES[viewing.grade] })}</Tag>
				{/if}
				{#if item.kind === 'sentence' && shownCard !== null}
					<Tag>{TIER_LABELS[shownCard.tier]}</Tag>
				{/if}
				{#if item.reshow !== undefined}
					<Tag>{t('study.session.again', { n: item.reshow + 1, max: MAX_RESHOWS + 1 })}</Tag>
				{/if}
				{#if item.virtual && item.kind !== 'vocab'}
					<Tag>{t('study.session.new')}</Tag>
				{/if}
			{/snippet}
			{#snippet note()}
				{#if shownCard !== null}
					<NoteAnswer text={shownDone && !offlineSession ? sessionNotes.get(shownCard.item.entryId) : undefined} />
				{/if}
			{/snippet}
			{#snippet status()}
				{#if gradeError}
					<p class="error" role="alert">{gradeError}</p>
				{/if}
				{#if buryNote}
					<p class="hint" role="status">{buryNote}</p>
				{/if}
				{#if leechNote}
					<p class="hint leech-note" role="status" data-leech-note>{leechNote}</p>
				{/if}
				{#if orderNote}
					<p class="hint" role="status">{orderNote}</p>
				{/if}
				{#if showCompanionNote({ offline: offlineSession, kinds })}
					<p class="hint">{companionNote()}</p>
				{/if}
			{/snippet}
			{#snippet grades()}
				{#if viewing !== null && viewing.suspended === true}
					<div class="unsuspend">
						<Button variant="primary" disabled={grading} onclick={() => void unsuspendStep()}
							>{t('study.session.unsuspend')}</Button
						>
					</div>
				{:else if viewing !== null}
					<GradeBar
						intervals={backIntervals}
						suggested={viewing.suggested}
						chosen={viewing.grade}
						busy={grading}
						ongrade={(grade) => void regrade(grade)}
					/>
				{:else}
					<GradeBar
						{intervals}
						{suggested}
						busy={grading}
						ongrade={(grade, source) => void submitGrade(grade, source)}
						bind:buttons={gradeButtons}
					/>
				{/if}
			{/snippet}
			{#snippet aux()}
				{#if steps.length > 0}
					<Button
						variant="plain"
						aria-label={t('study.session.regrade.backLabel')}
						aria-keyshortcuts={ariaKeys(shortcuts.keysOf('study.back'))}
						disabled={grading || backAt === 0}
						onclick={() => void goBack()}>{t('study.session.regrade.back')}</Button
					>
				{/if}
				{#if viewing !== null}
					<Button variant="plain" aria-keyshortcuts="Escape" onclick={() => void leaveBack()}
						>{t('study.session.regrade.return')}</Button
					>
				{/if}
			{/snippet}

			{#if entryError}
				<div class="card-state">
					<p class="error" role="alert">{entryError}</p>
					<Button onclick={retryEntry}>{t('study.session.retry')}</Button>
				</div>
			{:else if shownCard === null}
				<p class="hint loading-card" role="status">{t('study.session.loadingCard')}</p>
			{:else}
				{@const current = shownCard}
				{@const starter = starterOf(current)}
				{@const done = shownDone}
				{@const onCardDone = viewing === null ? onCardShown : noop}
				{#key viewing === null ? index : `back:${backAt}`}
					<HintScope plan={hintPlanOf(current)} locked={done} bind:hints={cardHints}>
					{#if current.item.kind === 'vocab'}
						<VocabCard
							{starter}
							item={current.item}
							entry={current.entry}
							revealed={done}
							onDone={onCardDone}
							audio={currentAudio ?? undefined}
						/>
					{:else if current.item.kind === 'sentence' && current.sentence !== null}
						<SentenceCard
							item={current.item}
							entry={current.entry}
							sentence={current.sentence}
							tier={current.tier}
							seed={current.seed}
							language={sessionLanguage || current.entry.language}
							{done}
							onDone={onCardDone}
						/>
					{:else if current.item.kind === 'writing'}
						<WritingCard item={current.item} entry={current.entry} chars={current.chars} {done} onDone={onCardDone} />
					{:else if current.item.kind === 'reverse'}
						<ReverseCard
							bind:this={reverseCard}
							item={current.item}
							entry={current.entry}
							revealed={done}
							language={sessionLanguage || current.entry.language}
							onDone={onCardDone}
							audio={currentAudio ?? undefined}
						/>
					{:else if current.item.kind === 'cloze' && current.cloze !== undefined}
						<ClozeCard
							item={current.item}
							entry={current.entry}
							sentence={current.cloze.sentence}
							prompt={current.cloze.prompt}
							mode={current.cloze.mode}
							choices={current.cloze.choices}
							accepted={current.cloze.accepted}
							language={sessionLanguage || current.entry.language}
							{done}
							onDone={onCardDone}
						/>
					{:else if current.item.kind === 'read' && current.sentence !== null}
						<ReadCard
							item={current.item}
							entry={current.entry}
							sentence={current.sentence}
							revealed={done}
							language={sessionLanguage || current.entry.language}
							known={sessionKnown}
							studyWorkspaceId={sessionWorkspaceId}
							onDone={onCardDone}
							onTranslated={(next) => translatedSentences.set(next.id, next)}
						/>
					{:else if current.item.kind === 'listening' && current.listening !== undefined}
						<ListeningCard
							bind:this={listeningCard}
							item={current.item}
							entry={current.entry}
							revealed={done}
							onDone={onCardDone}
							audio={current.listening.audio}
							sound={current.listening.sound}
							noSound={current.listening.noSound}
							onPlay={(rate) => playCurrent(rate)}
							loadModel={current.listening.sound === 'clip' ? speakingModel(current.listening.audio) : undefined}
							onSkip={viewing === null && !current.item.virtual ? () => void skipListening(current.item) : undefined}
							homophones={homophones[String(current.entry.id)] ?? null}
						/>
					{:else if current.item.kind === 'dictation' && current.dictation !== undefined}
						<DictationCard
							bind:this={dictationCard}
							item={current.item}
							entry={current.entry}
							revealed={done}
							language={sessionLanguage || current.entry.language}
							onDone={onCardDone}
							audio={current.dictation.audio}
							sound={current.dictation.sound}
							noSound={current.dictation.noSound}
							settings={dictationSettings}
							onPlay={(rate) => playCurrent(rate)}
							loadModel={current.dictation.sound === 'clip' ? speakingModel(current.dictation.audio) : undefined}
							onSkip={viewing === null && !current.item.virtual ? () => void skipListening(current.item) : undefined}
						/>
					{:else if current.item.kind === 'speaking' && current.speaking !== undefined}
						{@const spoken = current.speaking}
						{@const takeKey = `${index}:${current.item.cardId}`}
						<SpeakingCard
							item={current.item}
							entry={current.entry}
							revealed={done}
							onDone={onCardDone}
							sound={spoken.sound}
							onPlay={() => playCurrent()}
							loadModel={spoken.sound === 'clip' ? speakingModel(spoken.audio) : undefined}
							accents={spoken.accents}
							kept={session.recordings.on}
							earlier={spoken.earlier}
							onTake={viewing === null ? (blob) => (spokenTake = { key: takeKey, blob }) : undefined}
						/>
					{:else if current.item.kind === 'tone'}
						<ToneCard
							item={current.item}
							entry={current.entry}
							{done}
							onDone={onCardDone}
							audio={currentAudio ?? undefined}
						/>
					{/if}
					</HintScope>
				{/key}
			{/if}
		</StudyFace>
	{/if}
	{#if menuCard !== null}
		{@const entry = menuCard.entry}
		{@const last = lastStep}
		{@const seen = reviewCountFor(menuCard.item.cardId, [...reviews, ...sessionReviews])}
		<CardMenu
			bind:open={menuOpen}
			word={entry.written}
			wordLang={entry.language}
			line={`${KIND_TASK_LABELS[menuCard.item.kind]} · ${seen > 0 ? t('study.menu.seen', { count: seen }) : t('study.menu.new')}`}
			{entry}
			undo={last !== undefined && last.grade !== null && backAt === null
				? t('study.menu.undoSub', { grade: GRADE_NAMES[last.grade], word: last.shown.entry.written })
				: null}
			editHref={offlineSession ? null : `/entry/${entry.id}?edit=1`}
			entryHref={`/entry/${entry.id}`}
			canBury={canSuspend}
			canSuspend={canSuspend}
			canReport={!offlineSession}
			onundo={() => void goBack()}
			onbury={() => void buryCurrent()}
			onsuspend={() => void suspendCurrent()}
			onreported={(sent) => {
				if (sent) gradedMessage = t('study.menu.reported');
			}}
		/>
	{/if}
	{#if buryUndo !== null}
		<UndoStrip
			message={t('study.menu.buried')}
			onaction={() => void undoBury()}
			ondismiss={() => (buryUndo = null)}
		/>
	{/if}
	<!-- Always present: each grade is announced once, after its card has gone. -->
	<p class="graded visually-hidden" role="status" aria-live="polite">{gradedMessage}</p>
</div>

<style>
	.session.open {
		max-width: none;
		padding: 0;
	}

	.loading {
		max-width: 34rem;
		margin: var(--space-6) auto 0;
	}

	.back {
		margin: 0;
		text-align: center;
	}

	.back-link {
		display: inline-flex;
		align-items: center;
		min-height: var(--hit);
		color: var(--reading-accent);
		font-weight: var(--weight-bold);
	}

	.hint {
		margin: 0;
		color: var(--readable-muted);
	}

	.loading-card {
		text-align: center;
	}

	.unsuspend {
		display: flex;
		justify-content: center;
	}

	.error {
		margin: 0;
		color: var(--readable-bad);
		font-weight: var(--weight-strong);
	}

	.card-state {
		display: grid;
		gap: var(--space-3);
		justify-items: start;
	}

</style>
