// A card buried until tomorrow (#359, "Not today" in the card menu): out of every session for the rest of the
// learner's day it was buried on, its schedule untouched. The state is the client member `extra.buried = {day}` of
// the card's typed row (the server keeps it verbatim); `cardOf` reads it into `StudyCard.buried`, `cardRow` writes
// it back. A leech rescue's rest adds `until`, the last learner day of the bury (inclusive): the card is buried from
// `day` through `until`. A bury of any other day is over (or not yet): the sibling rule's buriedNow reads it for today.
// Contract: docs/contracts/study/bury.json ("Buried cards" in docs/contracts/study/README.md). Pure.

import { isDay } from '#lib/time/studyDay.ts';
import type { Bury, StudyCard } from './types';

export type { Bury };

/** The `extra` member that holds it. */
export const BURIED_MEMBER = 'buried';

/**
 * parseBury reads `extra.buried`: an object whose `day` is a YYYY-MM-DD date that exists; anything else is none. Its
 * `until` counts only as a date that exists and is later than `day` (else the bury is `day` alone).
 */
export function parseBury(value: unknown): Bury | null {
	if (typeof value !== 'object' || value === null || Array.isArray(value)) return null;
	const { day, until } = value as Record<string, unknown>;
	if (!isDay(day)) return null;
	return isDay(until) && until > day ? { day, until } : { day };
}

/** lastBuriedDay: the last learner day of a bury. */
export function lastBuriedDay(bury: Bury): string {
	return bury.until ?? bury.day;
}

/** isBuriedOn: the card is buried for the learner day `today` (from its `day` through its last day). */
export function isBuriedOn(card: Pick<StudyCard, 'buried'>, today: string): boolean {
	const bury = card.buried;
	return bury !== undefined && bury.day <= today && today <= lastBuriedDay(bury);
}

/** withBury: the card buried for `day` (through `until` when later), or with no bury for null. */
export function withBury(card: StudyCard, day: string | null, until?: string): StudyCard {
	const { buried: _old, ...rest } = card;
	void _old;
	if (day === null) return rest;
	return { ...rest, buried: until !== undefined && until > day ? { day, until } : { day } };
}

/**
 * buriedExtra puts a card's bury into the stored `extra` it echoes: its bury when it has one; without one a readable
 * member is dropped and one this version cannot read is kept (a newer client's shape is not ours to remove).
 */
export function buriedExtra(extra: Record<string, unknown>, bury: Bury | undefined): Record<string, unknown> {
	if (bury !== undefined) {
		// Members a newer client added to the stored bury are kept; `day` and `until` are this card's.
		const stored = extra[BURIED_MEMBER];
		const { until: _until, ...kept } =
			typeof stored === 'object' && stored !== null && !Array.isArray(stored)
				? (stored as Record<string, unknown>)
				: {};
		void _until;
		return {
			...extra,
			[BURIED_MEMBER]: { ...kept, day: bury.day, ...(bury.until === undefined ? {} : { until: bury.until }) }
		};
	}
	if (!(BURIED_MEMBER in extra) || parseBury(extra[BURIED_MEMBER]) === null) return extra;
	const { [BURIED_MEMBER]: _gone, ...rest } = extra;
	void _gone;
	return rest;
}
