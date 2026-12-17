// "Practise my mistakes" (#227): the notebook's cards that are due now become a flashcards session limited to them
// (a card is never asked before it is due: FSRS would count it as a review and spend its spacing).

import { soonerSchedule } from '#lib/studycore/sooner.ts';
import { DEFAULT_CONFIG, newSessionSeed, type StudySessionConfig } from '#lib/features/flashcards/session/session.ts';
import { scheduleFor } from '#lib/studycore/scheduler.ts';
import { isDueNow, type StudyContext } from '#lib/studycore/studyContext.ts';
import { isSuspended } from '#lib/studycore/suspend.ts';
import { CARD_KINDS, type ReviewEvent, type StudyCard } from '#lib/studycore/types.ts';

/**
 * dueCardIds: the cards of the list whose schedule is due at `now` (none on a
 * vacation day). With `cards`, a suspended card is left out (#302), as the
 * session leaves it out.
 */
export function dueCardIds(
	cardIds: readonly string[],
	reviews: readonly ReviewEvent[],
	now: Date,
	w: readonly number[],
	ctx: StudyContext,
	cards?: ReadonlyMap<string, StudyCard>
): string[] {
	const byCard = new Map<string, ReviewEvent[]>();
	for (const r of reviews) {
		const list = byCard.get(r.payload.cardId);
		if (list === undefined) byCard.set(r.payload.cardId, [r]);
		else list.push(r);
	}
	return cardIds.filter((id) => {
		const card = cards?.get(id);
		if (card !== undefined && isSuspended(card)) return false;
		const history = byCard.get(id) ?? [];
		const replayed = scheduleFor(id, history, now, w, ctx.clock);
		const schedule = card === undefined ? replayed : soonerSchedule(card, replayed, history);
		return schedule !== null && isDueNow(schedule, now, ctx);
	});
}

/** cardSessionConfig: a deck session over every deck and card kind, limited to these cards, without daily limits. */
export function cardSessionConfig(
	deckIds: readonly string[],
	cardIds: readonly string[],
	from: string,
	seed: number = newSessionSeed()
): StudySessionConfig {
	return {
		...DEFAULT_CONFIG,
		deckIds: [...deckIds],
		cardTypes: [...CARD_KINDS],
		studyAll: true,
		cardIds: [...cardIds],
		seed,
		from
	};
}
