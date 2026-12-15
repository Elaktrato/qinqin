// Page-side cleanup of the service worker's API cache partitions. The worker
// cannot read localStorage; the page knows when a session starts, switches or
// ends and removes every partition that is not the current credential's.

import { partitionCredential } from '../api/client';
import { API_CACHE_FAMILY, REVOKED_CACHE, partitionName, revokedKey } from './sw/partition';

export interface CachesLike {
	keys(): Promise<string[]>;
	delete(name: string): Promise<boolean>;
}

/** ownPartition: the partition name of the tab's session (a getToken() value), as the worker names it. */
export function ownPartition(token: string): Promise<string> {
	return partitionName(partitionCredential(token));
}

/**
 * cleanupPartitions deletes every API partition (any generation) except
 * `keep`; null keeps none (sign-out). Shell and stroke caches are not user
 * data and stay. Without Cache Storage (plain HTTP) or on any failure it does
 * nothing: cleanup must never break signing in or out.
 */
export async function cleanupPartitions(
	cachesLike: CachesLike | undefined = typeof caches === 'undefined' ? undefined : caches,
	keep: string | null
): Promise<void> {
	if (cachesLike === undefined) return;
	try {
		for (const name of await cachesLike.keys()) {
			if (name.startsWith(API_CACHE_FAMILY) && name !== keep) await cachesLike.delete(name);
		}
		// A session is current again: the marks of signed-out ones have done their work.
		if (keep !== null) await cachesLike.delete(REVOKED_CACHE);
	} catch {
		// Best effort.
	}
}

/** What forgetSession needs of Cache Storage: CachesLike, and a cache to mark a partition in. */
export interface MarkingCaches extends CachesLike {
	open(name: string): Promise<{ put(request: string, response: Response): Promise<void> }>;
}

/**
 * forgetSession is the sign-out cleanup (#424): it marks the partition of `partition` (ownPartition of the token
 * being signed out, worked out before the token is cleared) as signed out, so the worker neither re-creates nor
 * fills it for a read still in flight, then deletes every API partition. Best effort, like cleanupPartitions.
 */
export async function forgetSession(
	cachesLike: MarkingCaches | undefined = typeof caches === 'undefined' ? undefined : caches,
	partition: Promise<string> | null
): Promise<void> {
	if (cachesLike === undefined) return;
	try {
		if (partition !== null) {
			const marks = await cachesLike.open(REVOKED_CACHE);
			await marks.put(revokedKey(await partition), new Response(''));
		}
	} catch {
		// Best effort: the partitions still go.
	}
	await cleanupPartitions(cachesLike, null);
}
