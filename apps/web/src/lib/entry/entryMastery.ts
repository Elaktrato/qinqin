// The mastery ring of a dictionary result or entry (#361, design §12): a word's ring is its vocab card's — the stage
// from its schedule through the shared stage module (wordStage) and the fill from the card's own score; a character's
// is the character mastery the map shows (masteryForChars, charStage). Nothing is stored; no stage is computed here.

import { contextForData, type StudyDaysView } from '#lib/studycore/currentContext.ts';
import { activeWeights } from '#lib/studycore/readModel.ts';
import { scheduleFor } from '#lib/studycore/scheduler.ts';
import { cardScore, masteryForChars } from '#lib/studycore/mastery.ts';
import type { StudyClock } from '#lib/studycore/studyClock.ts';
import type { ReviewEvent, StudyCard, StudyHistory } from '#lib/studycore/types.ts';
import { wordStage, type Stage } from '#lib/stages/stages.ts';

export interface RingValue {
	/** 0–100. */
	value: number;
	stage: Stage;
}

export const NOT_STUDIED: RingValue = { value: 0, stage: 'none' };

/** masteryIndex: the ring of each entry by id (every entry asked for is in it). */
export function masteryIndex(
	history: { cards: readonly StudyCard[]; reviews: readonly ReviewEvent[] },
	now: Date,
	w: readonly number[],
	clock: StudyClock,
	entries: readonly { id: number; kind: string; written: string }[]
): Map<number, RingValue> {
	const out = new Map<number, RingValue>();
	const chars = entries.filter((e) => e.kind === 'character');
	const charScores = masteryForChars(
		chars.map((e) => e.written),
		history.cards,
		history.reviews,
		now,
		w,
		clock
	);
	for (const e of chars) {
		const m = charScores.get(e.written);
		out.set(e.id, m === undefined || m.stage === 'none' ? NOT_STUDIED : { value: m.score, stage: m.stage });
	}
	const words = entries.filter((e) => e.kind !== 'character');
	if (words.length === 0) return out;
	const vocab = new Map<number, StudyCard>();
	for (const card of history.cards)
		if (card.kind === 'vocab' && !vocab.has(card.entryId)) vocab.set(card.entryId, card);
	for (const e of words) {
		const card = vocab.get(e.id);
		if (card === undefined) {
			out.set(e.id, NOT_STUDIED);
			continue;
		}
		const schedule = scheduleFor(card.id, history.reviews, now, w, clock);
		out.set(e.id, { value: schedule === null ? 0 : cardScore(schedule.stability), stage: wordStage(schedule) });
	}
	return out;
}

/** entryRing: the ring of the entry page's entry, from the workspace's study history at `now` (ms). */
export function entryRing(
	history: StudyHistory,
	days: StudyDaysView,
	workspaceId: number,
	now: number,
	entry: { id: number; kind: string; written: string }
): RingValue {
	const clock = contextForData(days, history, workspaceId, now).clock;
	return masteryIndex(history, new Date(now), activeWeights(history), clock, [entry]).get(entry.id) ?? NOT_STUDIED;
}
