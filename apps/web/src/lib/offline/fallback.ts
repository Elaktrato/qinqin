// The offline fallbacks (#455): a request to the server first, and the kept dictionaries when it cannot be reached
// (no answer at all, or 502, 503 or 504: the worker answers so when it has no saved copy). Any other error, or a
// question the device cannot answer, keeps the server's error. The API modules stay the server's requests; the
// device's answers come from the session (`session.offlineDictionaries`) and are marked `offline: true`.

import { getEntry } from '#lib/api/entries.ts';
import { search, type SearchOptions } from '#lib/api/search.ts';
import type { Entry, LookupResult, OfflineMarked, SearchHit } from '#lib/api/types.ts';

const UNREACHABLE_STATUSES = new Set([502, 503, 504]);

/**
 * isUnreachable: the request failed for a network reason (fetch rejected: offline, DNS, a refused connection) or the
 * server answered 502, 503 or 504. An abort is the caller's own and is not. An API error is read by its shape (a
 * numeric `status`), so a test's partial mock of the client changes nothing here.
 */
export function isUnreachable(err: unknown): boolean {
	if (typeof err !== 'object' || err === null) return false;
	if ((err as { name?: unknown }).name === 'AbortError') return false;
	const status = (err as { status?: unknown }).status;
	if (typeof status === 'number') return UNREACHABLE_STATUSES.has(status);
	return err instanceof TypeError;
}

/** fallBack: the answer of offline() for the request that failed with `err`, or `err` again (the rule above). */
async function fallBack<T>(err: unknown, offline: (() => Promise<T | null>) | undefined): Promise<T> {
	if (offline === undefined || !isUnreachable(err)) throw err;
	let value: T | null = null;
	try {
		value = await offline();
	} catch {
		// The device's database failed too: the server's error stands.
	}
	if (value === null) throw err;
	return value;
}

/** withOffline runs online(); when it fails because the server cannot be reached, offline() may answer instead. */
export async function withOffline<T>(
	online: () => Promise<T>,
	offline: (() => Promise<T | null>) | undefined
): Promise<{ value: T; offline: boolean }> {
	try {
		return { value: await online(), offline: false };
	} catch (err) {
		return { value: await fallBack(err, offline), offline: true };
	}
}

/** The device's search (the session's offlineDictionaries.search): null when it cannot answer the query. */
export type OfflineSearch = (lang: string, q: string, opts: SearchOptions) => Promise<SearchHit[] | null>;

/** searchOrOffline: GET /api/search, else the kept dictionaries; `offline` says which answered. */
export async function searchOrOffline(
	lang: string,
	q: string,
	opts: SearchOptions,
	offline?: OfflineSearch
): Promise<{ hits: SearchHit[]; offline: boolean }> {
	const out = await withOffline(() => search(lang, q, opts), offline && (() => offline(lang, q, opts)));
	return { hits: out.value, offline: out.offline };
}

/**
 * getEntryOrOffline: GET /api/entries/{id}, else the entry from the kept dictionaries (marked offline). The server's
 * answer settles as soon as the request's would with a catch: not an async wrapper, which would add turns. The study
 * session shows a card's frame first and its entry when this settles; a few turns later the frame stands alone for a
 * moment, which the session's DOM tests read as a missing entry.
 */
export function getEntryOrOffline(
	id: number,
	offline?: (id: number) => Promise<OfflineMarked<Entry> | null>
): Promise<Entry> {
	return getEntry(id).catch((err: unknown) => fallBack<Entry>(err, offline && (() => offline(id))));
}

/** isOfflineCopy: the answer was built on the device from the kept dictionaries. */
export function isOfflineCopy<T extends object>(v: T): v is OfflineMarked<T> {
	return (v as { offline?: unknown }).offline === true;
}

/** The device's lookup (the session's offlineDictionaries.lookup): null when no kept dictionary of the language. */
export type OfflineLookup = (
	lang: string,
	text: string,
	offset: number,
	kinds?: string[]
) => Promise<LookupResult[] | null>;

/** The shape of lookupAt (and of the reader's cached lookup). */
export type LookupFunction = (
	lang: string,
	text: string,
	offset: number,
	kinds?: string[],
	signal?: AbortSignal
) => Promise<LookupResult[]>;

/**
 * lookupOrOffline: the lookup `online` (the reader's cached GET /api/lookup), else the kept dictionaries' match. The
 * device's results are marked offline and are not cached: the next lookup asks the server again.
 */
export function lookupOrOffline(online: LookupFunction, offline: OfflineLookup | undefined): LookupFunction {
	if (offline === undefined) return online;
	return async (lang, text, offset, kinds, signal) =>
		(
			await withOffline(
				() => online(lang, text, offset, kinds, signal),
				() => (signal?.aborted ? Promise.resolve(null) : offline(lang, text, offset, kinds))
			)
		).value;
}

/** isOfflineMatch: some result of a lookup was matched on the device. */
export function isOfflineMatch(results: readonly LookupResult[] | null | undefined): boolean {
	return (results ?? []).some((r) => isOfflineCopy(r));
}
