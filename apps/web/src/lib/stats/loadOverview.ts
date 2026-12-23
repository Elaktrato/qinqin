// The one read of Progress → Overview (#363): the workspace's study history (shared cache, studycore/data.ts), one
// activity window of the workspace (this week and this month: reading time and the days' points), and, for a Han
// language, the character map's set (characterMap.ts loadMapSet). The rules are summary.ts, overview.ts and the
// goal and activity modules; this module only gathers their input and applies them.

import type { Session } from '#lib/context/session.svelte.ts';
import { fetchActivity, type ActivityResponse } from '#lib/api/stats.ts';
import { foldRange } from '#lib/activity/activity.ts';
import { weekDays } from '#lib/activity/calendar.ts';
import { activityAmounts, amountsOf, flashcardAmounts } from '#lib/goals/amounts.ts';
import { goalDays, type UnitOf } from '#lib/goals/progress.ts';
import { hasCharacterMap } from '#lib/languages/profiles.ts';
import type { SectionStats } from '#lib/studycore/charGroups.ts';
import { contextForData } from '#lib/studycore/currentContext.ts';
import { loadStudyHistory } from '#lib/studycore/data.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { isVacationDay } from '#lib/studycore/vacation.ts';
import { characterSummary, loadMapSet } from '#lib/stats/characterMap.ts';
import { readMasteryMap } from '#lib/stats/mapGrading.ts';
import {
	dayMark,
	monthDays,
	monthLine,
	reviewAverage,
	weekTime,
	type MonthCell,
	type WeekTime
} from '#lib/stats/overview.ts';
import { reviewsPerDay, summaryNumbers, type ReviewDay, type SummaryNumbers } from '#lib/stats/summary.ts';
import { knownOverTime, type KnownOverTime } from '#lib/stats/knownOverTime.ts';
import { recallByKind, type KindRecall } from '#lib/features/flashcards/decks/deckStats.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { timelinesFor } from '#lib/weekly/replay.ts';

export interface OverviewDonut {
	/** "HSK 1–3": what the set is called. */
	label: string;
	stats: SectionStats;
}

export interface OverviewView {
	workspaceId: number;
	today: string;
	/** Flashcards' numbers and the reviews line; null with flashcards off. */
	numbers: SummaryNumbers | null;
	reviews: { series: ReviewDay[]; average: number } | null;
	/** Recall of the last 30 days by card type; null with flashcards off. */
	recallByKind: KindRecall[] | null;
	/** Words known at the start of the oldest week and at the end of each week, oldest first; null with flashcards off. */
	known: KnownOverTime | null;
	/** Null for a language without a character map, or when the map could not be read. */
	donut: OverviewDonut | null;
	week: WeekTime;
	month: { month: string; cells: MonthCell[]; line: { done: number; of: number }; goal: boolean };
	/** The activity request failed: reading time and the days' activity are missing. */
	activityFailed: boolean;
}

/** Everything Progress, Overview shows for a workspace (#363); `force` reads fresh. */
export async function loadOverview(
	session: Session,
	workspace: { id: number; language: string; settings?: Record<string, unknown> | null },
	opts: { flashcards: boolean; force?: boolean; now?: number }
): Promise<OverviewView> {
	const now = opts.now ?? Date.now();
	const id = workspace.id;
	const data = await loadStudyHistory(session.study, id, { force: opts.force });
	const ctx = contextForData(session.zone, data, id, now);
	const day = ctx.day;
	const today = day.today(now);
	const monday = weekDays(today)[0].day;
	const month = today.slice(0, 7);
	const monthStart = `${month}-01`;
	const from = monday < monthStart ? monday : monthStart;

	let activity: Pick<ActivityResponse, 'sources' | 'cells'> = { sources: [], cells: [] };
	let activityFailed = false;
	try {
		activity = await fetchActivity(from, today, id);
	} catch {
		activityFailed = true;
	}

	const w = activeWeights(data);
	const numbers = opts.flashcards
		? summaryNumbers({
				workspaceId: id,
				now,
				day,
				cards: data.cards,
				decks: data.decks,
				reviews: data.reviews,
				grammarRuns: data.grammarRuns,
				drillAnswers: data.drillAnswers,
				practice: data.practice,
				courseSteps: data.courseSteps,
				courseEvents: data.courseEvents,
				known: data.known,
				vacation: ctx.vacation,
				w,
				kinds: [],
				deckSettings: data.deckSettings
			})
		: null;
	const series = opts.flashcards ? reviewsPerDay({ workspaceId: id, now, day, reviews: data.reviews }) : null;
	const own = data.reviews.filter((review) => review.workspaceId === id);
	const kinds = opts.flashcards
		? recallByKind({ cards: data.cards, decks: data.decks, reviews: own, now: new Date(now), ctx, addDays })
		: null;
	const known = opts.flashcards
		? knownOverTime({
				cards: data.cards,
				timelines: timelinesFor(session.caches.timelines, own, w, ctx.clock),
				marks: data.known ?? [],
				since: data.knownSince ?? [],
				now,
				day
			})
		: null;

	const flash = flashcardAmounts(own, day.dayOf, data.courseEvents);
	const days = foldRange(
		{ sources: activity.sources, cells: activity.cells } as ActivityResponse,
		{ workspace: id },
		from,
		today
	);
	const week = weekTime({
		monday,
		today,
		flashSeconds: (d) => flash.get(d)?.studySeconds ?? 0,
		readSeconds: (d) => days.get(d)?.raw.read ?? 0
	});

	const goals = data.goals === undefined || data.goals === 'newer' ? null : data.goals;
	const unitOf: UnitOf = (type) => activity.sources.find((s) => s.type === type)?.unit ?? null;
	const of = amountsOf(flash, activityAmounts(activity.cells, id));
	const goalByDay = new Map(
		goalDays(goals, monthStart, today, today, of, ctx.vacation, unitOf).map((g) => [g.day, g])
	);
	const cells = monthDays({
		month,
		today,
		markOf: (d) =>
			dayMark({
				goal: goalByDay.get(d) ?? null,
				points: days.get(d)?.total ?? 0,
				vacation: isVacationDay(ctx.vacation, d)
			})
	});
	const goalToday = goalByDay.get(today);

	let donut: OverviewDonut | null = null;
	if (hasCharacterMap(workspace.language)) {
		try {
			const loaded = await loadMapSet(
				session,
				id,
				workspace.language,
				readMasteryMap(workspace.settings ?? undefined),
				{
					force: opts.force
				}
			);
			if (loaded.set.chars !== null) {
				// The map page's own pass over the same characters (characterSummary), so the two always agree.
				const stats = characterSummary(
					loaded.set.chars,
					loaded.cards,
					loaded.reviews,
					new Date(now),
					loaded.w,
					loaded.clock
				);
				donut = { label: loaded.set.label, stats };
			}
		} catch {
			donut = null;
		}
	}

	return {
		workspaceId: id,
		today,
		numbers,
		reviews: series === null ? null : { series, average: reviewAverage(series) },
		recallByKind: kinds,
		known,
		donut,
		week,
		month: {
			month,
			cells,
			line: monthLine(cells),
			goal: goalToday !== undefined && goalToday.status !== 'none' && !goalToday.unavailable
		},
		activityFailed
	};
}
