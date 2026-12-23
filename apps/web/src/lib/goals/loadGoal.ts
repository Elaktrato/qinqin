// The one I/O of daily goals: a workspace's study history (goal row,
// reviews, vacations, limits; cached and shared, studycore/data.ts loadStudyHistory) plus one
// activity window of that workspace. Both rings (home widget, flashcards
// widget) call this; concurrent calls for the same workspace, learner day
// and force flag (and signed-in user) share one promise, dropped once it settles.

import type { Session } from '#lib/context/session.svelte.ts';
import { errorText } from '#lib/api/apiErrors.ts';
import { t } from '../i18n';
import { fetchActivity, type ActivityResponse, type ActivitySource } from '../api/stats';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { effectiveLimits } from '#lib/studycore/limits.ts';
import { vacationRuns } from '#lib/studycore/vacation.ts';
import { addDays } from '../time/studyDay';
import { NO_AMOUNTS, activityAmounts, amountsOf, flashcardAmounts } from './amounts';
import { activityType, goalOn, goalsOn, metricsBetween, otherSlots, slotRow, type GoalsRow } from './goals';
import { goalDay, goalDays, goalStreak, type GoalDay, type GoalStreak, type UnitOf } from './progress';

/** Days before today the goal streak looks back (the activity route's 366-day cap). */
export const STREAK_WINDOW_DAYS = 365;
/** The days Progress → Goals draws as rings (#363): today and the six before it. */
export const WEEK_DAYS = 7;

export interface GoalView {
	row: GoalsRow | null;
	/** The row was written by a newer version: shown as no goal, never overwritten. */
	newer: boolean;
	today: GoalDay;
	streak: GoalStreak | null;
	/** The main goal on each of the last seven learner days, oldest first, today last (#363). */
	week: GoalDay[];
	sources: ActivitySource[];
	/** The workspace's effective daily new-card limit (deck overrides not considered); null = unlimited. */
	limitsNew: number | null;
	/** Today's other goals (#162), in the row's order: progress only, no streak. */
	others: OtherGoalDay[];
	/**
	 * The activity request failed (offline): days of activity:* goals are
	 * unavailable, flashcards:* goals are still computed from the local log.
	 */
	activityError: string | null;
}

export interface OtherGoalDay {
	/** The goal's slot id in `others`. */
	id: string;
	day: GoalDay;
}

async function load(session: Session, workspaceId: number, now: number, force: boolean): Promise<GoalView> {
	const day = session.zone.day();
	const today = day.today(now);
	const data = await loadStudyHistory(session.study, workspaceId, { force });
	const parsed = data.goals ?? null;
	const limitsNew = effectiveLimits(data.limits?.workspace ?? null, null).new;
	const vacation = vacationRuns(data.vacations ?? [], workspaceId, today);
	const weekStart = addDays(today, -(WEEK_DAYS - 1));
	if (parsed === null || parsed === 'newer') {
		return {
			row: null,
			newer: parsed === 'newer',
			today: goalDay(null, today, today, NO_AMOUNTS, vacation, () => null),
			streak: null,
			week: goalDays(
				null,
				weekStart,
				today,
				today,
				() => NO_AMOUNTS,
				vacation,
				() => null
			),
			sources: [],
			limitsNew,
			others: [],
			activityError: null
		};
	}
	const withStreak = parsed.showStreak && goalOn(parsed, today) !== null;
	const windowStart = withStreak ? addDays(today, -STREAK_WINDOW_DAYS) : weekStart;
	// Only an activity goal needs the server; flashcards goals are counted
	// from the local log, so they keep working offline.
	// Other goals have no streak: only today's matter for them.
	const needsActivity = [
		...metricsBetween(parsed, windowStart, today),
		...goalsOn(parsed, today).map((g) => g.metric)
	].some((m) => activityType(m) !== null);
	let activity: Pick<ActivityResponse, 'sources' | 'cells'> = { sources: [], cells: [] };
	let activityError: string | null = null;
	if (needsActivity) {
		try {
			activity = await fetchActivity(windowStart, today, workspaceId);
		} catch (err) {
			activityError = errorText(err, t('goals.activityFailed'));
		}
	}
	const sources = activity.sources ?? [];
	const unitOf: UnitOf = (type) => sources.find((s) => s.type === type)?.unit ?? null;
	const of = amountsOf(
		flashcardAmounts(data.reviews, day.dayOf, data.courseEvents),
		activityAmounts(activity.cells ?? [], workspaceId)
	);
	return {
		row: parsed,
		newer: false,
		today: goalDay(parsed, today, today, of(today), vacation, unitOf),
		streak: withStreak ? goalStreak(parsed, today, windowStart, of, vacation, unitOf) : null,
		week: goalDays(parsed, weekStart, today, today, of, vacation, unitOf),
		sources,
		limitsNew,
		others: otherSlots(parsed).flatMap((slot) => {
			const row = slotRow(slot);
			if (goalOn(row, today) === null) return [];
			return [{ id: slot.id, day: goalDay(row, today, today, of(today), vacation, unitOf) }];
		}),
		activityError
	};
}

/**
 * The workspace's goal and its status today, from the shared study history and one activity window; concurrent calls
 * for the same day share one load, and `force` reads fresh.
 */
export function loadGoalStatus(
	session: Session,
	workspaceId: number,
	opts?: { force?: boolean; now?: number }
): Promise<GoalView> {
	const now = opts?.now ?? Date.now();
	const force = opts?.force === true;
	// Loads in flight are the session's (a new session never joins one).
	const inflight = session.caches.goals;
	const key = `${workspaceId}|${session.zone.day().today(now)}|${force ? 1 : 0}`;
	const pending = inflight.get(key) as Promise<GoalView> | undefined;
	if (pending !== undefined) return pending;
	const promise = load(session, workspaceId, now, force).finally(() => {
		if (inflight.get(key) === promise) inflight.delete(key);
	});
	inflight.set(key, promise);
	return promise;
}
