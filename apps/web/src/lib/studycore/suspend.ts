// Suspended cards (#302): a card taken out of every session without losing
// its row, reviews or schedule. The state is the client member
// `extra.suspended = {at, reason}` of the card's typed row (the server keeps
// it verbatim); `cardOf` reads it into `StudyCard.suspended`, `cardRow`
// writes it back. Contract: docs/contracts/study/suspend.json ("Suspended
// cards" in docs/contracts/study/README.md). Pure.

import type { StudyCard, Suspension } from './types';

export type { Suspension };

/** The reasons this version writes: the learner (manual) and the leech rule (#66). Others are kept as read. */
export const SUSPEND_REASONS = ['manual', 'leech'] as const;

export type SuspendReason = (typeof SUSPEND_REASONS)[number];

/** The `extra` member that holds it. */
export const SUSPENDED_MEMBER = 'suspended';

const RFC3339 = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/i;

/** isInstantText: an RFC 3339 date-time that parses (the `at` of a suspension or a reset). */
export function isInstantText(value: unknown): value is string {
	return typeof value === 'string' && RFC3339.test(value) && !Number.isNaN(Date.parse(value));
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/**
 * parseSuspension reads `extra.suspended`: an object whose `at` is an RFC 3339
 * date-time, its `reason` a non-empty string or else `manual`. Anything else is
 * no suspension (null).
 */
export function parseSuspension(value: unknown): Suspension | null {
	if (!isRecord(value)) return null;
	const { at, reason } = value;
	if (typeof at !== 'string' || !RFC3339.test(at) || Number.isNaN(Date.parse(at))) return null;
	return { at, reason: typeof reason === 'string' && reason !== '' ? reason : 'manual' };
}

/** isSuspended: the card is out of every session until it is unsuspended. */
export function isSuspended(card: Pick<StudyCard, 'suspended'>): boolean {
	return card.suspended !== undefined;
}

/** withSuspension: the card suspended now (or with `at`), or unsuspended for null. */
export function withSuspension(card: StudyCard, suspension: Suspension | null): StudyCard {
	const { suspended: _old, ...rest } = card;
	void _old;
	return suspension === null ? rest : { ...rest, suspended: { ...suspension } };
}

/**
 * suspendedExtra puts a card's state into the stored `extra` it echoes: its
 * suspension when it has one; without one a readable member is dropped
 * (unsuspending, or a deleted card's id added again) and one this version
 * cannot read is kept (a newer client's shape is not ours to remove).
 */
export function suspendedExtra(
	extra: Record<string, unknown>,
	suspension: Suspension | undefined
): Record<string, unknown> {
	if (suspension !== undefined)
		return { ...extra, [SUSPENDED_MEMBER]: { at: suspension.at, reason: suspension.reason } };
	if (!(SUSPENDED_MEMBER in extra) || parseSuspension(extra[SUSPENDED_MEMBER]) === null) return extra;
	const { [SUSPENDED_MEMBER]: _gone, ...rest } = extra;
	void _gone;
	return rest;
}
