// Per-credential API cache partitions. Shared by the worker and the page so
// both name a partition the same way. The name is a hash of the request's own
// credential (requestCredential): its Authorization header, or the session key
// of a cookie session (#377): the worker never learns an identity, and a
// different session (another user, or the same user after a new login) can
// only ever find an empty partition.

/** Every API cache name of every generation starts with this. */
export const API_CACHE_FAMILY = 'qinqin-api-v';
/** The current generation's prefix; the partition suffix follows. */
export const API_CACHE_PREFIX = 'qinqin-api-v1-';

/**
 * The partitions of sessions signed out on this device (#424): the page marks one here before it deletes the
 * partitions, and the worker never opens or fills a marked one, so a read still in flight at sign-out cannot
 * re-create it. Not in the API family: the sign-out cleanup leaves it; a sign-in clears it.
 */
export const REVOKED_CACHE = 'qinqin-revoked';

/** The key a signed-out partition is marked by in REVOKED_CACHE. */
export function revokedKey(partition: string): string {
	return `https://revoked.qinqin.invalid/${partition}`;
}

export interface SubtleDigest {
	digest(algorithm: string, data: BufferSource): Promise<ArrayBuffer>;
}

/** A session key (docs/contracts/auth/session-cookie.json): the token's second half, 32 hex digits. */
const SESSION_KEY_SHAPE = /^[0-9a-f]{32}$/;

/**
 * requestCredential is what a request is partitioned by: its Authorization header (an access token, or a session not
 * yet moved to the cookie), else `Session <key>` for a cookie session's X-Qinqin-Csrf; null for a signed-out request
 * ("-" or none), which is never stored.
 */
export function requestCredential(headers: { get(name: string): string | null }): string | null {
	const authorization = headers.get('authorization');
	if (authorization) return authorization;
	const key = headers.get('x-qinqin-csrf');
	return key !== null && SESSION_KEY_SHAPE.test(key) ? `Session ${key}` : null;
}

/** partitionName: `qinqin-api-v1-` + the first 32 hex digits of SHA-256(credential). */
export async function partitionName(
	authorization: string,
	subtle: SubtleDigest = globalThis.crypto.subtle
): Promise<string> {
	const bytes = new TextEncoder().encode(authorization);
	const digest = new Uint8Array(await subtle.digest('SHA-256', bytes));
	let hex = '';
	for (const byte of digest) hex += byte.toString(16).padStart(2, '0');
	return API_CACHE_PREFIX + hex.slice(0, 32);
}
