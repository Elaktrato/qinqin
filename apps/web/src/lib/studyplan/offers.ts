// The study plan's two offers (#226, docs/contracts/studyplan/ "Adjusting"): the words a day as the daily goal, and a
// workspace new-card limit raised to them. Pure; the page shows an offer, asks, and only then writes.

import { MAX_COUNT_TARGET, type Goal } from '#lib/goals/goals.ts';
import { MAX_LIMIT } from '#lib/studycore/limits.ts';
import type { PlanPace } from './pace';

type Paced = Pick<PlanPace, 'status' | 'words'>;

function wordsADay(pace: Paced): number | null {
	if (pace.status === 'reached' || pace.status === 'passed') return null;
	const n = pace.words.perDay;
	return n === null || n < 1 ? null : n;
}

/**
 * goalOffer: the daily goal `flashcards:new` of the words a day, when flashcards are on and the goal in effect today is
 * another one (`inEffect`: the goal of today, or 'newer' for a row a newer client wrote, which is never edited).
 */
export function goalOffer(pace: Paced, inEffect: Goal | null | 'newer', flashcards: boolean): Goal | null {
	const n = wordsADay(pace);
	if (n === null || !flashcards || inEffect === 'newer') return null;
	const target = Math.min(n, MAX_COUNT_TARGET);
	if (inEffect !== null && inEffect.metric === 'flashcards:new' && inEffect.target === target) return null;
	return { metric: 'flashcards:new', target };
}

/** limitOffer: the new-card limit to raise the workspace's to, when its effective limit (null = unlimited) is lower. */
export function limitOffer(pace: Paced, limitNew: number | null): number | null {
	const n = wordsADay(pace);
	if (n === null || limitNew === null) return null;
	const target = Math.min(n, MAX_LIMIT);
	return limitNew < target ? target : null;
}

