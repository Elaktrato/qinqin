// The audiobooks shelf's display rules (docs/contracts/audiobooks/README.md).

/** minutesOf: a recording's length in whole minutes, at least 1. */
export function minutesOf(ms: number): number {
	return Math.max(1, Math.round(ms / 60_000));
}
