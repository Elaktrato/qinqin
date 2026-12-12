// Leeches (#66): cards the learner keeps forgetting. The learner's policy is
// the user-global keyed row `leech-policy` (threshold, action); the rule's
// bookkeeping is the client member `extra.leech = {at, lapses}` of a card's
// typed row (the rule acted at that many lapses; never shown), written and
// read like `extra.suspended`. A leech is a card tagged `leech` or suspended
// for the reason `leech`. Contract: docs/contracts/study/leeches.json
// ("Leeches" in docs/contracts/study/README.md). Pure.

import { instantOf } from './reviewOrder';
import { isInstantText } from './suspend';
import { addTag, hasTag, LEECH_TAG } from './tags';
import type { LeechMark, StudyCard } from './types';

export type { LeechMark };

/** The keyed row of the policy (user-global). */
export const LEECH_POLICY_KEY = 'leech-policy';

/** What happens to a leech: tag it, tag and suspend it, or nothing. */
export const LEECH_ACTIONS = ['tag', 'suspend', 'off'] as const;
export type LeechAction = (typeof LEECH_ACTIONS)[number];

export const LEECH_THRESHOLD_MIN = 2;
export const LEECH_THRESHOLD_MAX = 99;

export interface LeechPolicy {
	/** A card is a leech at this many lapses. */
	threshold: number;
	action: LeechAction;
}

/** The owner's default (2026-11-27): a leech at 8 lapses, tagged, not suspended. */
export const DEFAULT_LEECH_POLICY: Readonly<LeechPolicy> = Object.freeze({ threshold: 8, action: 'tag' });

/** The `extra` member that holds the mark. */
export const LEECH_MARK_MEMBER = 'leech';

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function rowVersion(value: unknown): number | null {
	if (!isRecord(value)) return null;
	const v = value.version;
	return typeof v === 'number' && Number.isInteger(v) && v >= 1 ? v : null;
}

function isThreshold(value: unknown): value is number {
	return (
		typeof value === 'number' &&
		Number.isInteger(value) &&
		value >= LEECH_THRESHOLD_MIN &&
		value <= LEECH_THRESHOLD_MAX
	);
}

/**
 * parseLeechPolicy reads the row: no row or a bad one is the default; a bad
 * threshold is 8; an action this version does not know is `tag` (never off).
 */
export function parseLeechPolicy(value: unknown): LeechPolicy {
	if (rowVersion(value) === null) return { ...DEFAULT_LEECH_POLICY };
	const row = value as Record<string, unknown>;
	const threshold = isThreshold(row.threshold) ? row.threshold : DEFAULT_LEECH_POLICY.threshold;
	const action = (LEECH_ACTIONS as readonly unknown[]).includes(row.action)
		? (row.action as LeechAction)
		: DEFAULT_LEECH_POLICY.action;
	return { threshold, action };
}

/** writeLeechPolicy: the stored row with the policy, every other member kept, version 1 unless higher. */
export function writeLeechPolicy(base: unknown, policy: LeechPolicy): Record<string, unknown> {
	const kept = isRecord(base) ? base : {};
	return { ...kept, version: rowVersion(base) ?? 1, threshold: policy.threshold, action: policy.action };
}

/** parseLeechMark reads `extra.leech`: a valid `at` and an integer `lapses` of at least 1, else none. */
export function parseLeechMark(value: unknown): LeechMark | null {
	if (!isRecord(value) || !isInstantText(value.at)) return null;
	const { lapses } = value;
	if (typeof lapses !== 'number' || !Number.isInteger(lapses) || lapses < 1) return null;
	return { at: value.at, lapses };
}

/** strongerMark: the mark with more lapses, on a tie the later one (canonical merge of duplicates). */
export function strongerMark(a: LeechMark | undefined, b: LeechMark | undefined): LeechMark | undefined {
	if (a === undefined) return b === undefined ? undefined : { ...b };
	if (b === undefined) return a;
	if (b.lapses !== a.lapses) return b.lapses > a.lapses ? { ...b } : a;
	return instantOf(b.at) > instantOf(a.at) ? { ...b } : a;
}

/**
 * leechMarkExtra puts a card's mark into the stored `extra` it echoes; without
 * one a readable mark is dropped and one this version cannot read is kept.
 */
export function leechMarkExtra(extra: Record<string, unknown>, mark: LeechMark | undefined): Record<string, unknown> {
	if (mark !== undefined) return { ...extra, [LEECH_MARK_MEMBER]: { at: mark.at, lapses: mark.lapses } };
	if (!(LEECH_MARK_MEMBER in extra) || parseLeechMark(extra[LEECH_MARK_MEMBER]) === null) return extra;
	const { [LEECH_MARK_MEMBER]: _gone, ...rest } = extra;
	void _gone;
	return rest;
}

/** refireStep: after a flag the rule acts again this many lapses later (Anki: half the threshold). */
export function refireStep(threshold: number): number {
	return Math.max(1, Math.ceil(threshold / 2));
}

/** The card's mark unless it is not later than the card's reset (a reset card starts over). */
function liveMark(card: Pick<StudyCard, 'leech' | 'reset'>): LeechMark | undefined {
	const mark = card.leech;
	if (mark === undefined || card.reset === undefined) return mark;
	return instantOf(mark.at) > instantOf(card.reset.at) ? mark : undefined;
}

/** leechDue: the rule acts on the card now that it has `lapses` lapses. */
export function leechDue(policy: LeechPolicy, card: Pick<StudyCard, 'leech' | 'reset'>, lapses: number): boolean {
	if (policy.action === 'off' || lapses < policy.threshold) return false;
	const mark = liveMark(card);
	return mark === undefined || lapses >= mark.lapses + refireStep(policy.threshold);
}

/**
 * markedLeech: the card once the rule acted at `lapses`: tagged `leech`, the
 * mark `{at, lapses}`, and with `suspend` suspended for the reason `leech`
 * unless it is suspended already.
 */
export function markedLeech(policy: LeechPolicy, card: StudyCard, lapses: number, at: string): StudyCard {
	const tags = addTag(card.tags ?? [], LEECH_TAG);
	const { leech: _old, ...rest } = card;
	void _old;
	const next: StudyCard = { ...rest, ...(tags.length > 0 ? { tags } : {}), leech: { at, lapses } };
	if (policy.action === 'suspend' && next.suspended === undefined) next.suspended = { at, reason: 'leech' };
	return next;
}

/** isLeech: the card is tagged `leech` (any case) or suspended for the reason `leech`. */
export function isLeech(card: Pick<StudyCard, 'tags' | 'suspended'>): boolean {
	return hasTag(card.tags, LEECH_TAG) || card.suspended?.reason === 'leech';
}

/** A card the rule acts on, and its lapses. */
export interface LeechTarget {
	cardId: string;
	lapses: number;
}

/** pendingLeeches: the cards the rule acts on now, given each card's lapses (absent: none). */
export function pendingLeeches(
	policy: LeechPolicy,
	cards: readonly StudyCard[],
	lapses: ReadonlyMap<string, number>
): LeechTarget[] {
	if (policy.action === 'off') return [];
	const out: LeechTarget[] = [];
	for (const card of cards) {
		const n = lapses.get(card.id) ?? 0;
		if (leechDue(policy, card, n)) out.push({ cardId: card.id, lapses: n });
	}
	return out;
}
