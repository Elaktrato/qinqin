// A practice session's choices (#303): review ahead or cram, kept in the
// tab's session config (session.ts) beside the setup it was started from.
// Pure. The planner is practicePlan.ts; the rule docs/contracts/study/practice.json.

import { CARD_KINDS, GENERAL_DECK_ID, type StudyCardKind } from '#lib/studycore/types.ts';
import { FOCUS_SOURCES, validFocusSize, type FocusRequest, type FocusSource } from './focusPlan';
import { validPracticeDays, validPracticeSize, type PracticeRequest } from './practicePlan';
import { newSessionSeed, type StudySessionConfig } from './session';

export type PracticeConfig =
	| { type: 'ahead'; days: number; size: number | null; real: boolean }
	| { type: 'cram'; source: 'setup'; size: number | null }
	| { type: 'cram'; source: 'failed'; days: number; size: number | null }
	| { type: 'cram'; source: 'cards'; size: number | null }
	/** A focus session (#76, focusPlan.ts): its answers are ordinary reviews. */
	| { type: 'focus'; source: FocusSource; size: number | null };

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** parsePracticeConfig reads the stored member; null when it cannot be read (the session config is then dropped). */
export function parsePracticeConfig(raw: unknown): PracticeConfig | null {
	if (!isRecord(raw) || !('size' in raw)) return null;
	if (raw.type === 'focus') {
		const source = FOCUS_SOURCES.find((s) => s === raw.source);
		return source !== undefined && validFocusSize(source, raw.size)
			? { type: 'focus', source, size: raw.size }
			: null;
	}
	if (!validPracticeSize(raw.size)) return null;
	const size = raw.size;
	if (raw.type === 'ahead') {
		return validPracticeDays(raw.days) ? { type: 'ahead', days: raw.days, size, real: raw.real === true } : null;
	}
	if (raw.type !== 'cram') return null;
	if (raw.source === 'setup' || raw.source === 'cards') return { type: 'cram', source: raw.source, size };
	if (raw.source === 'failed' && validPracticeDays(raw.days))
		return { type: 'cram', source: 'failed', days: raw.days, size };
	return null;
}

/**
 * recordsPractice: the session writes `practice` events (everything but review ahead counted as real reviews and
 * focus sessions, #76).
 */
export function recordsPractice(practice: PracticeConfig): boolean {
	return !(practice.type === 'focus' || (practice.type === 'ahead' && practice.real));
}

/** focusRequestOf: what the focus planner is asked for (the session's card types, every deck); null otherwise. */
export function focusRequestOf(config: StudySessionConfig): FocusRequest | null {
	const practice = config.practice;
	if (practice?.type !== 'focus') return null;
	const kinds = CARD_KINDS.filter((kind): kind is StudyCardKind => config.cardTypes.includes(kind));
	return { source: practice.source, kinds, size: practice.size };
}

/**
 * practiceRequestOf: what the planner is asked for: the setup's decks (or its
 * level's entries) and card types, or the session's card ids; null without
 * a practice member.
 */
export function practiceRequestOf(
	config: StudySessionConfig,
	levelEntryIds: readonly number[]
): PracticeRequest | null {
	const practice = config.practice;
	if (practice === undefined || practice.type === 'focus') return null;
	if (practice.type === 'cram' && practice.source === 'cards') {
		return { type: 'cram', source: 'cards', cardIds: [...(config.cardIds ?? [])], size: practice.size };
	}
	const scope = config.mode === 'levels' ? { entryIds: [...levelEntryIds] } : { deckIds: [...config.deckIds] };
	const kinds = CARD_KINDS.filter((kind): kind is StudyCardKind => config.cardTypes.includes(kind));
	if (practice.type === 'ahead') return { type: 'ahead', days: practice.days, scope, kinds, size: practice.size };
	if (practice.source === 'failed')
		return { type: 'cram', source: 'failed', days: practice.days, scope, kinds, size: practice.size };
	return { type: 'cram', source: 'setup', scope, kinds, size: practice.size };
}

/**
 * practiceSessionConfig: a cram session over a list of cards, all of them by
 * default (the card browser's selection, #305: decks and card types do not
 * narrow it). The caller saves it (saveConfig) and opens /study/session.
 */
export function practiceSessionConfig(
	cardIds: readonly string[],
	from: string,
	seed: number = newSessionSeed(),
	size: number | null = null
): StudySessionConfig {
	return {
		mode: 'decks',
		schemeId: null,
		levelName: null,
		deckIds: [GENERAL_DECK_ID],
		newLimit: 20,
		reviewLimit: 100,
		cardTypes: [...CARD_KINDS],
		cardIds: [...cardIds],
		practice: { type: 'cram', source: 'cards', size },
		seed,
		from
	};
}
