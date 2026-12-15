// The ripples on Home's week play only on the first Home open of the learner's day (#357; plan §3, design §7: "the
// first time Home opens"); later opens that day show them still. The day is the learner's (lib/time/studyDay.ts),
// kept per user on this device (localStorage), so a reload the same day stays still and the next day plays again.
// Without storage they stay still (no module state: record 0009), unless the caller hands its own memory.

const PREFIX = 'qinqin.water.ripples.';

/** The device key that holds the last day the ripples played for a user. */
export function rippleDayKey(user: number | null): string {
	return `${PREFIX}${user ?? 'anon'}`;
}

/**
 * claimRipples: true when this is the first Home open of `today` (YYYY-MM-DD, the learner's day) for `user` on
 * this device — the caller plays the ripples — and records it; false when they already played that day. Without
 * storage, `memory` (when given) keeps the record; with neither, the ripples stay still (the calmer guess).
 */
export function claimRipples(
	storage: Storage | null,
	user: number | null,
	today: string,
	memory?: Map<string, string>
): boolean {
	const key = rippleDayKey(user);
	if (storage !== null) {
		try {
			if (storage.getItem(key) === today) return false;
			storage.setItem(key, today);
			return true;
		} catch {
			// Private mode or blocked site data: the tab remembers instead.
		}
	}
	if (memory === undefined || memory.get(key) === today) return false;
	memory.set(key, today);
	return true;
}
