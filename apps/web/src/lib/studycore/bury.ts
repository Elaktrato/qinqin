// A card buried until tomorrow (#359, "Not today" in the card menu): out of every session for the rest of the
// learner's day it was buried on, its schedule untouched. The state is the client member `extra.buried = {day}` of
// the card's typed row (the server keeps it verbatim); `cardOf` reads it into `StudyCard.buried`, `cardRow` writes
// it back. A bury of any other day is over (or not yet): the sibling rule's buriedNow reads it for today only.
// Contract: docs/contracts/study/bury.json ("Buried cards" in docs/contracts/study/README.md). Pure.

import { isDay } from '#lib/time/studyDay.ts';
import type { Bury, StudyCard } from './types';

export type { Bury };

/** The `extra` member that holds it. */
export const BURIED_MEMBER = 'buried';

/** parseBury reads `extra.buried`: an object whose `day` is a YYYY-MM-DD date that exists; anything else is none. */
export function parseBury(value: unknown): Bury | null {
	if (typeof value !== 'object' || value === null || Array.isArray(value)) return null;
	const day = (value as Record<string, unknown>).day;
	return isDay(day) ? { day } : null;
}

/** isBuriedOn: the card is buried for the learner day `today`. */
export function isBuriedOn(card: Pick<StudyCard, 'buried'>, today: string): boolean {
	return card.buried?.day === today;
}

/** withBury: the card buried for `day`, or with no bury for null. */
export function withBury(card: StudyCard, day: string | null): StudyCard {
	const { buried: _old, ...rest } = card;
	void _old;
	return day === null ? rest : { ...rest, buried: { day } };
}

/**
 * buriedExtra puts a card's bury into the stored `extra` it echoes: its bury when it has one; without one a readable
 * member is dropped and one this version cannot read is kept (a newer client's shape is not ours to remove).
 */
export function buriedExtra(extra: Record<string, unknown>, bury: Bury | undefined): Record<string, unknown> {
	if (bury !== undefined) return { ...extra, [BURIED_MEMBER]: { day: bury.day } };
	if (!(BURIED_MEMBER in extra) || parseBury(extra[BURIED_MEMBER]) === null) return extra;
	const { [BURIED_MEMBER]: _gone, ...rest } = extra;
	void _gone;
	return rest;
}
