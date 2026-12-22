// How the study session loads (#101): the configured level, the learner's notes, the order of new cards and the
// queue planned for the session's mode (focus, practice, levels or decks). Split out of
// sessionController.svelte.ts (#477); the controller keeps the state and the load's sequence.
import { UserError } from '#lib/api/userError.ts';
import { t } from '#lib/i18n/index.ts';
import { getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { EntryBase } from '#lib/api/types.ts';
import { scheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
import {
	deckSessionPlan,
	fromCard,
	levelSessionItems,
	type FlowItem
} from '#lib/features/flashcards/session/cardFlow.ts';
import { buriedLevelEntries, buriedNow } from '#lib/features/flashcards/session/siblings.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { buildLevelPlan, type LevelUnit } from '#lib/features/flashcards/session/levelQueue.ts';
import { focusRequestOf, practiceRequestOf } from '#lib/features/flashcards/session/practiceSession.ts';
import { planPractice } from '#lib/features/flashcards/session/practicePlan.ts';
import { planFocus } from '#lib/features/flashcards/session/focusPlan.ts';
import { getFrequencyPacks } from '#lib/api/frequency.ts';
import { loadRanks } from '#lib/features/flashcards/session/frequencyRanks.ts';
import { loadLevelKeys } from '#lib/features/flashcards/session/levelKeys.ts';
import { SESSION_CONFIG_KEY, sessionNewOrder, sessionTypeOrder } from '#lib/features/flashcards/session/session.ts';
import {
	candidateNewEntries,
	deckOrdersOf,
	sessionNewKey,
	type SessionKey
} from '#lib/features/flashcards/session/sessionOrder.ts';
import { mixFlowQueue } from '#lib/features/flashcards/session/sessionMix.ts';
import { hasStrokeData } from '#lib/writing/strokeIndex.ts';
import { loadNoteCfg, loadNotes } from '#lib/notes/store.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { StudySessionController } from './sessionController.svelte.ts';
import type { SessionDeps } from './sessionDeps.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { errorText } from '#lib/api/apiErrors.ts';
import { knownIndex } from '#lib/studycore/known.ts';
import { companionEntryIds } from '#lib/features/flashcards/session/eligibility.svelte.ts';
import { plansOffline, sessionStartError } from '#lib/features/flashcards/session/sessionStart.ts';
import { catchUpLeeches } from '#lib/features/flashcards/commands/leeches.ts';
import { withMarks } from '#lib/features/flashcards/session/leechStep.ts';
import { DEFAULT_LEECH_POLICY } from '#lib/studycore/leech.ts';
import { loadStudyData } from '#lib/studycore/data.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';

/**
 * A levels session belongs to the workspace language it was set up
 * in. The scheme list is global, so the saved id/level must be
 * re-validated against the current workspace: a mid-session switch
 * to another language must abort instead of studying (or writing)
 * cards in the wrong workspace.
 */
export class LevelWorkspaceMismatch extends UserError {}

/** The configured level's entries and the unit of its scheme. */
export interface LevelRequest {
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

/** levelEntriesRequest loads the configured level, or nothing in decks mode. */
export async function levelEntriesRequest(
	c: StudySessionController,
	d: SessionDeps,
	language: string | null
): Promise<LevelRequest> {
	const config = c.config;
	if (config.mode !== 'levels') return { entries: [], unit: 'word' };
	if (config.schemeId === null || config.levelName === null) {
		return Promise.reject(new UserError('study.session.levelUnset'));
	}

	const schemes = await getSchemes(d.session.caches.schemeList);
	const scheme = schemes.find((candidate) => candidate.id === config.schemeId && candidate.language === language);
	if (scheme !== undefined && config.levelName !== null) {
		c.sessionLevel = t('study.session.levelName', { scheme: scheme.name, level: config.levelName });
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
 * Loads the learner's notes for the session when notes show on answer; a failure shows none, and an older load's
 * answer is dropped.
 */
export async function loadSessionNotes(
	c: StudySessionController,
	d: SessionDeps,
	workspaceId: number,
	seq: number
): Promise<void> {
	try {
		const [notes, cfg] = await Promise.all([loadNotes(workspaceId), loadNoteCfg(workspaceId)]);
		if (seq === d.book.requestSeq && cfg.onAnswer) c.sessionNotes = notes;
	} catch {
		// Notes are optional help: a failed load shows none.
	}
}

/** What the load hands the planners: the data, the level, the order of new cards and the schedules at `now`. */
export interface PlanInput {
	data: StudyHistory;
	levelRequest: LevelRequest;
	keyOf: SessionKey['key'];
	schedules: ReturnType<typeof scheduleIndex>;
	loaded: ReturnType<typeof contextForData>;
	now: Date;
	workspaceId: number;
	language: string | null;
}

/** newCardOrder: the key new cards are ordered by (#75); a practice session keeps the planner's order. */
export async function newCardOrder(
	c: StudySessionController,
	session: Session,
	data: StudyHistory,
	levelRequest: LevelRequest,
	language: string | null
): Promise<SessionKey> {
	const config = c.config;
	const history = data.reviews;
	if (c.practiceMode !== null) return { key: null, note: null };
	return sessionNewKey(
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
							kinds: c.kinds
						})
					: candidateNewEntries({ cards: data.cards, reviews: history, deckIds: config.deckIds }),
			online: !c.offlineSession,
			seed: c.sessionSeed
		},
		{
			packs: getFrequencyPacks,
			schemes: () => getSchemes(session.caches.schemeList),
			ranks: (language, ids) => loadRanks(session.caches.ranks, language, ids),
			levelKeys: (scheme) => loadLevelKeys(session.caches.levelItems, scheme)
		}
	);
}

/** planQueue plans the session's queue, its reserve of companions and how many of them may replace a dropped one. */
export function planQueue(
	c: StudySessionController,
	session: Session,
	{ data, levelRequest, keyOf, schedules, loaded, now, workspaceId, language }: PlanInput
): { queue: FlowItem[]; reserve: FlowItem[]; backfillLeft: number } {
	const config = c.config;
	const history = data.reviews;
	const w = c.weights;
	// The order of card types (#132): the same seed, so a reload keeps the mix. Deck sessions show a new word's
	// Recognise card before its other types; a character level gates writing itself.
	const mix = { seed: c.sessionSeed, order: sessionTypeOrder(config), vocabFirst: config.mode === 'decks' };
	let queue: FlowItem[];
	let reserve: FlowItem[];
	let backfillLeft: number;
	const practiceRequest = practiceRequestOf(
		config,
		levelRequest.entries.map((entry) => entry.id)
	);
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
			seed: c.sessionSeed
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
			seed: c.sessionSeed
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
			kinds: c.kinds,
			ctx,
			hasStrokes: hasStrokeData,
			skip: session.eligibility.skip(),
			excludeEntries: buriedLevelEntries(buried, data.cards),
			newKey: keyOf ?? undefined,
			studyAll: config.studyAll === true
		});
		// The order of card types (#132): due first, kinds interleaved.
		queue = mixFlowQueue(levelSessionItems(plan.queue, data.cards, c.kinds, buried), history, mix);
		reserve = levelSessionItems(plan.reserve, data.cards, c.kinds, buried);
		backfillLeft = plan.backfillLeft;
	} else {
		const plan = deckSessionPlan({
			cards: data.cards,
			reviews: history,
			deckIds: config.deckIds,
			kinds: c.kinds,
			newLimit: config.newLimit,
			reviewLimit: config.reviewLimit,
			now,
			w,
			ctx: contextForData(session.zone, data, workspaceId),
			deckSettings: data.deckSettings,
			offline: c.offlineSession,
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
		queue = mixFlowQueue(plan.queue, history, mix);
		reserve = plan.reserve;
		backfillLeft = plan.backfillLeft;
	}
	return { queue, reserve, backfillLeft };
}

/**
 * load starts the session of a workspace: everything reset, the outbox flushed, the data and the level loaded, the
 * leech rule caught up, then the queue planned. A later load (another workspace) wins over a slower earlier one.
 */
export async function load(
	c: StudySessionController,
	d: SessionDeps,
	workspaceId: number | null,
	language: string | null
): Promise<void> {
	const session = d.session;
	const app = d.app;
	const config = c.config;
	const seq = ++d.book.requestSeq;
	c.loading = true;
	c.loadError = '';
	c.workspaceMismatch = '';
	c.noWorkspace = false;
	c.sessionWorkspaceId = workspaceId;
	c.sessionLanguage = language ?? '';
	c.cards = [];
	c.queue = [];
	c.reserve = [];
	d.book.backfillLeft = 0;
	c.reviews = [];
	c.sessionReviews = [];
	c.grammarRuns = [];
	c.drillAnswers = [];
	c.courseSteps = [];
	c.practiceAnswers = [];
	c.sessionPractice = [];
	c.steps = [];
	c.backAt = null;
	c.index = 0;
	c.reshown = 0;
	c.startedAt = null;
	c.endedAt = null;
	c.buryUndo = null;
	c.menuOpen = false;
	c.buryNote = '';
	c.leechNote = '';
	c.leechCardId = null;
	c.rescueOpen = false;
	c.rescueBusy = false;
	c.rescueError = '';
	c.rescued = new Set();
	c.newLeeches = 0;
	c.leechPolicy = DEFAULT_LEECH_POLICY;
	c.orderNote = '';
	d.book.segmentCache = new Map();
	c.entries = {};
	c.audioMap = {};
	c.audioSettled = false;
	c.entryError = '';
	c.gradeError = '';
	c.grading = false;
	d.book.pendingEntryId = null;
	d.book.prepared = null;
	d.book.prepareSeq += 1;

	c.sessionNotes = new Map();
	c.deckNames = new Map();
	c.sessionLevel = '';
	c.gradedMessage = '';
	if (workspaceId === null) {
		c.noWorkspace = true;
		c.loading = false;
		return;
	}
	if (app.offline.online) void c.loadSessionNotes(workspaceId, seq);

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
			c.levelEntriesRequest(language)
		]);
		if (seq !== d.book.requestSeq) return;

		// Offline (or answered from the saved copy): real cards only, see planCompanions.
		c.offlineSession = plansOffline(app.offline);
		// Online, the server says which words can make which companion (#288):
		// none is planned that would be dropped when shown.
		if (!c.offlineSession) {
			await session.eligibility.ensure(companionEntryIds(data.cards));
			if (seq !== d.book.requestSeq) return;
		}
		// Leeches (#66): the rule acts on every card it is due on before the queue is
		// planned (answers given offline, a lowered threshold), so a suspended leech is
		// not planned. A failure waits for the next start.
		c.leechPolicy = data.leechPolicy ?? DEFAULT_LEECH_POLICY;
		if (!c.offlineSession) {
			try {
				const at = new Date().toISOString();
				const marked = await catchUpLeeches(session.study, workspaceId, data, { at });
				if (seq !== d.book.requestSeq) return;
				if (marked.length > 0) data.cards = withMarks(data.cards, marked, c.leechPolicy, at);
			} catch {
				// Retried at the next start or when the card browser opens.
			}
		}
		const history = data.reviews;
		c.reviews = history;
		c.grammarRuns = data.grammarRuns;
		c.drillAnswers = data.drillAnswers ?? [];
		c.courseSteps = data.courseSteps ?? [];
		c.practiceAnswers = data.practice ?? [];
		c.weights = activeWeights(data);
		const loaded = contextForData(session.zone, data, workspaceId);
		c.sessionClock = loaded.clock;
		c.sessionVacation = loaded.vacation;
		const w = c.weights;
		c.cards = data.cards;
		const schedules = scheduleIndex(data.cards, history, w, loaded.clock);
		c.sessionKnown = knownIndex(data.cards, (cardId) => schedules.get(cardId) ?? null, data.known);
		c.deckNames = new Map(data.decks.map((deck) => [deck.id, deck.name]));
		const now = new Date();
		// The order of new cards (#75): ranks or level keys only for entries
		// that can be new; offline or on failure the order added, with a note.
		const order = await newCardOrder(c, session, data, levelRequest, language);
		if (seq !== d.book.requestSeq) return;
		c.orderNote = order.note ?? '';
		const keyOf = order.key;
		const plan = planQueue(c, session, {
			data,
			levelRequest,
			keyOf,
			schedules,
			loaded,
			now,
			workspaceId,
			language
		});
		c.queue = plan.queue;
		c.reserve = plan.reserve;
		d.book.backfillLeft = plan.backfillLeft;
		c.ensureEntry(c.queue[0]);
		c.prefetchAudio(seq);
	} catch (err) {
		if (seq !== d.book.requestSeq) return;
		c.queue = [];
		c.reserve = [];
		if (err instanceof LevelWorkspaceMismatch) {
			c.workspaceMismatch = errorText(err, t('study.session.schemeMissing'));
		} else {
			c.loadError = sessionStartError({
				offline: !app.offline.online || err instanceof TypeError,
				mode: config.mode,
				fallback: errorText(err, t('study.session.startFailed'))
			});
		}
	} finally {
		if (seq === d.book.requestSeq) c.loading = false;
	}
}
