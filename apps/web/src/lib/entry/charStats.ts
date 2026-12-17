// The stats of one character (#399, CharStats board): its stage and mastery score (the character map's, through the
// shared stage module), when it was first studied and is next due, its reviews, lapses, how often it was right and
// the time spent, its memory over time, its score per card kind and the words you study that carry it. Everything is
// derived from the review history of the cards whose written form contains it; nothing new is collected.

import { cardScore, cardStrength, masteryForChars, MASTERY_KINDS } from '#lib/studycore/mastery.ts';
import { liveReviews } from '#lib/studycore/replaced.ts';
import { scheduleAt, scheduleFor, scheduleTimeline } from '#lib/studycore/scheduler.ts';
import { soonerSchedule } from '#lib/studycore/sooner.ts';
import type { StudyClock } from '#lib/studycore/studyClock.ts';
import type { ReviewEvent, StudyCard, StudyCardKind } from '#lib/studycore/types.ts';
import { charStage, wordStage, type Stage } from '#lib/stages/stages.ts';

export interface MemoryPoint {
	ts: string;
	/** The character's 0–100 score right after this review. */
	value: number;
	/** The review was Again. */
	lapse: boolean;
}

export interface CharStats {
	studied: boolean;
	score: number;
	stage: Stage;
	firstSeen: string | null;
	nextDue: string | null;
	reviews: number;
	lapses: number;
	/** Percent of reviews not answered Again (0 without reviews). */
	correct: number;
	timeMs: number;
	memory: MemoryPoint[];
	byKind: { kind: StudyCardKind; value: number; stage: Stage }[];
	words: { entryId: number; written: string; value: number; stage: Stage }[];
}

const AGAIN = 1;

/** charStats: the stats of `char` from the workspace's cards and review history. */
export function charStats(
	char: string,
	history: { cards: readonly StudyCard[]; reviews: readonly ReviewEvent[] },
	now: Date,
	w: readonly number[],
	clock: StudyClock
): CharStats {
	const reviews = liveReviews(history.reviews);
	const cards = history.cards.filter((c) => c.written !== undefined && char !== '' && c.written.includes(char));
	const ids = new Set(cards.map((c) => c.id));
	const own = reviews
		.filter((r) => ids.has(r.payload.cardId))
		.sort((a, b) => Date.parse(a.ts) - Date.parse(b.ts) || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
	const mastery = masteryForChars([char], history.cards, reviews, now, w, clock).get(char);
	const score = mastery?.score ?? 0;
	const stage = mastery === undefined ? 'none' : charStage(score);

	const schedules = new Map(
		cards.map((c) => [c.id, soonerSchedule(c, scheduleFor(c.id, reviews, now, w, clock), reviews)])
	);
	const dues = cards
		.filter((c) => c.suspended === undefined)
		.map((c) => schedules.get(c.id)?.due)
		.filter((d): d is string => typeof d === 'string')
		.sort();

	// Memory over time: after each review, the mean strength of the mastery cards with a schedule then.
	const scored = cards.filter((c) => MASTERY_KINDS.includes(c.kind));
	const timelines = new Map(scored.map((c) => [c.id, scheduleTimeline(c.id, reviews, w, clock)]));
	const memory: MemoryPoint[] = [];
	for (const r of own) {
		const cutoff = Date.parse(r.ts) + 1;
		let sum = 0;
		let count = 0;
		for (const c of scored) {
			const s = scheduleAt(timelines.get(c.id) ?? [], cutoff);
			if (s === null) continue;
			sum += cardStrength(s.stability);
			count += 1;
		}
		if (count > 0)
			memory.push({ ts: r.ts, value: Math.round((100 * sum) / count), lapse: r.payload.grade === AGAIN });
	}

	const byKind: CharStats['byKind'] = [];
	for (const kind of [...new Set(cards.map((c) => c.kind))]) {
		const values = cards
			.filter((c) => c.kind === kind)
			.map((c) => schedules.get(c.id))
			.filter((s) => s != null)
			.map((s) => cardScore(s.stability));
		if (values.length === 0) continue;
		const value = Math.round(values.reduce((a, b) => a + b, 0) / values.length);
		byKind.push({ kind, value, stage: charStage(value) });
	}

	const words: CharStats['words'] = [];
	for (const c of cards) {
		if (c.kind !== 'vocab' || c.written === char || words.some((x) => x.entryId === c.entryId)) continue;
		const s = schedules.get(c.id) ?? null;
		words.push({
			entryId: c.entryId,
			written: c.written as string,
			value: s === null ? 0 : cardScore(s.stability),
			stage: wordStage(s)
		});
	}

	const lapses = own.filter((r) => r.payload.grade === AGAIN).length;
	return {
		studied: own.length > 0,
		score,
		stage,
		firstSeen: own[0]?.ts ?? null,
		nextDue: dues[0] ?? null,
		reviews: own.length,
		lapses,
		correct: own.length === 0 ? 0 : Math.round((100 * (own.length - lapses)) / own.length),
		timeMs: own.reduce((n, r) => n + (r.payload.meta?.durationMs ?? 0), 0),
		memory,
		byKind,
		words
	};
}
