// The pitch accents of entries for the pitch-accent lines (#281): one question per entry per session (record 0009);
// "none" ([]) is remembered, a failure shows nothing and is asked again later. Online only: the service worker keeps
// no copy of the route (contract 128), so offline draws no line.
import { getEntryPitch } from '#lib/api/pitch.ts';
import type { ReadingPitch } from './answer';

/** The session's pitch accents by entry (#281): asked once, none remembered, failures asked again. */
export class PitchCache {
	readonly loaded = new Map<number, ReadingPitch[]>();
	readonly inFlight = new Map<number, Promise<ReadingPitch[]>>();

	/** The remembered answer, or undefined when the entry was not asked yet. */
	peek(entryId: number): ReadingPitch[] | undefined {
		return this.loaded.get(entryId);
	}

	clear(): void {
		this.loaded.clear();
		this.inFlight.clear();
	}
}

/** pitchFor: the pitch of an entry's readings ([] for none or on an error); concurrent callers share one request. */
export function pitchFor(
	cache: PitchCache,
	entryId: number,
	fetcher: (id: number) => Promise<ReadingPitch[]> = getEntryPitch
): Promise<ReadingPitch[]> {
	const known = cache.loaded.get(entryId);
	if (known !== undefined) return Promise.resolve(known);
	const pending = cache.inFlight.get(entryId);
	if (pending !== undefined) return pending;
	const promise = fetcher(entryId).then(
		(pitch) => {
			if (cache.inFlight.get(entryId) === promise) {
				cache.inFlight.delete(entryId);
				cache.loaded.set(entryId, pitch);
			}
			return pitch;
		},
		() => {
			if (cache.inFlight.get(entryId) === promise) cache.inFlight.delete(entryId);
			return [];
		}
	);
	cache.inFlight.set(entryId, promise);
	return promise;
}
