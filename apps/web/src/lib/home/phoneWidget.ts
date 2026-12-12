// The Android home-screen widget's numbers (#468): the cards due now and the new cards left today of the current
// workspace (the home Flashcards widget's rule, dueCounts.ts leftToday: daily limits, burying, vacation and the
// companions the session would plan), the streak (exp.ts dailyStreak) and the start of the learner's next day, after
// which the widget says "Open to update" instead of yesterday's numbers. Computed here from the study cache and handed
// to the shell (lib/native/widget.ts); the widget itself never asks the server anything.
//
// The runtime sends them on start, after a study change (a session's reviews, a sync round that brought rows), when
// the app comes back to the front, when the learner's day changes while it is open and when the workspace changes
// (the root layout calls request()); the session's end (signing out) clears the widget. Only in the shell.

import type { Timers, VisibilitySource } from '#lib/context/deps.ts';
import type { Session } from '#lib/context/session.svelte.ts';
import type { Workspace } from '#lib/api/types.ts';
import { leftToday } from '#lib/features/flashcards/session/dueCounts.ts';
import { plansOffline } from '#lib/features/flashcards/session/sessionStart.ts';
import { companionEntryIds } from '#lib/features/flashcards/session/eligibility.svelte.ts';
import { sessionKinds } from '#lib/features/flashcards/decks/studyStart.ts';
import { workspaceDisplay } from '#lib/languages/index.ts';
import { clearHomeWidget, homeWidgetAvailable, setHomeWidget, type WidgetCounts } from '#lib/native/widget.ts';
import { contextForData, onContextStale } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory, onStudyChange, touches } from '#lib/studycore/data.ts';
import { dailyStreak } from '#lib/studycore/exp.ts';
import { DEFAULT_W } from '#lib/studycore/fsrsParams.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { GENERAL_DECK_ID } from '#lib/studycore/types.ts';
import { addDays, type StudyDay } from '#lib/time/studyDay.ts';

/** The shell refuses larger numbers (WidgetCounts.java); nobody has a million cards due. */
export const MAX_COUNT = 999_999;
/** The workspace's name is cut to this many characters (the widget has one line for it). */
export const MAX_NAME = 60;
/** A burst of changes (a session's grades, a sync round) sends once. */
export const DEBOUNCE_MS = 2000;

const count = (n: number): number => (Number.isFinite(n) ? Math.min(MAX_COUNT, Math.max(0, Math.trunc(n))) : 0);

export interface CountsInput {
	due: number;
	fresh: number;
	streak: number;
	workspace: string;
	now: number;
	/** The learner's day rule the counts were made under. */
	day: StudyDay;
}

/** phoneWidgetCounts: the payload for the shell, every number clamped, valid until the learner's next day starts. */
export function phoneWidgetCounts(input: CountsInput): WidgetCounts {
	const name = [...input.workspace.trim()].slice(0, MAX_NAME).join('');
	return {
		due: count(input.due),
		fresh: count(input.fresh),
		streak: count(input.streak),
		workspace: name,
		takenAt: input.now,
		staleAt: input.day.dayStart(addDays(input.day.today(input.now), 1))
	};
}

/** widgetName: the workspace as the header names it (its own name, else its language). */
export function widgetName(list: readonly Workspace[], ws: Workspace): string {
	const d = workspaceDisplay(list, ws);
	return d.showName ? d.name : d.label;
}

export interface OfflineState {
	online: boolean;
	servedFromCacheAt: string | null;
}

/** computePhoneWidget: the widget's counts of one workspace from the session's study cache. */
export async function computePhoneWidget(
	session: Session,
	ws: Workspace,
	offline: OfflineState,
	now: number
): Promise<WidgetCounts> {
	const data = await loadStudyHistory(session.study, ws.id, {});
	// As the home Flashcards widget: the server's eligibility index decides which words make a companion (#288).
	if (offline.online) await session.eligibility.ensure(companionEntryIds(data.cards)).catch(() => undefined);
	const ctx = contextForData(session.zone, data, ws.id);
	const deckSettings = data.deckSettings ?? {};
	const deckIds = [GENERAL_DECK_ID, ...data.decks.map((d) => d.id)];
	const kinds = sessionKinds(session.setups.of(ws.id).setup, deckIds, deckSettings, ws.language);
	const left =
		data.cards.length === 0
			? { reviews: 0, new: 0 }
			: leftToday({
					cards: data.cards,
					reviews: data.reviews,
					deckIds,
					kinds,
					deckSettings,
					now: new Date(now),
					w: activeWeights(data) ?? DEFAULT_W,
					ctx,
					companions: {
						language: ws.language,
						skip: session.eligibility.skip(),
						offline: plansOffline(offline),
						offlineKnown: (id) => session.eligibility.knows(id)
					}
				});
	const streak = dailyStreak(
		data.reviews,
		now,
		ctx.day,
		ctx.vacation,
		data.grammarRuns,
		data.drillAnswers ?? [],
		data.courseSteps ?? [],
		data.practice ?? []
	);
	return phoneWidgetCounts({
		due: left.reviews,
		fresh: left.new,
		streak: streak.current,
		workspace: widgetName(session.workspaces.list, ws),
		now,
		day: ctx.day
	});
}

export interface WidgetPort {
	set(counts: WidgetCounts): Promise<boolean>;
	clear(): Promise<void>;
}

export interface PhoneWidgetDeps {
	timers: Timers;
	document: VisibilitySource | null;
	now: () => number;
	/** The workspace the widget shows: the current one (null: none). */
	workspace: () => Workspace | null;
	compute: (ws: Workspace, now: number) => Promise<WidgetCounts>;
	port: WidgetPort;
	/** Whether there is a widget to feed (the shell). */
	available: () => boolean;
	debounceMs?: number;
}

export interface PhoneWidgetHandle {
	/** A moment that may have changed the numbers (the layout calls it when the workspace changes). */
	request(): void;
	stop(): void;
}

const shellPort: WidgetPort = { set: setHomeWidget, clear: clearHomeWidget };

/** startPhoneWidget feeds the widget for the session's life; its end clears the widget. Nothing throws into the UI. */
export function startPhoneWidget(
	session: Session,
	offline: OfflineState,
	over: Partial<PhoneWidgetDeps> = {}
): PhoneWidgetHandle {
	const deps: PhoneWidgetDeps = {
		timers: session.deps.timers,
		document: session.deps.document,
		now: () => session.deps.now(),
		workspace: () => session.workspaces.current,
		compute: (ws, now) => computePhoneWidget(session, ws, offline, now),
		port: shellPort,
		available: homeWidgetAvailable,
		...over
	};
	if (!deps.available()) return { request: () => undefined, stop: () => undefined };
	const wait = deps.debounceMs ?? DEBOUNCE_MS;
	let timer: unknown = null;
	let stopped = false;
	let seq = 0;

	async function run(): Promise<void> {
		const mine = ++seq;
		const ws = deps.workspace();
		try {
			if (ws === null) {
				await deps.port.clear();
				return;
			}
			const counts = await deps.compute(ws, deps.now());
			// A newer run (another workspace, a later change) or the session's end wins.
			if (stopped || mine !== seq) return;
			await deps.port.set(counts);
		} catch (err) {
			console.warn('widget: the counts could not be handed to the shell', err);
		}
	}

	function request(): void {
		if (stopped) return;
		if (timer !== null) deps.timers.clear(timer);
		timer = deps.timers.set(() => {
			timer = null;
			void run();
		}, wait);
	}

	// A session's grades are events (the event log), other writes and sync rounds study rows (the study cache).
	const changed = (workspaceId: number): void => {
		if (touches(workspaceId, deps.workspace()?.id ?? null)) request();
	};
	const offLog = session.events.onChange(changed);
	const offStudy = onStudyChange(session.study, changed);
	const offDay = onContextStale(session.zone, request);
	const onVisible = (): void => {
		if (deps.document?.visibilityState === 'visible') request();
	};
	deps.document?.addEventListener('visibilitychange', onVisible);
	request();

	const stop = (): void => {
		if (stopped) return;
		stopped = true;
		if (timer !== null) deps.timers.clear(timer);
		timer = null;
		offLog();
		offStudy();
		offDay();
		deps.document?.removeEventListener('visibilitychange', onVisible);
	};
	// Signing out (or another account) ends the session: the widget must not keep this person's numbers.
	session.onDispose(() => {
		stop();
		void deps.port.clear();
	});
	return { request, stop };
}
