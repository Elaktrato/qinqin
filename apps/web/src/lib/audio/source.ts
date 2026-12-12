import { apiBlob } from '../api/client';
import type { ClipCache } from '../context/caches';

// The clip route needs the bearer token, which an <audio src> cannot send,
// so clips are fetched with the API client and played from object URLs. The
// most recent clips stay in memory (a study session replays a few); older
// ones are revoked.
const MAX_CLIPS = 40;

export interface Slot {
	promise: Promise<string>;
	url?: string;
	/**
	 * The clip's bytes, kept with its object URL: the URL is for <audio> playback only (media-src allows blob:), while
	 * whatever needs the audio itself (Say it's model wave) reads it from here. The page's CSP (connect-src 'self')
	 * refuses fetch() of a blob: URL.
	 */
	blob?: Blob;
}

// trim keeps the MAX_CLIPS most recently used clips that have finished loading:
// a clip still being fetched is never dropped, so no object URL is created for
// an entry that is already gone (it would leak), and none is revoked in use.
function trim(cache: Map<string, Slot>): void {
	for (const [key, slot] of cache) {
		if (cache.size <= MAX_CLIPS) return;
		if (slot.url === undefined) continue;
		cache.delete(key);
		URL.revokeObjectURL(slot.url);
	}
}

/** readyClipUrl is the object URL of a clip that has already been fetched, else null; it never waits. */
export function readyClipUrl(clips: ClipCache, clipUrl: string): string | null {
	return clips.slots.get(clipUrl)?.url ?? null;
}

/**
 * clipBlobOf is the audio behind an object URL that clipObjectUrl made and still holds (any voice's clip in the
 * session's slots), else null; it never waits and never fetches.
 */
export function clipBlobOf(clips: ClipCache, objectUrl: string): Blob | null {
	for (const slot of clips.slots.values()) if (slot.url === objectUrl && slot.blob !== undefined) return slot.blob;
	return null;
}

/**
 * clipObjectUrl returns a playable object URL for a clip URL, fetching it once. `load` fetches the audio (default:
 * GET the URL with the bearer token); AI voices (#301) pass their own, keyed by a name of their own.
 */
export function clipObjectUrl(
	clips: ClipCache,
	clipUrl: string,
	load: () => Promise<Blob> = () => apiBlob(clipUrl)
): Promise<string> {
	const cache = clips.slots;
	const hit = cache.get(clipUrl);
	if (hit) {
		// Refresh its place so the least recently used goes first.
		cache.delete(clipUrl);
		cache.set(clipUrl, hit);
		return hit.promise;
	}
	const slot: Slot = {
		promise: load().then((blob) => {
			slot.blob = blob;
			slot.url = URL.createObjectURL(blob);
			trim(cache);
			return slot.url;
		})
	};
	slot.promise.catch(() => {
		if (cache.get(clipUrl) === slot) cache.delete(clipUrl);
	});
	cache.set(clipUrl, slot);
	trim(cache);
	return slot.promise;
}
