// Bringing cards forward (sentence dictation, docs/contracts/study/sooner.json): the cards of the words missed in a
// dictation get `extra.sooner = {at}`, so they are due at once (sooner.ts). Only cards it changes are written: a card
// with a review, not suspended, whose due is still later than `at`. A card that was never reviewed stays new.

import { contextForData, type StudyDaysView } from '../currentContext';
import { loadStudyHistory, planningView, type StudyState } from '../data';
import { extraOf, studyWrite, type StudyWrite } from '../plan';
import { activeWeights } from '../readModel';
import { cardKey } from '../reviewParse';
import { cardRow } from '../rows';
import { scheduleFor } from '../scheduler';
import { soonerWanted, withSooner } from '../sooner';
import type { ReviewEvent } from '../types';
import { pushStudy, requireWorkspaceArg } from './write';

/**
 * soonerCards asks every card of the entries to come up by `at` where that changes its due, and returns how many
 * cards (merged duplicates counted once) it brought forward. Offline the writes wait in the outbox.
 */
export async function soonerCards(
	study: StudyState,
	days: StudyDaysView,
	workspaceId: number,
	entryIds: readonly number[],
	at: string
): Promise<number> {
	requireWorkspaceArg(workspaceId, 'soonerCards');
	const wanted = new Set(entryIds);
	if (wanted.size === 0) return 0;
	const history = await loadStudyHistory(study, workspaceId);
	const clock = contextForData(days, history, workspaceId).clock;
	const w = activeWeights(history);
	const byCard = new Map<string, ReviewEvent[]>();
	for (const review of history.reviews) {
		const list = byCard.get(review.payload.cardId);
		if (list === undefined) byCard.set(review.payload.cardId, [review]);
		else list.push(review);
	}
	const keys = new Set<string>();
	for (const card of history.cards) {
		if (!wanted.has(card.entryId)) continue;
		const reviews = byCard.get(card.id) ?? [];
		const schedule = scheduleFor(card.id, reviews, new Date(at), w, clock);
		if (soonerWanted(card, schedule, reviews, at)) keys.add(cardKey(card.kind, card.entryId, card.sentenceId));
	}
	if (keys.size === 0) return 0;
	const { snapshot: snap, data } = await planningView(study, workspaceId);
	const writes: StudyWrite[] = [];
	for (const row of data.cards) {
		if (!keys.has(cardKey(row.kind, row.entryId, row.sentenceId))) continue;
		const write = studyWrite(snap, 'cards', cardRow(withSooner(row, at), extraOf(snap, 'cards', row.id)));
		if (write !== null) writes.push(write);
	}
	if (writes.length > 0) await pushStudy(study, workspaceId, writes, { offline: 'edit' });
	return keys.size;
}
