// How strict (#136 part 2, Settings → Sound and speaking): how clear a mistake must be before the on-device
// feedback (#213 stages 1 and 2) names it. #213's thresholds are tuned on synthetic voices only, so the levels never
// go below them: Strict is exactly #213's values, Normal (the default) and Easy ask for a clearer mistake. A "sounds
// right" verdict keeps #213's certainty at every level. The feedback is a guide; the learner grades. The level is a
// setting of this device for this person (localStorage), never synced.

import { TUNED_ACCENT } from './japanese';
import { TUNED_TONE_MARGIN } from './mandarin';

export type Strictness = 'easy' | 'normal' | 'strict';

/** In the order the setting shows them (the SettingsSound board: Easy · Normal · Strict). */
export const STRICTNESS_LEVELS: readonly Strictness[] = ['easy', 'normal', 'strict'];

export const DEFAULT_STRICTNESS: Strictness = 'normal';

/** What a level sets, in semitones. */
export interface StrictThresholds {
	/** A wrong tone is named when its shape clears the deciding threshold by at least this much. */
	toneWrongMargin: number;
	/** A downstep the word does not have is named when the fall is at least this big. */
	accentWrongFall: number;
	/** A missing downstep is named when the largest fall is under this. */
	accentWrongFlat: number;
}

const LEVELS: Readonly<Record<Strictness, StrictThresholds>> = {
	strict: {
		toneWrongMargin: TUNED_TONE_MARGIN,
		accentWrongFall: TUNED_ACCENT.downstep,
		accentWrongFlat: TUNED_ACCENT.noFall
	},
	normal: { toneWrongMargin: 1, accentWrongFall: 3.5, accentWrongFlat: 1.5 },
	easy: { toneWrongMargin: 1.5, accentWrongFall: 4, accentWrongFlat: 1 }
};

/** The feedback thresholds of a strictness level. */
export function strictThresholds(level: Strictness): StrictThresholds {
	return LEVELS[level];
}

/** Whether a value is a strictness level. */
export function isStrictness(value: unknown): value is Strictness {
	return typeof value === 'string' && (STRICTNESS_LEVELS as readonly string[]).includes(value);
}

/** The localStorage key of a person's level on this device. */
export function strictnessKey(user: number): string {
	return `qinqin.speaking.strict.${user}`;
}

/** readStrictness: the person's level here; Normal when none was picked or nothing can be read. */
export function readStrictness(storage: Storage | null, user: number | null): Strictness {
	if (storage === null || user === null) return DEFAULT_STRICTNESS;
	try {
		const value = storage.getItem(strictnessKey(user));
		return isStrictness(value) ? value : DEFAULT_STRICTNESS;
	} catch {
		return DEFAULT_STRICTNESS;
	}
}

/** Stores the person's strictness on this device; a storage failure keeps it for this page only. */
export function writeStrictness(storage: Storage | null, user: number, level: Strictness): void {
	if (storage === null) return;
	try {
		storage.setItem(strictnessKey(user), level);
	} catch {
		// Storage full or blocked: the level holds for this page only.
	}
}
