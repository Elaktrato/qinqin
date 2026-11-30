// The leech settings' threshold list (#66): the common values, plus a stored
// value outside them (another client may store any of 2-99). Pure.

/** The thresholds Settings offers. */
export const THRESHOLD_CHOICES: readonly number[] = [3, 4, 5, 6, 7, 8, 10, 12, 15, 20];

/** thresholdChoices: the list, with `current` added in order when it is not one of them. */
export function thresholdChoices(current: number | null): number[] {
	if (current === null || THRESHOLD_CHOICES.includes(current)) return [...THRESHOLD_CHOICES];
	return [...THRESHOLD_CHOICES, current].sort((a, b) => a - b);
}
