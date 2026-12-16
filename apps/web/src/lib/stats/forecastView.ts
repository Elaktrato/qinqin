// Progress → Forecast (#363; docs/contracts/stats/ "The forecast view"): the numbers over the bars, the answer time
// that turns counts into minutes, the areas with something due, and the "new cards a day" what-if with its
// projection. The forecast itself is forecast.ts (#304); the what-if re-runs it with another new-card allowance and
// estimates the reviews with the study plan's rule (studyplan/pace.ts: five reviews for each new card a day). Pure.

import { MAX_REVIEW_MS } from '#lib/goals/amounts.ts';
import { RECENT_DAYS, REVIEWS_PER_NEW_WORD } from '#lib/studyplan/pace.ts';
import { isValidReview } from '#lib/studycore/scheduler.ts';
import type { LimitRows } from '#lib/studycore/studyContext.ts';
import type { ReviewEvent } from '#lib/studycore/types.ts';
import { isVacationDay, type Run } from '#lib/studycore/vacation.ts';
import { addDays } from '#lib/time/studyDay.ts';
import { totalOf, type ForecastDay } from '#lib/stats/forecast.ts';

/** Fewer timed reviews than this in the window: no minutes are shown. */
export const MIN_TIMED_REVIEWS = 10;
/** The choices of the what-if, besides the workspace's own limit. */
export const NEW_PER_DAY_CHOICES: readonly number[] = [5, 10, 20, 30];
/** The what-if's choice when the workspace has no positive limit. */
export const DEFAULT_NEW_PER_DAY = 10;

export interface ForecastNumbers {
	/** Everything today holds (reviews and new cards). */
	today: number;
	/** The mean of the days that are not vacation, rounded. */
	average: number;
	/** The day with the most, the first of equals; null when nothing is due. */
	busiest: { count: number; day: string } | null;
}

/**
 * The numbers over the forecast bars: today's count, the daily average and the busiest day, leaving out vacation
 * days.
 */
export function forecastNumbers(days: readonly ForecastDay[]): ForecastNumbers {
	const today = days.find((d) => d.today);
	const open = days.filter((d) => !d.vacation);
	const sum = open.reduce((n, d) => n + totalOf(d), 0);
	let busiest: ForecastNumbers['busiest'] = null;
	for (const d of open) {
		const count = totalOf(d);
		if (count > 0 && (busiest === null || count > busiest.count)) busiest = { count, day: d.day };
	}
	return {
		today: today === undefined || today.vacation ? 0 : totalOf(today),
		average: open.length === 0 ? 0 : Math.round(sum / open.length),
		busiest
	};
}

function answerMs(review: ReviewEvent): number | null {
	const ms: unknown = (review.payload as { meta?: { durationMs?: unknown } }).meta?.durationMs;
	if (typeof ms !== 'number' || !Number.isFinite(ms) || ms < 0) return null;
	return Math.min(ms, MAX_REVIEW_MS);
}

/**
 * secondsPerReview: the mean answer time of the valid reviews in [since, now] that carry one, each capped like the
 * goal's study time (a minute); null with fewer than MIN_TIMED_REVIEWS of them.
 */
export function secondsPerReview(reviews: readonly ReviewEvent[], since: number, now: number): number | null {
	let n = 0;
	let ms = 0;
	for (const review of reviews) {
		if (!isValidReview(review)) continue;
		const at = Date.parse(review.ts);
		if (at < since || at > now) continue;
		const answer = answerMs(review);
		if (answer === null) continue;
		n += 1;
		ms += answer;
	}
	return n < MIN_TIMED_REVIEWS ? null : ms / n / 1000;
}

/** minutesFor: about how long `count` reviews take, rounded; any work is at least a minute. */
export function minutesFor(count: number, secondsPer: number): number {
	if (count <= 0) return 0;
	return Math.max(1, Math.round((count * secondsPer) / 60));
}

export type ForecastArea = 'flashcards' | 'grammar' | 'drills';

/**
 * areaTotals: what falls due by `end` (the instant the range's last learner day ends) in each area: flashcards (the
 * forecast's total over the range), grammar points and drill items (their review schedules; overdue ones count).
 * Flashcards always; grammar and drills only with something due.
 */
export function areaTotals(input: {
	flashcards: number;
	grammarDue: readonly number[];
	drillDue: readonly number[];
	end: number;
}): { area: ForecastArea; count: number }[] {
	const due = (list: readonly number[]) => list.filter((at) => at < input.end).length;
	const out: { area: ForecastArea; count: number }[] = [{ area: 'flashcards', count: input.flashcards }];
	const grammar = due(input.grammarDue);
	if (grammar > 0) out.push({ area: 'grammar', count: grammar });
	const drills = due(input.drillDue);
	if (drills > 0) out.push({ area: 'drills', count: drills });
	return out;
}

export interface RecentRates {
	/** Reviews a study day over the recent window. */
	reviews: number;
	/** New cards started a study day. */
	fresh: number;
}

/**
 * recentRates: reviews and new cards a study day over the RECENT_DAYS learner days before today (the study plan's
 * window); vacation days are not study days. No study day: both 0.
 */
export function recentRates(input: {
	today: string;
	vacation: readonly Run[];
	of: (day: string) => { reviews: number; fresh: number };
}): RecentRates {
	let days = 0;
	let reviews = 0;
	let fresh = 0;
	for (let i = RECENT_DAYS; i >= 1; i--) {
		const day = addDays(input.today, -i);
		if (isVacationDay(input.vacation, day)) continue;
		days += 1;
		const amounts = input.of(day);
		reviews += amounts.reviews;
		fresh += amounts.fresh;
	}
	return days === 0 ? { reviews: 0, fresh: 0 } : { reviews: reviews / days, fresh: fresh / days };
}

/** newPerDayOptions: the what-if's choices (with the workspace's positive limit among them) and the one chosen first. */
export function newPerDayOptions(limit: number | null): { options: number[]; current: number } {
	const own = limit !== null && Number.isInteger(limit) && limit > 0 ? limit : null;
	const options = [...new Set([...NEW_PER_DAY_CHOICES, ...(own === null ? [] : [own])])].sort((a, b) => a - b);
	return { options, current: own ?? DEFAULT_NEW_PER_DAY };
}

/** withNewPerDay: the limit rows of the what-if: the workspace allows `n` new cards a day and no deck overrides it. */
export function withNewPerDay(rows: LimitRows, n: number): LimitRows {
	const decks: Record<string, LimitRows['decks'][string]> = {};
	for (const [id, row] of Object.entries(rows.decks)) {
		const rest = { ...row };
		delete rest.new;
		decks[id] = rest;
	}
	return { workspace: { ...(rows.workspace ?? {}), new: n }, decks, existingDecks: rows.existingDecks };
}

export interface WhatIf {
	/** The reviews a day once the pace settles. */
	reviewsPerDay: number;
	/** Study days until every waiting new card has been started; null when none waits. */
	waitingDays: number | null;
	/** Against the study plan's target: on track with days to spare, or the pace that would make it. */
	plan: { onTrack: boolean; spare: number; needed: number } | null;
}

/**
 * whatIf: at `perDay` new cards a day, the reviews settle at the recent reviews a day plus REVIEWS_PER_NEW_WORD for
 * each new card a day above the recent pace (the study plan's rule); the waiting new cards are all started after
 * ceil(waiting / perDay) study days; the plan's words left take ceil(left / perDay) of its study days left.
 */
export function whatIf(input: {
	perDay: number;
	rates: RecentRates;
	waiting: number;
	plan: { left: number; daysLeft: number } | null;
}): WhatIf {
	const { perDay, rates, waiting, plan } = input;
	const per = Math.max(1, perDay);
	const reviewsPerDay = Math.round(rates.reviews + REVIEWS_PER_NEW_WORD * Math.max(0, per - rates.fresh));
	let planned: WhatIf['plan'] = null;
	if (plan !== null && plan.daysLeft > 0) {
		const days = Math.ceil(plan.left / per);
		planned = {
			onTrack: days <= plan.daysLeft,
			spare: Math.max(0, plan.daysLeft - days),
			needed: Math.ceil(plan.left / plan.daysLeft)
		};
	}
	return { reviewsPerDay, waitingDays: waiting > 0 ? Math.ceil(waiting / per) : null, plan: planned };
}
