// The one read of Progress → Forecast (#363): the workspace's study history (shared cache) with one schedule replay
// per reviewed card (it serves every range, deck and what-if), the grammar points' and drill items' due instants,
// the answer time, the recent pace, and the study plan's target (studyplan/load.ts; none when it cannot be read).
// The rules are forecast.ts and forecastView.ts.

import type { Session } from '#lib/context/session.svelte.ts';
import type { FeatureSwitch } from '#lib/features/switches.svelte.ts';
import { flashcardAmounts } from '#lib/goals/amounts.ts';
import { scheduleIndex, type ScheduleIndex } from '#lib/features/flashcards/decks/deckStats.ts';
import { loadStudyPlan, type PlanView } from '#lib/studyplan/load.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { drillStates } from '#lib/studycore/drills.ts';
import { grammarPointStates } from '#lib/studycore/grammarReview.ts';
import { effectiveLimits } from '#lib/studycore/limits.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { isValidReview } from '#lib/studycore/scheduler.ts';
import type { StudyContext } from '#lib/studycore/studyContext.ts';
import type { StudyHistory } from '#lib/studycore/types.ts';
import { recentRates, secondsPerReview, type RecentRates } from '#lib/stats/forecastView.ts';

/** The answer time is the mean of this many days before now. */
const ANSWER_DAYS = 30;

export interface ForecastData {
	data: StudyHistory;
	ctx: StudyContext;
	w: readonly number[];
	index: ScheduleIndex;
	/** When the data was read: the forecast's "now" (a new day reloads). */
	at: number;
	grammarDue: number[];
	drillDue: number[];
	/** Seconds an answer takes; null with too few timed reviews. */
	secondsPer: number | null;
	rates: RecentRates;
	/** The workspace's own daily new-card limit (deck rows not considered); null = unlimited. */
	limitNew: number | null;
	plan: PlanView | null;
}

/** Everything Progress, Forecast shows for a workspace (#363), from the shared study history; `force` reads fresh. */
export async function loadForecast(
	session: Session,
	workspace: { id: number; language: string },
	features: readonly FeatureSwitch[],
	opts?: { force?: boolean }
): Promise<ForecastData> {
	const id = workspace.id;
	const data = await loadStudyHistory(session.study, id, { force: opts?.force });
	const at = Date.now();
	const ctx = contextForData(session.zone, data, id, at);
	const w = activeWeights(data);
	const own = data.reviews.filter((review) => review.workspaceId === id);
	const today = ctx.day.today(at);

	const reviewsByDay = new Map<string, number>();
	for (const review of own) {
		if (!isValidReview(review)) continue;
		const day = ctx.day.dayOf(Date.parse(review.ts));
		reviewsByDay.set(day, (reviewsByDay.get(day) ?? 0) + 1);
	}
	const flash = flashcardAmounts(own, ctx.day.dayOf);

	let plan: PlanView | null;
	try {
		plan = await loadStudyPlan(session, workspace, features, at);
	} catch {
		plan = null;
	}

	return {
		data,
		ctx,
		w,
		index: scheduleIndex(data.cards, data.reviews, w, ctx.clock),
		at,
		grammarDue: [...grammarPointStates(data.grammarRuns ?? [], ctx.clock).values()].map((s) => Date.parse(s.due)),
		drillDue: [...drillStates(data.drillAnswers ?? [], ctx.clock).values()].map((s) => Date.parse(s.due)),
		secondsPer: secondsPerReview(own, at - ANSWER_DAYS * 86_400_000, at),
		rates: recentRates({
			today,
			vacation: ctx.vacation,
			of: (day) => ({ reviews: reviewsByDay.get(day) ?? 0, fresh: flash.get(day)?.newCards ?? 0 })
		}),
		limitNew: effectiveLimits(data.limits?.workspace ?? null, null).new,
		plan
	};
}
