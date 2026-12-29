// The only I/O of the milestones: the cached study history and event log of
// one workspace, the feature switches, the vacation runs, the pending list
// and, on Stats → Week, the installed levels. Home computes the log families
// and the course families (#225: the workspace's held course, read only when
// the workspace has course events); the Week tab adds the replay families from
// the timelines and the character universe it already loaded. Rule:
// docs/contracts/milestones/.

import { getLanguage } from '#lib/i18n/index.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import { loadCommunityDays } from '#lib/api/communityMilestones.ts';
import { fetchSchemeCharacters, getSchemeEntries, getSchemes } from '#lib/api/schemes.ts';
import type { CharRow } from '#lib/api/types.ts';

import {
	COURSES_ID,
	FLASHCARDS_ID,
	GRAMMAR_ID,
	JOURNAL_ID,
	PRACTICE_ID,
	READER_ID,
	featureEnabled
} from '#lib/features/index.ts';
import { shownWorkspaceCourse } from '#lib/features/courses/shown.ts';
import { levelDecks, levelItems, ownedLevelDeckId } from '#lib/features/flashcards/decks/systemDecks.ts';
import { usesHan } from '#lib/languages/index.ts';
import type { FeatureSwitchesValue } from '#lib/features/switches.svelte.ts';
import { buildSections } from '#lib/studycore/charGroups.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { saveSeenMilestones } from '#lib/studycore/commands/keyed.ts';
import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
import type { StudyCard } from '#lib/studycore/types.ts';
import { vacationRuns } from '#lib/studycore/vacation.ts';
import type { Timelines } from '#lib/weekly/replay.ts';
import {
	MILESTONE_KEY_PREFIX,
	courseFamilies,
	enabledFamilies,
	logFamilies,
	socialFamilies,
	isSocialId
} from './catalogue';
import { shownAfterHide } from '#lib/home/homePrompts.ts';
import { board, type Board, type BoardCourse } from './board';
import { courseNames, courseParts, courseTotals, reachedFromCourse } from './courseReached';
import { milestoneTitle } from './milestoneText';
import { milestoneCard, milestoneHistory, unseenReached, type CardPlan, type HistoryItem } from './plan';
import { nextUp, type NextUp } from './nextUp';
import { communityReached, type CommunityResult } from './community';
import { logTotals, reachedFromLog, type Reached } from './reached';
import { reachedFromReplay, replayTotals, type LevelInput, type ReplayTotals } from './replayReached';
import { addPending, dropPending, prunePending, readPending, seenIds, seenWritePlan, type SeenMilestone } from './seen';

export interface MilestonesView {
	/** The workspace this view was loaded for: a dismiss writes there, never into another one. */
	workspaceId: number;
	plan: CardPlan;
	history: HistoryItem[];
	/** Titles of every id in the plan and the history. */
	titles: Map<string, string>;
	/** The reached milestones the plan was made from (markSeen writes their days). */
	reached: Reached[];
	/** The live seen rows the plan was made against. */
	live: ReadonlyMap<string, SeenMilestone>;
	/** Tombstoned seen rows: id → newest stamp (a re-dismiss is stamped after it). */
	tombstones?: ReadonlyMap<string, string>;
	/** The milestones closest to their next threshold (contract "Next up", #363); [] before the switches load. */
	next?: NextUp[];
	/** The full list (Progress → Milestones, contract 216): every milestone of the enabled families, reached or not. */
	board?: Board;
}

export interface WeekInputs {
	/** The Week tab's timelines (loadWeek), so the sweep replays nothing new. */
	timelines: Timelines;
	/** The language's character universe (loadWeekCharacters), null when not loaded. */
	chars: readonly CharRow[] | null;
	/** The cards the universe was scored with (written forms resolved); default: the history's. */
	cards?: readonly StudyCard[];
}

/** A pending flush is tried at most this often (a failed push notifies, and the page reloads). */
const FLUSH_EVERY_MS = 30_000;

function hookOnline(session: Session): void {
	const flushes = session.caches.milestones;
	const target = session.deps.window;
	if (flushes.hooked || target === null) return;
	flushes.hooked = true;
	const online = (): void => void flushOnOnline(session);
	target.addEventListener('online', online);
	session.onDispose(() => target.removeEventListener('online', online));
}

/** flushOnOnline: back online, push the pending ids that were not live at the last load. */
export async function flushOnOnline(session: Session): Promise<void> {
	const flushes = session.caches.milestones;
	flushes.last.clear();
	const place = flushes.place;
	if (place === null) return;
	await flushPending(session, place.user, place.workspaceId, place.live, place.tombstones, session.deps.now());
}

function rowOf(
	m: SeenMilestone,
	now: number,
	tombstones: ReadonlyMap<string, string>
): { key: string; data: unknown; knownAt?: string } {
	const knownAt = tombstones.get(m.id);
	return {
		...(knownAt === undefined ? {} : { knownAt }),
		key: `${MILESTONE_KEY_PREFIX}${m.id}`,
		data: {
			version: 1,
			id: m.id,
			seenAt: m.seenAt ?? new Date(now).toISOString(),
			...(m.reachedDay === null ? {} : { reachedDay: m.reachedDay })
		}
	};
}

/** flushPending pushes the pending ids that are not live; a failure keeps them. */
async function flushPending(
	session: Session,
	user: number,
	workspaceId: number,
	live: ReadonlyMap<string, SeenMilestone>,
	tombstones: ReadonlyMap<string, string>,
	now: number
): Promise<void> {
	const lastFlush = session.caches.milestones.last;
	const key = `${user}:${workspaceId}`;
	const last = lastFlush.get(key);
	if (last !== undefined && now - last < FLUSH_EVERY_MS) return;
	const pending = readPending(user, workspaceId).filter((m) => !live.has(m.id));
	if (pending.length === 0) return;
	lastFlush.set(key, now);
	try {
		const result = await saveSeenMilestones(
			session.study,
			workspaceId,
			pending.map((m) => rowOf(m, now, tombstones))
		);
		// 'pending': a row was skipped or refused; it stays pending until live in a pull.
		if (result === 'done')
			dropPending(
				user,
				workspaceId,
				pending.map((m) => m.id)
			);
	} catch {
		// Offline or refused as a whole: the ids stay pending (still seen here).
	}
}

/** The levels of the language's installed schemes with their members; [] when they cannot be read. */
async function loadLevels(
	session: Session,
	language: string,
	chars: readonly CharRow[] | null
): Promise<{ levels: LevelInput[]; names: Map<string, string> }> {
	const levels: LevelInput[] = [];
	const names = new Map<string, string>();
	let decks;
	try {
		decks = levelDecks(await getSchemes(session.caches.schemeList), language);
	} catch {
		return { levels, names };
	}
	const membersOf = new Map<number, Awaited<ReturnType<typeof fetchSchemeCharacters>>>();
	for (const deck of decks) {
		try {
			if (deck.unit === 'character') {
				if (chars === null) continue;
				let members = membersOf.get(deck.schemeId);
				if (members === undefined) {
					members = await fetchSchemeCharacters(session.caches.schemes, deck.schemeId);
					membersOf.set(deck.schemeId, members);
				}
				const level = members.find((m) => m.name === deck.level);
				if (level === undefined) continue;
				const section = buildSections(chars, 'scheme:0', members).find(
					(s) => s.id === `level-${level.levelId}`
				);
				const cells = (section?.chars ?? []).map((row) => [row.c, ...(row.v ?? [])]);
				levels.push({ packId: deck.packId, level: deck.level, unit: 'character', entryIds: [], cells });
			} else {
				const entries = levelItems(deck, await getSchemeEntries(deck.schemeId, deck.level, deck.unit));
				levels.push({
					packId: deck.packId,
					level: deck.level,
					unit: 'word',
					entryIds: entries.map((e) => e.id)
				});
			}
			names.set(ownedLevelDeckId(deck.packId, deck.level), `${deck.schemeName} · ${deck.level}`);
		} catch {
			// One level that cannot be read is left out; the others count.
		}
	}
	return { levels, names };
}

/**
 * loadMilestones: the card plan, the history and the titles of one
 * workspace. `scope: 'home'` computes the log families only; 'week' adds
 * the replay families from `week` and the installed levels. Before the
 * feature switches are loaded nothing is computed: no card, seen rows only.
 * Callers guard against a stale answer (workspace switch) themselves.
 * `hiddenAt` (Home) leaves milestones reached before the last Hide off the card; the history keeps them.
 */
export async function loadMilestones(
	session: Session,
	workspaceId: number,
	opts: {
		scope: 'home' | 'week';
		language: string;
		states: FeatureSwitchesValue;
		now?: number;
		week?: WeekInputs;
		/** Progress → Milestones: build the full list (and read the course before its first event). */
		board?: boolean;
		/** Home: when the card was last hidden (the `home-prompts` row); the card names only milestones reached after it. */
		hiddenAt?: string | null;
	}
): Promise<MilestonesView> {
	hookOnline(session);
	const now = opts.now ?? Date.now();
	const day = session.zone.day();
	const today = day.today(now);
	const [data, log] = await Promise.all([
		loadStudyHistory(session.study, workspaceId),
		session.events.load(workspaceId)
	]);
	const live = data.seenMilestones ?? new Map<string, SeenMilestone>();
	const tombstones = data.milestoneTombstones ?? new Map<string, string>();

	const user = session.user;
	// A load for a session that has ended leaves no place to flush into (#173).
	if (user !== null && session.alive) {
		session.caches.milestones.place = { user, workspaceId, live, tombstones };
		prunePending(user, workspaceId, live);
		await flushPending(session, user, workspaceId, live, tombstones, now);
	}
	const pending = user === null ? [] : readPending(user, workspaceId);

	const states = opts.states;
	let reached: Reached[] = [];
	let names = new Map<string, string>();
	let next: NextUp[] = [];
	let boardOf: ((history: readonly HistoryItem[]) => Board) | null = null;
	if (states.status === 'ready') {
		const all = enabledFamilies({
			flashcards: featureEnabled(FLASHCARDS_ID, states.list),
			reader: featureEnabled(READER_ID, states.list),
			journal: featureEnabled(JOURNAL_ID, states.list),
			courses: featureEnabled(COURSES_ID, states.list),
			grammar: featureEnabled(GRAMMAR_ID, states.list),
			practice: featureEnabled(PRACTICE_ID, states.list),
			social: opts.board === true && session.permissions.can('social'),
			han: usesHan(opts.language)
		});
		const families =
			opts.scope === 'home' || opts.week === undefined
				? new Set([...logFamilies(all), ...courseFamilies(all)])
				: all;
		const deckIds = new Set([GENERAL_DECK_ID, ...data.decks.map((d) => d.id)]);
		const vacation = vacationRuns(data.vacations ?? [], workspaceId, today);
		// The log as loaded (filtered inside, keyed by content): a reload is a memo hit.
		reached = reachedFromLog(session.caches.reached, {
			reviews: data.reviews,
			events: log,
			workspaceId,
			cards: data.cards,
			deckIds,
			day,
			vacation,
			now,
			families
		});
		const totals = logTotals(reached);
		if (totals !== null) next = nextUp(totals, families);
		let replay: ReplayTotals | null = null;
		let boardCourse: BoardCourse | null = null;
		if (opts.scope === 'week' && opts.week !== undefined && families.has('words-mature')) {
			const chars = families.has('characters-learned') ? opts.week.chars : null;
			const loaded = families.has('level-complete')
				? await loadLevels(session, opts.language, opts.week.chars)
				: null;
			names = loaded?.names ?? names;
			const replayed = reachedFromReplay({
				cards: opts.week.cards ?? data.cards,
				deckIds,
				timelines: opts.week.timelines,
				day,
				now,
				families,
				chars,
				levels: loaded?.levels ?? []
			});
			replay = replayTotals(replayed);
			reached = [...reached, ...replayed].sort((a, b) => a.at - b.at);
		}
		// The full list shows the course before its first event too; then a course that cannot be read is none.
		const started = data.courseEvents.length > 0;
		if (courseFamilies(families).size > 0 && (started || opts.board === true)) {
			const ws = { id: workspaceId, language: opts.language };
			const course = started
				? await shownWorkspaceCourse(session, ws)
				: await shownWorkspaceCourse(session, ws).catch(() => null);
			if (course !== null) {
				names = new Map([...names, ...courseNames(course, getLanguage())]);
				const fromCourse = reachedFromCourse(course, data.courseEvents, day, now);
				const counted = courseTotals(fromCourse);
				boardCourse = {
					id: course.id,
					...courseParts(course),
					characters: counted?.characters ?? null,
					words: counted?.words ?? null
				};
				reached = [...reached, ...fromCourse].sort((a, b) => a.at - b.at);
			}
		}
		// The Community families (the full list only): the server's counts; offline or refused, they keep their rows unknown.
		let community: CommunityResult['totals'] = {};
		if (opts.board === true && socialFamilies(all).size > 0) {
			const days = await loadCommunityDays().catch(() => null);
			if (days !== null) {
				const fromServer = communityReached(days, all, day);
				community = fromServer.totals;
				reached = [...reached, ...fromServer.reached].sort((a, b) => a.at - b.at);
			}
		}
		if (opts.board === true) {
			const known = { ...(totals ?? {}), ...(replay ?? {}), ...community };
			const levels = replay?.levels ?? [];
			const course = boardCourse;
			// Every enabled family: one the replay could not compute (offline) keeps its row with an unknown value.
			boardOf = (history) => board({ families: all, reached: history, totals: known, levels, course });
		}
	}

	// The Community milestones are account-wide: never on a workspace's card (each workspace would show them again).
	const cardable = reached.filter((r) => !isSocialId(r.id));
	const unseen = shownAfterHide(unseenReached(cardable, seenIds(live, pending)), {
		levelCheck: {},
		milestonesHiddenAt: opts.hiddenAt ?? null
	});
	const plan = states.status === 'ready' ? milestoneCard(unseen, today) : { kind: 'none' as const };
	const titles = new Map<string, string>();
	const title = (id: string): string | null => {
		const known = titles.get(id);
		if (known !== undefined) return known;
		const text = milestoneTitle(id, names);
		if (text !== null) titles.set(id, text);
		return text;
	};
	// A level no longer installed has no name: it stays seen, unlisted.
	// Community milestones never reach the card, so they never get a seen row: never "New" in the list either.
	const history = milestoneHistory(reached, live, pending, day)
		.filter((item) => title(item.id) !== null)
		.map((item) => (item.isNew && isSocialId(item.id) ? { ...item, isNew: false } : item));
	if (plan.kind !== 'none') for (const id of plan.ids) title(id);
	const full = boardOf?.(history);
	if (full !== undefined) {
		for (const { rows } of full.areas) {
			for (const row of rows) {
				if (row.family === 'level-complete') row.name = names.get(row.key.slice(row.key.indexOf(':') + 1));
				for (const tier of row.tiers) title(tier.id);
			}
		}
	}
	return { workspaceId, plan, history, titles, reached, live, tombstones, next, ...(full ? { board: full } : {}) };
}

/**
 * markSeen marks every milestone the card covered, in the view's own
 * workspace: the ids go into the
 * pending list first, then the rows of the ids without a live row are
 * pushed; on success they leave the pending list. Never throws.
 */
export async function markSeen(session: Session, view: MilestonesView): Promise<void> {
	const study = session.study;
	if (view.plan.kind === 'none') return;
	const { workspaceId } = view;
	const covered = new Set(view.plan.ids);
	const mark = view.reached.filter((r) => covered.has(r.id));
	const now = new Date(session.deps.now());
	const user = session.user;
	const items = mark.map((r) => ({ id: r.id, seenAt: now.toISOString(), reachedDay: r.day }));
	if (user !== null) addPending(user, workspaceId, items);
	const rows = seenWritePlan(mark, view.live, now, view.tombstones);
	try {
		// 'pending': a row was skipped or refused; its id stays pending until live in a pull.
		if ((await saveSeenMilestones(study, workspaceId, rows)) === 'done' && user !== null) {
			dropPending(
				user,
				workspaceId,
				items.map((m) => m.id)
			);
		}
	} catch {
		// Offline: the ids stay pending and the next load flushes them.
	}
}
